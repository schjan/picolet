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

const (
	// ageHybridRecipientPrefix starts a hybrid post-quantum recipient, the
	// only kind picolet accepts.
	ageHybridRecipientPrefix = "age1pq1"
	// keygenHint says how to get a hybrid post-quantum key.
	keygenHint = "`age-keygen` generates one by default since age v1.4, `age-keygen -pq` before"
)

// Recipient is a parsed hybrid post-quantum age recipient in canonical form.
// Two Recipients are equal (==) exactly when they name the same public key,
// so comparisons never depend on how a label was spelled.
type Recipient struct {
	canonical string
}

// ParseRecipient parses an age public key. Only hybrid post-quantum
// (age1pq1…) recipients are accepted; legacy X25519 (age1…), SSH and plugin
// recipients are rejected. The input is not trimmed.
func ParseRecipient(s string) (Recipient, error) {
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(s, "ssh-"):
		return Recipient{}, unsupportedRecipient("SSH recipients are not supported")
	case strings.HasPrefix(lower, ageHybridRecipientPrefix):
		r, err := age.ParseHybridRecipient(lower)
		if err != nil {
			return Recipient{}, notARecipient(s)
		}
		return Recipient{canonical: r.String()}, nil
	case strings.HasPrefix(lower, "age1") && strings.Contains(lower[len("age1"):], "1"):
		// Bech32 data never contains '1': a second separator means a plugin
		// HRP (age1<plugin>1…).
		return Recipient{}, unsupportedRecipient("plugin recipients are not supported")
	case strings.HasPrefix(lower, "age1"):
		// The HRP is plain "age": X25519, the only other native type, as
		// age itself classifies it.
		return Recipient{}, unsupportedRecipient("legacy X25519 recipients are not post-quantum and not supported")
	}
	return Recipient{}, notARecipient(s)
}

// unsupportedRecipient is the ErrUnsupportedRecipient error for reason,
// naming the key type to use instead.
func unsupportedRecipient(reason string) error {
	return fmt.Errorf("%w: %s; use a hybrid post-quantum key (%s…; %s)", ErrUnsupportedRecipient, reason, ageHybridRecipientPrefix, keygenHint)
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
	return fmt.Errorf("%w: %q is not a hybrid post-quantum age recipient (want %s…)", ErrUnsupportedRecipient, shown, ageHybridRecipientPrefix)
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
