// Package web sends Web Push notifications signed with VAPID.
//
// This package is specific to the jaraxasoftware fork: upstream gorush has no
// Web Push support.
package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

const (
	httpClientTimeout = 30 * time.Second

	// defaultTimeToLive is the TTL sent when the notification has none: 4 weeks,
	// the maximum most push services accept.
	defaultTimeToLive = 2419200

	// DefaultSubscriber is the VAPID contact used when none is configured. It is
	// the value the fork has always sent, kept so existing deployments behave
	// the same until `web.subscriber` is set.
	DefaultSubscriber = "example@example.com"

	// maxErrorBody caps how much of a push service error response is read.
	maxErrorBody = 4096
)

// Client sends Web Push notifications.
type Client struct {
	HTTPClient      *http.Client
	vapidPublicKey  string
	vapidPrivateKey string
	subscriber      string
}

// Response is the push service answer.
type Response struct {
	StatusCode int
	Body       string
}

// Subscription is the browser PushSubscription data.
type Subscription struct {
	Endpoint string `json:"endpoint,omitempty"`
	Key      string `json:"key,omitempty"`
	Auth     string `json:"auth,omitempty"`
}

// Notification is a single Web Push message.
type Notification struct {
	Subscription *Subscription   `json:"subscription,omitempty"`
	Payload      *map[string]any `json:"payload,omitempty"`
	TimeToLive   *uint           `json:"time_to_live,omitempty"`
}

// NewClient returns a new web.Client. subscriber is the VAPID contact (an
// email address without "mailto:", or an https URL); when empty,
// DefaultSubscriber is used.
func NewClient(vapidPrivateKey, vapidPublicKey, subscriber string) *Client {
	if subscriber == "" {
		subscriber = DefaultSubscriber
	}

	return &Client{
		HTTPClient: &http.Client{
			Timeout: httpClientTimeout,
		},
		vapidPrivateKey: vapidPrivateKey,
		vapidPublicKey:  vapidPublicKey,
		subscriber:      subscriber,
	}
}

// Push sends a notification using Web Push. A non-nil Response is returned
// together with the error when the push service answered with a status code
// other than 201 Created.
func (c *Client) Push(ctx context.Context, n *Notification) (*Response, error) {
	if n == nil || n.Subscription == nil {
		return nil, errors.New("missing web push subscription")
	}

	payload, err := json.Marshal(n.Payload)
	if err != nil {
		return nil, err
	}

	timeToLive := defaultTimeToLive
	if n.TimeToLive != nil {
		timeToLive = int(*n.TimeToLive) //nolint:gosec // TTL is bounded by the push service
	}

	subscription := webpush.Subscription{
		Endpoint: n.Subscription.Endpoint,
		Keys: webpush.Keys{
			P256dh: n.Subscription.Key,
			Auth:   n.Subscription.Auth,
		},
	}

	resp, err := webpush.SendNotificationWithContext(ctx, payload, &subscription, &webpush.Options{
		Subscriber:      c.subscriber,
		VAPIDPublicKey:  c.vapidPublicKey,
		VAPIDPrivateKey: c.vapidPrivateKey,
		TTL:             timeToLive,
		HTTPClient:      c.HTTPClient,
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// The body is only informative; a read error must not hide the status code.
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))

	pushResponse := &Response{
		StatusCode: resp.StatusCode,
		Body:       string(body),
	}
	if resp.StatusCode != http.StatusCreated {
		return pushResponse, errors.New(
			"push endpoint returned incorrect status code: " + strconv.Itoa(resp.StatusCode),
		)
	}

	return pushResponse, nil
}
