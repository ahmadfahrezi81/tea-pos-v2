// Package files gives the phones signed addresses to upload photos straight to Supabase
// Storage, and to read the private ones; the photo never passes through Go. The buckets are
// the old app's, shared while both run, and so is the address format saved in rows. Task 017c.
package files

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// Purpose is what a photo is for: it decides the bucket and who may upload.
type Purpose struct {
	Bucket string
	// OfficeAdmin: only the Office's admins upload it; else anyone signed in.
	OfficeAdmin bool
	// Store photos are kept under their store, which must be the tenant's.
	ByStore bool
	// Own photos are kept in this folder, under their person.
	Own string
	// Private photos are read through a short-lived signed address only.
	Private bool
}

// Purposes are the old app's buckets, as they are set up (public or not) in Storage.
var Purposes = map[string]Purpose{
	"daily_photo":   {Bucket: "daily-photos", ByStore: true, Private: true},
	"report":        {Bucket: "store-reports", ByStore: true, Private: true},
	"request":       {Bucket: "store-requests", ByStore: true, Private: true},
	"reimbursement": {Bucket: "reimbursements", Private: true},
	"payroll_proof": {Bucket: "payroll-proofs", OfficeAdmin: true, Private: true},
	"product_image": {Bucket: "product-images", OfficeAdmin: true},
	"chat_photo":    {Bucket: "chat-photos", Private: true},
	// The Assistant's, removed after 30 days (task 143).
	"assistant_photo": {Bucket: "chat-photos", Own: "assistant", Private: true},
}

// MaxBytes is the buckets' own limit. The phone shrinks each photo to about 0.4 MB first.
const MaxBytes = 1 << 20

// UploadTTL is how long a signed upload address works.
const UploadTTL = 2 * time.Minute

type Storage struct {
	URL, Key string
	HTTP     *http.Client

	// Signed read addresses kept while they still have most of their life left, so a day opened
	// again does not wait on Storage (its one sign call is about half a second).
	mu    sync.Mutex
	reads map[string]signedRead
}

type signedRead struct {
	url   string
	until time.Time
}

func NewStorage(supabaseURL, secretKey string) *Storage {
	return &Storage{URL: strings.TrimSuffix(supabaseURL, "/"), Key: secretKey, HTTP: &http.Client{Timeout: 10 * time.Second}}
}

// Path is where a photo goes: the tenant, its folder (a store, or one person's own), then a name of time
// and randomness, as the old app names them. Never the phone's own file name.
func Path(tenantID, folder, contentType string) string {
	ext := "jpg"
	if contentType == "image/webp" {
		ext = "webp"
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := fmt.Sprintf("%d-%s.%s", time.Now().UnixMilli(), hex.EncodeToString(b), ext)
	if folder != "" {
		return tenantID + "/" + folder + "/" + name
	}
	return tenantID + "/" + name
}

// SignUpload is an address the phone PUTs the photo to.
func (s *Storage) SignUpload(ctx context.Context, bucket, path string) (string, error) {
	var out struct {
		URL string `json:"url"`
	}
	if err := s.post(ctx, "/object/upload/sign/"+bucket+"/"+escape(path), map[string]any{}, &out); err != nil {
		return "", err
	}
	return s.URL + "/storage/v1" + out.URL, nil
}

// Read is a photo's bytes.
func (s *Storage) Read(ctx context.Context, bucket, path string) ([]byte, error) {
	resp, err := s.do(ctx, http.MethodGet, "/object/"+bucket+"/"+escape(path), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, MaxBytes))
}

