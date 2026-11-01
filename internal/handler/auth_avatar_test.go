package handler

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLibraryAvatarOnly(t *testing.T) {
	for _, ok := range []string{"/media/avatars/300-1.png", "/media/avatars/gray/5.png", "/media/avatars/blank.svg"} {
		assert.True(t, libraryAvatar.MatchString(ok), ok)
	}
	for _, bad := range []string{
		"https://evil.example/a.png", "/media/avatars/../../etc/passwd", "/media/flags/france.svg",
		"javascript:alert(1)", "/media/avatars/300-1.png?x=1", "//evil.example/media/avatars/a.png",
	} {
		assert.False(t, libraryAvatar.MatchString(bad), bad)
	}
}

func TestUploadedAvatar(t *testing.T) {
	small := base64.StdEncoding.EncodeToString([]byte("fake-png-bytes"))
	assert.True(t, validAvatar(""))
	assert.True(t, validAvatar("/media/avatars/300-2.png"))
	assert.True(t, validAvatar("data:image/png;base64,"+small))
	assert.True(t, validAvatar("data:image/webp;base64,"+small))
	assert.False(t, validAvatar("data:image/svg+xml;base64,"+small), "SVG can carry script")
	assert.False(t, validAvatar("data:text/html;base64,"+small))
	big := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", maxUploadedAvatarBytes+1)))
	assert.False(t, validAvatar("data:image/jpeg;base64,"+big), "too large")
}
