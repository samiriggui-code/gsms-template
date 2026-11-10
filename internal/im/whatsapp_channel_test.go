package im

import (
	"context"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
)

// WhatsApp only exists as a signed webhook: any other mode is refused before
// persistence or IO.
func TestWhatsAppOnlySupportsWebhook(t *testing.T) {
	service := &Service{}
	channel := &IMChannel{Platform: "whatsapp", Mode: "websocket"}
	require.Error(t, service.CreateChannel(channel))
	require.Error(t, service.UpdateChannel(channel))
	require.Error(t, service.StartChannel(channel))
	channel.Mode = "webhook"
	require.NoError(t, validateChannelTransport(channel))
	channel.Mode = ""
	require.NoError(t, validateChannelTransport(channel))
}

func TestWhatsAppDefaultsAndBotIdentity(t *testing.T) {
	ch := &IMChannel{Platform: "whatsapp", Credentials: types.JSON(`{"phone_number_id":"106540352242922","access_token":"t"}`)}
	require.NoError(t, ch.BeforeCreate(nil))
	require.Equal(t, "webhook", ch.Mode)
	require.Equal(t, "whatsapp:106540352242922", ch.BotIdentity, "one phone number = one channel")

	empty := &IMChannel{Platform: "whatsapp", Credentials: types.JSON(`{}`)}
	require.Equal(t, "", empty.computeBotIdentity())
}

// Meta retries a webhook until it gets a 200, for up to 7 days: the same
// wamid must only be answered once (single-instance dedup; Redis does the
// same with SETNX across replicas).
func TestWhatsAppMessageIDDedup(t *testing.T) {
	s := &Service{}
	ctx := context.Background()
	require.False(t, s.isDuplicate(ctx, "wamid.HBgLMzM2MTIzNDU2NzgVAgASGBQzQTRBNjU"))
	require.True(t, s.isDuplicate(ctx, "wamid.HBgLMzM2MTIzNDU2NzgVAgASGBQzQTRBNjU"))
	require.False(t, s.isDuplicate(ctx, "wamid.other"))
}

// WhatsApp files are tagged with the generic IM knowledge channel.
func TestWhatsAppKnowledgeChannel(t *testing.T) {
	require.Equal(t, types.ChannelIM, imPlatformToChannel("whatsapp"))
}
