package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

const (
	// Lifetime of a session, renewed while it is used.
	Lifetime = 30 * 24 * time.Hour
	// renewAfter keeps renewal to one write a day per session.
	renewAfter = 24 * time.Hour
	// cacheTTL is how long a looked-up session is trusted without the database;
	// a revoked session or a role change applies within it.
	cacheTTL = time.Minute

	CookieName = "session"
)

var ErrNoSession = errors.New("no session")

type Session struct {
	ID     pgtype.UUID
	UserID pgtype.UUID
	App    string
	Role   string
	Status string
	// Apps the user has a level in, in any tenant (Allowed).
	Apps []string
}

type cached struct {
	session Session
	until   time.Time
}

type Sessions struct {
	q     *store.Queries
	mu    sync.Mutex
	cache map[[32]byte]cached
}

func NewSessions(q *store.Queries) *Sessions {
	return &Sessions{q: q, cache: map[[32]byte]cached{}}
}

// Create starts a session and returns the token for the cookie; only its hash is stored.
func (s *Sessions) Create(ctx context.Context, userID pgtype.UUID, app, ip, userAgent string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	err := s.q.CreateSession(ctx, store.CreateSessionParams{
		TokenHash: hash[:],
		UserID:    userID,
		App:       app,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(Lifetime), Valid: true},
		Ip:        pgtype.Text{String: ip, Valid: ip != ""},
		UserAgent: pgtype.Text{String: userAgent, Valid: userAgent != ""},
	})
	return token, err
}

// Lookup returns the token's session. renewed is true when its expiry moved, so the cookie should too.
func (s *Sessions) Lookup(ctx context.Context, token string) (_ Session, renewed bool, _ error) {
	hash := sha256.Sum256([]byte(token))
	s.mu.Lock()
	hit, ok := s.cache[hash]
	s.mu.Unlock()
	if ok && time.Now().Before(hit.until) {
		return hit.session, false, nil
	}

	row, err := s.get(ctx, store.GetSessionParams{Hash: hash[:]})
	if err != nil {
		return Session{}, false, err
	}
	session := row.session()
	if time.Since(row.LastSeenAt.Time) > renewAfter {
		err := s.q.RenewSession(ctx, store.RenewSessionParams{
			ID:        row.ID,
			ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(Lifetime), Valid: true},
		})
		if err != nil {
			return Session{}, false, err
		}
		renewed = true
	}

	s.mu.Lock()
	// Bounded: past 10,000 cached sessions it starts over (they are re-read within a minute anyway).
	if len(s.cache) > 10_000 {
		clear(s.cache)
	}
	s.cache[hash] = cached{session: session, until: time.Now().Add(cacheTTL)}
	s.mu.Unlock()
	return session, renewed, nil
}

// LookupID returns the session with this id, read fresh (the Assistant's turn, task 135): it is
// never renewed, so a turn keeps no one signed in.
func (s *Sessions) LookupID(ctx context.Context, id pgtype.UUID) (Session, error) {
	row, err := s.get(ctx, store.GetSessionParams{ID: id})
	if err != nil {
		return Session{}, err
	}
	return row.session(), nil
}

type sessionRow store.GetSessionRow

func (r sessionRow) session() Session {
	return Session{ID: r.ID, UserID: r.UserID, App: r.App, Role: r.Role, Status: r.Status, Apps: r.Apps}
}

func (s *Sessions) get(ctx context.Context, p store.GetSessionParams) (sessionRow, error) {
	row, err := s.q.GetSession(ctx, p)
	if errors.Is(err, pgx.ErrNoRows) {
		return sessionRow{}, ErrNoSession
	}
	return sessionRow(row), err
}

type sessionIDKey struct{}

// WithSessionID signs a request made in memory in as the session with this id. Only Go code sets
// a context value: nothing from the network can.
func WithSessionID(ctx context.Context, id pgtype.UUID) context.Context {
	return context.WithValue(ctx, sessionIDKey{}, id)
}

// Forget drops a token from the cache, so its next Lookup reads the database (the realtime
// hub, told a user signed out somewhere).
func (s *Sessions) Forget(token string) {
	hash := sha256.Sum256([]byte(token))
	s.mu.Lock()
	delete(s.cache, hash)
	s.mu.Unlock()
}

// DeleteAll ends every session of the user; other processes' caches drop theirs within cacheTTL,
// the realtime hub at once (it is told).
func (s *Sessions) DeleteAll(ctx context.Context, userID pgtype.UUID) error {
	err := s.q.DeleteUserSessions(ctx, userID)
	s.ForgetUser(userID)
	return err
}

// ForgetUser drops the user's sessions from the cache, so a change to their status or access
// applies from their next request, not within cacheTTL.
func (s *Sessions) ForgetUser(userID pgtype.UUID) {
	s.mu.Lock()
	for hash, c := range s.cache {
		if c.session.UserID == userID {
			delete(s.cache, hash)
		}
	}
	s.mu.Unlock()
}

// DeleteOne ends one of the user's sessions; false when it is not theirs or already gone.
func (s *Sessions) DeleteOne(ctx context.Context, userID, id pgtype.UUID) (bool, error) {
	n, err := s.q.DeleteUserSession(ctx, store.DeleteUserSessionParams{ID: id, UserID: userID})
	s.ForgetUser(userID)
	return n > 0, err
}

// Is reports whether token is the session stored under hash.
func Is(token string, hash []byte) bool {
	h := sha256.Sum256([]byte(token))
	return bytes.Equal(h[:], hash)
}

func (s *Sessions) Delete(ctx context.Context, token string) error {
	hash := sha256.Sum256([]byte(token))
	s.mu.Lock()
	delete(s.cache, hash)
	s.mu.Unlock()
	return s.q.DeleteSession(ctx, hash[:])
}

// Cookie is the session cookie: on the app's own address only, unreadable by JavaScript.
// maxAge 0 clears it.
func Cookie(token string, maxAge time.Duration, secure bool) http.Cookie {
	c := http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(maxAge.Seconds()),
	}
	if maxAge == 0 {
		c.MaxAge = -1
	}
	return c
}