// Copy puts a second copy of a photo in another bucket.
func (s *Storage) Copy(ctx context.Context, bucket, path, toBucket, toPath string) error {
	resp, err := s.do(ctx, http.MethodPost, "/object/copy", map[string]any{
		"bucketId": bucket, "sourceKey": path, "destinationBucket": toBucket, "destinationKey": toPath,
	})
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// deleteAtOnce is Storage's own limit.
const deleteAtOnce = 1000

// Delete removes photos for good; one already gone is fine.
func (s *Storage) Delete(ctx context.Context, bucket string, paths []string) error {
	for some := range slices.Chunk(paths, deleteAtOnce) {
		resp, err := s.do(ctx, http.MethodDelete, "/object/"+bucket, map[string]any{"prefixes": some})
		if err != nil {
			return err
		}
		resp.Body.Close()
	}
	return nil
}

// SignRead is a private photo's address for a while.
func (s *Storage) SignRead(ctx context.Context, bucket, path string, ttl time.Duration) (string, error) {
	var out struct {
		SignedURL string `json:"signedURL"`
	}
	if err := s.post(ctx, "/object/sign/"+bucket+"/"+escape(path), map[string]any{"expiresIn": int(ttl.Seconds())}, &out); err != nil {
		return "", err
	}
	return s.URL + "/storage/v1" + out.SignedURL, nil
}

// SignReads signs several paths of one bucket in one call: path to address; a path Storage
// does not have is left out.
func (s *Storage) SignReads(ctx context.Context, bucket string, paths []string, ttl time.Duration) (map[string]string, error) {
	out := map[string]string{}
	now := time.Now()
	var missing []string
	s.mu.Lock()
	for _, p := range paths {
		// Reused only while at least half its life is left: a phone keeps it some minutes.
		if r, ok := s.reads[bucket+"/"+p]; ok && now.Add(ttl/2).Before(r.until) {
			out[p] = r.url
		} else {
			missing = append(missing, p)
		}
	}
	s.mu.Unlock()
	if len(missing) == 0 {
		return out, nil
	}
	paths = missing
	var signed []struct {
		Path      string  `json:"path"`
		SignedURL *string `json:"signedURL"`
	}
	if err := s.post(ctx, "/object/sign/"+bucket, map[string]any{"expiresIn": int(ttl.Seconds()), "paths": paths}, &signed); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Bounded: past 5,000 it starts over, re-signed on the next open anyway.
	if s.reads == nil || len(s.reads) > 5000 {
		s.reads = map[string]signedRead{}
	}
	for _, p := range signed {
		if p.SignedURL != nil {
			out[p.Path] = s.URL + "/storage/v1" + *p.SignedURL
			s.reads[bucket+"/"+p.Path] = signedRead{url: out[p.Path], until: now.Add(ttl)}
		}
	}
	return out, nil
}

// PathIn is the path inside bucket of an address saved in a row (the old app saves the public
// form, private bucket or not); empty when the address is not that bucket's.
func PathIn(bucket, address string) string {
	for _, kind := range []string{"/object/public/", "/object/sign/", "/object/"} {
		_, rest, ok := strings.Cut(address, kind+bucket+"/")
		if !ok {
			continue
		}
		rest, _, _ = strings.Cut(rest, "?")
		if p, err := url.PathUnescape(rest); err == nil {
			return p
		}
	}
	return ""
}

// PublicURL is the address saved in a row, the old app's form, private bucket or not; a
// private photo is read through SignRead with the path taken from it.
func (s *Storage) PublicURL(bucket, path string) string {
	return s.URL + "/storage/v1/object/public/" + bucket + "/" + escape(path)
}

var ErrNotConfigured = errors.New("files: SUPABASE_SECRET_KEY is not set")

func (s *Storage) post(ctx context.Context, path string, body, out any) error {
	resp, err := s.do(ctx, http.MethodPost, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(out)
}

// do is one call to Storage, its answer 200; the caller closes the body.
func (s *Storage) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	if s == nil || s.Key == "" {
		return nil, ErrNotConfigured
	}
	var send io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		send = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.URL+"/storage/v1"+path, send)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", s.Key)
	req.Header.Set("Authorization", "Bearer "+s.Key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("storage: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("storage: status %d", resp.StatusCode)
	}
	return resp, nil
}

func escape(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}
