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
		// expectDisabledEnv expects DD_DATA_PLANE_ENABLED=false when ADP is off: only for Agents that may default
		// data_plane.enabled to true (7.88.0+, or an undeterminable version).
		expectDisabledEnv bool
		// useChartDefaultTag keeps the chart's default agents.image.tag. Other cases default to 7.87.0, below the
		// 7.88.0 data_plane.enabled default, so bumping the chart's default tag doesn't change their expectations.
		useChartDefaultTag bool
	}{
		{
			// ADP is on for any default tag the chart ships (7.84.0+), whatever the tag's own data_plane default.
			name:               "omitted with default agent enables ADP",
			overrides:          map[string]string{},
			expectADP:          true,
			useChartDefaultTag: true,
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
			expectADP:         false,
			expectDisabledEnv: true,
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
			name:              "omitted with agents.image.digest disables ADP",
			overrides:         map[string]string{"agents.image.digest": "sha256:9b4be18f644bd35dad2387f37d9859674080889642b970c0e924d027c4182f6d"},
			expectADP:         false,
			expectDisabledEnv: true,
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
		// Agent 7.88.0 defaults data_plane.enabled to true in Linux containers, so the chart turns it off explicitly
		// when it doesn't run ADP. Older Agents keep their own false default, which their ADP pre-flight mode needs.
		{
			name: "explicit false with agent 7.87.0 leaves DD_DATA_PLANE_ENABLED unset",
			overrides: map[string]string{
				"datadog.dataPlane.enabled": "false",
				"agents.image.tag":          "7.87.0",
			},
			expectADP: false,
		},
		{
			name: "explicit false with agent 7.88.0 sets DD_DATA_PLANE_ENABLED=false",
			overrides: map[string]string{
				"datadog.dataPlane.enabled": "false",
				"agents.image.tag":          "7.88.0",
			},
			expectADP:         false,
			expectDisabledEnv: true,
		},
		{
			name: "explicit false with agent 7.88.0 release candidate sets DD_DATA_PLANE_ENABLED=false",
			overrides: map[string]string{
				"datadog.dataPlane.enabled": "false",
				"agents.image.tag":          "7.88.0-rc.1-jmx",
			},
			expectADP:         false,
			expectDisabledEnv: true,
		},
		{
			name: "explicit false with floating agent 7 sets DD_DATA_PLANE_ENABLED=false",
			overrides: map[string]string{
				"datadog.dataPlane.enabled": "false",
				"agents.image.tag":          "7",
			},
			expectADP:         false,
			expectDisabledEnv: true,
		},
		{
			name: "omitted on GKE GDC with agent 7.88.0 sets DD_DATA_PLANE_ENABLED=false",
			overrides: map[string]string{
				"providers.gke.gdc": "true",
				"agents.image.tag":  "7.88.0",
			},
			expectADP:         false,
			expectDisabledEnv: true,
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
			if !tt.useChartDefaultTag {
				overrides["agents.image.tag"] = "7.87.0"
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
			// On Agents that may default data_plane.enabled to true, the chart sets DD_DATA_PLANE_ENABLED both ways,
			// so that default never decides whether the core Agent serves DogStatsD.
			var expected []string
			if tt.expectADP {
				expected = []string{"true"}
			} else if tt.expectDisabledEnv {
				expected = []string{"false"}
			}
			assert.Equal(t, expected, envValues(agent.Env, "DD_DATA_PLANE_ENABLED"),
				"unexpected DD_DATA_PLANE_ENABLED on agent container")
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
			"agents.image.tag":             "7.87.0",
		},
	})
	require.NoError(t, err, "couldn't render template")

	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)
	_, hasADP := getContainer(t, ds.Spec.Template.Spec.Containers, "agent-data-plane")
	assert.False(t, hasADP, "agent-data-plane should not be enabled by default on Windows")
	agent, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent")
	require.True(t, ok, "expected agent container")
	assert.Empty(t, envValues(agent.Env, "DD_DATA_PLANE_ENABLED"), "Agent 7.87.0 keeps its own data_plane.enabled default")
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

