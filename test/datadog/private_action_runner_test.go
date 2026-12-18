package datadog

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/DataDog/helm-charts/test/common"
)

const (
	DDPAREnabled          = "DD_PRIVATE_ACTION_RUNNER_ENABLED"
	DDPARSelfEnroll       = "DD_PRIVATE_ACTION_RUNNER_SELF_ENROLL"
	DDPARURN              = "DD_PRIVATE_ACTION_RUNNER_URN"
	DDPARPrivateKey       = "DD_PRIVATE_ACTION_RUNNER_PRIVATE_KEY"
	DDPARActionsAllowlist = "DD_PRIVATE_ACTION_RUNNER_ACTIONS_ALLOWLIST"
	DDPARIdentitySecret   = "DD_PRIVATE_ACTION_RUNNER_IDENTITY_SECRET_NAME"
	DDPARSplitEnabled     = "DD_PRIVATE_ACTION_RUNNER_SPLIT_ENABLED"
	DDPARExtraConfigPath  = "DD_PRIVATE_ACTION_RUNNER_EXTRA_CONFIG_PATH"
	DDPMPath              = "DD_PM_SOCKET_PATH"
)

func selectPAREnvVars(envVars []corev1.EnvVar) map[string]string {
	parEnvVarNames := []string{
		DDPAREnabled,
		DDPARSelfEnroll,
		DDPARURN,
		DDPARPrivateKey,
		DDPARActionsAllowlist,
		DDPARIdentitySecret,
		DDPARSplitEnabled,
		DDPARExtraConfigPath,
		DDPMPath,
	}

	selection := map[string]string{}

	for _, envVar := range envVars {
		for _, name := range parEnvVarNames {
			if envVar.Name == name {
				selection[name] = envVar.Value
			}
		}
	}
	return selection
}

func Test_PrivateActionRunner_Disabled(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-deployment.yaml", "templates/cluster-agent-rbac.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled": "false",
		},
	})
	require.NoError(t, err)

	// Verify PAR env vars are not present
	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	envVars := selectPAREnvVars(deployment.Spec.Template.Spec.Containers[0].Env)

	assert.Empty(t, envVars[DDPAREnabled], "PAR should not be enabled")

	// Verify PAR RBAC Role is not created
	assert.NotContains(t, manifest, "datadog-private-action-runner", "PAR Role should not be created")
}

func Test_PrivateActionRunner_Enabled_SelfEnroll(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-deployment.yaml", "templates/cluster-agent-rbac.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":    "true",
			"clusterAgent.privateActionRunner.selfEnroll": "true",
		},
	})
	require.NoError(t, err)

	// Verify deployment has PAR env vars
	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	envVars := selectPAREnvVars(deployment.Spec.Template.Spec.Containers[0].Env)

	assert.Equal(t, "true", envVars[DDPAREnabled])
	assert.Equal(t, "true", envVars[DDPARSelfEnroll])
	assert.Empty(t, envVars[DDPARURN], "URN should not be set in self-enroll mode")
	assert.Empty(t, envVars[DDPARPrivateKey], "Private key should not be set in self-enroll mode")

	// Verify PAR RBAC is created
	assert.Contains(t, manifest, "kind: Role")
	assert.Contains(t, manifest, "datadog-private-action-runner")
	assert.Contains(t, manifest, "datadog-private-action-runner-identity")
}

func Test_PrivateActionRunner_Enabled_WithCredentials(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-deployment.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":    "true",
			"clusterAgent.privateActionRunner.selfEnroll": "false",
			"clusterAgent.privateActionRunner.urn":        "urn:datadog:private-action-runner:organization:123:runner:abc",
			"clusterAgent.privateActionRunner.privateKey": "test-private-key",
		},
	})
	require.NoError(t, err)

	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	envVars := selectPAREnvVars(deployment.Spec.Template.Spec.Containers[0].Env)

	assert.Equal(t, "true", envVars[DDPAREnabled])
	assert.Empty(t, envVars[DDPARSelfEnroll])
	assert.Equal(t, "urn:datadog:private-action-runner:organization:123:runner:abc", envVars[DDPARURN])
	assert.Equal(t, "test-private-key", envVars[DDPARPrivateKey])
}

