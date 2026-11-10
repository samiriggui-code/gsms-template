package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEmbedChannelSitePlacements(t *testing.T) {
	assert.True(t, IsEmbedSitePlacement("homepage"))
	assert.True(t, IsEmbedSitePlacement("docs"))
	assert.False(t, IsEmbedSitePlacement("admin"))

	ch := &EmbedChannel{SitePlacements: []byte(`["docs"]`)}
	assert.True(t, ch.HasSitePlacement("docs"))
	assert.False(t, ch.HasSitePlacement("homepage"))

	assert.False(t, (&EmbedChannel{}).HasSitePlacement("docs"), "ancienne ligne sans emplacement")
	assert.False(t, (&EmbedChannel{SitePlacements: []byte("oops")}).HasSitePlacement("docs"))
}
