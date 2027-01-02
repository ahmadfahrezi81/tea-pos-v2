package chatevent

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// whatsNew is packages/shell/whats-new.json, copied by `generate` (CI fails on a stale copy).
//
//go:embed whats-new.json
var whatsNew []byte

// ReleaseEntry is one entry of What's new: a version's lines for some apps.
type ReleaseEntry struct {
	Version string              `json:"version"`
	Apps    []string            `json:"apps"`
	Lines   map[string][]string `json:"lines"`
}

// WhatsNew is Go's copy of What's new, newest first; nil if it cannot be read.
func WhatsNew() []ReleaseEntry {
	var entries []ReleaseEntry
	_ = json.Unmarshal(whatsNew, &entries)
	return entries
}

// Poster posts the worker's events, each in its own transaction.
type Poster struct {
	Pool *pgxpool.Pool
	// Queue for a job's transaction: the worker's own River client, from the job's context.
	Queue func(ctx context.Context) Queue
	// ThreadQueue, the same for a line in one of the app's threads (task 081).
	ThreadQueue func(ctx context.Context) ThreadQueue
	// WhatsNew overrides the embedded What's new (tests).
	WhatsNew []byte
}

func (p Poster) post(ctx context.Context, e Event) (bool, error) {
	var posted bool
	err := pgx.BeginFunc(ctx, p.Pool, func(tx pgx.Tx) error {
		var err error
		posted, err = p.postIn(ctx, tx, e)
		return err
	})
	return posted, err
}

func (p Poster) postIn(ctx context.Context, tx pgx.Tx, e Event) (bool, error) {
	var queue Queue
	if p.Queue != nil {
		queue = p.Queue(ctx)
	}
	return Post(ctx, tx, queue, e)
}