func Test_PrivateActionRunner_Enabled_WithExistingSecret(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-deployment.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":                    "true",
			"clusterAgent.privateActionRunner.selfEnroll":                 "false",
			"clusterAgent.privateActionRunner.identityFromExistingSecret": "my-par-secret",
		},
	})
	require.NoError(t, err)

	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	container := deployment.Spec.Template.Spec.Containers[0]

	// Find URN env var and verify it uses valueFrom
	var urnEnv, privateKeyEnv *corev1.EnvVar
	for i := range container.Env {
		if container.Env[i].Name == DDPARURN {
			urnEnv = &container.Env[i]
		}
		if container.Env[i].Name == DDPARPrivateKey {
			privateKeyEnv = &container.Env[i]
		}
	}

	require.NotNil(t, urnEnv, "URN env var should exist")
	require.NotNil(t, privateKeyEnv, "Private key env var should exist")

	assert.NotNil(t, urnEnv.ValueFrom, "URN should use valueFrom")
	assert.NotNil(t, urnEnv.ValueFrom.SecretKeyRef, "URN should reference secret")
	assert.Equal(t, "my-par-secret", urnEnv.ValueFrom.SecretKeyRef.Name)
	assert.Equal(t, "urn", urnEnv.ValueFrom.SecretKeyRef.Key)

	assert.NotNil(t, privateKeyEnv.ValueFrom, "Private key should use valueFrom")
	assert.NotNil(t, privateKeyEnv.ValueFrom.SecretKeyRef, "Private key should reference secret")
	assert.Equal(t, "my-par-secret", privateKeyEnv.ValueFrom.SecretKeyRef.Name)
	assert.Equal(t, "private_key", privateKeyEnv.ValueFrom.SecretKeyRef.Key)
}

func Test_PrivateActionRunner_Enabled_WithActionsAllowlist(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-deployment.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		OverridesJson: map[string]string{
			"clusterAgent.privateActionRunner.enabled":          `true`,
			"clusterAgent.privateActionRunner.selfEnroll":       `true`,
			"clusterAgent.privateActionRunner.actionsAllowlist": `["com.datadoghq.http.request", "com.datadoghq.traceroute"]`,
		},
	})
	require.NoError(t, err)

	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	envVars := selectPAREnvVars(deployment.Spec.Template.Spec.Containers[0].Env)

	assert.Equal(t, "true", envVars[DDPAREnabled])
	assert.Contains(t, envVars[DDPARActionsAllowlist], "com.datadoghq.http.request")
	assert.Contains(t, envVars[DDPARActionsAllowlist], "com.datadoghq.traceroute")
}

func Test_PrivateActionRunner_RBAC(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-rbac.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":            "true",
			"clusterAgent.privateActionRunner.identitySecretName": "my-custom-secret",
		},
	})
	require.NoError(t, err)

	// Verify PAR Role exists
	assert.Contains(t, manifest, "kind: Role")
	assert.Contains(t, manifest, "name: datadog-private-action-runner")

	// Verify secret name is referenced
	assert.Contains(t, manifest, "my-custom-secret")

	// Verify permissions are present
	assert.Contains(t, manifest, "resources: [\"secrets\"]")
	assert.Contains(t, manifest, "verbs: [\"get\", \"update\", \"create\"]")

	// Verify RoleBinding is created
	assert.Contains(t, manifest, "kind: RoleBinding")
	assert.Contains(t, manifest, "roleRef:")
	assert.Contains(t, manifest, "name: datadog-private-action-runner")
	assert.Contains(t, manifest, "- kind: ServiceAccount")
	assert.Contains(t, manifest, "name: datadog-cluster-agent")
}

func Test_PrivateActionRunner_RBAC_Not_Created_When_Disabled(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-rbac.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled": "false",
		},
	})
	require.NoError(t, err)

	// Verify PAR Role is not in the manifest
	assert.NotContains(t, manifest, "name: datadog-private-action-runner")
	// Also verify the identity secret name is not referenced
	assert.NotContains(t, manifest, "datadog-private-action-runner-identity")
}

