// Package container - background-work wiring.
package container

import (
	"github.com/Tencent/WeKnora/internal/background"
	"github.com/Tencent/WeKnora/internal/stream"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// newBackgroundActivityRegistry returns the registry of live background work.
// No feature submits background work today (the sandbox shell that did is
// gone), so the process-local registry is enough.
func newBackgroundActivityRegistry() interfaces.ActivityRegistry {
	return background.NewMemoryActivityRegistry(nil)
}

// newBackgroundNoticeInbox returns the completion-notice inbox. With Redis it
// lives next to the steer lists; otherwise it is process-local, like the
// in-memory stream manager it follows.
func newBackgroundNoticeInbox(streams interfaces.StreamManager) interfaces.NoticeInbox {
	if redisStreams, ok := streams.(*stream.RedisStreamManager); ok {
		return stream.NewRedisNoticeInbox(redisStreams, nil)
	}
	return background.NewMemoryNoticeInbox(nil)
}