func date(t time.Time) pgtype.Date {
	return pgtype.Date{Time: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
}

// Said is what a message's run did: how many were sent, and about what (items, stores).
type Said struct {
	Sent  int
	Names []string
}

// add counts a message that was posted, not one that was there already.
func (s *Said) add(posted bool, names ...string) {
	if posted {
		s.Sent++
		s.Names = append(s.Names, names...)
	}
}

// DaySummaries posts each of a business's stores' day on day (WIB): cups and sales, against the day
// before and the 7 days before it. Once per day, however often it runs.
func (p Poster) DaySummaries(ctx context.Context, tenant pgtype.UUID, day time.Time) (Said, error) {
	var said Said
	day = day.In(domain.WIB)
	rows, err := store.New(p.Pool).StoreDayTotals(ctx, store.StoreDayTotalsParams{TenantID: tenant, FromDate: date(day.AddDate(0, 0, -7)), ToDate: date(day)})
	if err != nil {
		return said, err
	}
	today := day.Format(time.DateOnly)
	// Rows come a store at a time.
	for len(rows) > 0 {
		n := 1
		for n < len(rows) && rows[n].StoreID == rows[0].StoreID {
			n++
		}
		days := rows[:n]
		rows = rows[n:]
		this := days[len(days)-1]
		if this.Date.Time.Format(time.DateOnly) != today {
			continue
		}
		var prev any
		var sum int64
		before := days[:len(days)-1]
		for _, r := range before {
			sum += r.Cups
			if r.Date.Time.Format(time.DateOnly) == day.AddDate(0, 0, -1).Format(time.DateOnly) {
				prev = r.Cups
			}
		}
		data := map[string]any{
			"dayId": this.ID.String(), "storeId": this.StoreID.String(), "date": today,
			"link": Link{Kind: LinkDay, ID: this.ID.String()},
			"cups": this.Cups, "sales": this.Sales, "prevCups": prev,
		}
		if len(before) > 0 {
			data["avgCups"] = float64(sum) / float64(len(before))
		}
		ok, err := p.post(ctx, Event{Tenant: tenant, Where: Store(this.StoreID), Type: DaySummary, Data: data, Key: "day:" + today})
		if err != nil {
			return said, fmt.Errorf("day summary %s: %w", this.ID, err)
		}
		said.add(ok, this.Store)
	}
	return said, nil
}

// PayTotal posts, the morning after a pay period ends, what it owes in all to VIP.
func (p Poster) PayTotal(ctx context.Context, tenant pgtype.UUID, now time.Time) (Said, error) {
	var said Said
	q := store.New(p.Pool)
	yesterday := now.In(domain.WIB).AddDate(0, 0, -1)
	frequency, err := q.GetPayFrequency(ctx, tenant)
	if err != nil {
		return said, err
	}
	start, end, err := domain.PayWindow(yesterday, frequency)
	if err != nil || end.Format(time.DateOnly) != yesterday.Format(time.DateOnly) {
		return said, err
	}
	data, _, err := periodData(ctx, q, tenant, start, end)
	if err != nil || data == nil {
		return said, err
	}
	ok, err := p.post(ctx, payTotal(tenant, start, data))
	said.add(ok)
	return said, err
}

// PushReminders tells each person with notifications on nowhere that they are off, in their Inbox.
func (p Poster) PushReminders(ctx context.Context, tenant pgtype.UUID, now time.Time) (Said, error) {
	var said Said
	people, err := store.New(p.Pool).PeopleWithoutPush(ctx, tenant)
	if err != nil {
		return said, err
	}
	for _, u := range people {
		ok, err := p.post(ctx, Event{Tenant: tenant, Where: Inbox(u.ID), Type: PushReminder, Key: "push_reminder:" + now.In(domain.WIB).Format(time.DateOnly),
			Data: map[string]any{"link": Link{Kind: LinkPermissions, ID: "all"}}})
		if err != nil {
			return said, err
		}
		said.add(ok, u.FullName)
	}
	return said, nil
}

// BalanceReminders asks each of the Office's members and admins for the real amounts, in their Inbox.
func (p Poster) BalanceReminders(ctx context.Context, tenant pgtype.UUID, now time.Time) (Said, error) {
	var said Said
	people, err := store.New(p.Pool).ListTenantPeople(ctx, store.ListTenantPeopleParams{TenantID: tenant})
	if err != nil {
		return said, err
	}
	for _, u := range people {
		level := auth.LevelIn("backoffice", auth.Membership{Status: u.Status, Owner: u.IsOwner, Access: u.BackofficeAccess, HasLevels: u.HasLevels, Role: u.Role})
		if !level.AtLeast(auth.Member) {
			continue
		}
		ok, err := p.post(ctx, Event{Tenant: tenant, Where: Inbox(u.ID), Type: BalanceCheck, Key: "balance_check:" + now.In(domain.WIB).Format(time.DateOnly),
			Data: map[string]any{"link": Link{Kind: LinkBalance, ID: "all"}}})
		if err != nil {
			return said, err
		}
		said.add(ok, u.FullName)
	}
	return said, nil
}

// NewestRelease is What's new's newest version (notes, else the embedded file), or "".
func NewestRelease(notes []byte) string {
	if notes == nil {
		notes = whatsNew
	}
	var entries []ReleaseEntry
	if json.Unmarshal(notes, &entries) != nil || len(entries) == 0 {
		return ""
	}
	return entries[0].Version
}

// Releases posts the newest What's new version to General in every tenant that uses chat,
// once: the worker runs it as it starts, so after each release's deploy; on production only once
// both apps serve the release (jobs.ReleaseWorker, task 084).
func (p Poster) Releases(ctx context.Context) error {
	notes := whatsNew
	if p.WhatsNew != nil {
		notes = p.WhatsNew
	}
	var entries []ReleaseEntry
	if err := json.Unmarshal(notes, &entries); err != nil {
		return err
	}
	if len(entries) == 0 {
		return nil
	}
	v := entries[0].Version
	tenants, err := store.New(p.Pool).ListChatTenants(ctx)
	if err != nil {
		return err
	}
	for _, t := range tenants {
		if _, err := p.post(ctx, Event{Tenant: t, Where: General(), Type: Release, Key: "release:" + v, Data: map[string]any{
			"version": v, "link": Link{Kind: LinkWhatsNew, ID: v},
		}}); err != nil {
			return fmt.Errorf("release %s: %w", t, err)
		}
	}
	return nil
}
