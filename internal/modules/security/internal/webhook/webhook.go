package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrMissingSignature = errors.New("missing webhook signature")
	ErrInvalidSignature = errors.New("invalid webhook signature")
	ErrInvalidTimestamp = errors.New("invalid webhook timestamp")
	ErrReplay           = errors.New("replayed webhook request")
)

type ReplayGuard struct {
	mu     sync.Mutex
	seen   map[string]time.Time
	window time.Duration
}

func NewReplayGuard(window time.Duration) *ReplayGuard {
	return &ReplayGuard{seen: make(map[string]time.Time), window: window}
}

func (g *ReplayGuard) Check(nonce string, timestamp time.Time, now time.Time) error {
	if nonce == "" {
		return ErrReplay
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for seenNonce, seenAt := range g.seen {
		if now.Sub(seenAt) > g.window {
			delete(g.seen, seenNonce)
		}
	}
	if _, exists := g.seen[nonce]; exists {
		return ErrReplay
	}
	g.seen[nonce] = now
	return nil
}

func VerifySignature(payload, signature, secret []byte) bool {
	signatureText := strings.TrimSpace(string(signature))
	if !strings.HasPrefix(signatureText, "sha256=") {
		return false
	}
	want, err := hex.DecodeString(strings.TrimPrefix(signatureText, "sha256="))
	if err != nil || len(want) != sha256.Size {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(payload)
	return hmac.Equal(want, mac.Sum(nil))
}

func VerifyTimestampedRequest(payload []byte, signature []byte, timestampHeader, nonce string, secret []byte, now time.Time, window time.Duration, replay *ReplayGuard) error {
	if len(signature) == 0 {
		return ErrMissingSignature
	}
	if !VerifySignature(payload, signature, secret) {
		return ErrInvalidSignature
	}
	unixSeconds, err := strconv.ParseInt(strings.TrimSpace(timestampHeader), 10, 64)
	if err != nil {
		return ErrInvalidTimestamp
	}
	timestamp := time.Unix(unixSeconds, 0)
	if timestamp.Before(now.Add(-window)) || timestamp.After(now.Add(window)) {
		return ErrInvalidTimestamp
	}
	if replay == nil {
		replay = NewReplayGuard(window)
	}
	if err := replay.Check(nonce, timestamp, now); err != nil {
		return err
	}
	return nil
}