func Test_PrivateActionRunner_Validation_SelfEnrollWithoutLeaderElection(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-deployment.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":    "true",
			"clusterAgent.privateActionRunner.selfEnroll": "true",
			"datadog.leaderElection":                      "false",
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "selfEnroll requires leader election to be enabled")
}

func Test_PrivateActionRunner_Validation_ManualModeWithoutCredentials(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-deployment.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":    "true",
			"clusterAgent.privateActionRunner.selfEnroll": "false",
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "you must provide either clusterAgent.privateActionRunner.identityFromExistingSecret or both clusterAgent.privateActionRunner.urn and clusterAgent.privateActionRunner.privateKey")
}

func Test_PrivateActionRunner_Validation_ManualModeWithOnlyURN(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-deployment.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":    "true",
			"clusterAgent.privateActionRunner.selfEnroll": "false",
			"clusterAgent.privateActionRunner.urn":        "urn:datadog:private-action-runner:organization:123:runner:abc",
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "you must provide either clusterAgent.privateActionRunner.identityFromExistingSecret or both clusterAgent.privateActionRunner.urn and clusterAgent.privateActionRunner.privateKey")
}

func Test_PrivateActionRunner_Validation_ManualModeWithOnlyPrivateKey(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-deployment.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":    "true",
			"clusterAgent.privateActionRunner.selfEnroll": "false",
			"clusterAgent.privateActionRunner.privateKey": "test-key",
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "you must provide either clusterAgent.privateActionRunner.identityFromExistingSecret or both clusterAgent.privateActionRunner.urn and clusterAgent.privateActionRunner.privateKey")
}

// findPARContainer finds the private-action-runner container in the DaemonSet
func findPARContainer(daemonset appsv1.DaemonSet) *corev1.Container {
	for i := range daemonset.Spec.Template.Spec.Containers {
		if daemonset.Spec.Template.Spec.Containers[i].Name == "private-action-runner" {
			return &daemonset.Spec.Template.Spec.Containers[i]
		}
	}
	return nil
}

func Test_NodeAgent_PrivateActionRunner_Disabled(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":        "datadog-secret",
			"datadog.privateActionRunner.enabled": "false",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)

	parContainer := findPARContainer(daemonset)
	assert.Nil(t, parContainer, "PAR container should not exist when disabled")
}

func Test_NodeAgent_PrivateActionRunner_SplitMode(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"agents.image.tag":                         "7.84.0",
			"datadog.apiKeyExistingSecret":             "datadog-secret",
			"datadog.privateActionRunner.enabled":      "true",
			"datadog.privateActionRunner.splitEnabled": "true",
			"datadog.privateActionRunner.selfEnroll":   "true",
			"agents.terminationGracePeriodSeconds":     "240",
			"agents.containers.privateActionRunner.envDict.DD_PRIVATE_ACTION_RUNNER_TASK_CONCURRENCY": "3",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)
	parContainer := findPARContainer(daemonset)
	require.NotNil(t, parContainer)
	var agentContainer *corev1.Container
	for i := range daemonset.Spec.Template.Spec.Containers {
		if daemonset.Spec.Template.Spec.Containers[i].Name == "agent" {
			agentContainer = &daemonset.Spec.Template.Spec.Containers[i]
			break
		}
	}
	require.NotNil(t, agentContainer)
	assert.Equal(t, "true", selectPAREnvVars(agentContainer.Env)[DDPAREnabled])
	assert.Equal(t, "true", selectPAREnvVars(agentContainer.Env)[DDPARSplitEnabled])
	assert.Equal(t, "true", selectPAREnvVars(agentContainer.Env)[DDPARSelfEnroll])
	assert.Contains(t, agentContainer.Env, corev1.EnvVar{Name: "DD_PRIVATE_ACTION_RUNNER_TASK_CONCURRENCY", Value: "3"})

	assert.Equal(t, []string{"/opt/entrypoints/privateactionrunner"}, parContainer.Command)
	require.NotNil(t, parContainer.ReadinessProbe)
	require.NotNil(t, parContainer.ReadinessProbe.Exec)
	assert.Equal(t, []string{"/par-probe.sh"}, parContainer.ReadinessProbe.Exec.Command)

	envVars := selectPAREnvVars(parContainer.Env)
	assert.Equal(t, "true", envVars[DDPARSplitEnabled])
	assert.Equal(t, "/etc/privateactionrunner/privateactionrunner.yaml", envVars[DDPARExtraConfigPath])
	assert.Equal(t, "/opt/datadog-agent/run/dd-procmgrd.sock", envVars[DDPMPath])

	mounts := map[string]corev1.VolumeMount{}
	for _, mount := range parContainer.VolumeMounts {
		mounts[mount.Name] = mount
	}
	runMount, ok := mounts["private-action-runner-run"]
	require.True(t, ok)
	assert.Equal(t, "/opt/datadog-agent/run", runMount.MountPath)
	assert.False(t, runMount.ReadOnly)

	volumes := map[string]corev1.Volume{}
	for _, volume := range daemonset.Spec.Template.Spec.Volumes {
		volumes[volume.Name] = volume
	}
	runVolume, ok := volumes["private-action-runner-run"]
	require.True(t, ok)
	assert.NotNil(t, runVolume.EmptyDir)
	require.NotNil(t, daemonset.Spec.Template.Spec.TerminationGracePeriodSeconds)
	assert.Equal(t, int64(240), *daemonset.Spec.Template.Spec.TerminationGracePeriodSeconds)
}

