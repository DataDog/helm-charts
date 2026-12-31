package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

func Test_nodeAgentPodName(t *testing.T) {
	for _, targetSystem := range []string{"linux", "windows"} {
		t.Run(targetSystem, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret": "datadog-secret",
					"targetSystem":                 targetSystem,
				},
			})
			require.NoError(t, err)

			var daemonset appsv1.DaemonSet
			common.Unmarshal(t, manifest, &daemonset)

			var agentContainerFound bool
			for _, container := range daemonset.Spec.Template.Spec.Containers {
				if container.Name != "agent" {
					continue
				}
				agentContainerFound = true
				env, found := findEnvVar(container.Env, "DD_POD_NAME")
				require.True(t, found)
				require.NotNil(t, env.ValueFrom)
				require.NotNil(t, env.ValueFrom.FieldRef)
				assert.Equal(t, "metadata.name", env.ValueFrom.FieldRef.FieldPath)
			}
			require.True(t, agentContainerFound)
		})
	}
}

func Test_nodeAgentNodeName(t *testing.T) {
	const envName = "DD_KUBERNETES_KUBELET_NODENAME"
	tests := []struct {
		name      string
		overrides map[string]string
		// wantValue is the user's value. When empty, the chart's own entry is expected.
		wantValue string
	}{
		{name: "default"},
		{name: "windows", overrides: map[string]string{"targetSystem": "windows"}},
		{name: "GKE Autopilot", overrides: map[string]string{"providers.gke.autopilot": "true"}},
		{
			name: "datadog.env",
			overrides: map[string]string{
				"datadog.env[0].name":  envName,
				"datadog.env[0].value": "custom",
			},
			wantValue: "custom",
		},
		{
			name:      "datadog.envDict",
			overrides: map[string]string{"datadog.envDict." + envName: "custom"},
			wantValue: "custom",
		},
		{
			name: "agents.containers.agent.env",
			overrides: map[string]string{
				"agents.containers.agent.env[0].name":  envName,
				"agents.containers.agent.env[0].value": "custom",
			},
			wantValue: "custom",
		},
		{
			name:      "agents.containers.agent.envDict",
			overrides: map[string]string{"agents.containers.agent.envDict." + envName: "custom"},
			wantValue: "custom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{"datadog.apiKeyExistingSecret": "datadog-secret"}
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
			require.NoError(t, err)

			var daemonset appsv1.DaemonSet
			common.Unmarshal(t, manifest, &daemonset)
			agentContainer, ok := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
			require.True(t, ok)

			var found []corev1.EnvVar
			for _, envVar := range agentContainer.Env {
				if envVar.Name == envName {
					found = append(found, envVar)
				}
			}
			require.Len(t, found, 1, "%s must be defined once", envName)
			assert.Equal(t, tt.wantValue, found[0].Value)
			if tt.wantValue == "" {
				require.NotNil(t, found[0].ValueFrom)
				require.NotNil(t, found[0].ValueFrom.FieldRef)
				assert.Equal(t, "spec.nodeName", found[0].ValueFrom.FieldRef.FieldPath)
			}
		})
	}
}
