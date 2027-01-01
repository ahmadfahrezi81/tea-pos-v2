package handler

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// A code lasts a day: long enough to send on WhatsApp and be added later (task 111).
const joinCodeLife = 24 * time.Hour

var (
	errCodeNotFound  = httpx.NotFound("code_not_found", "No one is showing that code, or it ran out")
	errAlreadyMember = httpx.New(http.StatusConflict, "already_member", "That person is already in this business")
)

func registerJoin(api huma.API, d Deps) {
	route(api, huma.Operation{
		OperationID: "getJoinCode",
		Method:      http.MethodGet,
		Path:        "/join-code",
		Summary:     "The caller's code, for an admin to let them in; a new one once it runs out",
		Tags:        []string{"me"},
	}, auth.SignedIn.EvenShutOut(), func(ctx context.Context, _ *struct{}) (*contract.JoinCodeOutput, error) {
		caller, _ := auth.CallerFrom(ctx)
		c, err := d.Queries.GetJoinCode(ctx, caller.UserID)
		if err == nil {
			return &contract.JoinCodeOutput{Body: contract.JoinCode{Code: c.Code, Until: c.ExpiresAt.Time}}, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		until := time.Now().Add(joinCodeLife)
		// A million codes, few in use: a clash is rare, and drawing again settles it.
		for range 5 {
			code, err := newJoinCode()
			if err != nil {
				return nil, err
			}
			err = d.Queries.SetJoinCode(ctx, store.SetJoinCodeParams{
				UserID: caller.UserID, Code: code, ExpiresAt: pgtype.Timestamptz{Time: until, Valid: true},
			})
			var pg *pgconn.PgError
			if errors.As(err, &pg) && pg.Code == "23505" {
				continue
			}
			if err != nil {
				return nil, err
			}
			// The owner hears someone waits (task 123); a failed post never holds back the code.
			if err := pgx.BeginFunc(ctx, d.DB, func(tx pgx.Tx) error {
				return chatevent.JoinWaiting(ctx, tx, jobs.ChatPushQueue(d.Jobs), caller.UserID)
			}); err != nil {
				slog.ErrorContext(ctx, "join waiting", "err", err)
			}
			return &contract.JoinCodeOutput{Body: contract.JoinCode{Code: code, Until: until}}, nil
		}
		return nil, errors.New("join code: five clashes in a row")
	})

	// Rate limited: six numbers are few, so nobody tries them all.
	route(api, uacOp("findJoinCode", http.MethodPost, "/people/find", "The person showing this code, before letting them in"),
		uacAdmin.Repeatable().RateLimit(),
		func(ctx context.Context, in *contract.FindJoinCodeInput) (*contract.JoinPersonOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			p, err := byJoinCode(ctx, d.Queries, caller.TenantID, in.Body.Code)
			if err != nil {
				return nil, err
			}
			return &contract.JoinPersonOutput{Body: contract.JoinPerson{
				ID: p.ID.String(), Name: p.FullName, Email: p.Email, AvatarURL: p.AvatarUrl,
			}}, nil
		})

	route(api, uacOp("addUacPerson", http.MethodPost, "/people", "Let the person showing this code in, with these levels and stores"),
		uacWrite.RateLimit(),
		func(ctx context.Context, in *contract.AddUacPersonInput) (*contract.UacPersonOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			found, err := byJoinCode(ctx, q, caller.TenantID, in.Body.Code)
			if err != nil {
				return nil, err
			}
			if err := q.AddMember(ctx, store.AddMemberParams{TenantID: caller.TenantID, UserID: found.ID}); err != nil {
				return nil, err
			}
			change := in.Body.UacPersonChange
			change.Active = true
			// Levels they may still have from before count; their role, from another business, does not.
			was, err := person(ctx, q, caller.TenantID, found.ID.String())
			if err != nil {
				return nil, err
			}
			was.Role = ""
			if err := setPerson(ctx, q, caller, was, change); err != nil {
				return nil, err
			}
			// A new account becomes active, so v1 lets them in too.
			if err := q.ActivateUser(ctx, found.ID); err != nil {
				return nil, err
			}
			// setPerson told their phone too: the code page opens the app.
			p, err := person(ctx, q, caller.TenantID, found.ID.String())
			if err != nil {
				return nil, err
			}
			return &contract.UacPersonOutput{Body: uacPerson(p)}, nil
		})
}

func byJoinCode(ctx context.Context, q *store.Queries, tenant pgtype.UUID, code string) (store.FindByJoinCodeRow, error) {
	p, err := q.FindByJoinCode(ctx, store.FindByJoinCodeParams{TenantID: tenant, Code: code})
	if errors.Is(err, pgx.ErrNoRows) {
		return p, errCodeNotFound
	}
	if err == nil && p.Member {
		return p, errAlreadyMember
	}
	return p, err
}

func newJoinCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
