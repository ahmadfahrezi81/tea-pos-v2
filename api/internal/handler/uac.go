package handler

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

var (
	uacAccess = auth.App("backoffice", auth.Guest)
	uacWrite  = auth.App("backoffice", auth.Admin).Idempotent()
	// Where and when someone signs in is for admins only.
	uacAdmin = auth.App("backoffice", auth.Admin)

	errPersonNotFound = httpx.NotFound("person_not_found", "No such person in this tenant")
	errBadLevel       = httpx.New(http.StatusBadRequest, "bad_level", "That app does not offer that level")
	errOwnerKept      = httpx.New(http.StatusUnprocessableEntity, "owner_kept", "Only the owner can change their own name, phone, notifications and sign-ins, and they always keep full access")
	errAdminKept      = httpx.New(http.StatusUnprocessableEntity, "admin_kept", "Only the owner can make someone an admin, or change one")
	errNotYourself    = httpx.New(http.StatusUnprocessableEntity, "not_yourself", "You cannot turn yourself off")
	errSessionGone    = httpx.NotFound("session_not_found", "That session has already ended")
)

// AccessChanged: someone's levels, stores or status changed; UAC refetches, and their app reloads /me.
const accessChanged = "access"

// uacOp is a UAC route under /tenants/{tenant}/uac.
func uacOp(id, method, path, summary string) huma.Operation {
	return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/uac" + path, Summary: summary, Tags: []string{"uac"}}
}

