package datadog

import (
	"strconv"
	"strings"
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

func Test_gpuMonitoringEnableEbpfProbes(t *testing.T) {
	tests := []struct {
		name             string
		overrides        map[string]string
		expectKey        bool
		expectEbpfProbes bool
	}{
		{
			name: "privileged mode defaults to disabled eBPF probes",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":        "true",
				"datadog.gpuMonitoring.privilegedMode": "true",
			},
			expectKey:        true,
			expectEbpfProbes: false,
		},
		{
			name: "privileged mode with an explicit opt-in enables eBPF probes",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "true",
				"datadog.gpuMonitoring.privilegedMode":   "true",
				"datadog.gpuMonitoring.enableEbpfProbes": "true",
			},
			expectKey:        true,
			expectEbpfProbes: true,
		},
		{
			name: "non-privileged mode does not render the setting",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "true",
				"datadog.gpuMonitoring.enableEbpfProbes": "true",
			},
			expectKey: false,
		},
		{
			name: "privileged mode without GPU monitoring does not render the setting",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "false",
				"datadog.gpuMonitoring.privilegedMode":   "true",
				"datadog.gpuMonitoring.enableEbpfProbes": "true",
				// system-probe is pulled in by another feature here, so the gpu_monitoring block still renders.
				"datadog.networkMonitoring.enabled": "true",
			},
			expectKey: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest := renderGpuMonitoringManifest(t, tt.overrides)

			daemonset := extractAgentDaemonset(t, manifest)
			agentContainer, hasAgent := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
			require.True(t, hasAgent, "expected the core agent container to be rendered")

			envValue, hasEnv := getEnvValue(agentContainer.Env, "DD_GPU_MONITORING_ENABLE_EBPF_PROBES")
			assert.Equal(t, tt.expectKey, hasEnv, "unexpected DD_GPU_MONITORING_ENABLE_EBPF_PROBES presence")

			systemProbeConfig, hasSystemProbeConfig := extractSystemProbeConfig(t, manifest)
			require.True(t, hasSystemProbeConfig, "expected system-probe config to render")
			gpuConfig, found := nestedMap(systemProbeConfig, "gpu_monitoring")
			require.True(t, found, "expected gpu_monitoring block in system-probe config")
			configValue, hasConfigKey := gpuConfig["enable_ebpf_probes"]
			assert.Equal(t, tt.expectKey, hasConfigKey, "unexpected gpu_monitoring.enable_ebpf_probes presence")

			if !tt.expectKey {
				return
			}

			expected := "false"
			if tt.expectEbpfProbes {
				expected = "true"
			}
			assert.Equal(t, expected, envValue, "unexpected DD_GPU_MONITORING_ENABLE_EBPF_PROBES value")
			assert.Equal(t, tt.expectEbpfProbes, configValue, "unexpected gpu_monitoring.enable_ebpf_probes value")
		})
	}
}

