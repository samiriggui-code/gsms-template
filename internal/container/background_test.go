package container

import (
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/background"
	"github.com/Tencent/WeKnora/internal/stream"
)

func TestBackgroundActivityRegistryIsProcessLocal(t *testing.T) {
	require.IsType(t, &background.MemoryActivityRegistry{}, newBackgroundActivityRegistry())
}

func TestBackgroundNoticeInboxFollowsTheStreamManager(t *testing.T) {
	mini := miniredis.RunT(t)
	redisStreams, err := stream.NewRedisStreamManager(mini.Addr(), "", "", 0, "test", time.Hour)
	require.NoError(t, err)
	t.Cleanup(func() { _ = redisStreams.Close() })
	require.IsType(t, &stream.RedisNoticeInbox{}, newBackgroundNoticeInbox(redisStreams))

	require.IsType(t, &background.MemoryNoticeInbox{}, newBackgroundNoticeInbox(stream.NewMemoryStreamManager()))
	require.IsType(t, &background.MemoryNoticeInbox{}, newBackgroundNoticeInbox(nil))
}
