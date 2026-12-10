package version

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"time"
	"uuid"
)

const shareTTL = 7 * 24 * time.Hour

type Share struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func shareKey(secret []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("distrobin share links"))
	return mac.Sum(nil)
}

func (s *Service) Share(ctx context.Context, versionID uuid.UUID, onlyApproved bool) (Share, error) {
	v, err := s.Find(ctx, versionID, onlyApproved)
	if err != nil {
		return Share{}, err
	}
	if v.Status == Uploading {
		return Share{}, ErrNotFound
	}
	expires := time.Now().Add(shareTTL).Truncate(time.Second)
	payload := binary.BigEndian.AppendUint64(v.ID[:], uint64(expires.Unix()))
	token := append(payload, s.shareMAC(payload)...)
	return Share{Token: base64.RawURLEncoding.EncodeToString(token), ExpiresAt: expires}, nil
}

func (s *Service) SharedDownloadURL(ctx context.Context, token string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != 16+8+sha256.Size {
		return "", ErrNotFound
	}
	payload, mac := raw[:24], raw[24:]
	if !hmac.Equal(mac, s.shareMAC(payload)) {
		return "", ErrNotFound
	}
	if time.Now().Unix() > int64(binary.BigEndian.Uint64(payload[16:])) {
		return "", ErrNotFound
	}
	var versionID uuid.UUID
	copy(versionID[:], payload[:16])
	return s.DownloadURL(ctx, versionID, false)
}

func (s *Service) shareMAC(payload []byte) []byte {
	mac := hmac.New(sha256.New, s.shareKey)
	mac.Write(payload)
	return mac.Sum(nil)
}
