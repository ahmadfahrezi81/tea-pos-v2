package domain

import (
	"errors"
	"slices"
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
	p := DecisionPreview{
		Status: "approved", Expires: now.Add(PreviewTTL), User: "00000000-0000-0000-0002-00000000000a", Tenant: "tenant-a",
		Digest:      DecisionDigest([]DecisionRow{{"claim", "x", "pending", 1}}),
		Commissions: []string{"00000000-0000-0000-0000-000000000001"}, Claims: []string{"00000000-0000-0000-0000-000000000002", "00000000-0000-0000-0000-000000000003"},
	}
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
