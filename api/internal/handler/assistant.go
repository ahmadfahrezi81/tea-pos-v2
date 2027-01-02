package handler

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/dictation"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/page"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/tools"
)

var (
	errAssistantBusy       = httpx.New(http.StatusConflict, "assistant_busy", "The Assistant is still answering: wait for it")
	errAssistantDailyLimit = httpx.New(http.StatusTooManyRequests, "assistant_daily_limit", "The Assistant's limit for today is reached: try again tomorrow")
	errAssistantNotFound   = httpx.New(http.StatusNotFound, "assistant_not_found", "That was not found")
	errDictationOff        = httpx.New(http.StatusServiceUnavailable, "dictation_unavailable", "Dictation does not work right now")
	errPreviewExpired      = httpx.New(http.StatusConflict, "preview_expired", "This card has ended: ask again")
)

// Everyone active in the business has the Assistant, in every app; its tools hold them to their own
// access (task 148).
var assistantAccess = auth.SignedIn.InTenant()

func registerAssistant(api huma.API, mux *http.ServeMux, d Deps) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/assistant" + path, Summary: summary, Tags: []string{"assistant"}}
	}

	route(api, op("askAssistant", http.MethodPost, "/messages", "Ask the Assistant: saved at once, answered in the background"), assistantAccess.Idempotent(),
		func(ctx context.Context, in *contract.AssistantAskInput) (*contract.AssistantAskOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			text := strings.TrimSpace(in.Body.Text)
			if text == "" && len(in.Body.Photos) == 0 {
				return nil, errBlankMessage
			}
			photos, err := assistantPhotos(caller, in.Body.Photos)
			if err != nil {
				return nil, err
			}
			q := idem.Queries(ctx, d.Queries)
			tagged, err := assistantTagged(ctx, q, caller, in.Tenant, in.Body.Tagged)
			if err != nil {
				return nil, err
			}
			spent, err := assistantSpent(ctx, d, q, caller)
			if err != nil {
				return nil, err
			}
			if spent {
				return nil, errAssistantDailyLimit
			}
			chat, err := assistantChat(ctx, q, caller)
			if err != nil {
				return nil, err
			}
			turn, err := q.CreateAssistantTurn(ctx, store.CreateAssistantTurnParams{
				ChatID: chat, TenantID: caller.TenantID, UserID: caller.UserID, SessionID: caller.SessionID,
			})
			var pe *pgconn.PgError
			if errors.As(err, &pe) && pe.Code == "23505" {
				return nil, errAssistantBusy
			}
			if err != nil {
				return nil, err
			}
			if err := q.AddAssistantMessage(ctx, store.AddAssistantMessageParams{ChatID: chat, TurnID: turn, Role: "user", Content: text, Photos: photos, Tagged: tagged}); err != nil {
				return nil, err
			}
			if tx, ok := idem.Tx(ctx); ok && d.Jobs != nil {
				if err := jobs.Insert(ctx, d.Jobs, tx, jobs.AssistantTurnArgs{TurnID: turn.String()}); err != nil {
					return nil, err
				}
			}
			out := &contract.AssistantAskOutput{}
			out.Body.Turn = turn.String()
			return out, nil
		})

	route(api, op("listAssistantMessages", http.MethodGet, "/messages", "The caller's own chat with the Assistant, newest first, a page at a time"), assistantAccess,
		func(ctx context.Context, in *contract.AssistantMessagesInput) (*contract.AssistantMessagesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			cursor, err := page.Decode(in.Cursor)
			if err != nil {
				return nil, errBadCursor
			}
			rows, err := d.Queries.ListAssistantMessages(ctx, store.ListAssistantMessagesParams{
				UserID: caller.UserID, TenantID: caller.TenantID,
				CursorAt: pgtype.Timestamptz{Time: cursor.At, Valid: true}, CursorID: cursor.ID, RowLimit: int32(in.Limit + 1),
			})
			if err != nil {
				return nil, err
			}
			out := &contract.AssistantMessagesOutput{}
			out.Body.Output = page.Map(page.Rows(rows, in.Limit, func(r store.ListAssistantMessagesRow) page.Cursor {
				return page.Cursor{At: r.CreatedAt.Time, ID: r.ID}
			}), assistantMessage)
			if err := assistantLinks(ctx, d, caller, out.Body.Items); err != nil {
				return nil, err
			}
			signAssistantPhotos(ctx, d.Files, out.Body.Items)
			var cards []*contract.AssistantCard
			for _, m := range out.Body.Items {
				if m.Card != nil {
					cards = append(cards, m.Card)
				}
			}
			if err := assistantNoPrice(ctx, d.Queries, caller, in.Tenant, cards); err != nil {
				return nil, err
			}
			if in.Cursor == "" {
				// At most one is being answered, and it is the newest.
				if i := slices.IndexFunc(out.Body.Items, func(m contract.AssistantMessage) bool { return m.Role == "user" }); i >= 0 && out.Body.Items[i].Status == "running" {
					if out.Body.Items[i].Steps, err = assistantSteps(ctx, d.Queries, rows[i].TurnID); err != nil {
						return nil, err
					}
				}
				out.Body.Dictation = d.Dictation != nil
				if out.Body.Closed, err = assistantSpent(ctx, d, d.Queries, caller); err != nil {
					return nil, err
				}
			}
			return out, nil
		})

	route(api, huma.Operation{
		OperationID: "readAssistant", Method: http.MethodPost, Path: "/tenants/{tenant}/assistant/read",
		Summary: "The Assistant's answers up to a time are read; only ever moves forward", Tags: []string{"assistant"},
		DefaultStatus: http.StatusNoContent,
	}, assistantAccess.Repeatable(),
		func(ctx context.Context, in *contract.AssistantReadInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			at, err := time.Parse(time.RFC3339Nano, in.Body.At)
			if err != nil {
				return nil, errBadReadTime
			}
			n, err := d.Queries.ReadAssistant(ctx, store.ReadAssistantParams{
				At: pgtype.Timestamptz{Time: at, Valid: true}, UserID: caller.UserID, TenantID: caller.TenantID,
			})
			if err != nil || n == 0 {
				return nil, err
			}
			return nil, announceAssistant(ctx, d, caller, realtime.KindAssistantRead)
		})

	// Repeatable, never Idempotent: the save inside has its own transaction and its own key (the
	// card's), so a double tap saves once; an outer transaction would hold a second connection.
	route(api, op("confirmAssistantCard", http.MethodPost, "/cards/{id}/confirm", "Save what one of the caller's own cards shows"), assistantAccess.Repeatable(),
		func(ctx context.Context, in *contract.AssistantCardInput) (*contract.AssistantCardOutput, error) {
			caller, card, err := assistantCard(ctx, d, in.ID)
			if err != nil {
				return nil, err
			}
			if card.Result.Valid {
				return cardResult(card.Result.String), nil
			}
			s := &tools.Session{Handler: mux, SessionID: caller.SessionID, App: caller.App, Tenant: in.Tenant, SigningKey: []byte(d.AssistantKey)}
			// Finished even if the phone goes away, so what was saved is never shown as not saved.
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), confirmTimeout)
			defer cancel()
			var done tools.ConfirmOutput
			if err = s.SignIn(ctx); err == nil {
				done, err = tools.Confirm(ctx, s, card.Preview)
			}
			var re *tools.RouteError
			switch {
			case errors.Is(err, domain.ErrPreviewExpired), errors.Is(err, domain.ErrPreviewBad):
				return nil, errPreviewExpired
			case errors.Is(err, tools.ErrPreviewChanged):
				if err := endCard(ctx, d, caller, card, "changed", nil); err != nil {
					return nil, err
				}
				return nil, errPreviewChanged
			case errors.As(err, &re) && re.Status < 500:
				return nil, &httpx.Error{Status: re.Status, Code: re.Code, Message: re.Message}
			case err != nil:
				return nil, err
			}
			return cardResult("confirmed"), endCard(ctx, d, caller, card, "confirmed", done.Purchases)
		})

	route(api, op("cancelAssistantCard", http.MethodPost, "/cards/{id}/cancel", "Put away one of the caller's own cards, unsaved"), assistantAccess.Repeatable(),
		func(ctx context.Context, in *contract.AssistantCardInput) (*contract.AssistantCardOutput, error) {
			caller, card, err := assistantCard(ctx, d, in.ID)
			if err != nil {
				return nil, err
			}
			if card.Result.Valid {
				return cardResult(card.Result.String), nil
			}
			return cardResult("cancelled"), endCard(ctx, d, caller, card, "cancelled", nil)
		})

	route(api, op("listAssistantStores", http.MethodGet, "/stores", "The stores a question can pick, for someone with Office access"), assistantAccess,
		func(ctx context.Context, in *contract.TenantInput) (*contract.AssistantStoresOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			if ok, err := inOffice(ctx, d.Queries, caller, in.Tenant); err != nil || !ok {
				return nil, cmp.Or(err, error(errNotAllowed))
			}
			rows, err := d.Queries.AssistantStores(ctx, caller.TenantID)
			if err != nil {
				return nil, err
			}
			out := &contract.AssistantStoresOutput{}
			out.Body.Stores = make([]contract.AssistantTag, len(rows))
			for i, r := range rows {
				out.Body.Stores[i] = contract.AssistantTag{ID: r.ID.String(), Name: r.Name, Kind: tools.TagStore}
			}
			return out, nil
		})

	route(api, op("startAssistantDictation", http.MethodPost, "/dictation", "Start dictation: a key for one minute of Soniox, which the phone talks to itself"), assistantAccess.Repeatable(),
		func(ctx context.Context, in *contract.TenantInput) (*contract.AssistantDictationOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			if err := dictationOpen(ctx, d, caller); err != nil {
				return nil, err
			}
			words, err := dictationWords(ctx, d.Queries, caller, in.Tenant)
			if err != nil {
				return nil, err
			}
			key, err := d.Dictation.Key(ctx)
			if err != nil {
				slog.ErrorContext(ctx, "dictation key", "err", err)
				return nil, errDictationOff
			}
			if err := d.Queries.AddAssistantDictation(ctx, store.AddAssistantDictationParams{TenantID: caller.TenantID, UserID: caller.UserID, Cost: dictation.MinuteCost}); err != nil {
				return nil, err
			}
			out := &contract.AssistantDictationOutput{}
			out.Body.Key, out.Body.Model, out.Body.Languages, out.Body.Words = key, dictation.Model, dictation.Languages, words
			return out, nil
		})

	recording := op("writeAssistantRecording", http.MethodPost, "/dictation/recording", "Write down a whole recording, when live dictation did not work")
	recording.MaxBodyBytes, recording.BodyReadTimeout = 2<<20, recordingUpload
	route(api, recording, assistantAccess.Repeatable(),
		func(ctx context.Context, in *contract.AssistantRecordingInput) (*contract.AssistantRecordingOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			// The upload may have used up the request's own time.
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordingWrite)
			defer cancel()
			if err := dictationOpen(ctx, d, caller); err != nil {
				return nil, err
			}
			slog.WarnContext(ctx, "dictation was not live", "why", in.Body.Why)
			words, err := dictationWords(ctx, d.Queries, caller, in.Tenant)
			if err != nil {
				return nil, err
			}
			text, cost, err := d.Dictation.Write(ctx, in.Body.Audio, in.Body.Format, words)
			if err != nil {
				slog.ErrorContext(ctx, "dictation recording", "err", err)
				return nil, errDictationOff
			}
			if err := d.Queries.AddAssistantDictation(ctx, store.AddAssistantDictationParams{TenantID: caller.TenantID, UserID: caller.UserID, Cost: cost}); err != nil {
				return nil, err
			}
			out := &contract.AssistantRecordingOutput{}
			out.Body.Text = text
			return out, nil
		})

	route(api, op("recapAssistantDictation", http.MethodPost, "/dictation/recap", "What was said, once and clean: no fillers, repeats or restarts"), assistantAccess.Repeatable(),
		func(ctx context.Context, in *contract.AssistantRecapInput) (*contract.AssistantRecapOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			if err := dictationOpen(ctx, d, caller); err != nil {
				return nil, err
			}
			words, err := dictationWords(ctx, d.Queries, caller, in.Tenant)
			if err != nil {
				return nil, err
			}
			late, cancel := context.WithTimeout(ctx, recapWait)
			defer cancel()
			clean, cost, err := d.Dictation.Recap(late, in.Body.Text, words)
			if err != nil {
				slog.WarnContext(ctx, "dictation recap", "err", err)
				return nil, errDictationOff
			}
			if err := d.Queries.AddAssistantDictation(ctx, store.AddAssistantDictationParams{TenantID: caller.TenantID, UserID: caller.UserID, Cost: cost}); err != nil {
				return nil, err
			}
			if !domain.RecapKeeps(in.Body.Text, clean) {
				slog.WarnContext(ctx, "dictation recap not used", "said", len(in.Body.Text), "clean", len(clean))
				clean = in.Body.Text
			}
			out := &contract.AssistantRecapOutput{}
			out.Body.Text = clean
			return out, nil
		})

	route(api, huma.Operation{
		OperationID: "rateAssistant", Method: http.MethodPut, Path: "/tenants/{tenant}/assistant/turns/{id}/rating",
		Summary: "Thumbs up or down on an answer, or taken back: its turn is marked, for us to read", Tags: []string{"assistant"},
		DefaultStatus: http.StatusNoContent,
	}, assistantAccess.Repeatable(),
		func(ctx context.Context, in *contract.RateAssistantInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errAssistantNotFound)
			if err != nil {
				return nil, err
			}
			n, err := d.Queries.RateAssistantTurn(ctx, store.RateAssistantTurnParams{Rating: in.Body.Rating, ID: id, UserID: caller.UserID, TenantID: caller.TenantID})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, errAssistantNotFound
			}
			// The turn's id alone: its text can hold names and pay, and stays in our database.
			d.Telemetry.Capture(caller.UserID.String(), "assistant_rated", map[string]any{"turn": in.ID, "rating": in.Body.Rating}, time.Now())
			return nil, nil
		})
}