func registerUac(api huma.API, d Deps) {

	route(api, uacOp("getUac", http.MethodGet, "", "Everyone in the tenant, with their levels per app"), uacAccess,
		func(ctx context.Context, _ *contract.TenantInput) (*contract.UacOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			people, err := d.Queries.ListTenantPeople(ctx, store.ListTenantPeopleParams{TenantID: caller.TenantID})
			if err != nil {
				return nil, err
			}
			out := &contract.UacOutput{}
			out.Body.People = make([]contract.UacPerson, len(people))
			for i, p := range people {
				out.Body.People[i] = uacPerson(p)
			}
			return out, nil
		})

	route(api, uacOp("getUacPerson", http.MethodGet, "/people/{userId}", "One person: their levels per app, stores and status"), uacAccess,
		func(ctx context.Context, in *contract.UacPersonInput) (*contract.UacPersonOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			p, err := person(ctx, d.Queries, caller.TenantID, in.UserID)
			if err != nil {
				return nil, err
			}
			out := uacPerson(p)
			out.Bank = &contract.Bank{Name: p.BankName, AccountNumber: p.BankAccountNumber, AccountHolder: p.BankAccountHolder}
			if caller.Level == auth.Admin && out.Access.Chat != "" {
				if out.Push, err = personPush(ctx, d.Queries, caller.TenantID, p.ID, out.Access); err != nil {
					return nil, err
				}
			}
			return &contract.UacPersonOutput{Body: out}, nil
		})

	route(api, uacOp("setUacPerson", http.MethodPut, "/people/{userId}", "Set a person's levels per app, stores and status, at once"), uacWrite,
		func(ctx context.Context, in *contract.SetUacPersonInput) (*contract.UacPersonOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			p, err := person(ctx, q, caller.TenantID, in.UserID)
			if err != nil {
				return nil, err
			}
			if err := setPerson(ctx, q, caller, p, in.Body); err != nil {
				return nil, err
			}
			// Go checks their access again on their next request, not a minute later.
			idem.AfterCommit(ctx, func() { d.Sessions.ForgetUser(p.ID) })
			p, err = person(ctx, q, caller.TenantID, in.UserID)
			if err != nil {
				return nil, err
			}
			return &contract.UacPersonOutput{Body: uacPerson(p)}, nil
		})

	route(api, uacOp("setUacDetails", http.MethodPut, "/people/{userId}/details", "Change a person's name and phone"), uacWrite,
		func(ctx context.Context, in *contract.SetUacDetailsInput) (*contract.UacPersonOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			p, err := editable(ctx, q, caller, in.UserID)
			if err != nil {
				return nil, err
			}
			name := domain.OneLine(in.Body.FullName)
			if name == "" {
				return nil, errBlankName
			}
			if err := q.SetUserProfile(ctx, store.SetUserProfileParams{
				ID:       p.ID,
				FullName: pgtype.Text{String: name, Valid: true},
				Phone:    pgtype.Text{String: strings.TrimSpace(in.Body.Phone), Valid: true},
			}); err != nil {
				return nil, err
			}
			if err := announcePerson(ctx, q, caller, p.ID); err != nil {
				return nil, err
			}
			p, err = person(ctx, q, caller.TenantID, in.UserID)
			if err != nil {
				return nil, err
			}
			return &contract.UacPersonOutput{Body: uacPerson(p)}, nil
		})

	push := uacOp("setUacPush", http.MethodPut, "/people/{userId}/push/{app}", "Turn a person's notifications off in one app, or on again")
	push.DefaultStatus = http.StatusNoContent
	route(api, push, uacWrite,
		func(ctx context.Context, in *contract.SetUacPushInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			p, err := editable(ctx, q, caller, in.UserID)
			if err != nil {
				return nil, err
			}
			if in.Body.Off {
				err = q.TurnPushOff(ctx, store.TurnPushOffParams{TenantID: caller.TenantID, UserID: p.ID, App: in.App, OffBy: caller.UserID})
			} else {
				err = q.TurnPushOn(ctx, store.TurnPushOnParams{TenantID: caller.TenantID, UserID: p.ID, App: in.App})
			}
			if err != nil {
				return nil, err
			}
			return nil, announcePerson(ctx, q, caller, p.ID)
		})

	logout := uacOp("logoutUacPerson", http.MethodPost, "/people/{userId}/logout", "Sign a person out of every app on every phone")
	logout.DefaultStatus = http.StatusNoContent
	route(api, logout, uacWrite,
		func(ctx context.Context, in *contract.UacLogoutInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			p, err := editable(ctx, q, caller, in.UserID)
			if err != nil {
				return nil, err
			}
			if idem.Trying(ctx) {
				return nil, nil
			}
			// Through Sessions, not the write's q: it also forgets them in its memory.
			if err := d.Sessions.DeleteAll(ctx, p.ID); err != nil {
				return nil, err
			}
			return nil, realtime.Announce(ctx, q, realtime.Event{Topic: realtime.UserTopic(p.ID.String()), Kind: realtime.SignedOut})
		})

	route(api, uacOp("getUacSessions", http.MethodGet, "/people/{userId}/sessions", "Where a person is signed in: each phone or computer, in each app"), uacAdmin,
		func(ctx context.Context, in *contract.UacPersonInput) (*contract.UacSessionsOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			p, err := person(ctx, d.Queries, caller.TenantID, in.UserID)
			if err != nil {
				return nil, err
			}
			rows, err := d.Queries.ListUserSessions(ctx, p.ID)
			if err != nil {
				return nil, err
			}
			out := &contract.UacSessionsOutput{}
			out.Body.Sessions = make([]contract.UacSession, len(rows))
			for i, r := range rows {
				out.Body.Sessions[i] = contract.UacSession{
					ID: r.ID.String(), App: r.App, Device: domain.Device(r.UserAgent.String),
					UserAgent: r.UserAgent.String, IP: r.Ip.String,
					SignedInAt: r.CreatedAt.Time, LastSeenAt: r.LastSeenAt.Time,
					Current: auth.Is(caller.Token(), r.TokenHash),
				}
			}
			return out, nil
		})

	end := uacOp("endUacSession", http.MethodDelete, "/people/{userId}/sessions/{sessionId}", "Sign a person out of one phone or computer")
	end.DefaultStatus = http.StatusNoContent
	route(api, end, uacAdmin.Repeatable(),
		func(ctx context.Context, in *contract.EndUacSessionInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			p, err := editable(ctx, d.Queries, caller, in.UserID)
			if err != nil {
				return nil, err
			}
			id, err := uuid(in.SessionID, errSessionGone)
			if err != nil {
				return nil, err
			}
			ended, err := d.Sessions.DeleteOne(ctx, p.ID, id)
			if err != nil {
				return nil, err
			}
			if !ended {
				return nil, errSessionGone
			}
			// The hub closes that session's sockets; their other phones check and stay signed in.
			return nil, realtime.Announce(ctx, d.Queries, realtime.Event{Topic: realtime.UserTopic(p.ID.String()), Kind: realtime.SignedOut})
		})
}

