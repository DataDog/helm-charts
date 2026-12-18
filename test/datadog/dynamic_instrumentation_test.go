package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDynamicInstrumentationGoConfig(t *testing.T) {
	for _, tc := range []struct {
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
		t.Run(tc.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret":      "datadog-secret",
				"datadog.networkMonitoring.enabled": "true",
			}
			if tc.value != "" {
				overrides["datadog.dynamicInstrumentationGo.enabled"] = tc.value
			}
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/system-probe-configmap.yaml"},
				Overrides:   overrides,
			})
			require.NoError(t, err)

			config, found := extractSystemProbeConfig(t, manifest)
			require.True(t, found)
			if !tc.configured {
				assert.NotContains(t, config, "dynamic_instrumentation")
				return
			}
			di, found := nestedMap(config, "dynamic_instrumentation")
			require.True(t, found)
			assert.Equal(t, tc.enabled, di["enabled"])
		})
	}
}
