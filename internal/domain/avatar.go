package domain

import (
	"encoding/base64"
	"net/http"
)

// MaxAvatarBytes caps an uploaded avatar (users and Organizations).
const MaxAvatarBytes = 512 * 1024

// AvatarDataURL validates an uploaded PNG, JPEG or GIF and returns it as a data URL
// (empty data returns "", which clears the avatar).
func AvatarDataURL(data []byte) (string, error) {
	if len(data) == 0 {
		return "", nil
	}
	if len(data) > MaxAvatarBytes {
		return "", Err(ErrInvalid, "avatar.too_large", "the avatar must be 512 KB or smaller")
	}
	ct := http.DetectContentType(data)
	if ct != "image/png" && ct != "image/jpeg" && ct != "image/gif" {
		return "", Err(ErrInvalid, "avatar.type", "the avatar must be a PNG, JPEG or GIF image")
	}
	return "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}