func Test_gpuMonitoringAMD(t *testing.T) {
	tests := []struct {
		name               string
		overrides          map[string]string
		expectAMD          bool
		expectRuntimeClass string
	}{
		{
			name: "vendor amd with the runtime class unset sets the AMD env vars and no runtime class",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled": "true",
				"datadog.gpuMonitoring.vendor":  "amd",
				"agents.image.tag":              "7.86.0",
			},
			expectAMD:          true,
			expectRuntimeClass: "",
		},
		{
			name: "vendor amd with the nvidia runtime class sets the AMD env vars and no runtime class",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "true",
				"datadog.gpuMonitoring.vendor":           "amd",
				"datadog.gpuMonitoring.runtimeClassName": "nvidia",
				"agents.image.tag":                       "7.86.0",
			},
			expectAMD:          true,
			expectRuntimeClass: "",
		},
		{
			// A null runtimeClassName keeps the main behaviour: no RuntimeClass.
			name: "null runtime class without amd sets no runtime class",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "true",
				"datadog.gpuMonitoring.runtimeClassName": "null",
				"agents.image.tag":                       "7.86.0",
			},
			expectRuntimeClass: "",
		},
		{
			name: "vendor amd with an empty runtime class sets the AMD env vars and no runtime class",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "true",
				"datadog.gpuMonitoring.vendor":           "amd",
				"datadog.gpuMonitoring.runtimeClassName": "",
				"agents.image.tag":                       "7.86.0",
			},
			expectAMD:          true,
			expectRuntimeClass: "",
		},
		{
			name: "vendor amd with the amd runtime class sets the AMD env vars and keeps it",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "true",
				"datadog.gpuMonitoring.vendor":           "amd",
				"datadog.gpuMonitoring.runtimeClassName": "amd",
				"agents.image.tag":                       "7.86.0",
			},
			expectAMD:          true,
			expectRuntimeClass: "amd",
		},
		{
			name: "amd runtime class without vendor amd skips the AMD env vars",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "true",
				"datadog.gpuMonitoring.runtimeClassName": "amd",
				"agents.image.tag":                       "7.86.0",
			},
			expectRuntimeClass: "amd",
		},
		{
			name: "vendor nvidia with the amd runtime class skips the AMD env vars",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "true",
				"datadog.gpuMonitoring.vendor":           "nvidia",
				"datadog.gpuMonitoring.runtimeClassName": "amd",
				"agents.image.tag":                       "7.86.0",
			},
			expectRuntimeClass: "amd",
		},
		{
			name: "unknown vendor falls back to nvidia",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled": "true",
				"datadog.gpuMonitoring.vendor":  "amdd",
				"agents.image.tag":              "7.86.0",
			},
			expectRuntimeClass: "nvidia",
		},
		{
			name: "default values on Agent 7.86.0 skip the AMD env vars",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled": "true",
				"agents.image.tag":              "7.86.0",
			},
			expectRuntimeClass: "nvidia",
		},
		{
			name: "empty runtime class without vendor amd sets no runtime class",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":          "true",
				"datadog.gpuMonitoring.runtimeClassName": "",
				"agents.image.tag":                       "7.86.0",
			},
			expectRuntimeClass: "",
		},
		{
			// As in the Operator, the RuntimeClass and the NVIDIA settings follow the vendor; only the AMD check needs 7.86.
			name: "vendor amd on Agent 7.85 sets no runtime class and no AMD env vars",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled": "true",
				"datadog.gpuMonitoring.vendor":  "amd",
				"agents.image.tag":              "7.85.0",
			},
			expectRuntimeClass: "",
		},
		{
			name: "GPU monitoring disabled renders nothing",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled": "false",
				"datadog.gpuMonitoring.vendor":  "amd",
				"agents.image.tag":              "7.86.0",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			daemonset, err := renderGpuMonitoringDaemonset(t, tt.overrides)
			require.NoError(t, err, "couldn't render chart")
			assert.Equal(t, tt.expectRuntimeClass, ptrStringValue(daemonset.Spec.Template.Spec.RuntimeClassName), "unexpected runtimeClassName")

			agentContainer, hasAgent := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
			require.True(t, hasAgent, "expected the core agent container to be rendered")
			assertAMDEnv(t, agentContainer.Env, tt.expectAMD)

			gpuEnabled := tt.overrides["datadog.gpuMonitoring.enabled"] == "true"
			assertNVIDIASettings(t, daemonset, gpuEnabled && tt.overrides["datadog.gpuMonitoring.vendor"] != "amd")
		})
	}
}

