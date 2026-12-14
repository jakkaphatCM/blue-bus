package usecase

import (
	"net/http"
	"time"
)

// Bus image rules: the only definitions of the limits, types and object keys.
const (
	BusImageMax int = 3
	// BusImageMaxBytes is the largest accepted image, 5 MiB.
	BusImageMaxBytes int64 = 5 << 20
	// BusImageUploadTTL is how long a presigned PUT stays valid.
	BusImageUploadTTL = 5 * time.Minute
	// BusImageGuardDelay is how long an upload is protected from deletion
	// before its deletion guard row falls due.
	BusImageGuardDelay = 15 * time.Minute
)

// BusImageExt maps an accepted content type to its public key extension.
func BusImageExt(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return "jpg", true
	case "image/png":
		return "png", true
	case "image/webp":
		return "webp", true
	}
	return "", false
}

// StagingKey is where the browser uploads before the server verifies it.
func StagingKey(busPublicID, uploadID string) string {
	return "staging/" + busPublicID + "/" + uploadID
}

// PublicImageKey is the verified object's key, served anonymously.
func PublicImageKey(busPublicID, uploadID, ext string) string {
	return "bus-images/" + busPublicID + "/" + uploadID + "." + ext
}

// SniffImage reports the real type of an object from its first bytes
// (http.DetectContentType), accepted only when it is JPEG, PNG or WebP. The
// declared type is never trusted.
func SniffImage(head []byte) (string, bool) {
	if len(head) == 0 {
		return "", false
	}
	t := http.DetectContentType(head)
	if _, ok := BusImageExt(t); !ok {
		return "", false
	}
	return t, true
}