func Test_NodeAgent_PrivateActionRunner_SplitModeMinimumGracePeriod(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"agents.image.tag":                         "7.84.0",
			"datadog.apiKeyExistingSecret":             "datadog-secret",
			"datadog.privateActionRunner.enabled":      "true",
			"datadog.privateActionRunner.splitEnabled": "true",
			"datadog.privateActionRunner.selfEnroll":   "true",
			"agents.terminationGracePeriodSeconds":     "100",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)
	require.NotNil(t, daemonset.Spec.Template.Spec.TerminationGracePeriodSeconds)
	assert.Equal(t, int64(190), *daemonset.Spec.Template.Spec.TerminationGracePeriodSeconds)
}

func Test_NodeAgent_PrivateActionRunner_SplitModeDefault(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		wantSplit bool
	}{
		{name: "default Agent", wantSplit: true},
		{name: "doNotCheckTag", overrides: map[string]string{"agents.image.doNotCheckTag": "true", "agents.image.tag": "nightly"}, wantSplit: true},
		{name: "explicitly disabled", overrides: map[string]string{"datadog.privateActionRunner.splitEnabled": "false"}},
		{name: "Agent older than 7.84.0", overrides: map[string]string{"agents.image.tag": "7.83.1"}},
		{name: "FIPS Agent", overrides: map[string]string{"useFIPSAgent": "true"}},
		{name: "FIPS proxy", overrides: map[string]string{"fips.enabled": "true"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret":        "datadog-secret",
				"datadog.privateActionRunner.enabled": "true",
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
			require.NoError(t, err)

			var daemonset appsv1.DaemonSet
			common.Unmarshal(t, manifest, &daemonset)
			parContainer := findPARContainer(daemonset)
			require.NotNil(t, parContainer)
			agentContainer, ok := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
			require.True(t, ok)

			// Full split-mode rendering is covered by Test_NodeAgent_PrivateActionRunner_SplitMode;
			// here we only check that the PAR and Agent containers agree on the resolved mode.
			wantEnv := ""
			wantCommand := []string{"/opt/datadog-agent/embedded/bin/privateactionrunner", "run", "-c=/etc/datadog-agent", "-E=/etc/privateactionrunner/privateactionrunner.yaml"}
			if tt.wantSplit {
				wantEnv = "true"
				wantCommand = []string{"/opt/entrypoints/privateactionrunner"}
			}
			assert.Equal(t, wantCommand, parContainer.Command)
			agentEnv := selectPAREnvVars(agentContainer.Env)
			assert.Equal(t, "true", agentEnv[DDPAREnabled])
			assert.Equal(t, wantEnv, agentEnv[DDPARSplitEnabled])
		})
	}
}

