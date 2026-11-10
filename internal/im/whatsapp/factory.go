package whatsapp

import (
	"context"
	"fmt"

	"github.com/Tencent/WeKnora/internal/im"
)

// NewFactory returns an im.AdapterFactory for WhatsApp Cloud API channels.
//
// Credentials (JSON): phone_number_id, access_token, app_secret, verify_token
// and optional api_version (default DefaultAPIVersion). Only the "webhook"
// mode exists: Meta has no long connection for the Cloud API.
func NewFactory() im.AdapterFactory {
	return func(_ context.Context, channel *im.IMChannel, _ func(context.Context, *im.IncomingMessage) error) (im.Adapter, context.CancelFunc, error) {
		creds, err := im.ParseCredentials(channel.Credentials)
		if err != nil {
			return nil, nil, fmt.Errorf("parse whatsapp credentials: %w", err)
		}
		if mode := im.ResolveMode(channel, "webhook"); mode != "webhook" {
			return nil, nil, fmt.Errorf("unsupported whatsapp mode: %s", mode)
		}
		adapter := NewAdapter(Config{
			PhoneNumberID: im.GetString(creds, "phone_number_id"),
			AccessToken:   im.GetString(creds, "access_token"),
			AppSecret:     im.GetString(creds, "app_secret"),
			VerifyToken:   im.GetString(creds, "verify_token"),
			APIVersion:    im.GetString(creds, "api_version"),
		})
		return adapter, nil, nil
	}
}