// confirmTimeout is how long a tap on a card may take to save.
const confirmTimeout = 20 * time.Second

// A recording's upload on a weak signal, then its writing down: together inside the server's 30 s.
const (
	recordingUpload = 14 * time.Second
	recordingWrite  = 14 * time.Second
)

// recapWait is as long as the phone waits: after it the words stay as they were said.
const recapWait = 3 * time.Second

// dictationOpen: it is on, and the business has not reached what its Assistant may cost today.
func dictationOpen(ctx context.Context, d Deps, caller auth.Caller) error {
	if d.Dictation == nil {
		return errDictationOff
	}
	spent, err := assistantSpent(ctx, d, d.Queries, caller)
	if err == nil && spent {
		return errAssistantDailyLimit
	}
	return err
}

func dictationWords(ctx context.Context, q *store.Queries, caller auth.Caller, slug string) ([]string, error) {
	office, err := inOffice(ctx, q, caller, slug)
	if err != nil {
		return nil, err
	}
	names, err := q.DictationWords(ctx, store.DictationWordsParams{TenantID: caller.TenantID, UserID: caller.UserID, Office: office})
	return append(names, dictation.Words...), err
}

// inOffice: the caller has a level in the Office, whatever app they are in.
func inOffice(ctx context.Context, q *store.Queries, caller auth.Caller, slug string) (bool, error) {
	if caller.App == "backoffice" || caller.Owner {
		return true, nil
	}
	level, err := officeLevel(ctx, q, caller, slug)
	return level != auth.None, err
}