func Test_NodeAgent_PrivateActionRunner_MirrorsSettingsIntoCore(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides:   map[string]string{"datadog.apiKeyExistingSecret": "datadog-secret"},
		OverridesJson: map[string]string{
			"datadog.privateActionRunner": `{"enabled":true,"splitEnabled":false,"selfEnroll":false,"identityFromExistingSecret":"par-identity","apiKeyOnlyEnrollment":true,"actionsAllowlist":["com.example.test"]}`,
			"datadog.envDict":             `{"DD_PRIVATE_ACTION_RUNNER_TASK_CONCURRENCY":"2","DD_ENV":"test"}`,
			"agents.containers.privateActionRunner.env": `[
				{"name":"DD_PRIVATE_ACTION_RUNNER_TASK_CONCURRENCY","value":"3"},
				{"name":"DD_PRIVATE_ACTION_RUNNER_HTTP_TIMEOUT_SECONDS","valueFrom":{"secretKeyRef":{"name":"par-config","key":"timeout"}}},
				{"name":"DD_PRIVATE_ACTION_RUNNER_IDLE_TIMEOUT_SECONDS","valueFrom":{"secretKeyRef":{"name":"par-config","key":"idle-timeout"}}}
			]`,
			"agents.containers.privateActionRunner.envDict": `{
				"DD_PRIVATE_ACTION_RUNNER_TASK_TIMEOUT_SECONDS":"45",
				"DD_PRIVATE_ACTION_RUNNER_IDLE_TIMEOUT_SECONDS":{"value":"120"},
				"DD_PRIVATE_ACTION_RUNNER_CREDENTIALS_VALUES":"dummy-credentials",
				"DD_PRIVATE_ACTION_RUNNER_IDENTITY_FILE_PATH":"/par/identity",
				"DD_LOG_LEVEL":"debug"
			}`,
			"agents.containers.agent.envDict": `{"DD_PRIVATE_ACTION_RUNNER_TASK_TIMEOUT_SECONDS":"47"}`,
		},
	})
	require.NoError(t, err)
	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)
	core, ok := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
	require.True(t, ok)
	mirrored := map[string]string{}
	for _, env := range core.Env {
		if strings.HasPrefix(env.Name, "DD_PRIVATE_ACTION_RUNNER_") {
			assert.NotContains(t, mirrored, env.Name)
			mirrored[env.Name] = env.Value
		}
	}
	assert.Equal(t, map[string]string{
		DDPAREnabled:          "true",
		DDPARSelfEnroll:       "false",
		DDPARActionsAllowlist: "com.example.test",
		"DD_PRIVATE_ACTION_RUNNER_API_KEY_ONLY_ENROLLMENT": "true",
		"DD_PRIVATE_ACTION_RUNNER_TASK_CONCURRENCY":        "3",
		"DD_PRIVATE_ACTION_RUNNER_TASK_TIMEOUT_SECONDS":    "47",
		"DD_PRIVATE_ACTION_RUNNER_IDLE_TIMEOUT_SECONDS":    "120",
	}, mirrored)
	assert.Contains(t, core.Env, corev1.EnvVar{Name: "DD_ENV", Value: "test"})
	runner := findPARContainer(daemonset)
	require.NotNil(t, runner)
	assert.Contains(t, runner.Env, corev1.EnvVar{Name: "DD_PRIVATE_ACTION_RUNNER_CREDENTIALS_VALUES", Value: "dummy-credentials"})
	assert.Contains(t, runner.Env, corev1.EnvVar{Name: "DD_PRIVATE_ACTION_RUNNER_IDENTITY_FILE_PATH", Value: "/par/identity"})
}

