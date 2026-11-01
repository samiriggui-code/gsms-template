package handler

import (
	"encoding/base64"
	"net/http"
	"regexp"
	"strings"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/gin-gonic/gin"
)

// libraryAvatar matches the avatars shipped with the frontend under
// /media/avatars/. Only those are accepted: an arbitrary URL would let a user
// make every viewer's browser fetch a third-party address.
var libraryAvatar = regexp.MustCompile(`^/media/avatars/(gray/)?[a-z0-9][a-z0-9-]{0,40}\.(png|jpg|jpeg|svg|webp)$`)

// uploadedAvatar matches a photo the user uploaded, resized in the browser and
// sent as a data URL. SVG is excluded: it can carry script.
var uploadedAvatar = regexp.MustCompile(`^data:image/(png|jpeg|webp);base64,([A-Za-z0-9+/]+={0,2})$`)

// maxUploadedAvatarBytes bounds a decoded uploaded avatar (the UI sends ~256 px images).
const maxUploadedAvatarBytes = 200 << 10

// validAvatar reports whether avatar is empty, a library image or a small uploaded photo.
func validAvatar(avatar string) bool {
	if avatar == "" || libraryAvatar.MatchString(avatar) {
		return true
	}
	m := uploadedAvatar.FindStringSubmatch(avatar)
	if m == nil {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(m[2])
	return err == nil && len(raw) > 0 && len(raw) <= maxUploadedAvatarBytes
}

type updateMyAvatarRequest struct {
	// Avatar is a library path such as /media/avatars/300-1.png, or an
	// uploaded photo as a data URL; empty clears it.
	Avatar string `json:"avatar"`
}

// UpdateMyAvatar sets the calling user's avatar: an uploaded photo or a library image.
func (h *AuthHandler) UpdateMyAvatar(c *gin.Context) {
	ctx := c.Request.Context()
	user, err := h.userService.GetCurrentUser(ctx)
	if err != nil {
		_ = c.Error(errors.NewUnauthorizedError("Failed to get user information").WithDetails(err.Error()))
		return
	}
	var req updateMyAvatarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(errors.NewValidationError("Invalid avatar request").WithDetails(err.Error()))
		return
	}
	avatar := strings.TrimSpace(req.Avatar)
	if !validAvatar(avatar) {
		_ = c.Error(errors.NewValidationError(
			"avatar must be a library image or a PNG, JPEG or WebP photo under 200 KB"))
		return
	}
	user.Avatar = avatar
	if err := h.userService.UpdateUser(ctx, user); err != nil {
		logger.Errorf(ctx, "Failed to update avatar for user %s: %v", user.ID, err)
		_ = c.Error(errors.NewInternalServerError("Failed to update avatar"))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"avatar": avatar}})
}
