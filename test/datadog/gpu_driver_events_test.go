package datadog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

// defaultSystemProbeCapabilities mirrors agents.containers.systemProbe.securityContext.capabilities.add in values.yaml.
var defaultSystemProbeCapabilities = []corev1.Capability{"SYS_ADMIN", "SYS_RESOURCE", "SYS_PTRACE", "NET_ADMIN", "NET_BROADCAST", "NET_RAW", "IPC_LOCK", "CHOWN", "DAC_READ_SEARCH"}

func Test_gpuMonitoringDriverEvents(t *testing.T) {
	privileged := map[string]string{
		"datadog.gpuMonitoring.enabled":        "true",
		"datadog.gpuMonitoring.privilegedMode": "true",
	}
	with := func(extra map[string]string) map[string]string {
		merged := map[string]string{}
		for k, v := range privileged {
			merged[k] = v
		}
		for k, v := range extra {
			merged[k] = v
		}
		return merged
	}
	enabled := map[string]string{"datadog.gpuMonitoring.driverEvents.enabled": "true"}

	tests := []struct {
		name      string
		overrides map[string]string
		expect    bool
	}{
		{name: "disabled by default", overrides: privileged, expect: false},
		{name: "enabled in privileged mode", overrides: with(enabled), expect: true},
		{
			name: "ignored without privileged mode",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":              "true",
				"datadog.gpuMonitoring.driverEvents.enabled": "true",
				// system-probe is pulled in by another feature here.
				"datadog.networkMonitoring.enabled": "true",
			},
			expect: false,
		},
		{
			name: "ignored without GPU monitoring",
			overrides: map[string]string{
				"datadog.gpuMonitoring.privilegedMode":       "true",
				"datadog.gpuMonitoring.driverEvents.enabled": "true",
				"datadog.networkMonitoring.enabled":          "true",
			},
			expect: false,
		},
		{
			name: "ignored with vendor amd",
			overrides: with(map[string]string{
				"datadog.gpuMonitoring.driverEvents.enabled": "true",
				"datadog.gpuMonitoring.vendor":               "amd",
				"agents.image.tag":                           "7.86.0",
			}),
			expect: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			daemonset, err := renderGpuMonitoringDaemonset(t, tt.overrides)
			require.NoError(t, err)
			assertDriverEvents(t, daemonset, tt.expect)

			systemProbe := mustContainer(t, daemonset, "system-probe")
			require.NotNil(t, systemProbe.SecurityContext)
			require.NotNil(t, systemProbe.SecurityContext.Capabilities)
			for _, capability := range defaultSystemProbeCapabilities {
				assert.Contains(t, systemProbe.SecurityContext.Capabilities.Add, capability, "the default capabilities are kept")
			}
		})
	}
}

// MKNOD comes from privileged GPU monitoring on NVIDIA nodes.
func Test_gpuMonitoringDriverEventsCustomSecurityContext(t *testing.T) {
	tests := []struct {
		name         string
		capabilities string
		expected     []corev1.Capability
	}{
		{
			name:         "SYSLOG is appended to custom capabilities",
			capabilities: `["BPF","SYS_ADMIN"]`,
			expected:     []corev1.Capability{"BPF", "SYS_ADMIN", "MKNOD", "SYSLOG"},
		},
		{
			name:         "SYSLOG is not duplicated",
			capabilities: `["SYSLOG","SYS_ADMIN"]`,
			expected:     []corev1.Capability{"SYSLOG", "SYS_ADMIN", "MKNOD"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			daemonset, err := renderGpuMonitoringDaemonsetWithJSON(t, map[string]string{
				"datadog.gpuMonitoring.enabled":              "true",
				"datadog.gpuMonitoring.privilegedMode":       "true",
				"datadog.gpuMonitoring.driverEvents.enabled": "true",
			}, map[string]string{
				"agents.containers.systemProbe.securityContext": `{"privileged":false,"capabilities":{"add":` + tt.capabilities + `}}`,
			})
			require.NoError(t, err)
			systemProbe := mustContainer(t, daemonset, "system-probe")
			require.NotNil(t, systemProbe.SecurityContext)
			require.NotNil(t, systemProbe.SecurityContext.Capabilities)
			assert.Equal(t, tt.expected, systemProbe.SecurityContext.Capabilities.Add)
		})
	}
}

func assertDriverEvents(t *testing.T, daemonset appsv1.DaemonSet, expect bool) {
	t.Helper()
	agent := mustContainer(t, daemonset, "agent")
	systemProbe := mustContainer(t, daemonset, "system-probe")

	for _, c := range []corev1.Container{agent, systemProbe} {
		values := envValues(c.Env, "DD_GPU_MONITORING_DRIVER_EVENTS_ENABLED")
		if expect {
			assert.Equal(t, []string{"true"}, values, "expected DD_GPU_MONITORING_DRIVER_EVENTS_ENABLED on %s", c.Name)
		} else {
			assert.Empty(t, values, "unexpected DD_GPU_MONITORING_DRIVER_EVENTS_ENABLED on %s", c.Name)
		}
	}

	assert.Equal(t, expect, hasCapability(systemProbe, "SYSLOG"), "unexpected SYSLOG capability on system-probe")
	assert.False(t, hasCapability(agent, "SYSLOG"), "the agent container never gets SYSLOG")
	assert.False(t, hasVolumeMount(agent, "host-kmsg"), "the agent container never mounts /dev/kmsg")

	var mount *corev1.VolumeMount
	for i := range systemProbe.VolumeMounts {
		if systemProbe.VolumeMounts[i].Name == "host-kmsg" {
			mount = &systemProbe.VolumeMounts[i]
		}
	}
	var volume *corev1.Volume
	for i := range daemonset.Spec.Template.Spec.Volumes {
		if daemonset.Spec.Template.Spec.Volumes[i].Name == "host-kmsg" {
			volume = &daemonset.Spec.Template.Spec.Volumes[i]
		}
	}
	if !expect {
		assert.Nil(t, mount, "unexpected kmsg mount")
		assert.Nil(t, volume, "unexpected kmsg volume")
		return
	}
	require.NotNil(t, mount, "expected the kmsg mount on system-probe")
	assert.Equal(t, "/dev/kmsg", mount.MountPath)
	assert.True(t, mount.ReadOnly, "/dev/kmsg must be mounted read-only")
	require.NotNil(t, volume, "expected the kmsg volume")
	require.NotNil(t, volume.HostPath)
	assert.Equal(t, "/dev/kmsg", volume.HostPath.Path)
	require.NotNil(t, volume.HostPath.Type)
	assert.Equal(t, corev1.HostPathCharDev, *volume.HostPath.Type)
}