func Test_NodeAgent_PrivateActionRunner_PreservesEnvFrom(t *testing.T) {
	for _, split := range []string{"false", "true"} {
		t.Run("split="+split, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.privateActionRunner.enabled":      "true",
					"datadog.privateActionRunner.splitEnabled": split,
					"agents.image.tag":                         "7.84.0",
				},
				OverridesJson: map[string]string{
					"datadog.envFrom": `[{"configMapRef":{"name":"par-settings"}}]`,
					"agents.containers.privateActionRunner.envDict": `null`,
					"agents.containers.privateActionRunner.env":     `[{"name":"DD_PRIVATE_ACTION_RUNNER_TASK_CONCURRENCY","value":"3"}]`,
				},
			})
			require.NoError(t, err)
			var daemonset appsv1.DaemonSet
			common.Unmarshal(t, manifest, &daemonset)
			core, ok := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
			require.True(t, ok)
			runner := findPARContainer(daemonset)
			require.NotNil(t, runner)
			source := corev1.EnvFromSource{ConfigMapRef: &corev1.ConfigMapEnvSource{
				LocalObjectReference: corev1.LocalObjectReference{Name: "par-settings"},
			}}
			assert.Contains(t, core.EnvFrom, source)
			assert.Contains(t, runner.EnvFrom, source)
			agentEnv := selectPAREnvVars(core.Env)
			assert.NotContains(t, agentEnv, DDPARSelfEnroll)
			assert.Contains(t, core.Env, corev1.EnvVar{Name: "DD_PRIVATE_ACTION_RUNNER_TASK_CONCURRENCY", Value: "3"})
			if split == "true" {
				assert.Equal(t, "true", agentEnv[DDPAREnabled])
				assert.Equal(t, "true", agentEnv[DDPARSplitEnabled])
			} else {
				assert.NotContains(t, agentEnv, DDPAREnabled)
			}
		})
	}
}

func Test_NodeAgent_PrivateActionRunner_Enabled_SelfEnroll(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml", "templates/private-action-runner-configmap.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":           "datadog-secret",
			"datadog.appKeyExistingSecret":           "datadog-secret",
			"datadog.privateActionRunner.enabled":    "true",
			"datadog.privateActionRunner.selfEnroll": "true",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)

	parContainer := findPARContainer(daemonset)
	require.NotNil(t, parContainer, "PAR container should exist")

	// Verify DD_APP_KEY is injected for self-enrollment
	foundAppKey := false
	for _, envVar := range parContainer.Env {
		if envVar.Name == "DD_APP_KEY" {
			foundAppKey = true
			assert.NotNil(t, envVar.ValueFrom, "DD_APP_KEY should use valueFrom")
			assert.Equal(t, "datadog-secret", envVar.ValueFrom.SecretKeyRef.Name)
			assert.Equal(t, "app-key", envVar.ValueFrom.SecretKeyRef.Key)
		}
	}
	assert.True(t, foundAppKey, "DD_APP_KEY should be present on PAR container")

	// Verify ConfigMap contains self-enroll config (identity stored in local file, not k8s secret)
	assert.Contains(t, manifest, "self_enroll: true")
	assert.NotContains(t, manifest, "identity_use_k8s_secret")
	assert.NotContains(t, manifest, "identity_secret_name")
}

func Test_NodeAgent_PrivateActionRunner_Enabled_WithCredentials(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml", "templates/private-action-runner-configmap.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":           "datadog-secret",
			"datadog.privateActionRunner.enabled":    "true",
			"datadog.privateActionRunner.selfEnroll": "false",
			"datadog.privateActionRunner.urn":        "urn:datadog:private-action-runner:organization:123:runner:abc",
			"datadog.privateActionRunner.privateKey": "test-private-key",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)

	parContainer := findPARContainer(daemonset)
	require.NotNil(t, parContainer, "PAR container should exist")

	// Verify ConfigMap contains manual credentials
	assert.Contains(t, manifest, "self_enroll: false")
	assert.Contains(t, manifest, "urn:datadog:private-action-runner:organization:123:runner:abc")
	assert.Contains(t, manifest, "test-private-key")
}

