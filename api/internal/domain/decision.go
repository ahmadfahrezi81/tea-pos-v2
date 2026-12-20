package domain

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

// DecisionRow is one commission or claim as a bulk decision saw it.
type DecisionRow struct {
	Kind   string // commission or claim
	ID     string
	Status string
	Amount int64
}

// DecisionDigest fingerprints rows as seen at a preview, so the save can tell whether any changed
// since (RFC: Assistant and MCP, item 38). Order does not matter; each row's own amount does, never a total.
func DecisionDigest(rows []DecisionRow) string {
	lines := make([]string, len(rows))
	for i, r := range rows {
		lines[i] = fmt.Sprintf("%s:%s:%s:%d", r.Kind, strings.ToLower(r.ID), r.Status, r.Amount)
	}
	slices.Sort(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}

// PreviewTTL is how long a preview can be confirmed: well under the day a save-once key is kept.
const PreviewTTL = time.Hour

// DecisionPreview is a decision shown to the person, signed so confirming needs nothing stored
// (RFC: Assistant and MCP, item 38).
type DecisionPreview struct {
	Status      string // approved or rejected
	Expires     time.Time
	User        string
	Tenant      string
	Digest      string // domain.DecisionDigest of the rows as shown
	Commissions []string
	Claims      []string
}

var (
	ErrPreviewBad     = errors.New("that preview is not one of ours or was changed: call approve again")
	ErrPreviewExpired = errors.New("preview_expired: that preview has ended; call approve again and show the new one")
)

// Sign packs p small (ids as 16 bytes) and adds an HMAC, so the model can pass it back whole.
func (p DecisionPreview) Sign(key []byte) (string, error) {
	var b bytes.Buffer
	b.WriteByte(1)
	b.WriteByte(map[string]byte{"approved": 1, "rejected": 2}[p.Status])
	_ = binary.Write(&b, binary.BigEndian, p.Expires.Unix())
	if err := writeUUID(&b, p.User); err != nil {
		return "", err
	}
	b.WriteByte(byte(len(p.Tenant)))
	b.WriteString(p.Tenant)
	digest, err := hex.DecodeString(p.Digest)
	if err != nil || len(digest) != sha256.Size {
		return "", ErrPreviewBad
	}
	b.Write(digest)
	for _, ids := range [][]string{p.Commissions, p.Claims} {
		b.WriteByte(byte(len(ids)))
		for _, id := range ids {
			if err := writeUUID(&b, id); err != nil {
				return "", err
			}
		}
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(b.Bytes())
	b.Write(mac.Sum(nil)[:16])
	return base64.RawURLEncoding.EncodeToString(b.Bytes()), nil
}

// ReadDecisionPreview checks the signature and the expiry, then unpacks; whose it is is the caller's to check.
func ReadDecisionPreview(token string, key []byte, now time.Time) (DecisionPreview, error) {
	var p DecisionPreview
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) < 16 {
		return p, ErrPreviewBad
	}
	body, sum := raw[:len(raw)-16], raw[len(raw)-16:]
	mac := hmac.New(sha256.New, key)
	mac.Write(body)
	if !hmac.Equal(sum, mac.Sum(nil)[:16]) {
		return p, ErrPreviewBad
	}
	r := bytes.NewReader(body)
	version, _ := r.ReadByte()
	status, _ := r.ReadByte()
	var expires int64
	if version != 1 || binary.Read(r, binary.BigEndian, &expires) != nil {
		return p, ErrPreviewBad
	}
	p.Status = map[byte]string{1: "approved", 2: "rejected"}[status]
	p.Expires = time.Unix(expires, 0)
	if p.User, err = readUUID(r); err != nil {
		return p, err
	}
	n, _ := r.ReadByte()
	tenant := make([]byte, n)
	if _, err := io.ReadFull(r, tenant); err != nil {
		return p, ErrPreviewBad
	}
	p.Tenant = string(tenant)
	digest := make([]byte, sha256.Size)
	if _, err := io.ReadFull(r, digest); err != nil {
		return p, ErrPreviewBad
	}
	p.Digest = hex.EncodeToString(digest)
	for _, ids := range []*[]string{&p.Commissions, &p.Claims} {
		n, err := r.ReadByte()
		if err != nil {
			return p, ErrPreviewBad
		}
		for range n {
			id, err := readUUID(r)
			if err != nil {
				return p, err
			}
			*ids = append(*ids, id)
		}
	}
	if p.Status == "" || r.Len() != 0 {
		return p, ErrPreviewBad
	}
	if now.After(p.Expires) {
		return p, ErrPreviewExpired
	}
	return p, nil
}

func writeUUID(b *bytes.Buffer, id string) error {
	raw, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	if err != nil || len(raw) != 16 {
		return ErrPreviewBad
	}
	b.Write(raw)
	return nil
}

func readUUID(r *bytes.Reader) (string, error) {
	var u [16]byte
	if _, err := io.ReadFull(r, u[:]); err != nil {
		return "", ErrPreviewBad
	}
	h := hex.EncodeToString(u[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:], nil
}