func officeLevel(ctx context.Context, q *store.Queries, caller auth.Caller, slug string) (auth.Level, error) {
	if caller.Owner {
		return auth.Admin, nil
	}
	m, err := q.GetUserTenant(ctx, store.GetUserTenantParams{App: "backoffice", Slug: slug, UserID: caller.UserID})
	return auth.LevelIn("backoffice", auth.Membership{
		Status: m.Status, Owner: m.IsOwner, Access: m.Access, HasLevels: m.HasLevels, Role: caller.Role,
	}), err
}

// assistantChat is the person's one long chat in the business, made on their first question.
func assistantChat(ctx context.Context, q *store.Queries, caller auth.Caller) (pgtype.UUID, error) {
	id, err := q.LatestAssistantChat(ctx, store.LatestAssistantChatParams{UserID: caller.UserID, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		return q.CreateAssistantChat(ctx, store.CreateAssistantChatParams{TenantID: caller.TenantID, UserID: caller.UserID})
	}
	if err != nil {
		return id, err
	}
	return id, q.TouchAssistantChat(ctx, id)
}

// assistantSpent: the business reached what its Assistant may cost in a day.
func assistantSpent(ctx context.Context, d Deps, q *store.Queries, caller auth.Caller) (bool, error) {
	now := time.Now().In(domain.WIB)
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, domain.WIB)
	spent, err := q.AssistantSpentSince(ctx, store.AssistantSpentSinceParams{
		TenantID: caller.TenantID, CreatedAt: pgtype.Timestamptz{Time: midnight, Valid: true},
	})
	return spent >= d.AssistantDailyCap, err
}

