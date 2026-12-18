package datadog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DataDog/helm-charts/test/common"
)

func renderAgentSCC(t *testing.T, overrides map[string]string) string {
	t.Helper()
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/agent-scc.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides:   overrides,
	})
	require.NoError(t, err)
	return manifest
}

func TestAgentSCCDoesNotRenderEmptyFlexVolumes(t *testing.T) {
	manifest := renderAgentSCC(t, map[string]string{
		"datadog.apiKeyExistingSecret":                         "datadog-secret",
		"providers.openshift.enabled":                          "true",
		"agents.podSecurity.securityContextConstraints.create": "true",
	})

	assert.Contains(t, manifest, "kind: SecurityContextConstraints")
	assert.NotContains(t, manifest, "allowedFlexVolumes",
		"OpenShift drops an empty allowedFlexVolumes, which leaves GitOps tools out of sync")
	assert.NotContains(t, manifest, "flexVolume",
		"flexVolume must stay out of the allowed volume types")
}
