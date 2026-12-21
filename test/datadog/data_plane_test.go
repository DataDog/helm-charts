package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
)

// Test_dataPlaneDefaulting covers how datadog.dataPlane.enabled resolves when omitted: Agent Data Plane is
// enabled by default on Linux for Agent 7.84.0+, mirroring the Datadog Operator's Linux ADP default, and an
// explicit true/false always wins.
func Test_dataPlaneDefaulting(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		expectADP bool
		// userSetsDataPlaneEnv skips the check of the chart's DD_DATA_PLANE_ENABLED, which the case sets itself.
		userSetsDataPlaneEnv bool
	}{
		{
			name:      "omitted with default agent enables ADP",
			overrides: map[string]string{},
			expectADP: true,
		},
		{
			name:      "omitted with agent 7.84.0 enables ADP",
			overrides: map[string]string{"agents.image.tag": "7.84.0"},
			expectADP: true,
		},
		{
			name:      "omitted with agent 7.84.0 release candidate enables ADP",
			overrides: map[string]string{"agents.image.tag": "7.84.0-rc.1"},
			expectADP: true,
		},
		{
			name:      "omitted with agent 7.84.0 full variant enables ADP",
			overrides: map[string]string{"agents.image.tag": "7.84.0-full"},
			expectADP: true,
		},
		{
			name:      "omitted with floating agent 7 enables ADP",
			overrides: map[string]string{"agents.image.tag": "7"},
			expectADP: true,
		},
		{
			name:      "omitted with FIPS agent 7.84.0 enables ADP",
			overrides: map[string]string{"agents.image.tag": "7.84.0", "useFIPSAgent": "true"},
			expectADP: true,
		},
		{
			name:      "omitted with agent 7.83.9 disables ADP",
			overrides: map[string]string{"agents.image.tag": "7.83.9"},
			expectADP: false,
		},
		{
			name:      "omitted with agent older than the explicit minimum disables ADP",
			overrides: map[string]string{"agents.image.tag": "7.60.0"},
			expectADP: false,
		},
		{
			name: "omitted with doNotCheckTag disables ADP",
			overrides: map[string]string{
				"agents.image.tag":           "custom-build",
				"agents.image.doNotCheckTag": "true",
			},
			expectADP: false,
		},
		{
			name:      "omitted with DogStatsD pipeline disabled disables ADP",
			overrides: map[string]string{"datadog.dataPlane.dogstatsd.enabled": "false"},
			expectADP: false,
		},
		{
			name:      "omitted on GKE GDC disables ADP",
			overrides: map[string]string{"providers.gke.gdc": "true"},
			expectADP: false,
		},
		{
			name: "omitted on GKE Autopilot with WorkloadAllowlists enables ADP",
			overrides: map[string]string{
				"providers.gke.autopilot":           "true",
				"datadog.envDict.HELM_FORCE_RENDER": "true",
			},
			expectADP: true,
		},
		{
			name: "omitted on GKE Autopilot without WorkloadAllowlists disables ADP",
			overrides: map[string]string{
				"providers.gke.autopilot":           "true",
				"datadog.envDict.HELM_FORCE_RENDER": "false",
			},
			expectADP: false,
		},
		// DogStatsD disabled in the core Agent leaves ADP without a pipeline, so it would exit and crash-loop.
		{
			name: "omitted with DD_USE_DOGSTATSD=false in datadog.env disables ADP",
			overrides: map[string]string{
				"datadog.env[0].name":  "DD_USE_DOGSTATSD",
				"datadog.env[0].value": "false",
			},
			expectADP: false,
		},
		{
			name:      "omitted with DD_USE_DOGSTATSD=0 in datadog.envDict disables ADP",
			overrides: map[string]string{"datadog.envDict.DD_USE_DOGSTATSD": "0"},
			expectADP: false,
		},
		{
			name: "omitted with DD_USE_DOGSTATSD=FALSE in agents.containers.agent.env disables ADP",
			overrides: map[string]string{
				"agents.containers.agent.env[0].name":  "DD_USE_DOGSTATSD",
				"agents.containers.agent.env[0].value": "FALSE",
			},
			expectADP: false,
		},
		{
			name:      "omitted with DD_USE_DOGSTATSD=false in agents.containers.agent.envDict disables ADP",
			overrides: map[string]string{"agents.containers.agent.envDict.DD_USE_DOGSTATSD": "false"},
			expectADP: false,
		},
		{
			name: "omitted with DD_USE_DOGSTATSD=true in datadog.env enables ADP",
			overrides: map[string]string{
				"datadog.env[0].name":  "DD_USE_DOGSTATSD",
				"datadog.env[0].value": "true",
			},
			expectADP: true,
		},
		{
			name: "omitted with agent container env re-enabling DogStatsD enables ADP",
			overrides: map[string]string{
				"datadog.env[0].name":                  "DD_USE_DOGSTATSD",
				"datadog.env[0].value":                 "false",
				"agents.containers.agent.env[0].name":  "DD_USE_DOGSTATSD",
				"agents.containers.agent.env[0].value": "true",
			},
			expectADP: true,
		},
		{
			name: "omitted with use_dogstatsd false in customAgentConfig disables ADP",
			overrides: map[string]string{
				"agents.useConfigMap":                    "true",
				"agents.customAgentConfig.use_dogstatsd": "false",
			},
			expectADP: false,
		},
		{
			name:      "omitted with customAgentConfig ignored without useConfigMap enables ADP",
			overrides: map[string]string{"agents.customAgentConfig.use_dogstatsd": "false"},
			expectADP: true,
		},
		{
			name: "omitted with env overriding customAgentConfig enables ADP",
			overrides: map[string]string{
				"agents.useConfigMap":                    "true",
				"agents.customAgentConfig.use_dogstatsd": "false",
				"datadog.env[0].name":                    "DD_USE_DOGSTATSD",
				"datadog.env[0].value":                   "true",
			},
			expectADP: true,
		},
		// The agent container's own env overrides the chart's DD_DATA_PLANE_* values; datadog.env comes before them.
		{
			name:      "omitted with DD_DATA_PLANE_DOGSTATSD_ENABLED=false in agents.containers.agent.envDict disables ADP",
			overrides: map[string]string{"agents.containers.agent.envDict.DD_DATA_PLANE_DOGSTATSD_ENABLED": "false"},
			expectADP: false,
		},
		{
			name: "omitted with DD_DATA_PLANE_ENABLED=false in agents.containers.agent.env disables ADP",
			overrides: map[string]string{
				"agents.containers.agent.env[0].name":  "DD_DATA_PLANE_ENABLED",
				"agents.containers.agent.env[0].value": "false",
			},
			expectADP:            false,
			userSetsDataPlaneEnv: true,
		},
		{
			name:                 "omitted with DD_DATA_PLANE_ENABLED=false in datadog.envDict enables ADP",
			overrides:            map[string]string{"datadog.envDict.DD_DATA_PLANE_ENABLED": "false"},
			expectADP:            true,
			userSetsDataPlaneEnv: true,
		},
		{
			name:      "omitted with DD_DATA_PLANE_DOGSTATSD_ENABLED=true in agents.containers.agent.envDict enables ADP",
			overrides: map[string]string{"agents.containers.agent.envDict.DD_DATA_PLANE_DOGSTATSD_ENABLED": "true"},
			expectADP: true,
		},
		// The version check reads agents.image.tag, so it can't tell which Agent a digest points to.
		{
			name:      "omitted with agents.image.digest disables ADP",
			overrides: map[string]string{"agents.image.digest": "sha256:9b4be18f644bd35dad2387f37d9859674080889642b970c0e924d027c4182f6d"},
			expectADP: false,
		},
		{
			name: "explicit true with agents.image.digest enables ADP",
			overrides: map[string]string{
				"datadog.dataPlane.enabled": "true",
				"agents.image.digest":       "sha256:9b4be18f644bd35dad2387f37d9859674080889642b970c0e924d027c4182f6d",
			},
			expectADP: true,
		},
		// The Datadog WorkloadAllowlist doesn't allow the datadog-yaml mount in the agent-data-plane container.
		{
			name: "omitted on GKE Autopilot with WorkloadAllowlists and useConfigMap disables ADP",
			overrides: map[string]string{
				"providers.gke.autopilot":           "true",
				"datadog.envDict.HELM_FORCE_RENDER": "true",
				"agents.useConfigMap":               "true",
			},
			expectADP: false,
		},
		{
			name:      "omitted with useConfigMap outside GKE Autopilot enables ADP",
			overrides: map[string]string{"agents.useConfigMap": "true"},
			expectADP: true,
		},
		{
			name:      "explicit false disables ADP",
			overrides: map[string]string{"datadog.dataPlane.enabled": "false"},
			expectADP: false,
		},
		{
			name: "explicit true with agent older than the default minimum enables ADP",
			overrides: map[string]string{
				"datadog.dataPlane.enabled": "true",
				"agents.image.tag":          "7.80.0",
			},
			expectADP: true,
		},
		{
			// doNotCheckTag skips the 7.74 minimum check for an explicit opt-in.
			name: "explicit true with doNotCheckTag enables ADP",
			overrides: map[string]string{
				"datadog.dataPlane.enabled":  "true",
				"agents.image.tag":           "7.70.0",
				"agents.image.doNotCheckTag": "true",
			},
			expectADP: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret": "datadog-secret",
				"datadog.appKeyExistingSecret": "datadog-secret",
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

			_, hasADP := getContainer(t, ds.Spec.Template.Spec.Containers, "agent-data-plane")
			assert.Equal(t, tt.expectADP, hasADP, "unexpected agent-data-plane container presence")

			if tt.userSetsDataPlaneEnv {
				return
			}
			agent, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent")
			require.True(t, ok, "expected agent container")
			dataPlaneEnv, hasDataPlaneEnv := getEnvValue(agent.Env, "DD_DATA_PLANE_ENABLED")
			assert.Equal(t, tt.expectADP, hasDataPlaneEnv, "unexpected DD_DATA_PLANE_ENABLED presence on agent container")
			if tt.expectADP {
				assert.Equal(t, "true", dataPlaneEnv)
			}
		})
	}
}

// Test_dataPlaneDefaultingWindows verifies the default doesn't apply to Windows, matching the Operator, which
// only enables the Linux ADP default.
func Test_dataPlaneDefaultingWindows(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret": "datadog-secret",
			"datadog.appKeyExistingSecret": "datadog-secret",
			"targetSystem":                 "windows",
		},
	})
	require.NoError(t, err, "couldn't render template")

	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)
	_, hasADP := getContainer(t, ds.Spec.Template.Spec.Containers, "agent-data-plane")
	assert.False(t, hasADP, "agent-data-plane should not be enabled by default on Windows")
}

// Test_dataPlaneExplicitTrueWithoutPipelineFails verifies an explicit opt-in without any data pipeline still fails,
// while the omitted default silently stays off (covered in Test_dataPlaneDefaulting).
func Test_dataPlaneExplicitTrueWithoutPipelineFails(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":        "datadog-secret",
			"datadog.appKeyExistingSecret":        "datadog-secret",
			"datadog.dataPlane.enabled":           "true",
			"datadog.dataPlane.dogstatsd.enabled": "false",
		},
	})
	assert.ErrorContains(t, err, "One or more data pipelines must be enabled when the Data Plane feature is enabled.")
}
