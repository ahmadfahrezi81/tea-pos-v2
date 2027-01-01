package handler

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

func registerMe(api huma.API, d Deps) {
	route(api, huma.Operation{
		OperationID: "getMe",
		Method:      http.MethodGet,
		Path:        "/me",
		Summary:     "The signed-in user, their tenants and stores, their flags, and why the app shuts them out if it does",
		Tags:        []string{"me"},
	}, auth.SignedIn.EvenShutOut(), func(ctx context.Context, _ *struct{}) (*contract.MeOutput, error) {
		caller, _ := auth.CallerFrom(ctx)

		// Three small reads, side by side: one round trip of waiting instead of three.
		var (
			wg      sync.WaitGroup
			me      store.GetMeRow
			tenants []store.ListUserTenantsRow
			stores  []store.ListAssignedStoresRow
			errs    [3]error
		)
		wg.Go(func() { me, errs[0] = d.Queries.GetMe(ctx, caller.UserID) })
		wg.Go(func() { tenants, errs[1] = d.Queries.ListUserTenants(ctx, caller.UserID) })
		// Their page shows no stores.
		if !caller.ShutOut {
			wg.Go(func() { stores, errs[2] = listStores(ctx, d.Queries, caller) })
		}
		wg.Wait()
		for _, err := range errs {
			if err != nil {
				return nil, err
			}
		}

		out := &contract.MeOutput{Body: contract.Me{
			User: contract.MeUser{
				ID:        me.ID.String(),
				Email:     me.Email,
				FullName:  me.FullName,
				Role:      me.Role,
				AvatarURL: me.AvatarUrl.String,
				Language:  me.PreferredLanguage,
				Phone:     me.PhoneNumber.String,
				Since:     since(me.CreatedAt),
			},
			Tenants: make([]contract.MeTenant, 0, len(tenants)),
			Flags:   d.Flags.All(caller.UserID.String(), auth.FlagProps(caller)),
			Shut:    shutReason(caller.ShutOut, me.Status, len(tenants)),
		}}
		byTenant := map[string][]contract.MeStore{}
		for _, s := range stores {
			id := s.TenantID.String()
			// In memory, no network: a few stores cost microseconds.
			props := auth.FlagProps(caller)
			props["tenantId"], props["storeId"] = id, s.ID.String()
			byTenant[id] = append(byTenant[id], contract.MeStore{
				ID:        s.ID.String(),
				Name:      s.Name,
				Status:    s.Status,
				OpenTime:  s.OpenTime,
				CloseTime: s.CloseTime,
				IsDefault: s.IsDefault,
				Flags:     d.Flags.All(caller.UserID.String(), props),
			})
		}
		for _, t := range tenants {
			id := t.ID.String()
			level := func(app, access string) string {
				return string(auth.LevelIn(app, auth.Membership{
					Status: t.Status, Owner: t.IsOwner, Access: access, HasLevels: t.HasLevels, Role: me.Role,
				}))
			}
			office := level("backoffice", t.BackofficeAccess)
			area := string(auth.OldArea(auth.Level(office)))
			out.Body.Tenants = append(out.Body.Tenants, contract.MeTenant{
				ID:           id,
				Slug:         t.Slug,
				Name:         t.Name,
				PayFrequency: t.PayFrequency,
				Since:        sinceDay(t.CreatedAt),
				Access: contract.MeAccess{
					Seller:     level("seller", t.SellerAccess),
					Backoffice: office,
					Center:     level(auth.Center, t.CenterAccess),
					Chat:       string(auth.GrantedLevel(t.Status, t.IsOwner, t.ChatAccess)),
					Tasks:      area,
					Finance:    area,
				},
				PushOff: slices.Contains(t.PushOff, caller.App),
				Owner:   t.IsOwner,
				Stores:  append([]contract.MeStore{}, byTenant[id]...),
			})
		}
		return out, nil
	})
}

// shutReason is why the app lets someone in no further (task 111): in no tenant they show their
// join code; turned off, or with no level in this app, they ask their manager.
func shutReason(shutOut bool, status string, tenants int) string {
	switch {
	case !shutOut:
		return ""
	case status == "inactive":
		return "off"
	case tenants == 0:
		return "join"
	}
	return "app"
}

var errBlankName = httpx.New(http.StatusBadRequest, "blank_name", "A name cannot be blank")

func registerMePatch(api huma.API, d Deps) {
	route(api, huma.Operation{
		OperationID:   "patchMe",
		Method:        http.MethodPatch,
		Path:          "/me",
		Summary:       "Change the signed-in user's own language, name or phone",
		Tags:          []string{"me"},
		DefaultStatus: http.StatusNoContent,
	}, auth.SignedIn.Repeatable(), func(ctx context.Context, in *contract.MePatchInput) (*struct{}, error) {
		caller, _ := auth.CallerFrom(ctx)
		p := store.SetUserProfileParams{ID: caller.UserID, Language: pgtype.Text{String: in.Body.Language, Valid: in.Body.Language != ""}}
		if in.Body.FullName != nil {
			name := domain.OneLine(*in.Body.FullName)
			if name == "" {
				return nil, errBlankName
			}
			p.FullName = pgtype.Text{String: name, Valid: true}
		}
		if in.Body.Phone != nil {
			p.Phone = pgtype.Text{String: strings.TrimSpace(*in.Body.Phone), Valid: true}
		}
		return nil, d.Queries.SetUserProfile(ctx, p)
	})
}

// listStores is the stores the app shows: seller its roster, backoffice and Tea-Center the whole tenant.
func listStores(ctx context.Context, q *store.Queries, caller auth.Caller) ([]store.ListAssignedStoresRow, error) {
	if caller.App == "seller" {
		return q.ListAssignedStores(ctx, caller.UserID)
	}
	rows, err := q.ListTenantStores(ctx, caller.UserID)
	out := make([]store.ListAssignedStoresRow, len(rows))
	for i, r := range rows {
		out[i] = store.ListAssignedStoresRow(r)
	}
	return out, err
}

// users.created_at has no zone; the database writes it in UTC.
func since(t pgtype.Timestamp) string {
	if !t.Valid {
		return ""
	}
	return t.Time.UTC().Format(time.RFC3339)
}

// sinceDay is a tenant's first day, in UTC: only its month is used.
func sinceDay(t pgtype.Timestamptz) string {
	if !t.Valid {
		return ""
	}
	return t.Time.UTC().Format(time.DateOnly)
}