func Test_NodeAgent_PrivateActionRunner_Enabled_WithExistingSecret(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":                           "datadog-secret",
			"datadog.privateActionRunner.enabled":                    "true",
			"datadog.privateActionRunner.selfEnroll":                 "false",
			"datadog.privateActionRunner.identityFromExistingSecret": "my-par-secret",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)

	parContainer := findPARContainer(daemonset)
	require.NotNil(t, parContainer, "PAR container should exist")

	// Verify URN and private key env vars reference the existing secret
	var urnEnv, privateKeyEnv *corev1.EnvVar
	for i := range parContainer.Env {
		if parContainer.Env[i].Name == DDPARURN {
			urnEnv = &parContainer.Env[i]
		}
		if parContainer.Env[i].Name == DDPARPrivateKey {
			privateKeyEnv = &parContainer.Env[i]
		}
	}

	require.NotNil(t, urnEnv, "URN env var should exist on PAR container")
	require.NotNil(t, privateKeyEnv, "Private key env var should exist on PAR container")

	assert.NotNil(t, urnEnv.ValueFrom, "URN should use valueFrom")
	assert.Equal(t, "my-par-secret", urnEnv.ValueFrom.SecretKeyRef.Name)
	assert.Equal(t, "urn", urnEnv.ValueFrom.SecretKeyRef.Key)

	assert.NotNil(t, privateKeyEnv.ValueFrom, "Private key should use valueFrom")
	assert.Equal(t, "my-par-secret", privateKeyEnv.ValueFrom.SecretKeyRef.Name)
	assert.Equal(t, "private_key", privateKeyEnv.ValueFrom.SecretKeyRef.Key)
}

func Test_NodeAgent_PrivateActionRunner_Enabled_WithActionsAllowlist(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/private-action-runner-configmap.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret": "datadog-secret",
		},
		OverridesJson: map[string]string{
			"datadog.privateActionRunner.enabled":          `true`,
			"datadog.privateActionRunner.selfEnroll":       `true`,
			"datadog.privateActionRunner.actionsAllowlist": `["com.datadoghq.http.request", "com.datadoghq.traceroute"]`,
		},
	})
	require.NoError(t, err)

	// Verify ConfigMap contains the actions allowlist
	assert.Contains(t, manifest, "com.datadoghq.http.request")
	assert.Contains(t, manifest, "com.datadoghq.traceroute")
}

func Test_NodeAgent_PrivateActionRunner_SelfEnroll_WithoutLeaderElection(t *testing.T) {
	// Node agent stores identity in a local file, not a k8s secret, so leader election is not required
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":           "datadog-secret",
			"datadog.appKeyExistingSecret":           "datadog-secret",
			"datadog.privateActionRunner.enabled":    "true",
			"datadog.privateActionRunner.selfEnroll": "true",
			"datadog.leaderElection":                 "false",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)

	parContainer := findPARContainer(daemonset)
	require.NotNil(t, parContainer, "PAR container should exist even without leader election")
}

func Test_NodeAgent_PrivateActionRunner_Validation_ManualModeWithoutCredentials(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":           "datadog-secret",
			"datadog.privateActionRunner.enabled":    "true",
			"datadog.privateActionRunner.selfEnroll": "false",
		},
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "when selfEnroll is disabled, you must provide either")
}

func Test_NodeAgent_PrivateActionRunner_No_RBAC_Created(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/rbac.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.privateActionRunner.enabled": "true",
		},
	})
	require.NoError(t, err)

	// Node agent PAR stores identity in a local file, not a k8s secret — no RBAC needed
	assert.NotContains(t, manifest, "node-private-action-runner")
}

func Test_NodeAgent_PrivateActionRunner_HostMounts(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":           "datadog-secret",
			"datadog.privateActionRunner.enabled":    "true",
			"datadog.privateActionRunner.selfEnroll": "true",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)

	parContainer := findPARContainer(daemonset)
	require.NotNil(t, parContainer, "PAR container should exist")

	mountsByName := map[string]corev1.VolumeMount{}
	for _, m := range parContainer.VolumeMounts {
		mountsByName[m.Name] = m
	}

	procdirMount, ok := mountsByName["procdir"]
	require.True(t, ok, "procdir volume mount should be present")
	assert.Equal(t, "/host/proc", procdirMount.MountPath)
	assert.True(t, procdirMount.ReadOnly)

	osReleaseMount, ok := mountsByName["host-osrelease"]
	require.True(t, ok, "host-osrelease volume mount should be present")
	assert.Equal(t, "/host/etc/os-release", osReleaseMount.MountPath)
	assert.True(t, osReleaseMount.ReadOnly)

	varLogMount, ok := mountsByName["host-varlog"]
	require.True(t, ok, "host-varlog volume mount should be present")
	assert.Equal(t, "/host/var/log", varLogMount.MountPath)
	assert.True(t, varLogMount.ReadOnly)
}