func person(ctx context.Context, q *store.Queries, tenant pgtype.UUID, userID string) (store.ListTenantPeopleRow, error) {
	id, err := uuid(userID, errPersonNotFound)
	if err != nil {
		return store.ListTenantPeopleRow{}, err
	}
	rows, err := q.ListTenantPeople(ctx, store.ListTenantPeopleParams{TenantID: tenant, UserID: id})
	if err != nil {
		return store.ListTenantPeopleRow{}, err
	}
	if len(rows) == 0 {
		return store.ListTenantPeopleRow{}, errPersonNotFound
	}
	return rows[0], nil
}

// mayEdit refuses changing someone above the caller: the owner is only their own to change, and an
// admin only the owner's, or their own.
func mayEdit(caller auth.Caller, p store.ListTenantPeopleRow) error {
	switch {
	case caller.Owner || p.ID == caller.UserID:
		return nil
	case p.IsOwner:
		return errOwnerKept
	case isAdmin(uacPerson(p).Access):
		return errAdminKept
	}
	return nil
}

func isAdmin(a contract.MeAccess) bool {
	return a.Backoffice == string(auth.Admin) || a.Chat == string(auth.Admin)
}

// editable is person, for a route that changes them.
func editable(ctx context.Context, q *store.Queries, caller auth.Caller, userID string) (store.ListTenantPeopleRow, error) {
	p, err := person(ctx, q, caller.TenantID, userID)
	if err != nil {
		return p, err
	}
	return p, mayEdit(caller, p)
}

// setPerson writes everything about one person on q (the write's transaction), checked first:
// levels the apps offer, the tenant's own stores, the owner untouched, admins made and changed by the
// owner alone, nobody turning themselves off.
// Turned off with no other business: signed out everywhere, in the same save (task 140).
func setPerson(ctx context.Context, q *store.Queries, caller auth.Caller, p store.ListTenantPeopleRow, c contract.UacPersonChange) error {
	if !c.Active {
		// Off is off: None in every app and no stores, also after turning them back on.
		c.Access, c.StoreIDs = contract.MeAccess{}, nil
	}
	if p.IsOwner {
		// The page shows an owner as admin in every app, and sends that back; stored as the app offers it.
		if c.Access.Seller == string(auth.Admin) {
			c.Access.Seller = string(auth.Member)
		}
		if !c.Active || c.Access.Seller != string(auth.Member) || c.Access.Backoffice != string(auth.Admin) {
			return errOwnerKept
		}
		if p.ID != caller.UserID && !sameStores(p.StoreIds, c.StoreIDs) {
			return errOwnerKept
		}
	}
	levels := map[string]string{
		"seller": c.Access.Seller, "backoffice": c.Access.Backoffice, auth.Center: c.Access.Center, auth.Chat: c.Access.Chat,
	}
	for app, level := range levels {
		if level != "" && !slices.Contains(auth.Levels[app], auth.Level(level)) {
			return errBadLevel
		}
	}
	if p.ID == caller.UserID && !c.Active {
		return errNotYourself
	}
	if !p.IsOwner {
		if err := mayEdit(caller, p); err != nil {
			return err
		}
		// Their own page sends their levels back as they are; giving or taking admin is the owner's.
		now := uacPerson(p).Access
		if !caller.Owner && (adminChanges(now.Backoffice, c.Access.Backoffice) || adminChanges(now.Chat, c.Access.Chat)) {
			return errAdminKept
		}
	}
	area := string(auth.OldArea(auth.Level(c.Access.Backoffice)))
	levels["tasks"], levels["finance"] = area, area
	ids := make([]pgtype.UUID, len(c.StoreIDs))
	for i, s := range c.StoreIDs {
		if err := ids[i].Scan(s); err != nil {
			return errNotAStore
		}
	}
	if n, err := q.CountTenantStores(ctx, store.CountTenantStoresParams{TenantID: caller.TenantID, Ids: ids}); err != nil {
		return err
	} else if int(n) != len(uniq(c.StoreIDs)) {
		return errStoreNotFound
	}

	for app, level := range levels {
		key := store.SetAppAccessParams{TenantID: caller.TenantID, UserID: p.ID, App: app, Access: level}
		if level == "" {
			err := q.RemoveAppAccess(ctx, store.RemoveAppAccessParams{TenantID: key.TenantID, UserID: key.UserID, App: app})
			if err != nil {
				return err
			}
			continue
		}
		if err := q.SetAppAccess(ctx, key); err != nil {
			return err
		}
	}
	status := "active"
	if !c.Active {
		// users.status can stay active for someone in another tenant: without stores, v1 shows them nothing here.
		status = "inactive"
	}
	if _, err := q.SetMembershipStatus(ctx, store.SetMembershipStatusParams{TenantID: caller.TenantID, UserID: p.ID, Status: status}); err != nil {
		return err
	}
	if err := q.SetUserStores(ctx, store.SetUserStoresParams{TenantID: caller.TenantID, UserID: p.ID, StoreIds: ids}); err != nil {
		return err
	}
	if err := q.SyncUserRole(ctx, p.ID); err != nil {
		return err
	}
	if _, err := q.SyncUserStatus(ctx, p.ID); err != nil {
		return err
	}
	if !c.Active {
		ended, err := q.EndSessionsIfOff(ctx, p.ID)
		if err != nil {
			return err
		}
		if ended > 0 {
			if err := realtime.Announce(ctx, q, realtime.Event{Topic: realtime.UserTopic(p.ID.String()), Kind: realtime.SignedOut}); err != nil {
				return err
			}
		}
	}
	return announcePerson(ctx, q, caller, p.ID)
}

