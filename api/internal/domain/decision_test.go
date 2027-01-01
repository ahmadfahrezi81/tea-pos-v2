package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDecisionDigest(t *testing.T) {
	a := []DecisionRow{{"claim", "B", "pending", 5000}, {"commission", "a", "pending", 1000}}
	b := []DecisionRow{{"commission", "A", "pending", 1000}, {"claim", "b", "pending", 5000}}
	if DecisionDigest(a) != DecisionDigest(b) {
		t.Error("order or case changed the digest")
	}
	for _, changed := range [][]DecisionRow{
		{{"claim", "b", "approved", 5000}, {"commission", "a", "pending", 1000}},
		{{"claim", "b", "pending", 6000}, {"commission", "a", "pending", 1000}},
		{{"commission", "a", "pending", 1000}},
	} {
		if DecisionDigest(changed) == DecisionDigest(a) {
			t.Errorf("same digest for %v", changed)
		}
	}
}

func TestDecisionPreview(t *testing.T) {
	key := []byte("test-key-test-key-test-key-test-key")
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	p := NewDecisionPreview("00000000-0000-0000-0002-00000000000a", "tenant-a", now)
	p.Status, p.Digest = "approved", DecisionDigest([]DecisionRow{{"claim", "x", "pending", 1}})
	p.Commissions, p.Claims = []string{"00000000-0000-0000-0000-000000000001"}, []string{"00000000-0000-0000-0000-000000000002", "00000000-0000-0000-0000-000000000003"}
	token, err := p.Sign(key)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadDecisionPreview(token, key, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != p.Status || !got.Expires.Equal(p.Expires) || got.User != p.User || got.Tenant != p.Tenant || got.Digest != p.Digest ||
		!slices.Equal(got.Commissions, p.Commissions) || !slices.Equal(got.Claims, p.Claims) {
		t.Errorf("read back %+v, want %+v", got, p)
	}
	if _, err := ReadDecisionPreview(token, key, now.Add(PreviewTTL+time.Second)); !errors.Is(err, ErrPreviewExpired) {
		t.Errorf("expired: %v", err)
	}
	if _, err := ReadDecisionPreview(token, []byte("another-key-another-key-another-key"), now); !errors.Is(err, ErrPreviewBad) {
		t.Errorf("other key: %v", err)
	}
	// One changed character anywhere is refused.
	for i := range token {
		c := byte('A')
		if token[i] == 'A' {
			c = 'B'
		}
		if _, err := ReadDecisionPreview(token[:i]+string(c)+token[i+1:], key, now); err == nil {
			t.Fatalf("changed at %d: accepted", i)
		}
	}
	if _, err := ReadDecisionPreview("", key, now); !errors.Is(err, ErrPreviewBad) {
		t.Errorf("empty: %v", err)
	}
}

func TestSupplyPreview(t *testing.T) {
	key := []byte("a-key-of-at-least-thirty-two-bytes!!")
	now := time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC)
	p := NewSupplyPreview("00000000-0000-0000-0002-00000000000a", "tenant-a", now)
	p.Route, p.Body = "entries", `{"lines":[{"amount":5}]}`
	token, err := p.Sign(key)
	if err != nil {
		t.Fatal(err)
	}
	if kind, err := PreviewKind(token, key); err != nil || kind != PreviewSupply {
		t.Fatalf("kind %d %v", kind, err)
	}
	if got, err := ReadSupplyPreview(token, key, now); err != nil || got.Route != p.Route || got.Body != p.Body || got.User != p.User {
		t.Errorf("read back: %+v %v", got, err)
	}
	if _, err := ReadPostPreview(token, key, now); !errors.Is(err, ErrPreviewBad) {
		t.Errorf("read as a post: %v", err)
	}
	if _, err := ReadSupplyPreview(token, key, now.Add(PreviewTTL+time.Second)); !errors.Is(err, ErrPreviewExpired) {
		t.Errorf("an hour later: %v", err)
	}
	p.Body = strings.Repeat("x", 70000)
	if _, err := p.Sign(key); !errors.Is(err, ErrPreviewBad) {
		t.Errorf("too long: %v", err)
	}
}

func TestPostPreview(t *testing.T) {
	key := []byte("test-key-test-key-test-key-test-key")
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	p := NewPostPreview("00000000-0000-0000-0002-00000000000a", "tenant-a", now)
	p.Channel, p.Body, p.CardKind, p.CardID = "00000000-0000-0000-0000-000000000009", "@Dewi Lestari tolong cek stok cups ya 🙏", "pay_period", "2026-12-15"
	p.Thread, p.Quote = "00000000-0000-0000-0000-000000000010", "00000000-0000-0000-0000-000000000011"
	token, err := p.Sign(key)
	if err != nil {
		t.Fatal(err)
	}
	if kind, err := PreviewKind(token, key); err != nil || kind != PreviewPost {
		t.Errorf("kind %d %v", kind, err)
	}
	got, err := ReadPostPreview(token, key, now)
	if got.Expires.Equal(p.Expires) {
		got.Expires = p.Expires
	}
	if err != nil || got != p {
		t.Errorf("read back %+v %v, want %+v", got, err, p)
	}
	// A post's preview is not a decision's, and the other way round.
	if _, err := ReadDecisionPreview(token, key, now); !errors.Is(err, ErrPreviewBad) {
		t.Errorf("post read as a decision: %v", err)
	}
	if _, err := ReadPostPreview(token, key, now.Add(PreviewTTL+time.Second)); !errors.Is(err, ErrPreviewExpired) {
		t.Errorf("expired: %v", err)
	}
	for i := range token {
		c := byte('A')
		if token[i] == 'A' {
			c = 'B'
		}
		if _, err := ReadPostPreview(token[:i]+string(c)+token[i+1:], key, now); err == nil {
			t.Fatalf("changed at %d: read", i)
		}
	}
}