func Test_NodeAgent_PrivateActionRunner_HostVolumes(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":           "datadog-secret",
			"datadog.privateActionRunner.enabled":    "true",
			"datadog.privateActionRunner.selfEnroll": "true",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)

	volumesByName := map[string]corev1.Volume{}
	for _, v := range daemonset.Spec.Template.Spec.Volumes {
		volumesByName[v.Name] = v
	}

	osReleaseVol, ok := volumesByName["host-osrelease"]
	require.True(t, ok, "host-osrelease volume should be declared")
	require.NotNil(t, osReleaseVol.HostPath)
	assert.Equal(t, "/etc/os-release", osReleaseVol.HostPath.Path)

	varLogVol, ok := volumesByName["host-varlog"]
	require.True(t, ok, "host-varlog volume should be declared")
	require.NotNil(t, varLogVol.HostPath)
	assert.Equal(t, "/var/log", varLogVol.HostPath.Path)
}

func Test_NodeAgent_PrivateActionRunner_SecurityContext(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":           "datadog-secret",
			"datadog.privateActionRunner.enabled":    "true",
			"datadog.privateActionRunner.selfEnroll": "true",
		},
	})
	require.NoError(t, err)

	var daemonset appsv1.DaemonSet
	common.Unmarshal(t, manifest, &daemonset)

	parContainer := findPARContainer(daemonset)
	require.NotNil(t, parContainer, "PAR container should exist")
	require.NotNil(t, parContainer.SecurityContext, "PAR container should have a security context")

	require.NotNil(t, parContainer.SecurityContext.ReadOnlyRootFilesystem)
	assert.True(t, *parContainer.SecurityContext.ReadOnlyRootFilesystem)

	require.NotNil(t, parContainer.SecurityContext.Capabilities)
	assert.Contains(t, parContainer.SecurityContext.Capabilities.Add, corev1.Capability("NET_RAW"))
}

func Test_NodeAgent_PrivateActionRunner_NotSupported_OnAutopilot(t *testing.T) {
	// PAR is blocked on GKE Autopilot via NOTES.txt validation — the chart errors before rendering
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":           "datadog-secret",
			"datadog.privateActionRunner.enabled":    "true",
			"datadog.privateActionRunner.selfEnroll": "true",
			"providers.gke.autopilot":                "true",
		},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Private Action Runner is not supported on GKE Autopilot")
}

func Test_PrivateActionRunner_K8sRemediation_RBAC_Created(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-rbac.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":               "true",
			"clusterAgent.privateActionRunner.k8sRemediationEnabled": "true",
		},
	})
	require.NoError(t, err)

	assert.Contains(t, manifest, "kind: ClusterRole")
	assert.Contains(t, manifest, "kind: ClusterRoleBinding")
	assert.Contains(t, manifest, "name: datadog-private-action-runner")
	assert.Contains(t, manifest, `["deployments", "daemonsets", "statefulsets", "replicasets"]`)
	assert.Contains(t, manifest, `["get", "list", "watch"]`)
	assert.Contains(t, manifest, `["patch"]`)
}

func Test_PrivateActionRunner_K8sRemediation_RBAC_Not_Created_When_Disabled(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/cluster-agent-rbac.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"clusterAgent.privateActionRunner.enabled":               "true",
			"clusterAgent.privateActionRunner.k8sRemediationEnabled": "false",
		},
	})
	require.NoError(t, err)

	// The PAR k8s remediation ClusterRole uses inline resource format unique to that block
	assert.NotContains(t, manifest, `["deployments", "daemonsets", "statefulsets", "replicasets"]`)
}
