package notify

import (
	"context"
	"errors"
	"strconv"

	"github.com/appleboy/gorush/config"
	"github.com/appleboy/gorush/core"
	"github.com/appleboy/gorush/logx"
	"github.com/appleboy/gorush/status"
	"github.com/appleboy/gorush/web"
)

// InitWebClient initializes the Web Push client (fork-specific).
func InitWebClient(cfg *config.ConfYaml) (*web.Client, error) {
	if cfg.Web.VAPIDPrivateKey == "" || cfg.Web.VAPIDPublicKey == "" {
		return nil, errors.New("missing web VAPID data")
	}

	webClientMu.Lock()
	defer webClientMu.Unlock()

	if WebClient == nil {
		WebClient = web.NewClient(
			cfg.Web.VAPIDPrivateKey,
			cfg.Web.VAPIDPublicKey,
			cfg.Web.Subscriber,
		)
	}

	return WebClient, nil
}

func getWebNotification(req *PushNotification, subscription *Subscription) *web.Notification {
	return &web.Notification{
		Payload: (*map[string]any)(&req.Data),
		Subscription: &web.Subscription{
			Endpoint: subscription.Endpoint,
			Key:      subscription.Key,
			Auth:     subscription.Auth,
		},
		TimeToLive: req.TimeToLive,
	}
}

// PushToWeb sends a notification to every Web Push subscription of the request.
//
// The error reported for a subscription the push service rejected is the bare
// HTTP status code ("410", "404"...): API clients rely on it to drop expired
// subscriptions.
func PushToWeb(
	ctx context.Context,
	req *PushNotification,
	cfg *config.ConfYaml,
) (resp *ResponsePush, err error) {
	logx.LogAccess.Debug("Start push notification for Web")

	maxRetry := cfg.Web.MaxRetry
	if req.Retry > 0 && req.Retry < maxRetry {
		maxRetry = req.Retry
	}

	if err = CheckMessage(req); err != nil {
		logx.LogError.Error("request error: " + err.Error())
		return nil, err
	}

	client, err := InitWebClient(cfg)
	if err != nil {
		logx.LogError.Error("web push client error: " + err.Error())
		return nil, err
	}

	// Work on a copy: the request must keep its original subscriptions.
	pending := req.Subscriptions

	for attempt := 0; ; attempt++ {
		resp = &ResponsePush{}
		var failed []Subscription

		for i := range pending {
			subscription := pending[i]

			response, pushErr := client.Push(ctx, getWebNotification(req, &subscription))
			if pushErr == nil {
				logPush(cfg, core.SucceededPush, subscription.Endpoint, req, nil)
				continue
			}

			if response != nil {
				pushErr = errors.New(strconv.Itoa(response.StatusCode))
			}
			errLog := logPush(cfg, core.FailedPush, subscription.Endpoint, req, pushErr)
			resp.Logs = append(resp.Logs, errLog)
			failed = append(failed, subscription)
		}

		status.StatStorage.AddWebSuccess(int64(len(pending) - len(failed)))
		status.StatStorage.AddWebError(int64(len(failed)))

		if len(failed) == 0 || attempt >= maxRetry {
			return resp, nil
		}

		// resend only the failed subscriptions
		pending = failed
	}
}
