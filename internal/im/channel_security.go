package im

import "fmt"

// validateChannelTransport rejects transport modes a platform cannot use safely.
func validateChannelTransport(channel *IMChannel) error {
	// The WhatsApp Cloud API only delivers messages through a signed webhook.
	if channel.Platform == "whatsapp" && ResolveMode(channel, "webhook") != "webhook" {
		return fmt.Errorf("WhatsApp Cloud API requires webhook mode")
	}
	return nil
}
