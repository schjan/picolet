package sops

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"filippo.io/age"
)

// NoIdentityHint is the fix NoIdentityError names by default: the Agent's.
const NoIdentityHint = "set sops.age_identity_path in the Agent config"

// NoIdentityError is the ErrNoIdentity error of subject (the sops:// refs
// read without identities), naming hint as the fix.
func NoIdentityError(subject, hint string) error {
	return fmt.Errorf("%s: %w; %s", subject, ErrNoIdentity, hint)
}

var (
	// ErrNoIdentity is returned (wrapped) when a sops:// ref is read without
	// any age identity configured, and by ParseIdentities for a file that
	// holds none.
	ErrNoIdentity = errors.New("no age identity configured")
	// ErrBadIdentity is returned (wrapped) by ParseIdentities for a line that
	// is not a hybrid post-quantum age identity. The message names
	// the line number only, never its content.
	ErrBadIdentity = errors.New("invalid age identity")
)

// Identities is a parsed set of age identities (secret keys) and the
// recipients derived from them. Only hybrid post-quantum identities are
// accepted.
type Identities struct {
	ids        []age.Identity
	recipients []Recipient
}

const (
	agePluginIdentityPrefix = "AGE-PLUGIN-"
	ageHybridIdentityPrefix = ageIdentityPrefix + "PQ-1"
	ageX25519IdentityPrefix = ageIdentityPrefix + "1"
)

// ParseIdentities parses an age identity file: one AGE-SECRET-KEY-PQ-1… per
// line, blank lines and '#' comments ignored. Legacy X25519, plugin and SSH
// identities are rejected; a file with no identity is ErrNoIdentity. Errors
// never quote the file's content.
func ParseIdentities(data []byte) (*Identities, error) {
	var set Identities
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := set.add(line); err != nil {
			return nil, fmt.Errorf("%w on line %d: %w", ErrBadIdentity, i+1, err)
		}
	}
	if len(set.ids) == 0 {
		return nil, fmt.Errorf("%w: the identity file holds no %s… line", ErrNoIdentity, ageHybridIdentityPrefix)
	}
	return &set, nil
}

// add parses one identity line and adds the identity and its recipient.
func (s *Identities) add(line string) error {
	upper := strings.ToUpper(line)
	switch {
	case strings.HasPrefix(upper, agePluginIdentityPrefix):
		return unsupportedIdentity("plugin identities are not supported")
	case strings.HasPrefix(line, "-----BEGIN"), strings.HasPrefix(line, "ssh-"):
		return unsupportedIdentity("SSH keys are not supported")
	case strings.HasPrefix(upper, ageHybridIdentityPrefix):
		id, err := age.ParseHybridIdentity(upper)
		if err != nil {
			return errors.New("malformed hybrid post-quantum age identity")
		}
		s.addIdentity(id)
		return nil
	case strings.HasPrefix(upper, ageX25519IdentityPrefix):
		return unsupportedIdentity("legacy X25519 identities are not post-quantum and not supported")
	}
	return fmt.Errorf("not an age identity (want %s…)", ageHybridIdentityPrefix)
}

// unsupportedIdentity is the error for an identity line of an unsupported
// kind, naming the key type to use instead.
func unsupportedIdentity(reason string) error {
	return fmt.Errorf("%s; use a hybrid post-quantum age key (%s…; %s)", reason, ageHybridIdentityPrefix, keygenHint)
}

func (s *Identities) addIdentity(id *age.HybridIdentity) {
	s.ids = append(s.ids, id)
	r := Recipient{canonical: id.Recipient().String()}
	if !slices.Contains(s.recipients, r) {
		s.recipients = append(s.recipients, r)
	}
}

// Recipients returns the recipients of the identities, in file order without
// duplicates.
func (s *Identities) Recipients() []Recipient {
	if s == nil {
		return nil
	}
	return append([]Recipient(nil), s.recipients...)
}

// Len returns the number of identities.
func (s *Identities) Len() int {
	if s == nil {
		return 0
	}
	return len(s.ids)
}
