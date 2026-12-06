package sops

import (
	"errors"
	"fmt"
	"strings"

	"filippo.io/age"
)

// ErrUnsupportedRecipient is returned (wrapped) for a string that is not a
// hybrid post-quantum age recipient.
var ErrUnsupportedRecipient = errors.New("unsupported age recipient")

// pqHint names how to get the only age key type picolet accepts.
const pqHint = "use a hybrid post-quantum key (age1pq1…; `age-keygen` generates one by default since age v1.4, `age-keygen -pq` before)"

// Recipient is a parsed hybrid post-quantum age recipient in canonical form.
// Two Recipients are equal (==) exactly when they name the same public key,
// so comparisons never depend on how a label was spelled.
type Recipient struct {
	canonical string
}

// x25519RecipientLen is the length of a legacy X25519 recipient: "age1" and
// 58 Bech32 characters (a 32-byte key and the checksum).
const x25519RecipientLen = 62

// ParseRecipient parses an age public key. Only hybrid post-quantum
// (age1pq1…) recipients are accepted; legacy X25519 (age1…), SSH and plugin
// recipients are rejected. The input is not trimmed.
func ParseRecipient(s string) (Recipient, error) {
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(s, "ssh-"):
		return Recipient{}, fmt.Errorf("%w: SSH recipients are not supported, %s", ErrUnsupportedRecipient, pqHint)
	case strings.HasPrefix(lower, "age1pq1"):
		r, err := age.ParseHybridRecipient(lower)
		if err != nil {
			return Recipient{}, notARecipient(s)
		}
		return Recipient{canonical: r.String()}, nil
	case strings.HasPrefix(lower, "age1") && strings.Contains(lower[len("age1"):], "1"):
		// Bech32 data never contains '1': a second separator means a plugin
		// HRP (age1<plugin>1…).
		return Recipient{}, fmt.Errorf("%w: plugin recipients are not supported, %s", ErrUnsupportedRecipient, pqHint)
	case strings.HasPrefix(lower, "age1") && len(lower) == x25519RecipientLen:
		return Recipient{}, fmt.Errorf("%w: legacy X25519 recipients are not post-quantum and not supported, %s", ErrUnsupportedRecipient, pqHint)
	}
	return Recipient{}, notARecipient(s)
}

// ageIdentityPrefix starts an age identity (secret key), in any case.
const ageIdentityPrefix = "AGE-SECRET-KEY-"

// isAgeIdentity reports whether s is (or looks like) an age secret key, which
// must never be echoed.
func isAgeIdentity(s string) bool {
	return strings.HasPrefix(strings.ToUpper(s), ageIdentityPrefix)
}

// recipientLabel returns s for reporting, with an age identity redacted to
// its prefix.
func recipientLabel(s string) string {
	if isAgeIdentity(s) {
		return ageIdentityPrefix + "<redacted>"
	}
	return s
}

func notARecipient(s string) error {
	if isAgeIdentity(s) {
		// Never echo a private key.
		return fmt.Errorf("%w: an age identity (secret key) is not an age recipient; use its public key", ErrUnsupportedRecipient)
	}
	const maxShown = 24
	shown := s
	if len(shown) > maxShown {
		shown = shown[:maxShown] + "…"
	}
	return fmt.Errorf("%w: %q is not a hybrid post-quantum age recipient (want age1pq1…)", ErrUnsupportedRecipient, shown)
}

// String returns the canonical (lowercase Bech32) form.
func (r Recipient) String() string { return r.canonical }

// RecipientStrings returns the canonical forms of rs, in order; nil when rs
// is empty.
func RecipientStrings(rs []Recipient) []string {
	if len(rs) == 0 {
		return nil
	}
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.canonical
	}
	return out
}

// MarshalText implements encoding.TextMarshaler with the canonical form.
func (r Recipient) MarshalText() ([]byte, error) { return []byte(r.canonical), nil }
