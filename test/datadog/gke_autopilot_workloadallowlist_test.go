package datadog

import (
	"fmt"
	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"testing"

	yaml "gopkg.in/yaml.v3"
)

// Capabilities allowed by the Datadog WorkloadAllowlist (system-probe securityContext).
// Keep in sync with the Datadog WorkloadAllowlist.
var workloadAllowlistAllowedCapabilities = map[corev1.Capability]struct{}{
	"BPF":             {},
	"CHOWN":           {},
	"DAC_READ_SEARCH": {},
	"IPC_LOCK":        {},
	"NET_ADMIN":       {},
	"NET_BROADCAST":   {},
	"NET_RAW":         {},
	"SYS_ADMIN":       {},
	"SYS_PTRACE":      {},
	"SYS_RESOURCE":    {},
}

// hostPaths exempted by the Datadog WorkloadAllowlist.
// Keep in sync with the Datadog WorkloadAllowlist.
var workloadAllowlistExemptedHostPaths = map[string]interface{}{
	// agent / process-agent / trace-agent
	"/var/run/datadog":                  nil,
	"/var/lib/docker/containers":        nil,
	"/var/run/containerd":               nil,
	"/sys/fs/cgroup":                    nil,
	"/var/log/containers":               nil,
	"/proc":                             nil,
	"/etc/passwd":                       nil,
	"/var/autopilot/addon/datadog/logs": nil,
	"/var/log/pods":                     nil,
	"/etc/os-release":                   nil,
	// system-probe
	"/sys/kernel/debug":                                  nil,
	"/var/tmp/datadog-agent/system-probe/build":          nil,
	"/var/tmp/datadog-agent/system-probe/kernel-headers": nil,
	"/var/lib/kubelet/seccomp":                           nil,
	"/":                                                  nil,
	"/lib/modules":                                       nil,
	"/sys/fs/bpf":                                        nil,
	// runtime compilation / package management
	"/etc/apt":         nil,
	"/etc/yum.repos.d": nil,
	"/etc/zypp":        nil,
	"/etc/pki":         nil,
	"/etc/yum/vars":    nil,
	"/etc/dnf/vars":    nil,
	"/etc/rhsm":        nil,
}

