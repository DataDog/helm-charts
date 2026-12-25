package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const kubeletConfigCheckEnabledEnvVar = "DD_ORCHESTRATOR_EXPLORER_KUBELET_CONFIG_CHECK_ENABLED"

func Test_kubeletConfigurationCheckEnvVar(t *testing.T) {
	base := map[string]string{
		"datadog.apiKeyExistingSecret": "datadog-secret",
		"datadog.appKeyExistingSecret": "datadog-secret",
	}

	tests := []struct {
		name          string
		overrides     map[string]string
		expectedValue string
	}{
		{
			name: "enabled true emits true",
			overrides: map[string]string{
				"datadog.orchestratorExplorer.kubelet_configuration_check.enabled": "true",
			},
			expectedValue: "true",
		},
		{
			name: "enabled false emits false",
			overrides: map[string]string{
				"datadog.orchestratorExplorer.kubelet_configuration_check.enabled": "false",
			},
			expectedValue: "false",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged := map[string]string{}
			for k, v := range base {
				merged[k] = v
			}
			for k, v := range tt.overrides {
				merged[k] = v
			}

			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides:   merged,
			})
			require.NoError(t, err)

			daemonset := extractAgentDaemonset(t, manifest)
			agent := mustContainer(t, daemonset, "agent")
			assert.Equal(t, []string{tt.expectedValue}, envValues(agent.Env, kubeletConfigCheckEnabledEnvVar))
		})
	}
}