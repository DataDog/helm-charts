package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
)

// Test_dataPlaneTelemetryEndpoint verifies, with datadog.dataPlane.telemetry.enabled set, the ADP openmetrics check scrapes the port ADP actually serves its
// internal telemetry on: the dedicated telemetry listener before Agent 7.81.0 (ADP < 1.2.0), and the unprivileged
// API afterwards.
func Test_dataPlaneTelemetryEndpoint(t *testing.T) {
	tests := []struct {
		name                  string
		overrides             map[string]string
		expectPort            string
		expectDedicatedListen bool
	}{
		{
			name:       "default agent tag scrapes the unprivileged API",
			overrides:  map[string]string{},
			expectPort: "5100",
		},
		{
			name: "agent 7.81.0 release candidate scrapes the unprivileged API",
			overrides: map[string]string{
				"agents.image.tag": "7.81.0-rc.1",
			},
			expectPort: "5100",
		},
		{
			name: "custom unprivileged API port is scraped",
			overrides: map[string]string{
				"agents.containers.agentDataPlane.unprivilegedApiPort": "6100",
			},
			expectPort: "6100",
		},
		{
			name: "doNotCheckTag is treated as recent",
			overrides: map[string]string{
				"agents.image.tag":           "7.86.1",
				"agents.image.doNotCheckTag": "true",
			},
			expectPort: "5100",
		},
		{
			name: "agent 7.80.4 scrapes the dedicated telemetry listener",
			overrides: map[string]string{
				"agents.image.tag": "7.80.4",
			},
			expectPort:            "5102",
			expectDedicatedListen: true,
		},
		{
			name: "agent 7.74.0 scrapes a custom dedicated telemetry listener",
			overrides: map[string]string{
				"agents.image.tag": "7.74.0",
				"agents.containers.agentDataPlane.telemetryApiPort": "6102",
			},
			expectPort:            "6102",
			expectDedicatedListen: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret":        "datadog-secret",
				"datadog.appKeyExistingSecret":        "datadog-secret",
				"datadog.dataPlane.enabled":           "true",
				"datadog.dataPlane.telemetry.enabled": "true",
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
			require.NoError(t, err, "couldn't render template")

			var ds appsv1.DaemonSet
			common.Unmarshal(t, manifest, &ds)

			instances := ds.Spec.Template.Annotations["ad.datadoghq.com/agent-data-plane.instances"]
			assert.Contains(t, instances, `"prometheus_url":"http://127.0.0.1:`+tt.expectPort+`/metrics"`)

			adp, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent-data-plane")
			require.True(t, ok, "expected agent-data-plane container")
			listenAddr, hasListenAddr := getEnvValue(adp.Env, "DD_DATA_PLANE_TELEMETRY_LISTEN_ADDR")
			_, hasTelemetryEnabled := getEnvValue(adp.Env, "DD_DATA_PLANE_TELEMETRY_ENABLED")
			assert.Equal(t, tt.expectDedicatedListen, hasListenAddr, "unexpected DD_DATA_PLANE_TELEMETRY_LISTEN_ADDR presence")
			assert.Equal(t, tt.expectDedicatedListen, hasTelemetryEnabled, "unexpected DD_DATA_PLANE_TELEMETRY_ENABLED presence")
			if tt.expectDedicatedListen {
				assert.Equal(t, "tcp://127.0.0.1:"+tt.expectPort, listenAddr)
			}
		})
	}
}

// Test_dataPlaneTelemetryDisabledByDefault verifies ADP telemetry collection is opt-in: without
// datadog.dataPlane.telemetry.enabled, the chart adds no openmetrics check and starts no dedicated telemetry listener.
func Test_dataPlaneTelemetryDisabledByDefault(t *testing.T) {
	for _, tag := range []string{"7.86.1", "7.80.4"} {
		t.Run("agent "+tag, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret": "datadog-secret",
					"datadog.appKeyExistingSecret": "datadog-secret",
					"datadog.dataPlane.enabled":    "true",
					"agents.image.tag":             tag,
				},
			})
			require.NoError(t, err, "couldn't render template")

			var ds appsv1.DaemonSet
			common.Unmarshal(t, manifest, &ds)

			for key := range ds.Spec.Template.Annotations {
				assert.NotContains(t, key, "ad.datadoghq.com/agent-data-plane.", "unexpected ADP autodiscovery annotation")
			}

			adp, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent-data-plane")
			require.True(t, ok, "expected agent-data-plane container")
			_, hasListenAddr := getEnvValue(adp.Env, "DD_DATA_PLANE_TELEMETRY_LISTEN_ADDR")
			_, hasTelemetryEnabled := getEnvValue(adp.Env, "DD_DATA_PLANE_TELEMETRY_ENABLED")
			assert.False(t, hasListenAddr, "unexpected DD_DATA_PLANE_TELEMETRY_LISTEN_ADDR")
			assert.False(t, hasTelemetryEnabled, "unexpected DD_DATA_PLANE_TELEMETRY_ENABLED")
		})
	}
}