// Test_autopilotWorkloadAllowlistConfigs tests GKE Autopilot with WorkloadAllowlist.
// HELM_FORCE_RENDER=true simulates a cluster with WorkloadAllowlist CRDs available
// (GKE >= 1.32.1-gke.1729000). On real clusters the CRDs are detected automatically.
func Test_autopilotWorkloadAllowlistConfigs(t *testing.T) {
	tests := []struct {
		name          string
		command       common.HelmCommand
		errorContains string
		assertions    func(t *testing.T, manifest string)
	}{
		{
			name: "default",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.envDict.HELM_FORCE_RENDER": "true",
					"datadog.apiKeyExistingSecret":      "datadog-secret",
					"datadog.appKeyExistingSecret":      "datadog-secret",
					"providers.gke.autopilot":           "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
				requireContainerNames(t, ds, "agent", "system-probe", "agent-data-plane")
				verifyAutopilotWorkloadAllowlistConstraints(t, manifest)
				assert.Empty(t, agentDiscoveryEnvValues(t, ds), "expected DD_DISCOVERY_ENABLED to be unset when discovery is enabled")
			},
		},
		{
			// SBOM collection is off on Autopilot, so the runtime storage volumes
			// stay out even when the direct scan is requested.
			name: "sbom container image with direct scan",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.envDict.HELM_FORCE_RENDER":               "true",
					"datadog.apiKeyExistingSecret":                    "datadog-secret",
					"datadog.appKeyExistingSecret":                    "datadog-secret",
					"providers.gke.autopilot":                         "true",
					"datadog.sbom.containerImage.enabled":             "true",
					"datadog.sbom.containerImage.overlayFSDirectScan": "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				verifyAutopilotWorkloadAllowlistConstraints(t, manifest)
				assertNoSBOMStorageVolumes(t, manifest)
			},
		},
		{
			// SBOM collection is off on Autopilot, so the host root stays out even
			// when host SBOM is requested.
			name: "sbom host",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.envDict.HELM_FORCE_RENDER": "true",
					"datadog.apiKeyExistingSecret":      "datadog-secret",
					"datadog.appKeyExistingSecret":      "datadog-secret",
					"providers.gke.autopilot":           "true",
					"datadog.sbom.host.enabled":         "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				verifyAutopilotWorkloadAllowlistConstraints(t, manifest)
				assertNoHostRootVolume(t, manifest)
			},
		},
		{
			name: "gpu monitoring with vendor amd",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.envDict.HELM_FORCE_RENDER": "true",
					"datadog.apiKeyExistingSecret":      "datadog-secret",
					"datadog.appKeyExistingSecret":      "datadog-secret",
					"providers.gke.autopilot":           "true",
					"datadog.gpuMonitoring.enabled":     "true",
					"datadog.gpuMonitoring.vendor":      "amd",
					"agents.image.tag":                  "7.86.0",
				},
			},
			// GPU Monitoring already fails these constraints on main (gpu-devices hostPath, MKNOD). vendor is
			// ignored here, so vendor amd keeps the NVIDIA defaults and changes nothing for admission.
			assertions: func(t *testing.T, manifest string) {
				assertGPUVendorIgnored(t, manifest)
			},
		},
		{
			name: "service discovery disabled",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.envDict.HELM_FORCE_RENDER": "true",
					"datadog.apiKeyExistingSecret":      "datadog-secret",
					"datadog.appKeyExistingSecret":      "datadog-secret",
					"providers.gke.autopilot":           "true",
					"datadog.discovery.enabled":         "false",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
				requireContainerNames(t, ds, "agent", "agent-data-plane")
				verifyAutopilotWorkloadAllowlistConstraints(t, manifest)
				assert.Equal(t, []string{"false"}, agentDiscoveryEnvValues(t, ds))
			},
		},
		{
			name: "split private action runner rejected",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"agents.image.tag":                       "7.84.0",
					"datadog.envDict.HELM_FORCE_RENDER":      "true",
					"datadog.apiKeyExistingSecret":           "datadog-secret",
					"providers.gke.autopilot":                "true",
					"datadog.privateActionRunner.enabled":    "true",
					"datadog.privateActionRunner.selfEnroll": "true",
				},
			},
			errorContains: "Private Action Runner is not supported on GKE Autopilot / GDC environments",
		},
		{
			name: "workload identity rejected",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"agents.image.tag":                  "7.88.0",
					"datadog.envDict.HELM_FORCE_RENDER": "true",
					"datadog.apiKeyExistingSecret":      "datadog-secret",
					"providers.gke.autopilot":           "true",
					"datadog.workloadIdentity.enabled":  "true",
					"datadog.workloadIdentity.orgUUID":  wifOrgUUID,
				},
			},
			errorContains: "datadog.workloadIdentity is not supported on GKE Autopilot or GDC",
		},
		{
			name: "with agent-data-plane",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.envDict.HELM_FORCE_RENDER":   "true",
					"datadog.apiKeyExistingSecret":        "datadog-secret",
					"datadog.appKeyExistingSecret":        "datadog-secret",
					"providers.gke.autopilot":             "true",
					"datadog.dataPlane.enabled":           "true",
					"datadog.dataPlane.dogstatsd.enabled": "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
				requireContainerNames(t, ds, "agent", "system-probe", "agent-data-plane")
				verifyAutopilotWorkloadAllowlistConstraints(t, manifest)
			},
		},
		{
			// Exercises system-probe features to catch hostPath and capability violations
			// when npm/usm/enforcement are enabled (e.g. KILL from CWS enforcement).
			name: "with system-probe",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.envDict.HELM_FORCE_RENDER":        "true",
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"providers.gke.autopilot":                  "true",
					"datadog.networkMonitoring.enabled":        "true",
					"datadog.serviceMonitoring.enabled":        "true",
					"datadog.systemProbe.enableTCPQueueLength": "true",
					"datadog.systemProbe.enableOOMKill":        "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
				requireContainerNames(t, ds, "agent", "process-agent", "system-probe", "agent-data-plane")
				verifyAutopilotWorkloadAllowlistConstraints(t, manifest)
			},
		},
		{
			// OTel Collector: the WorkloadAllowlist doesn't permit K8S_NODE_NAME on otel-agent (its env[] patterns only
			// allow DD_*, OTEL_*, and a fixed list of names), so the chart doesn't add it on Autopilot.
			name: "otel collector without K8S_NODE_NAME",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.envDict.HELM_FORCE_RENDER": "true",
					"datadog.apiKeyExistingSecret":      "datadog-secret",
					"datadog.appKeyExistingSecret":      "datadog-secret",
					"providers.gke.autopilot":           "true",
					"datadog.otelCollector.enabled":     "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
				requireContainerNames(t, ds, "agent", "system-probe", "otel-agent", "agent-data-plane")
				verifyAutopilotWorkloadAllowlistConstraints(t, manifest)
				assertOtelAgentWithoutK8sNodeNameEnv(t, ds)
			},
		},
		{
			// Packet capture requested without the runner: nothing is added for it.
			name: "packet capture without private action runner",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"agents.image.tag":                                  "7.86.0",
					"datadog.envDict.HELM_FORCE_RENDER":                 "true",
					"datadog.apiKeyExistingSecret":                      "datadog-secret",
					"providers.gke.autopilot":                           "true",
					"datadog.privateActionRunner.packetCapture.enabled": "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				verifyAutopilotWorkloadAllowlistConstraints(t, manifest)
				assertNoPacketCaptureOnProvider(t, manifest, common.HelmCommand{
					ReleaseName: "datadog",
					ChartPath:   "../../charts/datadog",
					ShowOnly:    []string{"templates/daemonset.yaml"},
					Values:      []string{"../../charts/datadog/values.yaml"},
					Overrides: map[string]string{
						"agents.image.tag":                                  "7.86.0",
						"datadog.envDict.HELM_FORCE_RENDER":                 "true",
						"datadog.apiKeyExistingSecret":                      "datadog-secret",
						"providers.gke.autopilot":                           "true",
						"datadog.privateActionRunner.packetCapture.enabled": "true",
					},
				})
			},
		},
		{
			name: "packet capture with private action runner rejected",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"agents.image.tag":                                  "7.86.0",
					"datadog.envDict.HELM_FORCE_RENDER":                 "true",
					"datadog.apiKeyExistingSecret":                      "datadog-secret",
					"providers.gke.autopilot":                           "true",
					"datadog.privateActionRunner.enabled":               "true",
					"datadog.privateActionRunner.selfEnroll":            "true",
					"datadog.privateActionRunner.packetCapture.enabled": "true",
				},
			},
			errorContains: "Private Action Runner is not supported on GKE Autopilot / GDC environments",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, tt.command)
			if tt.errorContains != "" {
				assert.ErrorContains(t, err, tt.errorContains)
				return
			}
			assert.NoError(t, err, "couldn't render template")
			tt.assertions(t, manifest)
		})
	}
}

