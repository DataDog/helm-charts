package datadog

import (
	"fmt"
	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
	"testing"
)

// hostPaths permitted in GKE Distributed Cloud (GDC) environments.
// GDC is more restricted than GKE Autopilot: /proc, /sys/fs/cgroup, and most
// system-level paths are not available.
var allowedGDCHostPaths = map[string]interface{}{
	"/var/datadog/logs":   nil,
	"/var/log/pods":       nil,
	"/var/log/containers": nil,
}

func Test_gdcConfigs(t *testing.T) {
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
					"datadog.apiKeyExistingSecret":            "datadog-secret",
					"datadog.appKeyExistingSecret":            "datadog-secret",
					"datadog.logs.enabled":                    "true",
					"agents.image.doNotCheckTag":              "true",
					"datadog.logs.containerCollectAll":        "true",
					"datadog.logs.containerCollectUsingFiles": "true",
					"datadog.logs.autoMultiLineDetection":     "true",
					"providers.gke.gdc":                       "true",
				},
			},
			assertions: verifyDaemonsetGDCConstraints,
		},
		{
			// GDC only runs the core agent container: enabling the OTel Collector renders no otel-agent container, so
			// no K8S_NODE_NAME env var.
			name: "otel collector without K8S_NODE_NAME",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":  "datadog-secret",
					"datadog.appKeyExistingSecret":  "datadog-secret",
					"agents.image.doNotCheckTag":    "true",
					"providers.gke.gdc":             "true",
					"datadog.otelCollector.enabled": "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				verifyDaemonsetGDCConstraints(t, manifest)
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
				for _, container := range ds.Spec.Template.Spec.Containers {
					assert.NotEqual(t, "otel-agent", container.Name, "GDC must not render the otel-agent container")
					for _, envVar := range container.Env {
						assert.NotEqual(t, "K8S_NODE_NAME", envVar.Name, "container %q must not get K8S_NODE_NAME in GDC", container.Name)
					}
				}
			},
		},
		{
			// SBOM collection is off on GDC, so the runtime storage volumes stay
			// out even when the direct scan is requested.
			name: "sbom container image with direct scan",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":                    "datadog-secret",
					"datadog.appKeyExistingSecret":                    "datadog-secret",
					"agents.image.doNotCheckTag":                      "true",
					"providers.gke.gdc":                               "true",
					"datadog.sbom.containerImage.enabled":             "true",
					"datadog.sbom.containerImage.overlayFSDirectScan": "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				verifyDaemonsetGDCConstraints(t, manifest)
				assertNoSBOMStorageVolumes(t, manifest)
			},
		},
		{
			// SBOM collection is off on GDC, so the host root stays out even
			// when host SBOM is requested.
			name: "sbom host",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret": "datadog-secret",
					"datadog.appKeyExistingSecret": "datadog-secret",
					"agents.image.doNotCheckTag":   "true",
					"providers.gke.gdc":            "true",
					"datadog.sbom.host.enabled":    "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				verifyDaemonsetGDCConstraints(t, manifest)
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
					"datadog.apiKeyExistingSecret":  "datadog-secret",
					"datadog.appKeyExistingSecret":  "datadog-secret",
					"agents.image.doNotCheckTag":    "true",
					"providers.gke.gdc":             "true",
					"datadog.gpuMonitoring.enabled": "true",
					"datadog.gpuMonitoring.vendor":  "amd",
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
					"datadog.apiKeyExistingSecret": "datadog-secret",
					"datadog.appKeyExistingSecret": "datadog-secret",
					"agents.image.doNotCheckTag":   "true",
					"providers.gke.gdc":            "true",
					"datadog.discovery.enabled":    "false",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				verifyDaemonsetGDCConstraints(t, manifest)
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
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
					"datadog.apiKeyExistingSecret":           "datadog-secret",
					"providers.gke.gdc":                      "true",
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
					"agents.image.tag":                 "7.88.0",
					"datadog.apiKeyExistingSecret":     "datadog-secret",
					"providers.gke.gdc":                "true",
					"datadog.workloadIdentity.enabled": "true",
					"datadog.workloadIdentity.orgUUID": wifOrgUUID,
				},
			},
			errorContains: "datadog.workloadIdentity is not supported on GKE Autopilot or GDC",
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
					"datadog.apiKeyExistingSecret":                      "datadog-secret",
					"providers.gke.gdc":                                 "true",
					"datadog.privateActionRunner.packetCapture.enabled": "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				verifyDaemonsetGDCConstraints(t, manifest)
				assertNoPacketCaptureOnProvider(t, manifest, common.HelmCommand{
					ReleaseName: "datadog",
					ChartPath:   "../../charts/datadog",
					ShowOnly:    []string{"templates/daemonset.yaml"},
					Values:      []string{"../../charts/datadog/values.yaml"},
					Overrides: map[string]string{
						"agents.image.tag":                                  "7.86.0",
						"datadog.apiKeyExistingSecret":                      "datadog-secret",
						"providers.gke.gdc":                                 "true",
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
					"datadog.apiKeyExistingSecret":                      "datadog-secret",
					"providers.gke.gdc":                                 "true",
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

// verifyDaemonsetGDCConstraints checks that the rendered DaemonSet complies with GDC
// constraints: only 1 container, no forbidden volumes, all hostPaths within the allowed
// set, no hostPorts, and all volumeMounts reference defined volumes.
func verifyDaemonsetGDCConstraints(t *testing.T, manifest string) {
	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)

	assert.Equal(t, 1, len(ds.Spec.Template.Spec.Containers), "GDC only supports the core agent container")

	volumeNames := common.GetVolumeNames(ds)

	for _, volume := range ds.Spec.Template.Spec.Volumes {
		if volume.HostPath != nil {
			_, allowed := allowedGDCHostPaths[volume.HostPath.Path]
			assert.True(t, allowed, fmt.Sprintf("volume %q uses hostPath %q which is not allowed in GDC", volume.Name, volume.HostPath.Path))
		}
	}

	for _, container := range ds.Spec.Template.Spec.Containers {
		for _, port := range container.Ports {
			assert.Equal(t, int32(0), port.HostPort,
				fmt.Sprintf("container %q has hostPort %d which is not allowed in GDC", container.Name, port.HostPort))
		}
		for _, vm := range container.VolumeMounts {
			assert.True(t, common.Contains(vm.Name, volumeNames),
				fmt.Sprintf("container %q has volumeMount %q with no matching volume", container.Name, vm.Name))
		}
	}

	for _, initContainer := range ds.Spec.Template.Spec.InitContainers {
		for _, port := range initContainer.Ports {
			assert.Equal(t, int32(0), port.HostPort,
				fmt.Sprintf("init container %q has hostPort %d which is not allowed in GDC", initContainer.Name, port.HostPort))
		}
		for _, vm := range initContainer.VolumeMounts {
			assert.True(t, common.Contains(vm.Name, volumeNames),
				fmt.Sprintf("init container %q has volumeMount %q with no matching volume", initContainer.Name, vm.Name))
		}
	}
}
