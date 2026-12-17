package datadog

import (
	"path/filepath"
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
)

// Leaving DI unset must not manufacture an opt-out, start system-probe, or add its cache volume.
// Explicit booleans must keep their existing configuration and deployment behavior.
func TestDynamicInstrumentationGo(t *testing.T) {
	for _, state := range []struct {
		name       string
		value      string
		configured bool
		enabled    bool
	}{
		{name: "omitted"},
		{name: "null", value: "null"},
		{name: "false", value: "false", configured: true},
		{name: "true", value: "true", configured: true, enabled: true},
	} {
		for _, feature := range []struct {
			name   string
			key    string
			config string
		}{
			{name: "no other system-probe feature"},
			{name: "NPM", key: "datadog.networkMonitoring.enabled", config: "network_config"},
			{name: "USM", key: "datadog.serviceMonitoring.enabled", config: "service_monitoring_config"},
		} {
			t.Run(state.name+"/"+feature.name, func(t *testing.T) {
				overrides := map[string]string{
					"datadog.apiKeyExistingSecret": "datadog-secret",
					"datadog.discovery.enabled":    "false",
				}
				if state.value != "" {
					overrides["datadog.dynamicInstrumentationGo.enabled"] = state.value
				}
				if feature.key != "" {
					overrides[feature.key] = "true"
				}
				manifest, err := common.RenderChart(t, common.HelmCommand{
					ReleaseName: "datadog",
					ChartPath:   "../../charts/datadog",
					Overrides:   overrides,
				})
				require.NoError(t, err)

				var daemonSet appsv1.DaemonSet
				require.True(t, decodeK8sResource(t, manifest, "DaemonSet", "datadog", &daemonSet))
				systemProbe, hasSystemProbe := getContainer(t, daemonSet.Spec.Template.Spec.Containers, "system-probe")
				wantSystemProbe := feature.key != "" || state.enabled
				require.Equal(t, wantSystemProbe, hasSystemProbe, "system-probe container presence")

				config, hasConfig := extractSystemProbeConfig(t, manifest)
				require.Equal(t, wantSystemProbe, hasConfig, "system-probe ConfigMap presence")
				if hasConfig {
					if state.configured {
						di, found := nestedMap(config, "dynamic_instrumentation")
						require.True(t, found, "explicit DI configuration must be rendered")
						assert.Equal(t, state.enabled, di["enabled"], "DI enabled must remain a YAML boolean")
					} else {
						assert.NotContains(t, config, "dynamic_instrumentation", "unset DI must use the Agent's behavior")
					}
					if feature.config != "" {
						independent, found := nestedMap(config, feature.config)
						require.True(t, found)
						assert.Equal(t, true, independent["enabled"], "DI must not disable the independent feature")
					}
				}

				const cacheVolume = "dynamic-instrumentation-cache-dir"
				assert.Equal(t, state.enabled, common.Contains(cacheVolume, common.GetVolumeNames(daemonSet)), "DI cache volume presence")
				var hasCacheMount bool
				for _, mount := range systemProbe.VolumeMounts {
					if mount.Name == cacheVolume {
						hasCacheMount = true
						assert.Equal(t, "/opt/datadog-agent/run/system-probe/dynamic-instrumentation", mount.MountPath)
					}
				}
				assert.Equal(t, state.enabled, hasCacheMount, "DI cache mount presence")
			})
		}
	}
}

// A saved false (including old exported defaults) stays false until it is explicitly cleared.
func TestDynamicInstrumentationGoRetainedValues(t *testing.T) {
	previousValues := filepath.Join(t.TempDir(), "previous-values.yaml")
	common.WriteToFile(t, previousValues, "datadog:\n  dynamicInstrumentationGo:\n    enabled: false\n")

	for _, tc := range []struct {
		name       string
		override   string
		configured bool
	}{
		{name: "retained false", configured: true},
		{name: "explicit null clears retained false", override: "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret":      "datadog-secret",
				"datadog.networkMonitoring.enabled": "true",
			}
			if tc.override != "" {
				overrides["datadog.dynamicInstrumentationGo.enabled"] = tc.override
			}
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				Values:      []string{previousValues},
				Overrides:   overrides,
			})
			require.NoError(t, err)
			config, found := extractSystemProbeConfig(t, manifest)
			require.True(t, found)
			if tc.configured {
				di, found := nestedMap(config, "dynamic_instrumentation")
				require.True(t, found)
				assert.Equal(t, false, di["enabled"])
			} else {
				assert.NotContains(t, config, "dynamic_instrumentation")
			}
		})
	}
}

func TestDynamicInstrumentationGoEnvironmentOverride(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":                                             "datadog-secret",
			"datadog.networkMonitoring.enabled":                                        "true",
			"agents.containers.systemProbe.envDict.DD_DYNAMIC_INSTRUMENTATION_ENABLED": "false",
		},
	})
	require.NoError(t, err)
	config, found := extractSystemProbeConfig(t, manifest)
	require.True(t, found)
	assert.NotContains(t, config, "dynamic_instrumentation")

	var daemonSet appsv1.DaemonSet
	require.True(t, decodeK8sResource(t, manifest, "DaemonSet", "datadog", &daemonSet))
	systemProbe, found := getContainer(t, daemonSet.Spec.Template.Spec.Containers, "system-probe")
	require.True(t, found)
	assert.Equal(t, "false", getEnvVarMap(systemProbe.Env)["DD_DYNAMIC_INSTRUMENTATION_ENABLED"])
}

func TestDynamicInstrumentationGoSchema(t *testing.T) {
	for _, value := range []string{`"false"`, `1`, `{}`, `[]`} {
		t.Run(value, func(t *testing.T) {
			_, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret": "datadog-secret",
				},
				OverridesJson: map[string]string{
					"datadog.dynamicInstrumentationGo.enabled": value,
				},
			})
			require.Error(t, err)
			require.Contains(t, err.Error(), "values don't meet the specifications")
			require.Regexp(t, `datadog[./]dynamicInstrumentationGo[./]enabled`, err.Error())
		})
	}
}
