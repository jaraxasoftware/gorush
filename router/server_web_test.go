package router

import (
	"testing"

	"github.com/appleboy/gorush/config"
	"github.com/appleboy/gorush/core"
	"github.com/appleboy/gorush/notify"

	"github.com/stretchr/testify/assert"
)

func TestIsPlatformEnabledWeb(t *testing.T) {
	cfg := &config.ConfYaml{}
	assert.False(t, isPlatformEnabled(cfg, core.PlatFormWeb))

	cfg.Web.Enabled = true
	assert.True(t, isPlatformEnabled(cfg, core.PlatFormWeb))
	assert.False(t, isPlatformEnabled(cfg, core.PlatFormHuawei))
}

func TestCountNotificationTargetsPerPlatform(t *testing.T) {
	subscriptions := []notify.Subscription{{Endpoint: "a"}, {Endpoint: "b"}}

	tests := []struct {
		name string
		req  notify.PushNotification
		want int
	}{
		{"web subscriptions", notify.PushNotification{Platform: core.PlatFormWeb, Subscriptions: subscriptions}, 2},
		{"android tokens", notify.PushNotification{Platform: core.PlatFormAndroid, Tokens: []string{"a"}}, 1},
		{"android topic is a target", notify.PushNotification{Platform: core.PlatFormAndroid, Topic: "news"}, 1},
		{
			"ios topic is the bundle id, not a target",
			notify.PushNotification{Platform: core.PlatFormIos, Tokens: []string{"a"}, Topic: "com.example.app"},
			1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, countNotificationTargets(&tt.req))
		})
	}
}
