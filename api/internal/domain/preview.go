package domain

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"time"
)

// PreviewTTL is how long a preview can be confirmed: well under the day a save-once key is kept.
const PreviewTTL = time.Hour

// What a preview is of: its first byte.
const (
	PreviewDecision byte = 1
	PreviewPost     byte = 2
	PreviewSupply   byte = 3
	PreviewChange   byte = 4
)

var (
	ErrPreviewBad     = errors.New("that preview is not one of ours or was changed: make it again")
	ErrPreviewExpired = errors.New("preview_expired: that preview has ended; make it again and show the new one")
)

// A preview is shown to the person and signed, so confirming needs nothing stored (RFC: Assistant and MCP,
// item 38). Packed small (ids as 16 bytes) with a 16-byte HMAC, so the model can pass it back whole.
type previewHead struct {
	Expires time.Time
	User    string
	Tenant  string
}

// DecisionPreview approves or rejects these commissions and claims, as they were seen (Digest).
type DecisionPreview struct {
	previewHead
	Status      string // approved or rejected
	Digest      string // DecisionDigest of the rows as shown
	Commissions []string
	Claims      []string
}

// PostPreview posts Body in a chat, with a card if CardKind is set (day, pay_period or payout).
type PostPreview struct {
	previewHead
	Channel  string
	Body     string
	CardKind string
	CardID   string
	// Thread is the first message of the thread it goes in, empty for the chat itself; Quote the
	// message of that thread it answers, if one.
	Thread string
	Quote  string
}

// SupplyPreview saves Body, as its route takes it: a purchase (entries), a count (checks) or a price (costs).
type SupplyPreview struct {
	previewHead
	Route string
	Body  string
}

// ChangePreview is any other change: Tool asked again with Body must still say the same, and is then saved.
type ChangePreview struct {
	previewHead
	Tool string
	Body string
}

func NewChangePreview(user, tenant string, now time.Time) ChangePreview {
	return ChangePreview{previewHead: previewHead{now.Add(PreviewTTL), user, tenant}}
}

func NewSupplyPreview(user, tenant string, now time.Time) SupplyPreview {
	return SupplyPreview{previewHead: previewHead{now.Add(PreviewTTL), user, tenant}}
}

func NewDecisionPreview(user, tenant string, now time.Time) DecisionPreview {
	return DecisionPreview{previewHead: previewHead{now.Add(PreviewTTL), user, tenant}}
}

func NewPostPreview(user, tenant string, now time.Time) PostPreview {
	return PostPreview{previewHead: previewHead{now.Add(PreviewTTL), user, tenant}}
}

func (p DecisionPreview) Sign(key []byte) (string, error) {
	w := p.head(PreviewDecision)
	w.byte(map[string]byte{"approved": 1, "rejected": 2}[p.Status])
	digest, err := hex.DecodeString(p.Digest)
	if err != nil || len(digest) != sha256.Size {
		return "", ErrPreviewBad
	}
	w.b.Write(digest)
	for _, ids := range [][]string{p.Commissions, p.Claims} {
		w.byte(byte(len(ids)))
		for _, id := range ids {
			w.uuid(id)
		}
	}
	return w.seal(key)
}

func (p PostPreview) Sign(key []byte) (string, error) {
	w := p.head(PreviewPost)
	w.uuid(p.Channel)
	w.str8(p.CardKind)
	w.str8(p.CardID)
	w.str16(p.Body)
	w.str8(p.Thread)
	w.str8(p.Quote)
	return w.seal(key)
}

func (p SupplyPreview) Sign(key []byte) (string, error) {
	w := p.head(PreviewSupply)
	w.str8(p.Route)
	w.str16(p.Body)
	return w.seal(key)
}

func (p ChangePreview) Sign(key []byte) (string, error) {
	w := p.head(PreviewChange)
	w.str8(p.Tool)
	w.str16(p.Body)
	return w.seal(key)
}

// PreviewKind is what a signed preview is of, after checking its signature.
func PreviewKind(token string, key []byte) (byte, error) {
	body, err := open(token, key)
	if err != nil {
		return 0, err
	}
	return body[0], nil
}

// ReadDecisionPreview checks the signature and the expiry, then unpacks; whose it is is the caller's to check.
func ReadDecisionPreview(token string, key []byte, now time.Time) (DecisionPreview, error) {
	var p DecisionPreview
	r, err := readHead(token, key, PreviewDecision, &p.previewHead)
	if err != nil {
		return p, err
	}
	p.Status = map[byte]string{1: "approved", 2: "rejected"}[r.byte()]
	digest := make([]byte, sha256.Size)
	r.full(digest)
	p.Digest = hex.EncodeToString(digest)
	for _, ids := range []*[]string{&p.Commissions, &p.Claims} {
		for range r.byte() {
			*ids = append(*ids, r.uuid())
		}
	}
	if r.err != nil || p.Status == "" || r.r.Len() != 0 {
		return p, ErrPreviewBad
	}
	return p, p.expired(now)
}

