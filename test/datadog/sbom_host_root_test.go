package datadog

import (
	"path"
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

// TestSBOMHostRoot renders the Agent with host SBOM, which scans the host
// root mounted at /host/root, and checks the volume, the mount and HOST_ROOT.
func TestSBOMHostRoot(t *testing.T) {
	for _, tc := range []struct {
		name          string
		overrides     map[string]string
		jsonValues    map[string]string
		extraArgs     []string
		wantHostRoot  bool // HOST_ROOT=/host/root
		wantMount     bool // one hostroot volume on the host's / and the chart's mount of it in the agent container
		wantProp      corev1.MountPropagationMode
		wantRecursive bool
		wantNVML      bool // DD_GPU_NVML_LIB_PATH names the GKE COS driver mount
		wantNVMLPath  string
	}{
		{name: "defaults", wantHostRoot: true, wantMount: true, wantProp: corev1.MountPropagationNone, wantRecursive: true},
		{name: "Kubernetes 1.30", extraArgs: []string{"--kube-version", "1.30.0"}, wantHostRoot: true, wantMount: true, wantProp: corev1.MountPropagationNone},
		{
			name:         "Kubernetes 1.33 on EKS",
			extraArgs:    []string{"--kube-version", "v1.33.5-eks-3cfe0ce"},
			wantHostRoot: true,
			wantMount:    true,
			wantProp:     corev1.MountPropagationNone,
		},
		{
			name:          "Kubernetes 1.34 on EKS",
			extraArgs:     []string{"--kube-version", "v1.34.1-eks-3cfe0ce"},
			wantHostRoot:  true,
			wantMount:     true,
			wantProp:      corev1.MountPropagationNone,
			wantRecursive: true,
		},
		{
			name:          "propagation unset",
			jsonValues:    map[string]string{"datadog.hostVolumeMountPropagation": `null`},
			wantHostRoot:  true,
			wantMount:     true,
			wantRecursive: true,
		},
		{
			name:         "HostToContainer propagation",
			overrides:    map[string]string{"datadog.hostVolumeMountPropagation": "HostToContainer"},
			wantHostRoot: true,
			wantMount:    true,
			wantProp:     corev1.MountPropagationHostToContainer,
		},
		{
			name:          "hostroot volume in the values",
			jsonValues:    map[string]string{"agents.volumes": `[{"name":"hostroot","hostPath":{"path":"/"}}]`},
			wantHostRoot:  true,
			wantMount:     true,
			wantProp:      corev1.MountPropagationNone,
			wantRecursive: true,
		},
		{
			name: "host root mounted by the values",
			jsonValues: map[string]string{
				"agents.volumes":      `[{"name":"myroot","hostPath":{"path":"/"}}]`,
				"agents.volumeMounts": `[{"name":"myroot","mountPath":"/host/root/","readOnly":true}]`,
			},
			wantHostRoot: true,
		},
		{
			name: "a directory under the host root mounted by the values",
			jsonValues: map[string]string{
				"agents.volumes":      `[{"name":"myetc","hostPath":{"path":"/etc"}}]`,
				"agents.volumeMounts": `[{"name":"myetc","mountPath":"/host/root/etc","readOnly":true}]`,
			},
			wantHostRoot:  true,
			wantMount:     true,
			wantProp:      corev1.MountPropagationNone,
			wantRecursive: true,
		},
		{
			name:          "GKE COS with GPU monitoring",
			overrides:     map[string]string{"providers.gke.cos": "true", "datadog.gpuMonitoring.enabled": "true"},
			wantHostRoot:  true,
			wantMount:     true,
			wantProp:      corev1.MountPropagationNone,
			wantRecursive: true,
			wantNVML:      true,
		},
		{
			name:          "GKE COS with GPU monitoring and an NVML path in datadog.env",
			overrides:     map[string]string{"providers.gke.cos": "true", "datadog.gpuMonitoring.enabled": "true"},
			jsonValues:    map[string]string{"datadog.env": `[{"name":"DD_GPU_NVML_LIB_PATH","value":"/opt/libnvidia-ml.so.1"}]`},
			wantHostRoot:  true,
			wantMount:     true,
			wantProp:      corev1.MountPropagationNone,
			wantRecursive: true,
			wantNVMLPath:  "/opt/libnvidia-ml.so.1",
		},
		{
			name:          "GPU monitoring outside GKE COS",
			overrides:     map[string]string{"datadog.gpuMonitoring.enabled": "true"},
			wantHostRoot:  true,
			wantMount:     true,
			wantProp:      corev1.MountPropagationNone,
			wantRecursive: true,
		},
		{
			name: "the host root under another name and path in the values",
			jsonValues: map[string]string{
				"agents.volumes":      `[{"name":"rootfs","hostPath":{"path":"/"}}]`,
				"agents.volumeMounts": `[{"name":"rootfs","mountPath":"/rootfs","readOnly":true}]`,
			},
			wantHostRoot:  true,
			wantMount:     true,
			wantProp:      corev1.MountPropagationNone,
			wantRecursive: true,
		},
		{name: "GKE Autopilot", overrides: map[string]string{"providers.gke.autopilot": "true"}},
		{name: "GKE GDC", overrides: map[string]string{"providers.gke.gdc": "true"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret": "datadog-secret",
				"datadog.sbom.host.enabled":    "true",
			}
			for k, v := range tc.overrides {
				overrides[k] = v
			}
			args := tc.extraArgs
			if args == nil {
				args = []string{"--kube-version", "1.34.0"}
			}
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName:   "datadog",
				ChartPath:     "../../charts/datadog",
				ShowOnly:      []string{"templates/daemonset.yaml"},
				Overrides:     overrides,
				OverridesJson: tc.jsonValues,
				ExtraArgs:     args,
			})
			require.NoError(t, err)
			var ds appsv1.DaemonSet
			common.Unmarshal(t, manifest, &ds)

			var volumes []corev1.Volume
			for _, v := range ds.Spec.Template.Spec.Volumes {
				if v.Name == "hostroot" {
					volumes = append(volumes, v)
				}
			}
			agent, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent")
			require.True(t, ok)
			hostRoot, set := lastEnvValue(agent.Env, "HOST_ROOT")
			if tc.wantHostRoot {
				assert.Equal(t, "/host/root", hostRoot)
				if tc.wantMount {
					require.Len(t, volumes, 1, "hostroot volumes")
					require.NotNil(t, volumes[0].HostPath)
					assert.Equal(t, "/", volumes[0].HostPath.Path)
				} else {
					assert.Empty(t, volumes, "hostroot volumes")
				}
			} else {
				assert.False(t, set, "HOST_ROOT set")
				assert.Empty(t, volumes, "hostroot volumes")
			}

			var mounts []corev1.VolumeMount
			driverDir := ""
			for _, m := range agent.VolumeMounts {
				switch m.Name {
				case "hostroot":
					mounts = append(mounts, m)
				case "gke-nvidia-driver-lib64":
					driverDir = m.MountPath
				}
				assert.NotContains(t, []string{"/host/var/lib/apk", "/host/var/lib/dpkg", "/host/var/lib/rpm"}, m.MountPath)
			}
			if tc.wantMount {
				require.Len(t, mounts, 1, "hostroot mounts")
				m := mounts[0]
				assert.Equal(t, "/host/root", m.MountPath)
				assert.True(t, m.ReadOnly)
				if tc.wantProp == "" {
					assert.Nil(t, m.MountPropagation)
				} else {
					require.NotNil(t, m.MountPropagation)
					assert.Equal(t, tc.wantProp, *m.MountPropagation)
				}
				if tc.wantRecursive {
					require.NotNil(t, m.RecursiveReadOnly)
					assert.Equal(t, corev1.RecursiveReadOnlyIfPossible, *m.RecursiveReadOnly)
				} else {
					assert.Nil(t, m.RecursiveReadOnly)
				}
			} else {
				assert.Empty(t, mounts, "hostroot mounts")
			}

			nvml, set := lastEnvValue(agent.Env, "DD_GPU_NVML_LIB_PATH")
			switch {
			case tc.wantNVML:
				require.NotEmpty(t, driverDir, "the GKE COS driver mount")
				assert.Equal(t, path.Join(driverDir, "libnvidia-ml.so.1"), nvml)
			case tc.wantNVMLPath != "":
				assert.Equal(t, tc.wantNVMLPath, nvml)
			default:
				assert.False(t, set, "DD_GPU_NVML_LIB_PATH set")
			}
		})
	}
}

// assertNoHostRootVolume checks that the DaemonSet of manifest has no volume
// named hostroot, as on GKE Autopilot and GDC, where host SBOM is off.
func assertNoHostRootVolume(t *testing.T, manifest string) {
	t.Helper()
	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)
	for _, v := range ds.Spec.Template.Spec.Volumes {
		assert.NotEqual(t, "hostroot", v.Name, "hostroot volume")
	}
}
