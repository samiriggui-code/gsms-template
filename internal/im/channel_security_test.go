package im

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A channel row whose platform no longer has an adapter (for instance a
// platform removed from the product) must fail to start with an error that
// LoadAndStartChannels logs, never a panic.
func TestStartChannelWithoutFactoryFailsGracefully(t *testing.T) {
	service := &Service{}
	channel := &IMChannel{ID: "legacy", Platform: "retired-platform", Mode: "websocket"}
	require.NotPanics(t, func() {
		err := service.StartChannel(channel)
		require.ErrorContains(t, err, "no adapter factory for platform")
	})
	require.NoError(t, validateChannelTransport(&IMChannel{Platform: "slack", Mode: "webhook"}))
}