func Test_gpuMonitoringAMDVersionGate(t *testing.T) {
	tests := []struct {
		name          string
		imageTag      string
		doNotCheckTag bool
		expectAMD     bool
	}{
		{name: "older stable release", imageTag: "7.85.0"},
		{name: "floating tag resolves to the chart default", imageTag: "latest", expectAMD: true},
		{name: "release candidate", imageTag: "7.86.0-rc.3", expectAMD: true},
		{name: "first supported stable release", imageTag: "7.86.0", expectAMD: true},
		{name: "full image variant", imageTag: "7.86.0-full", expectAMD: true},
		{name: "unchecked custom tag", imageTag: "custom-amd-build", doNotCheckTag: true, expectAMD: true},
		{name: "unchecked older tag", imageTag: "7.85.0", doNotCheckTag: true, expectAMD: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			daemonset, err := renderGpuMonitoringDaemonset(t, map[string]string{
				"datadog.gpuMonitoring.enabled": "true",
				"datadog.gpuMonitoring.vendor":  "amd",
				"agents.image.tag":              tt.imageTag,
				"agents.image.doNotCheckTag":    strconv.FormatBool(tt.doNotCheckTag),
			})
			require.NoError(t, err, "below the version gate the AMD env vars are skipped, not an error")
			assert.Nil(t, daemonset.Spec.Template.Spec.RuntimeClassName, "vendor amd sets no RuntimeClass on any Agent version")
			assertNVIDIASettings(t, daemonset, false)

			agentContainer, hasAgent := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
			require.True(t, hasAgent, "expected the core agent container to be rendered")
			assertAMDEnv(t, agentContainer.Env, tt.expectAMD)
		})
	}
}

func Test_gpuMonitoringAMDUserEnvWins(t *testing.T) {
	// The user's values are strings, as in a values file: --set would turn "false" into a bool.
	userEnvList := `[{"name":"DD_GPU_AMD_ENABLED","value":"false"},{"name":"AMD_VISIBLE_DEVICES","value":"1"}]`
	userEnvDict := `{"DD_GPU_AMD_ENABLED":"false","AMD_VISIBLE_DEVICES":"1"}`
	for _, key := range []string{"datadog.env", "datadog.envDict", "agents.containers.agent.env", "agents.containers.agent.envDict"} {
		t.Run(key, func(t *testing.T) {
			value := userEnvList
			if strings.HasSuffix(key, "envDict") {
				value = userEnvDict
			}
			daemonset, err := renderGpuMonitoringDaemonsetWithJSON(t, map[string]string{
				"datadog.gpuMonitoring.enabled": "true",
				"datadog.gpuMonitoring.vendor":  "amd",
				"agents.image.tag":              "7.86.0",
			}, map[string]string{key: value})
			require.NoError(t, err, "couldn't render chart")

			agentContainer, hasAgent := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
			require.True(t, hasAgent, "expected the core agent container to be rendered")
			assert.Equal(t, []string{"false"}, envValues(agentContainer.Env, "DD_GPU_AMD_ENABLED"))
			assert.Equal(t, []string{"1"}, envValues(agentContainer.Env, "AMD_VISIBLE_DEVICES"))
		})
	}
}

func Test_gpuMonitoringAMDUnsupportedProviders(t *testing.T) {
	for _, provider := range []string{"providers.gke.autopilot", "providers.gke.gdc"} {
		t.Run(provider, func(t *testing.T) {
			daemonset, err := renderGpuMonitoringDaemonset(t, map[string]string{
				"datadog.gpuMonitoring.enabled": "true",
				"datadog.gpuMonitoring.vendor":  "amd",
				"agents.image.tag":              "7.86.0",
				provider:                        "true",
			})
			require.NoError(t, err, "GKE Autopilot and GDC skip the AMD env vars, not an error")
			assert.Equal(t, "nvidia", ptrStringValue(daemonset.Spec.Template.Spec.RuntimeClassName), "vendor amd is ignored, so the nvidia default is kept")
			// These providers never mount gpu-devices, so only the NVIDIA env vars show that vendor amd was ignored.
			agentContainer, hasAgent := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
			require.True(t, hasAgent, "expected the core agent container to be rendered")
			for _, name := range []string{"NVIDIA_VISIBLE_DEVICES", "DD_ENABLE_NVML_DETECTION"} {
				_, found := getEnvValue(agentContainer.Env, name)
				assert.True(t, found, "expected %s", name)
			}
			assertAMDEnv(t, agentContainer.Env, false)
		})
	}
}

