//go:build integration

package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
)

// TestAppsServe: the release message waits until every app's version.json names the release.
func TestAppsServe(t *testing.T) {
	app := func(body string, status int) string {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/version.json" {
				http.NotFound(w, r)
				return
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(srv.Close)
		return srv.URL
	}
	ctx := context.Background()
	seller := app(`{"version":"seller@2026.12.3+a1b2c3d"}`, 200)
	office := app(`{"version":"backoffice@2026.12.3+a1b2c3d"}`, 200)
	old := app(`{"version":"backoffice@2026.12.2+0000000"}`, 200)
	down := app(`oops`, 502)
	for _, c := range []struct {
		apps []string
		want bool
	}{
		{[]string{seller, office}, true},
		{[]string{seller, old}, false},
		{[]string{seller, down}, false},
	} {
		if got := jobs.AppsServe(ctx, nil, c.apps, "2026.12.3"); got != c.want {
			t.Errorf("%v: %v, want %v", c.apps, got, c.want)
		}
	}
}
