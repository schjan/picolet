package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/schjan/picolet/internal/testsops"
	"github.com/schjan/picolet/pkg/sops"
)

// A stanza label no Host or Operator can declare is reported with the
// parser's reason, so a file still encrypted to a legacy X25519 key says
// why instead of naming an unknown owner.
func TestAudienceReportsUnsupportedLabelReason(t *testing.T) {
	t.Parallel()
	a := &audience{readers: map[string][]string{}, hostOwners: map[sops.Recipient][]string{}, operators: map[sops.Recipient]bool{}}
	f := &sops.File{KeyGroups: []sops.KeyGroup{{UnsupportedAge: []string{testsops.LegacyX25519Recipient}}}}

	errs := a.check("secrets/old.sops.yaml", f)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0].Error(), "`secrets/old.sops.yaml`: age recipient "+testsops.LegacyX25519Recipient+" (owner: unknown) may not read it: ")
	assert.Contains(t, errs[0].Error(), "legacy X25519 recipients are not post-quantum")
	assert.Contains(t, errs[0].Error(), "sops rotate -i secrets/old.sops.yaml")
}
