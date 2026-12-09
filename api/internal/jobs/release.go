package jobs

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/riverqueue/river"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
)

// The apps production serves: the release message waits until every one serves the new build
// (task 084: it came a minute before the build could be loaded; the API deploys first).
var prodApps = []string{"https://tea-pos.lykostech.app", "https://tea-office.lykostech.app", "https://tea-center.lykostech.app"}

const (
	// releaseWait: past this, the message is posted anyway (an app that never answers must not
	// keep it back for ever).
	releaseWait = 30 * time.Minute
	// releaseAgain: how soon the apps are asked again.
	releaseAgain = time.Minute
)

// ReleaseArgs links the newest What's new in General, once per version.
type ReleaseArgs struct{}

func (ReleaseArgs) Kind() string { return "release" }

type ReleaseWorker struct {
	river.WorkerDefaults[ReleaseArgs]
	Events chatevent.Poster
	// Apps are asked for their build before posting; none (staging, a laptop) posts at once.
	Apps   []string
	Client *http.Client
}

func (w *ReleaseWorker) Work(ctx context.Context, j *river.Job[ReleaseArgs]) error {
	if v := chatevent.NewestRelease(w.Events.WhatsNew); v != "" && len(w.Apps) > 0 && time.Since(j.CreatedAt) < releaseWait {
		if !AppsServe(ctx, w.Client, w.Apps, v) {
			return river.JobSnooze(releaseAgain)
		}
	}
	return w.Events.Releases(ctx)
}

// AppsServe: every app's version.json (static, never cached) names this release, as
// "backoffice@2026.12.3+a1b2c3d".
func AppsServe(ctx context.Context, client *http.Client, apps []string, version string) bool {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	for _, app := range apps {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, app+"/version.json", nil)
		if err != nil {
			return false
		}
		req.Header.Set("Cache-Control", "no-cache")
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		var body struct {
			Version string `json:"version"`
		}
		err = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			return false
		}
		_, tag, _ := strings.Cut(body.Version, "@")
		if release, _, _ := strings.Cut(tag, "+"); release != version {
			return false
		}
	}
	return true
}
