// Package push sends Web Push notifications (VAPID, RFC 8291) to the phones that subscribed:
// from the worker only, never in a request. A push is a nudge; the row it points at is the truth.
package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

// Sender holds the VAPID keys; nil (keys not set) sends nothing.
type Sender struct {
	Public, Private, Subject string
}

// New is a Sender, or nil when the keys are not set (a laptop, or before they are made).
func New(public, private, subject string) *Sender {
	if public == "" || private == "" {
		return nil
	}
	return &Sender{Public: public, Private: private, Subject: subject}
}

// Subscription is one phone, as its browser gave it.
type Subscription struct {
	Endpoint, P256dh, Auth string
}

// Message is what the phone's service worker shows. Tag groups a channel's notifications into
// one line that updates; URL is where a tap goes.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tag   string `json:"tag"`
	URL   string `json:"url"`
	// Icon: the sender's photo where the phone shows one (Android); else the app's icon.
	Icon string `json:"icon,omitempty"`
	// Badge: the person's unread total, for the app's icon even with the app closed (task 079).
	Badge int `json:"badge"`
	// Renotify rings again while the Tag's line is still on the screen; without it, it updates quietly.
	Renotify bool `json:"renotify,omitempty"`
}

// ErrGone: the phone dropped this subscription (404 or 410); delete it.
var ErrGone = errors.New("push subscription gone")

// ErrRefused: the push service will not take it, now or later. Any other error may pass.
var ErrRefused = errors.New("push refused")

// sendTimeout: one push service that does not answer must not hold up the other phones.
const sendTimeout = 10 * time.Second

// Send pushes m to one phone. topic replaces an undelivered push with the same topic at the push
// service, so a phone that was off gets the latest, not fifteen.
func (s *Sender) Send(ctx context.Context, sub Subscription, m Message, topic string) error {
	if s == nil {
		return nil
	}
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	resp, err := webpush.SendNotificationWithContext(ctx, body, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		Subscriber:      s.Subject,
		VAPIDPublicKey:  s.Public,
		VAPIDPrivateKey: s.Private,
		TTL:             24 * 60 * 60,
		Urgency:         webpush.UrgencyHigh,
		Topic:           strings.ReplaceAll(topic, "-", ""),
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return ErrGone
	case resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusRequestTimeout:
		return errors.New("push service: " + resp.Status)
	case resp.StatusCode >= 300:
		return fmt.Errorf("%w: %s", ErrRefused, resp.Status)
	}
	return nil
}