// ReadPostPreview checks the signature and the expiry, then unpacks; whose it is is the caller's to check.
func ReadPostPreview(token string, key []byte, now time.Time) (PostPreview, error) {
	var p PostPreview
	r, err := readHead(token, key, PreviewPost, &p.previewHead)
	if err != nil {
		return p, err
	}
	p.Channel, p.CardKind, p.CardID, p.Body = r.uuid(), r.str8(), r.str8(), r.str16()
	// A card made before task 166 has none.
	if r.err == nil && r.r.Len() > 0 {
		p.Thread, p.Quote = r.str8(), r.str8()
	}
	if r.err != nil || r.r.Len() != 0 {
		return p, ErrPreviewBad
	}
	return p, p.expired(now)
}

// ReadSupplyPreview checks the signature and the expiry, then unpacks; whose it is is the caller's to check.
func ReadSupplyPreview(token string, key []byte, now time.Time) (SupplyPreview, error) {
	var p SupplyPreview
	r, err := readHead(token, key, PreviewSupply, &p.previewHead)
	if err != nil {
		return p, err
	}
	p.Route, p.Body = r.str8(), r.str16()
	if r.err != nil || r.r.Len() != 0 {
		return p, ErrPreviewBad
	}
	return p, p.expired(now)
}

// ReadChangePreview checks the signature and the expiry, then unpacks; whose it is is the caller's to check.
func ReadChangePreview(token string, key []byte, now time.Time) (ChangePreview, error) {
	var p ChangePreview
	r, err := readHead(token, key, PreviewChange, &p.previewHead)
	if err != nil {
		return p, err
	}
	p.Tool, p.Body = r.str8(), r.str16()
	if r.err != nil || r.r.Len() != 0 {
		return p, ErrPreviewBad
	}
	return p, p.expired(now)
}

func (h previewHead) expired(now time.Time) error {
	if now.After(h.Expires) {
		return ErrPreviewExpired
	}
	return nil
}

func (h previewHead) head(kind byte) *packer {
	w := &packer{}
	w.byte(kind)
	_ = binary.Write(&w.b, binary.BigEndian, h.Expires.Unix())
	w.uuid(h.User)
	w.str8(h.Tenant)
	return w
}

func readHead(token string, key []byte, kind byte, h *previewHead) (*unpacker, error) {
	body, err := open(token, key)
	if err != nil {
		return nil, err
	}
	r := &unpacker{r: bytes.NewReader(body)}
	if r.byte() != kind {
		return nil, ErrPreviewBad
	}
	var expires int64
	if binary.Read(r.r, binary.BigEndian, &expires) != nil {
		return nil, ErrPreviewBad
	}
	h.Expires, h.User, h.Tenant = time.Unix(expires, 0), r.uuid(), r.str8()
	return r, r.err
}

// open checks the HMAC and returns what it signs.
func open(token string, key []byte) ([]byte, error) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) < 17 {
		return nil, ErrPreviewBad
	}
	body, sum := raw[:len(raw)-16], raw[len(raw)-16:]
	mac := hmac.New(sha256.New, key)
	mac.Write(body)
	if !hmac.Equal(sum, mac.Sum(nil)[:16]) {
		return nil, ErrPreviewBad
	}
	return body, nil
}

type packer struct {
	b   bytes.Buffer
	err error
}

func (w *packer) byte(c byte) { w.b.WriteByte(c) }

func (w *packer) uuid(id string) {
	raw, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	if err != nil || len(raw) != 16 {
		w.err = ErrPreviewBad
		return
	}
	w.b.Write(raw)
}

func (w *packer) str8(s string) {
	if len(s) > 255 {
		w.err = ErrPreviewBad
		return
	}
	w.byte(byte(len(s)))
	w.b.WriteString(s)
}

func (w *packer) str16(s string) {
	if len(s) > 65535 {
		w.err = ErrPreviewBad
		return
	}
	_ = binary.Write(&w.b, binary.BigEndian, uint16(len(s)))
	w.b.WriteString(s)
}

func (w *packer) seal(key []byte) (string, error) {
	if w.err != nil {
		return "", w.err
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(w.b.Bytes())
	w.b.Write(mac.Sum(nil)[:16])
	return base64.RawURLEncoding.EncodeToString(w.b.Bytes()), nil
}

// unpacker reads what packer wrote; the first error sticks and every later read gives zero.
type unpacker struct {
	r   *bytes.Reader
	err error
}

func (u *unpacker) full(p []byte) {
	if u.err == nil {
		if _, err := io.ReadFull(u.r, p); err != nil {
			u.err = ErrPreviewBad
		}
	}
}

func (u *unpacker) byte() byte {
	var c [1]byte
	u.full(c[:])
	return c[0]
}

func (u *unpacker) uuid() string {
	var id [16]byte
	u.full(id[:])
	h := hex.EncodeToString(id[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func (u *unpacker) str8() string {
	b := make([]byte, u.byte())
	u.full(b)
	return string(b)
}

func (u *unpacker) str16() string {
	var n uint16
	if u.err == nil && binary.Read(u.r, binary.BigEndian, &n) != nil {
		u.err = ErrPreviewBad
	}
	b := make([]byte, n)
	u.full(b)
	return string(b)
}