// assertNVIDIASettings checks the settings only NVIDIA nodes get: NVIDIA_VISIBLE_DEVICES, NVML detection, the
// NVIDIA device list mount and CAP_MKNOD on the core agent.
func assertNVIDIASettings(t *testing.T, daemonset appsv1.DaemonSet, expectNVIDIA bool) {
	t.Helper()
	agentContainer, hasAgent := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
	require.True(t, hasAgent, "expected the core agent container to be rendered")
	for _, name := range []string{"NVIDIA_VISIBLE_DEVICES", "DD_ENABLE_NVML_DETECTION"} {
		_, found := getEnvValue(agentContainer.Env, name)
		assert.Equal(t, expectNVIDIA, found, "unexpected %s presence", name)
	}
	hasDevicesMount := false
	for _, mount := range agentContainer.VolumeMounts {
		if mount.Name == "gpu-devices" {
			hasDevicesMount = true
		}
	}
	assert.Equal(t, expectNVIDIA, hasDevicesMount, "unexpected gpu-devices mount")
	hasMknod := false
	if sc := agentContainer.SecurityContext; sc != nil && sc.Capabilities != nil {
		for _, c := range sc.Capabilities.Add {
			if c == "MKNOD" {
				hasMknod = true
			}
		}
	}
	assert.Equal(t, expectNVIDIA, hasMknod, "unexpected MKNOD capability")
}

// With privilegedMode and GKE COS, the NVIDIA-only settings also reach system-probe and the pod volumes.
func Test_gpuMonitoringAMDPrivilegedCOS(t *testing.T) {
	for _, vendor := range []string{"nvidia", "amd"} {
		t.Run(vendor, func(t *testing.T) {
			daemonset, err := renderGpuMonitoringDaemonset(t, map[string]string{
				"datadog.gpuMonitoring.enabled":        "true",
				"datadog.gpuMonitoring.privilegedMode": "true",
				"datadog.gpuMonitoring.vendor":         vendor,
				"providers.gke.cos":                    "true",
				"agents.image.tag":                     "7.86.0",
			})
			require.NoError(t, err, "couldn't render chart")
			expectNVIDIA := vendor == "nvidia"

			systemProbe, hasSystemProbe := getContainer(t, daemonset.Spec.Template.Spec.Containers, "system-probe")
			require.True(t, hasSystemProbe, "expected the system-probe container to be rendered")
			_, hasEnv := getEnvValue(systemProbe.Env, "NVIDIA_VISIBLE_DEVICES")
			assert.Equal(t, expectNVIDIA, hasEnv, "unexpected system-probe NVIDIA_VISIBLE_DEVICES presence")
			assert.Equal(t, expectNVIDIA, hasCapability(systemProbe, "MKNOD"), "unexpected system-probe MKNOD capability")

			for _, c := range []corev1.Container{systemProbe, mustContainer(t, daemonset, "agent")} {
				for _, name := range []string{"gpu-devices", "gke-nvidia-driver-lib64"} {
					assert.Equal(t, expectNVIDIA, hasVolumeMount(c, name), "unexpected %s mount in %s", name, c.Name)
				}
			}
			for _, name := range []string{"gpu-devices", "gke-nvidia-driver-lib64"} {
				found := false
				for _, v := range daemonset.Spec.Template.Spec.Volumes {
					if v.Name == name {
						found = true
					}
				}
				assert.Equal(t, expectNVIDIA, found, "unexpected %s volume", name)
			}
		})
	}
}

// assertGPUVendorIgnored checks that a GKE Autopilot or GDC manifest with vendor amd keeps the NVIDIA defaults.
func assertGPUVendorIgnored(t *testing.T, manifest string) {
	t.Helper()
	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)
	assert.Equal(t, "nvidia", ptrStringValue(ds.Spec.Template.Spec.RuntimeClassName), "vendor amd is ignored, so the nvidia default is kept")
	agentContainer := mustContainer(t, ds, "agent")
	_, found := getEnvValue(agentContainer.Env, "NVIDIA_VISIBLE_DEVICES")
	assert.True(t, found, "expected NVIDIA_VISIBLE_DEVICES")
	assertAMDEnv(t, agentContainer.Env, false)
}

