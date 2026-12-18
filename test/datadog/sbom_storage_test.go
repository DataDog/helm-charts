package datadog

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/DataDog/helm-charts/test/common"
)

var sbomStorageVolumes = []string{"host-containerd-dir", "host-docker-dir", "host-crio-dir"}

// assertNoSBOMStorageVolumes checks that the DaemonSet in manifest carries none
// of the container runtime storage volumes.
func assertNoSBOMStorageVolumes(t *testing.T, manifest string) {
	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)
	for _, v := range ds.Spec.Template.Spec.Volumes {
		assert.NotContains(t, sbomStorageVolumes, v.Name)
	}
}

// TestSBOMContainerImageStorage checks the container runtime storage volumes
// and mounts, the scan variables and SYS_ADMIN for each combination of
// uncompressedLayersSupport and overlayFSDirectScan, on Agents before and from
// 7.87.0.
func TestSBOMContainerImageStorage(t *testing.T) {
	for _, tc := range []struct {
		uncompressed, overlay         bool
		storage, directScan, sysAdmin bool
		useMount                      bool // before Agent 7.87.0
	}{
		{uncompressed: true, storage: true, sysAdmin: true, useMount: true},
		{uncompressed: true, overlay: true, storage: true, directScan: true},
		{overlay: true, storage: true, directScan: true},
		{},
	} {
		for _, tag := range []string{"7.86.1", "7.87.0"} {
			t.Run(fmt.Sprintf("%s,uncompressedLayersSupport=%t,overlayFSDirectScan=%t", tag, tc.uncompressed, tc.overlay), func(t *testing.T) {
				manifest, err := common.RenderChart(t, common.HelmCommand{
					ReleaseName: "datadog",
					ChartPath:   "../../charts/datadog",
					ShowOnly:    []string{"templates/daemonset.yaml"},
					Values:      []string{"../../charts/datadog/values.yaml"},
					Overrides: map[string]string{
						"agents.image.tag":                                      tag,
						"datadog.apiKeyExistingSecret":                          "datadog-secret",
						"datadog.sbom.containerImage.enabled":                   "true",
						"datadog.sbom.containerImage.uncompressedLayersSupport": strconv.FormatBool(tc.uncompressed),
						"datadog.sbom.containerImage.overlayFSDirectScan":       strconv.FormatBool(tc.overlay),
					},
				})
				require.NoError(t, err)
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
				agent, found := getContainer(t, ds.Spec.Template.Spec.Containers, "agent")
				require.True(t, found)

				var volumes, mounts []string
				for _, v := range ds.Spec.Template.Spec.Volumes {
					if slices.Contains(sbomStorageVolumes, v.Name) {
						volumes = append(volumes, v.Name)
					}
				}
				for _, m := range agent.VolumeMounts {
					if slices.Contains(sbomStorageVolumes, m.Name) {
						assert.True(t, m.ReadOnly, m.Name)
						mounts = append(mounts, m.Name)
					}
				}
				if tc.storage {
					assert.ElementsMatch(t, sbomStorageVolumes, volumes)
					assert.ElementsMatch(t, sbomStorageVolumes, mounts)
				} else {
					assert.Empty(t, volumes)
					assert.Empty(t, mounts)
				}

				env := getEnvVarMap(agent.Env)
				_, directScan := env["DD_SBOM_CONTAINER_IMAGE_OVERLAYFS_DIRECT_SCAN"]
				assert.Equal(t, tc.directScan, directScan)
				_, useMount := env["DD_SBOM_CONTAINER_IMAGE_USE_MOUNT"]
				assert.Equal(t, tc.useMount && tag == "7.86.1", useMount)
				var sysAdmin bool
				if agent.SecurityContext != nil && agent.SecurityContext.Capabilities != nil {
					sysAdmin = slices.Contains(agent.SecurityContext.Capabilities.Add, corev1.Capability("SYS_ADMIN"))
				}
				assert.Equal(t, tc.sysAdmin, sysAdmin)
			})
		}
	}
}

// TestSBOMContainerImageAppArmor checks that the agent container runs
// unconfined for the mount scan alone, which Agents before 7.87.0 and custom
// images run with uncompressedLayersSupport and without overlayFSDirectScan.
// It checks the annotation before Kubernetes 1.30 and the securityContext
// field from 1.30.
func TestSBOMContainerImageAppArmor(t *testing.T) {
	for _, tc := range []struct {
		name          string
		tag           string
		doNotCheckTag bool
		uncompressed  bool
		overlay       bool
		unconfined    bool
	}{
		{name: "7.86", tag: "7.86.1", uncompressed: true, unconfined: true},
		{name: "7.86 overlayFS direct scan", tag: "7.86.1", uncompressed: true, overlay: true},
		{name: "7.86 without uncompressed layers", tag: "7.86.1"},
		{name: "7.87", tag: "7.87.0", uncompressed: true},
		{name: "custom image", tag: "custom", doNotCheckTag: true, uncompressed: true, unconfined: true},
	} {
		for _, kubeVersion := range []string{"1.29.8", "1.30.4"} {
			t.Run(tc.name+" on "+kubeVersion, func(t *testing.T) {
				overrides := map[string]string{
					"agents.image.tag":                                      tc.tag,
					"datadog.apiKeyExistingSecret":                          "datadog-secret",
					"datadog.sbom.containerImage.enabled":                   "true",
					"datadog.sbom.containerImage.uncompressedLayersSupport": strconv.FormatBool(tc.uncompressed),
					"datadog.sbom.containerImage.overlayFSDirectScan":       strconv.FormatBool(tc.overlay),
				}
				if tc.doNotCheckTag {
					overrides["agents.image.doNotCheckTag"] = "true"
				}
				manifest, err := common.RenderChart(t, common.HelmCommand{
					ReleaseName: "datadog",
					ChartPath:   "../../charts/datadog",
					ShowOnly:    []string{"templates/daemonset.yaml"},
					Values:      []string{"../../charts/datadog/values.yaml"},
					Overrides:   overrides,
					ExtraArgs:   []string{"--kube-version=" + kubeVersion},
				})
				require.NoError(t, err)
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
				agent, found := getContainer(t, ds.Spec.Template.Spec.Containers, "agent")
				require.True(t, found)

				annotation := ds.Spec.Template.Annotations["container.apparmor.security.beta.kubernetes.io/agent"] == "unconfined"
				var field bool
				if agent.SecurityContext != nil && agent.SecurityContext.AppArmorProfile != nil {
					field = agent.SecurityContext.AppArmorProfile.Type == corev1.AppArmorProfileTypeUnconfined
				}
				if strings.HasPrefix(kubeVersion, "1.29") {
					assert.Equal(t, tc.unconfined, annotation, "annotation")
					assert.False(t, field, "securityContext.appArmorProfile")
				} else {
					assert.Equal(t, tc.unconfined, field, "securityContext.appArmorProfile")
					assert.False(t, annotation, "annotation")
				}
			})
		}
	}
}
