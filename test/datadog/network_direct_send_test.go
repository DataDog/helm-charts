package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

func TestNetworkDirectSend(t *testing.T) {
	for _, feature := range []string{"networkMonitoring", "serviceMonitoring"} {
		for _, tc := range []struct {
			name       string
			tag        string
			overrides  map[string]string
			directSend bool
		}{
			{name: "supported", tag: "7.81.0", directSend: true},
			{name: "older-agent", tag: "7.80.3"},
			{name: "opt-out", tag: "7.81.0", overrides: map[string]string{"datadog.networkMonitoring.directSend": "false"}},
			{
				// The USM case reproduces the settings from helm-charts issue #3152.
				name: "explicit-direct-send-with-live-processes",
				tag:  "7.86.1",
				overrides: map[string]string{
					"targetSystem":                           "linux",
					"datadog.networkMonitoring.directSend":   "true",
					"datadog.processAgent.enabled":           "true",
					"datadog.processAgent.processCollection": "true",
				},
				directSend: true,
			},
		} {
			t.Run(feature+"/"+tc.name, func(t *testing.T) {
				cmd := common.HelmCommand{
					ReleaseName: "datadog",
					ChartPath:   "../../charts/datadog",
					Overrides: map[string]string{
						"datadog.apiKeyExistingSecret":    "datadog-secret",
						"agents.image.tag":                tc.tag,
						"datadog." + feature + ".enabled": "true",
					},
				}
				for key, value := range tc.overrides {
					cmd.Overrides[key] = value
				}

				cmd.ShowOnly = []string{"templates/daemonset.yaml"}
				manifest, err := common.RenderChart(t, cmd)
				require.NoError(t, err)
				var ds appsv1.DaemonSet
				common.Unmarshal(t, manifest, &ds)
				containers := ds.Spec.Template.Spec.Containers
				_, hasProcessAgent := getContainer(t, containers, "process-agent")
				require.Equal(t, !tc.directSend, hasProcessAgent)
				systemProbe, hasSystemProbe := getContainer(t, containers, "system-probe")
				require.True(t, hasSystemProbe)
				core, hasCore := getContainer(t, containers, "agent")
				require.True(t, hasCore)

				const refreshInterval = "DD_AGENT_IPC_CONFIG_REFRESH_INTERVAL"
				require.Equal(t, tc.directSend, hasEnvVar(core.Env, refreshInterval))
				require.Equal(t, tc.directSend, hasEnvVar(systemProbe.Env, refreshInterval))
				if feature == "networkMonitoring" {
					require.Equal(t, "true", getEnvVarMap(core.Env)[DDNetworkMonitoringEnabled])
				}
				if tc.overrides["datadog.processAgent.processCollection"] == "true" {
					require.Equal(t, "true", getEnvVarMap(core.Env)[DDProcessCollectionEnabled])
				}

				cmd.ShowOnly = []string{"templates/system-probe-configmap.yaml"}
				manifest, err = common.RenderChart(t, cmd)
				require.NoError(t, err)
				var cm corev1.ConfigMap
				common.Unmarshal(t, manifest, &cm)
				var config struct {
					Network struct {
						DirectSend *bool `yaml:"direct_send"`
					} `yaml:"network_config"`
				}
				require.NoError(t, yaml.Unmarshal([]byte(cm.Data["system-probe.yaml"]), &config))
				require.NotNil(t, config.Network.DirectSend)
				require.Equal(t, tc.directSend, *config.Network.DirectSend)
			})
		}
	}
}
