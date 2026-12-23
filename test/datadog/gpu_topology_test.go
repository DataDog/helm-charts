package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	rbacv1 "k8s.io/api/rbac/v1"
)

const gpuTopologyEnvVar = "DD_GPU_SCHEDULERS_TOPOLOGY_ENABLED"

func Test_gpuTopology(t *testing.T) {
	tests := []struct {
		name          string
		overrides     map[string]string
		overridesJSON map[string]string
		wantEnabled   bool
		wantKueueRBAC bool
		wantKAIRBAC   bool
		wantEnv       map[string]string // extra env vars on the Cluster Agent; "" means absent
	}{
		{
			name: "disabled by default",
			overrides: map[string]string{
				"datadog.gpuTopology.enabled": "false",
			},
		},
		{
			name:          "kueue and kai",
			wantEnabled:   true,
			wantKueueRBAC: true,
			wantKAIRBAC:   true,
			wantEnv: map[string]string{
				"DD_GPU_SCHEDULERS_TOPOLOGY_ASSUMED_TOLERATIONS":   "",
				"DD_GPU_SCHEDULERS_TOPOLOGY_MAX_DOMAINS_PER_LEVEL": "",
				"DD_GPU_SCHEDULERS_TOPOLOGY_KAI_NODE_POOL_LABEL":   "",
			},
		},
		{
			name: "kueue only",
			overrides: map[string]string{
				"datadog.kaiScheduler.enabled": "false",
			},
			wantEnabled:   true,
			wantKueueRBAC: true,
		},
		{
			name: "kai only",
			overrides: map[string]string{
				"datadog.kueue.enabled": "false",
			},
			wantEnabled: true,
			wantKAIRBAC: true,
		},
		{
			name: "without kueue or kai",
			overrides: map[string]string{
				"datadog.kueue.enabled":        "false",
				"datadog.kaiScheduler.enabled": "false",
			},
		},
		{
			name: "leader election off",
			overrides: map[string]string{
				"datadog.leaderElection": "false",
			},
		},
		{
			name: "cluster agent below 7.88.0",
			overrides: map[string]string{
				"clusterAgent.image.tag": "7.87.0",
			},
		},
		{
			name: "prerelease versions are accepted",
			overrides: map[string]string{
				"clusterAgent.image.tag": "7.88.0-rc.1",
			},
			wantEnabled:   true,
			wantKueueRBAC: true,
			wantKAIRBAC:   true,
		},
		{
			name: "doNotCheckTag skips the version gate",
			overrides: map[string]string{
				"clusterAgent.image.tag":           "custom",
				"clusterAgent.image.doNotCheckTag": "true",
			},
			wantEnabled:   true,
			wantKueueRBAC: true,
			wantKAIRBAC:   true,
		},
		{
			name: "settings",
			overrides: map[string]string{
				"datadog.gpuTopology.maxDomainsPerLevel": "0",
				"datadog.gpuTopology.kai.nodePoolLabel":  "example.com/pool",
			},
			overridesJSON: map[string]string{
				"datadog.gpuTopology.assumedTolerations": `[{"key":"dedicated","operator":"Equal","value":"gpu","effect":"NoSchedule"}]`,
			},
			wantEnabled:   true,
			wantKueueRBAC: true,
			wantKAIRBAC:   true,
			wantEnv: map[string]string{
				"DD_GPU_SCHEDULERS_TOPOLOGY_ASSUMED_TOLERATIONS":   `[{"effect":"NoSchedule","key":"dedicated","operator":"Equal","value":"gpu"}]`,
				"DD_GPU_SCHEDULERS_TOPOLOGY_MAX_DOMAINS_PER_LEVEL": "0",
				"DD_GPU_SCHEDULERS_TOPOLOGY_KAI_NODE_POOL_LABEL":   "example.com/pool",
			},
		},
		{
			name: "settings are not set when the feature is off",
			overrides: map[string]string{
				"datadog.gpuTopology.enabled":            "false",
				"datadog.gpuTopology.maxDomainsPerLevel": "1000000",
				"datadog.gpuTopology.kai.nodePoolLabel":  "example.com/pool",
			},
			overridesJSON: map[string]string{
				"datadog.gpuTopology.assumedTolerations": `[{"key":"dedicated","operator":"Equal","value":"gpu","effect":"NoSchedule"}]`,
			},
			wantEnv: map[string]string{
				"DD_GPU_SCHEDULERS_TOPOLOGY_ASSUMED_TOLERATIONS":   "",
				"DD_GPU_SCHEDULERS_TOPOLOGY_MAX_DOMAINS_PER_LEVEL": "",
				"DD_GPU_SCHEDULERS_TOPOLOGY_KAI_NODE_POOL_LABEL":   "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret": "datadog-secret",
				"datadog.appKeyExistingSecret": "datadog-secret",
				"datadog.kueue.enabled":        "true",
				"datadog.kaiScheduler.enabled": "true",
				"datadog.gpuTopology.enabled":  "true",
				"clusterAgent.image.tag":       "7.88.0",
			}
			for k, v := range tt.overrides {
				overrides[k] = v
			}

			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName:   "datadog",
				ChartPath:     "../../charts/datadog",
				Values:        []string{"../../charts/datadog/values.yaml"},
				Overrides:     overrides,
				OverridesJson: tt.overridesJSON,
			})
			require.NoError(t, err, "couldn't render chart")

			var deployment appsv1.Deployment
			require.True(t, decodeK8sResource(t, manifest, "Deployment", "datadog-cluster-agent", &deployment))
			dca, found := getContainer(t, deployment.Spec.Template.Spec.Containers, "cluster-agent")
			require.True(t, found)
			env := getEnvVarMap(dca.Env)
			assert.Equal(t, tt.wantEnabled, hasEnvVar(dca.Env, gpuTopologyEnvVar))
			for name, want := range tt.wantEnv {
				got, ok := env[name]
				if want == "" {
					assert.False(t, ok, "%s should not be set", name)
					continue
				}
				assert.Equal(t, want, got, name)
			}

			var dcaRole rbacv1.ClusterRole
			require.True(t, decodeK8sResource(t, manifest, "ClusterRole", "datadog-cluster-agent", &dcaRole))
			for _, verb := range []string{"list", "watch"} {
				assert.Equal(t, tt.wantKueueRBAC, clusterRoleHasRule(dcaRole.Rules, "kueue.x-k8s.io", "topologies", verb))
				assert.Equal(t, tt.wantKAIRBAC, clusterRoleHasRule(dcaRole.Rules, "kai.scheduler", "topologies", verb))
				if tt.wantKueueRBAC {
					assert.True(t, clusterRoleHasRule(dcaRole.Rules, "kueue.x-k8s.io", "resourceflavors", verb))
				}
				if tt.wantEnabled {
					assert.True(t, clusterRoleHasRule(dcaRole.Rules, "", "pods", verb))
					assert.True(t, clusterRoleHasRule(dcaRole.Rules, "", "nodes", verb))
				}
			}
		})
	}
}
