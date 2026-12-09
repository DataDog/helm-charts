package datadog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"

	"github.com/DataDog/helm-charts/test/common"
)

// TestSBOMEnrichmentUsage checks that the system-probe container gets the SBOM
// settings of the Agent container while the Agent collects SBOMs, from which
// both default sbom.enrichment.usage.enabled, and that
// datadog.sbom.enrichment.usage.enabled reaches them when it is true or false.
func TestSBOMEnrichmentUsage(t *testing.T) {
	cws := map[string]string{
		"datadog.securityAgent.runtime.enabled": "true",
	}
	cwsSBOM := map[string]string{
		"datadog.securityAgent.runtime.enabled": "true",
		"datadog.sbom.containerImage.enabled":   "true",
		"datadog.sbom.host.enabled":             "true",
	}
	for _, tc := range []struct {
		name      string
		overrides map[string]string
		usage     string // empty to leave datadog.sbom.enrichment.usage.enabled unset
		want      map[string]string
		agentOnly bool // the system-probe container keeps its environment
	}{
		{
			name:      "unset with CWS and SBOM collection",
			overrides: cwsSBOM,
			want: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":      "true",
				"DD_SBOM_ENABLED":                 "true",
				"DD_SBOM_CONTAINER_IMAGE_ENABLED": "true",
				"DD_SBOM_HOST_ENABLED":            "true",
			},
		},
		{
			name:      "false with CWS and SBOM collection",
			overrides: cwsSBOM,
			usage:     "false",
			want: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_CONTAINER_IMAGE_ENABLED":  "true",
				"DD_SBOM_HOST_ENABLED":             "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
		},
		{
			name:      "false with CWS alone",
			overrides: cws,
			usage:     "false",
			want: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
			agentOnly: true,
		},
		{
			name:  "true",
			usage: "true",
			want: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
		},
		{
			name: "true on GKE Autopilot",
			overrides: map[string]string{
				"providers.gke.autopilot":               "true",
				"datadog.envDict.HELM_FORCE_RENDER":     "true",
				"datadog.securityAgent.runtime.enabled": "true",
			},
			usage: "true",
			want: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED": "true",
			},
			agentOnly: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret": "datadog-secret",
			}
			for k, v := range tc.overrides {
				overrides[k] = v
			}
			if tc.usage != "" {
				overrides["datadog.sbom.enrichment.usage.enabled"] = tc.usage
			}
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides:   overrides,
			})
			require.NoError(t, err)
			var ds appsv1.DaemonSet
			common.Unmarshal(t, manifest, &ds)
			for _, name := range []string{"agent", "system-probe"} {
				c, ok := getContainer(t, ds.Spec.Template.Spec.Containers, name)
				require.True(t, ok, "%s container", name)
				env := getEnvVarMap(c.Env)
				got := map[string]string{}
				for _, k := range []string{
					"DD_CONTAINER_IMAGE_ENABLED",
					"DD_SBOM_ENABLED",
					"DD_SBOM_CONTAINER_IMAGE_ENABLED",
					"DD_SBOM_HOST_ENABLED",
					"DD_SBOM_ENRICHMENT_USAGE_ENABLED",
				} {
					if v, ok := env[k]; ok {
						got[k] = v
					}
				}
				want := tc.want
				if tc.agentOnly && name == "system-probe" {
					want = map[string]string{}
				}
				assert.Equal(t, want, got, name)
			}
		})
	}
}