func adminChanges(now, next string) bool {
	return now != next && (now == string(auth.Admin) || next == string(auth.Admin))
}

// personPush is where a person's notifications are on, for each app they may use.
func personPush(ctx context.Context, q *store.Queries, tenant, id pgtype.UUID, access contract.MeAccess) ([]contract.UacPush, error) {
	rows, err := q.PersonPush(ctx, id)
	if err != nil {
		return nil, err
	}
	off, err := q.PersonPushOff(ctx, store.PersonPushOffParams{TenantID: tenant, UserID: id})
	if err != nil {
		return nil, err
	}
	var out []contract.UacPush
	for _, a := range []struct{ app, level string }{{"seller", access.Seller}, {"backoffice", access.Backoffice}, {auth.Center, access.Center}} {
		if a.level == "" {
			continue
		}
		p := contract.UacPush{App: a.app, Off: slices.Contains(off, a.app)}
		for _, r := range rows {
			if r.App == a.app {
				p.On, p.SeenAt = true, &r.SeenAt.Time
			}
		}
		out = append(out, p)
	}
	return out, nil
}

func sameStores(have []pgtype.UUID, want []string) bool {
	got := make([]string, len(have))
	for i, id := range have {
		got[i] = id.String()
	}
	w := slices.Clone(want)
	slices.Sort(got)
	slices.Sort(w)
	return slices.Equal(got, slices.Compact(w))
}

func announcePerson(ctx context.Context, q *store.Queries, caller auth.Caller, id pgtype.UUID) error {
	for _, topic := range []string{realtime.TenantTopic(caller.TenantID.String()), realtime.UserTopic(id.String())} {
		if err := realtime.Announce(ctx, q, realtime.Event{Topic: topic, Kind: accessChanged, ID: id.String()}); err != nil {
			return err
		}
	}
	return nil
}

func uacPerson(p store.ListTenantPeopleRow) contract.UacPerson {
	level := func(app, access string) string {
		return string(auth.LevelIn(app, auth.Membership{Status: p.Status, Owner: p.IsOwner, Access: access, HasLevels: p.HasLevels, Role: p.Role}))
	}
	office := level("backoffice", p.BackofficeAccess)
	area := string(auth.OldArea(auth.Level(office)))
	out := contract.UacPerson{
		ID: p.ID.String(), Name: p.FullName, Email: p.Email, AvatarURL: p.AvatarUrl,
		Phone: p.Phone, Since: since(p.CreatedAt),
		Active: p.Status == "active", Owner: p.IsOwner,
		Access: contract.MeAccess{
			Seller: level("seller", p.SellerAccess), Backoffice: office,
			Center:  level(auth.Center, p.CenterAccess),
			Chat:    string(auth.GrantedLevel(p.Status, p.IsOwner, p.ChatAccess)),
			Tasks:   area,
			Finance: area,
		},
		StoreIDs:         make([]string, len(p.StoreIds)),
		CommissionTypeID: p.CommissionTypeID, CommissionName: p.CommissionName, CommissionRate: p.CommissionRate,
		ClaimTypeIDs: make([]string, len(p.ClaimTypeIds)),
	}
	for i, id := range p.StoreIds {
		out.StoreIDs[i] = id.String()
	}
	for i, id := range p.ClaimTypeIds {
		out.ClaimTypeIDs[i] = id.String()
	}
	return out
}
