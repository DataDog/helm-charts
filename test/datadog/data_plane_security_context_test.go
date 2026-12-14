package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
)

// Test_dataPlaneSecurityContext verifies agents.containers.agentDataPlane.securityContext is applied to the
// agent-data-plane container, like the securityContext of the other Agent containers.
func Test_dataPlaneSecurityContext(t *testing.T) {
	tests := []struct {
		name       string
		overrides  map[string]string
		assertions func(t *testing.T, ds appsv1.DaemonSet)
	}{
		{
			name:      "default sets a read-only root filesystem",
			overrides: map[string]string{},
			assertions: func(t *testing.T, ds appsv1.DaemonSet) {
				adp, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent-data-plane")
				require.True(t, ok, "expected agent-data-plane container")
				require.NotNil(t, adp.SecurityContext, "expected agent-data-plane securityContext")
				require.NotNil(t, adp.SecurityContext.ReadOnlyRootFilesystem)
				assert.True(t, *adp.SecurityContext.ReadOnlyRootFilesystem)
			},
		},
		{
			name: "overrides are applied",
			overrides: map[string]string{
				"agents.containers.agentDataPlane.securityContext.readOnlyRootFilesystem": "false",
				"agents.containers.agentDataPlane.securityContext.runAsUser":              "1000",
			},
			assertions: func(t *testing.T, ds appsv1.DaemonSet) {
				adp, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent-data-plane")
				require.True(t, ok, "expected agent-data-plane container")
				require.NotNil(t, adp.SecurityContext, "expected agent-data-plane securityContext")
				require.NotNil(t, adp.SecurityContext.ReadOnlyRootFilesystem)
				assert.False(t, *adp.SecurityContext.ReadOnlyRootFilesystem)
				require.NotNil(t, adp.SecurityContext.RunAsUser)
				assert.Equal(t, int64(1000), *adp.SecurityContext.RunAsUser)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret": "datadog-secret",
				"datadog.appKeyExistingSecret": "datadog-secret",
				"datadog.dataPlane.enabled":    "true",
			}
			for k, v := range tt.overrides {
				overrides[k] = v
			}

			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides:   overrides,
			})
			require.NoError(t, err, "couldn't render template")

			var ds appsv1.DaemonSet
			common.Unmarshal(t, manifest, &ds)
			tt.assertions(t, ds)
		})
	}
}
