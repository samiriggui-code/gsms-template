package sandbox

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/types"
)

// Identity comes from the stored row alone. Nothing about the deployment can
// change it, which is what makes "did this edit strand a sandbox" answerable
// without reaching for process-level sandbox configuration.
func TestIdentityOfReadsStoredFieldsOnly(t *testing.T) {
	identity := IdentityOf(&types.TenantSandboxConfig{
		SandboxType: "e2b",
		E2B: &types.E2BSandboxConfig{
			APIURL: "https://api.e2b.app", SandboxDomain: "e2b.app", APIKey: "key-a",
		},
	})

	require.Equal(t, SandboxIdentity{
		Provider:      "e2b",
		APIURL:        "https://api.e2b.app",
		APIKey:        "key-a",
		SandboxDomain: "e2b.app",
	}, identity)
}

// A blank field is blank, not "whatever the deployment runs". Two configs that
// differ only in what they spell out are therefore different identities.
func TestIdentityOfDoesNotInherit(t *testing.T) {
	const proxyURL = "http://127.0.0.1:3000"
	blank := IdentityOf(&types.TenantSandboxConfig{SandboxType: "e2b"})
	spelledOut := IdentityOf(&types.TenantSandboxConfig{
		SandboxType: "e2b",
		E2B: &types.E2BSandboxConfig{
			APIURL: "https://api.e2b.app", ProxyURL: proxyURL,
			SandboxDomain: DefaultE2BSandboxDomain,
		},
	})

	require.Equal(t, SandboxIdentity{Provider: "e2b"}, blank)
	require.NotEqual(t, blank, spelledOut)
	require.Equal(t, proxyURL, spelledOut.ProxyURL)
}

// Only the active provider describes where the sandboxes are; the other
// sub-struct is leftover state from an earlier switch.
func TestIdentityOfReadsOnlyActiveProvider(t *testing.T) {
	cfg := &types.TenantSandboxConfig{
		SandboxType: "e2b",
		E2B:         &types.E2BSandboxConfig{APIKey: "e2b-key"},
		Docker:      &types.DockerSandboxConfig{Host: "tcp://stale-docker:2376"},
	}

	identity := IdentityOf(cfg)

	require.Equal(t, "e2b-key", identity.APIKey)
	require.Empty(t, identity.APIURL, "the Docker daemon is irrelevant while E2B is active")
}

// Backends that hold no remote resources carry no credentials, but switching
// between them still has to register as a change.
func TestIdentityOfDockerWithoutHostCarriesProviderOnly(t *testing.T) {
	docker := IdentityOf(&types.TenantSandboxConfig{SandboxType: "docker"})
	host := IdentityOf(&types.TenantSandboxConfig{SandboxType: "host"})

	require.Equal(t, SandboxIdentity{Provider: "docker"}, docker)
	require.NotEqual(t, docker, host)
}

// A nil config must not panic: Update compares against it when creating.
func TestIdentityOfToleratesNilConfig(t *testing.T) {
	require.Equal(t, SandboxIdentity{}, IdentityOf(nil))
}