// Test_autopilotAllowlistSynchronizerPaths verifies the AllowlistSynchronizer references
// the latest exemption for WorkloadAllowlist-mode GKE Autopilot clusters. Uses
// --api-versions to simulate a GKE cluster that supports WorkloadAllowlist CRDs
// (>= 1.32.1-gke.1729000).
func Test_autopilotAllowlistSynchronizerPaths(t *testing.T) {
	gkeCRDArgs := []string{
		"--api-versions", "auto.gke.io/v1/AllowlistSynchronizer",
		"--api-versions", "auto.gke.io/v1/WorkloadAllowlist",
		"--kube-version", "v1.33.0",
	}

	tests := []struct {
		name      string
		overrides map[string]string
	}{
		{
			name: "without ADP",
			overrides: map[string]string{
				"datadog.apiKeyExistingSecret": "datadog-secret",
				"datadog.appKeyExistingSecret": "datadog-secret",
				"providers.gke.autopilot":      "true",
			},
		},
		{
			name: "with ADP enabled",
			overrides: map[string]string{
				"datadog.apiKeyExistingSecret":        "datadog-secret",
				"datadog.appKeyExistingSecret":        "datadog-secret",
				"providers.gke.autopilot":             "true",
				"datadog.dataPlane.enabled":           "true",
				"datadog.dataPlane.dogstatsd.enabled": "true",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/gke_autopilot_allowlist_synchronizer.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides:   tt.overrides,
				ExtraArgs:   gkeCRDArgs,
			})
			assert.Nil(t, err, "couldn't render template")

			var synchronizer struct {
				Spec struct {
					AllowlistPaths []string `yaml:"allowlistPaths"`
				} `yaml:"spec"`
			}
			assert.NoError(t, yaml.Unmarshal([]byte(manifest), &synchronizer))

			const v105Path = "Datadog/datadog/datadog-datadog-daemonset-exemption-v1.0.5.yaml"
			assert.True(t, common.Contains(v105Path, synchronizer.Spec.AllowlistPaths), "expected v1.0.5 exemption path")
			const v108Path = "Datadog/datadog/datadog-datadog-daemonset-exemption-v1.0.8.yaml"
			assert.True(t, common.Contains(v108Path, synchronizer.Spec.AllowlistPaths), "expected v1.0.8 exemption for host passwd mounts")
		})
	}
}

