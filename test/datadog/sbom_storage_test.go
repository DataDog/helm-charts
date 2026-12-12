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

// TestSBOMContainerImageStorage checks the container runtime storage volumes
// and mounts, the direct scan variable and SYS_ADMIN for each combination of
// uncompressedLayersSupport and overlayFSDirectScan.
func TestSBOMContainerImageStorage(t *testing.T) {
	for _, tc := range []struct {
		uncompressed, overlay         bool
		storage, directScan, sysAdmin bool
	}{
		{uncompressed: true, storage: true, sysAdmin: true},
		{uncompressed: true, overlay: true, storage: true, directScan: true},
		{overlay: true, storage: true, directScan: true},
		{},
	} {
		t.Run(fmt.Sprintf("uncompressedLayersSupport=%t,overlayFSDirectScan=%t", tc.uncompressed, tc.overlay), func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"agents.image.tag":                                      "7.87.0",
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

			_, directScan := getEnvVarMap(agent.Env)["DD_SBOM_CONTAINER_IMAGE_OVERLAYFS_DIRECT_SCAN"]
			assert.Equal(t, tc.directScan, directScan)
			var sysAdmin bool
			if agent.SecurityContext != nil && agent.SecurityContext.Capabilities != nil {
				sysAdmin = slices.Contains(agent.SecurityContext.Capabilities.Add, corev1.Capability("SYS_ADMIN"))
			}
			assert.Equal(t, tc.sysAdmin, sysAdmin)
		})
	}
}

// TestSBOMContainerImageAppArmor checks that the agent container runs
// unconfined for the mount scan of Agents before 7.87.0 and custom images,
// and under the default profile for the in-place scan of later Agents.
func TestSBOMContainerImageAppArmor(t *testing.T) {
	for _, tc := range []struct {
		name          string
		tag           string
		doNotCheckTag bool
		overlay       bool
		unconfined    bool
	}{
		{name: "7.86", tag: "7.86.1", unconfined: true},
		{name: "7.86 overlayFS direct scan", tag: "7.86.1", overlay: true, unconfined: true},
		{name: "7.87", tag: "7.87.0"},
		{name: "custom image", tag: "custom", doNotCheckTag: true, unconfined: true},
	} {
		for _, kubeVersion := range []string{"1.29.8", "1.30.4"} {
			t.Run(tc.name+" on "+kubeVersion, func(t *testing.T) {
				overrides := map[string]string{
					"agents.image.tag":                                tc.tag,
					"datadog.apiKeyExistingSecret":                    "datadog-secret",
					"datadog.sbom.containerImage.enabled":             "true",
					"datadog.sbom.containerImage.overlayFSDirectScan": strconv.FormatBool(tc.overlay),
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

				var unconfined bool
				if strings.HasPrefix(kubeVersion, "1.29") {
					unconfined = ds.Spec.Template.Annotations["container.apparmor.security.beta.kubernetes.io/agent"] == "unconfined"
				} else if agent.SecurityContext != nil && agent.SecurityContext.AppArmorProfile != nil {
					unconfined = agent.SecurityContext.AppArmorProfile.Type == corev1.AppArmorProfileTypeUnconfined
				}
				assert.Equal(t, tc.unconfined, unconfined)
			})
		}
	}
}