// assistantPhotos is a question's photos as its row keeps them: only the caller's own uploads.
func assistantPhotos(caller auth.Caller, photos []contract.ChatPhotoInput) ([]byte, error) {
	if len(photos) == 0 {
		return nil, nil
	}
	for _, p := range photos {
		if !ownAssistantPhoto(caller, p.Path) || !ownAssistantPhoto(caller, p.PreviewPath) {
			return nil, errBadPhoto
		}
	}
	return json.Marshal(photos)
}

// ownAssistantPhoto: the caller uploaded it to ask the Assistant.
func ownAssistantPhoto(caller auth.Caller, path string) bool {
	own := caller.TenantID.String() + "/" + files.Purposes["assistant_photo"].Own + "/" + caller.UserID.String() + "/"
	return strings.HasPrefix(path, own) && !strings.Contains(path, "..")
}

// photosOf reads what assistantPhotos wrote.
func photosOf(row []byte) (photos []contract.ChatPhotoInput) {
	if len(row) > 0 {
		_ = json.Unmarshal(row, &photos)
	}
	return photos
}

// assistantTagged is the people and stores a question picks, with their names as they are now; each
// must be in the business, and only the Office picks them: nobody else has the lists.
func assistantTagged(ctx context.Context, q *store.Queries, caller auth.Caller, slug string, ids []string) ([]byte, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if ok, err := inOffice(ctx, q, caller, slug); err != nil || !ok {
		return nil, cmp.Or(err, error(errNotAllowed))
	}
	stores, err := q.AssistantStores(ctx, caller.TenantID)
	if err != nil {
		return nil, err
	}
	people, err := q.ListTenantPeople(ctx, store.ListTenantPeopleParams{TenantID: caller.TenantID})
	if err != nil {
		return nil, err
	}
	var tagged []tools.Tag
	for _, id := range ids {
		if i := slices.IndexFunc(stores, func(s store.AssistantStoresRow) bool { return s.ID.String() == id }); i >= 0 {
			tagged = append(tagged, tools.Tag{ID: id, Name: stores[i].Name, Kind: tools.TagStore})
			continue
		}
		i := slices.IndexFunc(people, func(p store.ListTenantPeopleRow) bool { return p.ID.String() == id })
		if i < 0 {
			return nil, errPersonNotFound
		}
		tagged = append(tagged, tools.Tag{ID: id, Name: people[i].FullName})
	}
	return json.Marshal(tagged)
}

