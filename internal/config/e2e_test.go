package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// emptyResolver resolves every reference to the empty string, modelling an
// unset environment variable.
type emptyResolver struct{}

func (emptyResolver) ResolveValue(string) (string, error) { return "", nil }

// TestProviderConfigTestConnectionSkipsEmptyKey pins the behaviour that a
// provider with no credential is not validated. Validating with an empty key
// would make providers like Google Generative AI return 403 and abort config
// load, even though the user may configure the key later or not need that
// provider at all.
func TestProviderConfigTestConnectionSkipsEmptyKey(t *testing.T) {
	t.Parallel()

	cfg := ProviderConfig{
		ID:     "some-provider",
		APIKey: "",
	}

	require.NoError(t, cfg.TestConnection(emptyResolver{}))
}

// TestProviderConfigTestConnectionSkipsUnsetEnvKey covers the same path when
// the key is a reference to an unset environment variable rather than a
// literal empty string.
func TestProviderConfigTestConnectionSkipsUnsetEnvKey(t *testing.T) {
	t.Parallel()

	cfg := ProviderConfig{
		ID:     "some-provider",
		APIKey: "$UNSET_PROVIDER_KEY",
	}

	require.NoError(t, cfg.TestConnection(emptyResolver{}))
}

// TestProviderConfigTestConnectionEmptyKeyIgnoresProviderType makes sure the
// short-circuit happens before the per-provider switch, so it applies to
// every provider type, not just OpenAI-compatible ones.
func TestProviderConfigTestConnectionEmptyKeyIgnoresProviderType(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"anthropic", "gemini", "bedrock", "vercel", "minimax"} {
		cfg := ProviderConfig{ID: id}
		require.NoErrorf(t, cfg.TestConnection(emptyResolver{}), "provider %q", id)
	}
}