// requireContainerNames asserts that exactly the expected container names are present.
func requireContainerNames(t *testing.T, ds appsv1.DaemonSet, expected ...string) {
	t.Helper()
	names := make([]string, 0, len(ds.Spec.Template.Spec.Containers))
	for _, c := range ds.Spec.Template.Spec.Containers {
		names = append(names, c.Name)
	}
	for _, name := range expected {
		assert.True(t, common.Contains(name, names),
			fmt.Sprintf("expected container %q to be present, got: %v", name, names))
	}
	assert.Equal(t, len(expected), len(names),
		fmt.Sprintf("unexpected containers present: %v", names))
}

// verifyAutopilotWorkloadAllowlistConstraints checks that the rendered DaemonSet
// complies with the Datadog WorkloadAllowlist: all hostPaths and capabilities are
// within the allowed sets, no forbidden volumes, no hostPorts, and all volumeMounts
// reference defined volumes.
func verifyAutopilotWorkloadAllowlistConstraints(t *testing.T, manifest string) {
	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)

	volumeNames := common.GetVolumeNames(ds)

	for _, volume := range ds.Spec.Template.Spec.Volumes {
		if volume.HostPath != nil {
			_, allowed := workloadAllowlistExemptedHostPaths[volume.HostPath.Path]
			assert.True(t, allowed, fmt.Sprintf("volume %q uses hostPath %q not in the Datadog WorkloadAllowlist", volume.Name, volume.HostPath.Path))
		}
	}

	for _, container := range ds.Spec.Template.Spec.Containers {
		for _, port := range container.Ports {
			assert.Equal(t, int32(0), port.HostPort,
				fmt.Sprintf("container %q has hostPort %d which is not allowed", container.Name, port.HostPort))
		}
		for _, vm := range container.VolumeMounts {
			assert.True(t, common.Contains(vm.Name, volumeNames),
				fmt.Sprintf("container %q has volumeMount %q with no matching volume", container.Name, vm.Name))
		}
		if container.SecurityContext != nil && container.SecurityContext.Capabilities != nil {
			for _, cap := range container.SecurityContext.Capabilities.Add {
				_, allowed := workloadAllowlistAllowedCapabilities[cap]
				assert.True(t, allowed,
					fmt.Sprintf("container %q adds capability %q not in the Datadog WorkloadAllowlist", container.Name, cap))
			}
		}
	}

	for _, initContainer := range ds.Spec.Template.Spec.InitContainers {
		for _, port := range initContainer.Ports {
			assert.Equal(t, int32(0), port.HostPort,
				fmt.Sprintf("init container %q has hostPort %d which is not allowed", initContainer.Name, port.HostPort))
		}
		for _, vm := range initContainer.VolumeMounts {
			assert.True(t, common.Contains(vm.Name, volumeNames),
				fmt.Sprintf("init container %q has volumeMount %q with no matching volume", initContainer.Name, vm.Name))
		}
	}
}

// assertOtelAgentWithoutK8sNodeNameEnv checks that the otel-agent container doesn't get K8S_NODE_NAME, which the GKE
// Autopilot WorkloadAllowlist doesn't permit on otel-agent.
func assertOtelAgentWithoutK8sNodeNameEnv(t *testing.T, ds appsv1.DaemonSet) {
	otelAgentContainer, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "otel-agent")
	if !assert.True(t, ok, "otel-agent container not found") {
		return
	}
	for _, envVar := range otelAgentContainer.Env {
		assert.NotEqual(t, "K8S_NODE_NAME", envVar.Name, "otel-agent must not get K8S_NODE_NAME on GKE Autopilot")
	}
}