func mustContainer(t *testing.T, daemonset appsv1.DaemonSet, name string) corev1.Container {
	t.Helper()
	c, ok := getContainer(t, daemonset.Spec.Template.Spec.Containers, name)
	require.True(t, ok, "expected the %s container to be rendered", name)
	return c
}

func hasVolumeMount(c corev1.Container, name string) bool {
	for _, m := range c.VolumeMounts {
		if m.Name == name {
			return true
		}
	}
	return false
}

func hasCapability(c corev1.Container, capability corev1.Capability) bool {
	if c.SecurityContext == nil || c.SecurityContext.Capabilities == nil {
		return false
	}
	for _, added := range c.SecurityContext.Capabilities.Add {
		if added == capability {
			return true
		}
	}
	return false
}

func assertAMDEnv(t *testing.T, envs []corev1.EnvVar, expectAMD bool) {
	t.Helper()
	if expectAMD {
		assert.Equal(t, []string{"true"}, envValues(envs, "DD_GPU_AMD_ENABLED"))
		assert.Equal(t, []string{"all"}, envValues(envs, "AMD_VISIBLE_DEVICES"))
		return
	}
	assert.Empty(t, envValues(envs, "DD_GPU_AMD_ENABLED"), "unexpected DD_GPU_AMD_ENABLED")
	assert.Empty(t, envValues(envs, "AMD_VISIBLE_DEVICES"), "unexpected AMD_VISIBLE_DEVICES")
}

// envValues returns the value of every env entry named name, to catch duplicates.
func envValues(envs []corev1.EnvVar, name string) []string {
	var values []string
	for _, env := range envs {
		if env.Name == name {
			values = append(values, env.Value)
		}
	}
	return values
}

// renderGpuMonitoringDaemonset decodes the agent DaemonSet with the Kubernetes field names, unlike extractAgentDaemonset.
func renderGpuMonitoringDaemonset(t *testing.T, overrides map[string]string) (appsv1.DaemonSet, error) {
	t.Helper()
	return renderGpuMonitoringDaemonsetWithJSON(t, overrides, nil)
}

func renderGpuMonitoringDaemonsetWithJSON(t *testing.T, overrides, jsonOverrides map[string]string) (appsv1.DaemonSet, error) {
	t.Helper()

	merged := map[string]string{
		"datadog.apiKeyExistingSecret": "datadog-secret",
		"datadog.appKeyExistingSecret": "datadog-secret",
	}
	for key, value := range overrides {
		merged[key] = value
	}

	var daemonset appsv1.DaemonSet
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName:   "datadog",
		ChartPath:     "../../charts/datadog",
		ShowOnly:      []string{"templates/daemonset.yaml"},
		Values:        []string{"../../charts/datadog/values.yaml"},
		Overrides:     merged,
		OverridesJson: jsonOverrides,
	})
	if err != nil {
		return daemonset, err
	}
	common.Unmarshal(t, manifest, &daemonset)
	return daemonset, nil
}

func ptrStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func renderGpuMonitoringManifest(t *testing.T, overrides map[string]string) string {
	t.Helper()

	merged := map[string]string{
		"datadog.apiKeyExistingSecret": "datadog-secret",
		"datadog.appKeyExistingSecret": "datadog-secret",
	}
	for key, value := range overrides {
		merged[key] = value
	}

	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides:   merged,
	})
	require.NoError(t, err, "couldn't render chart")
	return manifest
}

func getEnvValue(envs []corev1.EnvVar, name string) (string, bool) {
	for _, env := range envs {
		if env.Name == name {
			return env.Value, true
		}
	}
	return "", false
}