// signAssistantPhotos gives the questions' photos their addresses, in one call; one that cannot
// be signed is left empty.
func signAssistantPhotos(ctx context.Context, s *files.Storage, items []contract.AssistantMessage) {
	var paths []string
	for _, m := range items {
		for _, p := range m.Photos {
			paths = append(paths, p.Path, p.PreviewPath)
		}
	}
	if len(paths) == 0 {
		return
	}
	signed, err := s.SignReads(ctx, files.Purposes["assistant_photo"].Bucket, paths, chatPhotoTTL)
	if err != nil && !errors.Is(err, files.ErrNotConfigured) && !errors.Is(err, context.Canceled) {
		slog.WarnContext(ctx, "sign assistant photos", "err", err)
	}
	for _, m := range items {
		for i, p := range m.Photos {
			m.Photos[i].URL, m.Photos[i].PreviewURL = signed[p.Path], signed[p.PreviewPath]
		}
	}
}

// assistantCard is one of the caller's own cards.
func assistantCard(ctx context.Context, d Deps, id string) (auth.Caller, store.GetAssistantCardRow, error) {
	caller, _ := auth.CallerFrom(ctx)
	uid, err := uuid(id, errAssistantNotFound)
	if err != nil {
		return caller, store.GetAssistantCardRow{}, err
	}
	card, err := d.Queries.GetAssistantCard(ctx, store.GetAssistantCardParams{ID: uid, UserID: caller.UserID, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		return caller, card, errAssistantNotFound
	}
	// One in a thread, only for as long as they are in its chat.
	if err == nil && card.ChannelID.Valid {
		_, err = chatChannel(ctx, d.Queries, caller, card.ChannelID.String())
	}
	return caller, card, err
}

func cardResult(result string) *contract.AssistantCardOutput {
	out := &contract.AssistantCardOutput{}
	out.Body.Result = result
	return out
}

// endCard marks how a card ended; saved are the purchases it made.
func endCard(ctx context.Context, d Deps, caller auth.Caller, card store.GetAssistantCardRow, result string, saved []string) error {
	var ids []pgtype.UUID
	for _, s := range saved {
		u, err := uuid(s, errAssistantNotFound)
		if err != nil {
			return err
		}
		ids = append(ids, u)
	}
	if _, err := d.Queries.EndAssistantCard(ctx, store.EndAssistantCardParams{ID: card.ID, Result: text(result), Saved: ids}); err != nil {
		return err
	}
	// In a thread everyone sees how it ended.
	if card.ChannelID.Valid {
		if n, err := d.Queries.ShowCardEnds(ctx, card.ChatID); err != nil || n == 0 {
			return err
		}
		return announceMembers(ctx, d.Queries, card.ChannelID)
	}
	return announceAssistant(ctx, d, caller, realtime.KindAssistant)
}

// announceAssistant tells the caller's phones their chat with the Assistant changed, or was read.
func announceAssistant(ctx context.Context, d Deps, caller auth.Caller, kind string) error {
	return realtime.Announce(ctx, d.Queries, realtime.Event{Topic: realtime.UserTopic(caller.UserID.String()), Kind: kind})
}

func assistantMessage(r store.ListAssistantMessagesRow) contract.AssistantMessage {
	m := contract.AssistantMessage{ID: r.ID.String(), Turn: r.TurnID.String(), Role: r.Role, Text: r.Content,
		At: nano(r.CreatedAt), Status: r.Status, Error: r.Error.String}
	if r.HasPreview {
		m.Role, m.Text, m.Card = "card", "", assistantCardOf(r)
	}
	if r.Role == "user" {
		// Their addresses come in signAssistantPhotos.
		for _, p := range photosOf(r.Photos) {
			m.Photos = append(m.Photos, contract.AssistantPhoto{Path: p.Path, PreviewPath: p.PreviewPath, ChatPhoto: contract.ChatPhoto{Width: p.Width, Height: p.Height}})
		}
		var tagged []tools.Tag
		if len(r.Tagged) > 0 {
			_ = json.Unmarshal(r.Tagged, &tagged)
		}
		for _, p := range tagged {
			m.Tagged = append(m.Tagged, contract.AssistantTag(p))
		}
	}
	if r.Role == "assistant" {
		m.Rating = r.Rating
		var l chatevent.Link
		if len(r.Link) > 0 && json.Unmarshal(r.Link, &l) == nil && l.Kind != "" {
			m.Link = &contract.ChatLink{Kind: l.Kind, ID: l.ID}
		}
	}
	return m
}

// assistantSteps is what a turn still running has done so far. One that was refused is left out: it is
// tried again another way, or the answer says it.
func assistantSteps(ctx context.Context, q *store.Queries, turn pgtype.UUID) ([]contract.AssistantStep, error) {
	rows, err := q.AssistantSteps(ctx, turn)
	if err != nil {
		return nil, err
	}
	var calls []model.ToolCall
	refused, done := map[string]bool{}, map[string]bool{}
	for _, r := range rows {
		if r.ToolCallID != "" {
			refused[r.ToolCallID], done[r.ToolCallID] = r.Refused, true
			continue
		}
		var asked []model.ToolCall
		if err := json.Unmarshal(r.ToolCalls, &asked); err != nil {
			return nil, err
		}
		calls = append(calls, asked...)
	}
	var steps []contract.AssistantStep
	for _, c := range calls {
		if refused[c.ID] {
			continue
		}
		about, when := tools.StepWords(c.Function.Arguments)
		steps = append(steps, contract.AssistantStep{Tool: c.Function.Name, About: about, When: when, Done: done[c.ID]})
	}
	return steps, nil
}

// assistantCardOf is a card as the phone draws it, with how it ended.
func assistantCardOf(r store.ListAssistantMessagesRow) *contract.AssistantCard {
	c := tools.CardOf(r.ToolName.String, r.Content, r.CreatedAt.Time)
	c.Result = r.Result.String
	for _, id := range r.Saved {
		c.NoPrice = append(c.NoPrice, id.String())
	}
	return c
}

// assistantNoPrice keeps, of the purchases the cards saved, those still without a price, and only for
// someone who may give one: the card asks.
func assistantNoPrice(ctx context.Context, q *store.Queries, caller auth.Caller, slug string, cards []*contract.AssistantCard) error {
	var ids []pgtype.UUID
	for _, c := range cards {
		if c.Amount != 0 {
			c.NoPrice = nil
		}
		for _, s := range c.NoPrice {
			id, err := uuid(s, errAssistantNotFound)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	left := map[string]bool{}
	level, err := officeLevel(ctx, q, caller, slug)
	if err != nil {
		return err
	}
	if level.AtLeast(auth.Member) {
		rows, err := q.SupplyStillNoPrice(ctx, store.SupplyStillNoPriceParams{TenantID: caller.TenantID, Ids: ids})
		if err != nil {
			return err
		}
		for _, id := range rows {
			left[id.String()] = true
		}
	}
	for _, c := range cards {
		c.NoPrice = slices.DeleteFunc(c.NoPrice, func(id string) bool { return !left[id] })
	}
	return nil
}

// assistantLinks fills the screens under answers as chat's links are; one the caller can no longer
// open (gone since) is left out.
func assistantLinks(ctx context.Context, d Deps, caller auth.Caller, items []contract.AssistantMessage) error {
	var links []contract.ChatMessage
	for _, m := range items {
		if m.Link != nil {
			links = append(links, contract.ChatMessage{Link: m.Link})
		}
	}
	if len(links) == 0 {
		return nil
	}
	if err := resolveLinks(ctx, d.Files, d.Queries, caller, links); err != nil {
		return err
	}
	for i := range items {
		if l := items[i].Link; l != nil && !l.Open {
			items[i].Link = nil
		}
	}
	return nil
}