// Test_dataPlaneDisabledEnvUserValueWins verifies that when Agent Data Plane resolves off on Agent 7.88.0, the chart's
// explicit DD_DATA_PLANE_ENABLED=false on the agent container gives way to a value the user sets through env or envDict, with
// no duplicate entry.
func Test_dataPlaneDisabledEnvUserValueWins(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		expected  []string
	}{
		{
			name: "datadog.env",
			overrides: map[string]string{
				"datadog.env[0].name":  "DD_DATA_PLANE_ENABLED",
				"datadog.env[0].value": "true",
			},
			expected: []string{"true"},
		},
		{
			name:      "datadog.envDict",
			overrides: map[string]string{"datadog.envDict.DD_DATA_PLANE_ENABLED": "true"},
			expected:  []string{"true"},
		},
		{
			name: "agents.containers.agent.env",
			overrides: map[string]string{
				"agents.containers.agent.env[0].name":  "DD_DATA_PLANE_ENABLED",
				"agents.containers.agent.env[0].value": "true",
			},
			expected: []string{"true"},
		},
		{
			name:      "agents.containers.agent.envDict",
			overrides: map[string]string{"agents.containers.agent.envDict.DD_DATA_PLANE_ENABLED": "true"},
			expected:  []string{"true"},
		},
		{
			// DD_DATA_PLANE_ENABLED=false in the agent container's own env turns the ADP default off.
			name: "agents.containers.agent.envDict false with the default",
			overrides: map[string]string{
				"datadog.dataPlane.enabled":                             "",
				"agents.containers.agent.envDict.DD_DATA_PLANE_ENABLED": "false",
			},
			expected: []string{"false"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret": "datadog-secret",
				"datadog.appKeyExistingSecret": "datadog-secret",
				"datadog.dataPlane.enabled":    "false",
				"agents.image.tag":             "7.88.0",
			}
			for k, v := range tt.overrides {
				overrides[k] = v
			}
			if overrides["datadog.dataPlane.enabled"] == "" {
				delete(overrides, "datadog.dataPlane.enabled")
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
			require.False(t, hasADP, "expected Agent Data Plane to resolve off")
			agent, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent")
			require.True(t, ok, "expected agent container")
			assert.Equal(t, tt.expected, envValues(agent.Env, "DD_DATA_PLANE_ENABLED"))
		})
	}
}

// Test_dataPlaneDisabledOnClusterChecksRunner verifies the cluster checks runner's agent container, which never has an
// agent-data-plane container, gets DD_DATA_PLANE_ENABLED=false on Agent 7.88.0+ so its core Agent keeps DogStatsD (used by JMXFetch in
// the jmx variant) whatever the Agent's own default is, unless the user sets it through clusterChecksRunner.env or
// envDict. datadog.env doesn't reach the runner.
func Test_dataPlaneDisabledOnClusterChecksRunner(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		expected  []string
	}{
		{
			name:      "agent 7.88.0",
			overrides: map[string]string{},
			expected:  []string{"false"},
		},
		{
			// Older Agents keep their own false default, which their ADP pre-flight mode needs.
			name:      "agent 7.87.0",
			overrides: map[string]string{"clusterChecksRunner.image.tag": "7.87.0"},
			expected:  nil,
		},
		{
			name: "doNotCheckTag",
			overrides: map[string]string{
				"clusterChecksRunner.image.tag":           "custom-build",
				"clusterChecksRunner.image.doNotCheckTag": "true",
			},
			expected: []string{"false"},
		},
		{
			name:      "latest",
			overrides: map[string]string{"clusterChecksRunner.image.tag": "latest"},
			expected:  []string{"false"},
		},
		{
			name:      "jmx variant",
			overrides: map[string]string{"clusterChecksRunner.image.tagSuffix": "jmx"},
			expected:  []string{"false"},
		},
		{
			name:      "explicit datadog.dataPlane.enabled true on the node Agent",
			overrides: map[string]string{"datadog.dataPlane.enabled": "true"},
			expected:  []string{"false"},
		},
		{
			name:      "datadog.envDict doesn't reach the runner",
			overrides: map[string]string{"datadog.envDict.DD_DATA_PLANE_ENABLED": "true"},
			expected:  []string{"false"},
		},
		{
			name: "clusterChecksRunner.env",
			overrides: map[string]string{
				"clusterChecksRunner.env[0].name":  "DD_DATA_PLANE_ENABLED",
				"clusterChecksRunner.env[0].value": "true",
			},
			expected: []string{"true"},
		},
		{
			name:      "clusterChecksRunner.envDict",
			overrides: map[string]string{"clusterChecksRunner.envDict.DD_DATA_PLANE_ENABLED": "true"},
			expected:  []string{"true"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret":  "datadog-secret",
				"datadog.appKeyExistingSecret":  "datadog-secret",
				"clusterChecksRunner.enabled":   "true",
				"clusterChecksRunner.image.tag": "7.88.0",
			}
			for k, v := range tt.overrides {
				overrides[k] = v
			}

			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/agent-clusterchecks-deployment.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides:   overrides,
			})
			require.NoError(t, err, "couldn't render template")

			var deployment appsv1.Deployment
			common.Unmarshal(t, manifest, &deployment)
			agent, ok := getContainer(t, deployment.Spec.Template.Spec.Containers, "agent")
			require.True(t, ok, "expected agent container")
			assert.Equal(t, tt.expected, envValues(agent.Env, "DD_DATA_PLANE_ENABLED"))
		})
	}
}
