package datadog

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"

	"github.com/DataDog/helm-charts/test/common"
)

// sbomEnvNames are the settings from which Agents that include
// DataDog/datadog-agent#59519 default sbom.enrichment.usage.enabled in both
// containers, and that setting itself.
var sbomEnvNames = []string{
	"DD_CONTAINER_IMAGE_ENABLED",
	"DD_SBOM_ENABLED",
	"DD_SBOM_CONTAINER_IMAGE_ENABLED",
	"DD_SBOM_HOST_ENABLED",
	"DD_SBOM_ENRICHMENT_USAGE_ENABLED",
}

// TestSBOMEnrichmentUsage checks that the system-probe container gets the SBOM
// settings of the agent container while the Agent collects SBOMs, so that both
// default sbom.enrichment.usage.enabled alike, and that
// datadog.sbom.enrichment.usage.enabled reaches both when it is true or false.
func TestSBOMEnrichmentUsage(t *testing.T) {
	const (
		cws         = "datadog.securityAgent.runtime.enabled"
		imageSBOM   = "datadog.sbom.containerImage.enabled"
		hostSBOM    = "datadog.sbom.host.enabled"
		usage       = "datadog.sbom.enrichment.usage.enabled"
		forceRender = "datadog.envDict.HELM_FORCE_RENDER"
	)
	bothKinds := map[string]string{
		"DD_CONTAINER_IMAGE_ENABLED":      "true",
		"DD_SBOM_ENABLED":                 "true",
		"DD_SBOM_CONTAINER_IMAGE_ENABLED": "true",
		"DD_SBOM_HOST_ENABLED":            "true",
	}
	with := func(m map[string]string, k, v string) map[string]string {
		c := maps.Clone(m)
		c[k] = v
		return c
	}
	for _, tc := range []struct {
		name        string
		values      map[string]string
		jsonValues  map[string]string
		agent       map[string]string
		systemProbe map[string]string // nil when system-probe is off
	}{
		{
			name:        "unset with CWS and both kinds of SBOM",
			values:      map[string]string{cws: "true", imageSBOM: "true", hostSBOM: "true"},
			agent:       bothKinds,
			systemProbe: bothKinds,
		},
		{
			name:   "unset with CWS and container image SBOM",
			values: map[string]string{cws: "true", imageSBOM: "true"},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":      "true",
				"DD_SBOM_ENABLED":                 "true",
				"DD_SBOM_CONTAINER_IMAGE_ENABLED": "true",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":      "true",
				"DD_SBOM_ENABLED":                 "true",
				"DD_SBOM_CONTAINER_IMAGE_ENABLED": "true",
			},
		},
		{
			name:   "unset with CWS and host SBOM",
			values: map[string]string{cws: "true", hostSBOM: "true"},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED": "true",
				"DD_SBOM_ENABLED":            "true",
				"DD_SBOM_HOST_ENABLED":       "true",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED": "true",
				"DD_SBOM_ENABLED":            "true",
				"DD_SBOM_HOST_ENABLED":       "true",
			},
		},
		{
			name: "unset with CWS, host SBOM and container image collection off",
			values: map[string]string{
				cws: "true", hostSBOM: "true",
				"datadog.containerImageCollection.enabled": "false",
			},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED": "false",
				"DD_SBOM_ENABLED":            "true",
				"DD_SBOM_HOST_ENABLED":       "true",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED": "false",
				"DD_SBOM_ENABLED":            "true",
				"DD_SBOM_HOST_ENABLED":       "true",
			},
		},
		{
			// SBOM collection runs in the agent container alone.
			name:        "unset with SBOM and discovery off",
			values:      map[string]string{imageSBOM: "true", hostSBOM: "true", "datadog.discovery.enabled": "false"},
			agent:       bothKinds,
			systemProbe: nil,
		},
		{
			name:        "false with CWS and both kinds of SBOM",
			values:      map[string]string{cws: "true", imageSBOM: "true", hostSBOM: "true", usage: "false"},
			agent:       with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "false"),
			systemProbe: with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "false"),
		},
		{
			name:   "false with CWS alone",
			values: map[string]string{cws: "true", usage: "false"},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
			systemProbe: map[string]string{
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
		},
		{
			name:       "string false with discovery off",
			values:     map[string]string{"datadog.discovery.enabled": "false"},
			jsonValues: map[string]string{usage: `"false"`},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
			systemProbe: nil,
		},
		{
			name:       "number 0 with CWS alone",
			values:     map[string]string{cws: "true"},
			jsonValues: map[string]string{usage: `0`},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
			systemProbe: map[string]string{
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
		},
		{
			name:       "number 1",
			jsonValues: map[string]string{usage: `1`},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
		},
		{
			name:        "string yes leaves the Agent default",
			values:      map[string]string{cws: "true", imageSBOM: "true"},
			jsonValues:  map[string]string{usage: `"yes"`},
			agent:       map[string]string{"DD_CONTAINER_IMAGE_ENABLED": "true", "DD_SBOM_ENABLED": "true", "DD_SBOM_CONTAINER_IMAGE_ENABLED": "true"},
			systemProbe: map[string]string{"DD_CONTAINER_IMAGE_ENABLED": "true", "DD_SBOM_ENABLED": "true", "DD_SBOM_CONTAINER_IMAGE_ENABLED": "true"},
		},
		{
			name:       "string True",
			jsonValues: map[string]string{usage: `"True"`},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
		},
		{
			name:   "true",
			values: map[string]string{usage: "true"},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
		},
		{
			name: "user env wins over false",
			values: map[string]string{
				cws: "true", imageSBOM: "true", hostSBOM: "true", usage: "false",
				"datadog.envDict.DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
			agent:       with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "true"),
			systemProbe: with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "true"),
		},
		{
			name: "custom agent config wins over false",
			values: map[string]string{
				cws: "true", imageSBOM: "true", hostSBOM: "true", usage: "false",
				"agents.useConfigMap": "true",
				"agents.customAgentConfig.sbom.enrichment.usage.enabled": "true",
			},
			agent:       bothKinds,
			systemProbe: bothKinds,
		},
		{
			name: "custom agent config without useConfigMap",
			values: map[string]string{
				cws: "true", imageSBOM: "true", hostSBOM: "true", usage: "false",
				"agents.customAgentConfig.sbom.enrichment.usage.enabled": "true",
			},
			agent:       with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "false"),
			systemProbe: with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "false"),
		},
		{
			name: "custom agent config false wins over true",
			values: map[string]string{
				usage:                 "true",
				"agents.useConfigMap": "true",
				"agents.customAgentConfig.sbom.enrichment.usage.enabled": "false",
			},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED": "true",
				"DD_SBOM_ENABLED":            "true",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED": "true",
				"DD_SBOM_ENABLED":            "true",
			},
		},
		{
			name:       "custom agent config with a null enrichment",
			values:     map[string]string{cws: "true", hostSBOM: "true", usage: "false", "agents.useConfigMap": "true"},
			jsonValues: map[string]string{"agents.customAgentConfig": `{"sbom":{"enrichment":null}}`},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_HOST_ENABLED":             "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_HOST_ENABLED":             "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
		},
		{
			name:       "custom agent config with a scalar sbom",
			values:     map[string]string{cws: "true", hostSBOM: "true", usage: "false", "agents.useConfigMap": "true"},
			jsonValues: map[string]string{"agents.customAgentConfig": `{"sbom":true}`},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_HOST_ENABLED":             "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_HOST_ENABLED":             "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
		},
		{
			name:        "system-probe env list keeps its SBOM settings",
			values:      map[string]string{cws: "true", hostSBOM: "true"},
			jsonValues:  map[string]string{"agents.containers.systemProbe.env": `[{"name":"DD_SBOM_HOST_ENABLED","value":"false"}]`},
			agent:       map[string]string{"DD_CONTAINER_IMAGE_ENABLED": "true", "DD_SBOM_ENABLED": "true", "DD_SBOM_HOST_ENABLED": "true"},
			systemProbe: map[string]string{"DD_CONTAINER_IMAGE_ENABLED": "true", "DD_SBOM_ENABLED": "true", "DD_SBOM_HOST_ENABLED": "false"},
		},
		{
			name:       "system-probe env as a map",
			values:     map[string]string{cws: "true", hostSBOM: "true", usage: "false"},
			jsonValues: map[string]string{"agents.containers.systemProbe.env": `{"a":{"name":"DD_FOO","value":"1"}}`},
			agent: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_HOST_ENABLED":             "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_HOST_ENABLED":             "true",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "false",
			},
		},
		{
			name: "datadog.env list wins over false",
			values: map[string]string{
				cws: "true", imageSBOM: "true", hostSBOM: "true", usage: "false",
			},
			jsonValues:  map[string]string{"datadog.env": `[{"name":"DD_SBOM_ENRICHMENT_USAGE_ENABLED","value":"true"}]`},
			agent:       with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "true"),
			systemProbe: with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "true"),
		},
		{
			name: "system-probe envDict keeps its settings",
			values: map[string]string{
				cws: "true", imageSBOM: "true", hostSBOM: "true", usage: "false",
				"agents.containers.systemProbe.envDict.DD_SBOM_HOST_ENABLED":             "false",
				"agents.containers.systemProbe.envDict.DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
			agent: with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "false"),
			systemProbe: map[string]string{
				"DD_CONTAINER_IMAGE_ENABLED":       "true",
				"DD_SBOM_ENABLED":                  "true",
				"DD_SBOM_CONTAINER_IMAGE_ENABLED":  "true",
				"DD_SBOM_HOST_ENABLED":             "false",
				"DD_SBOM_ENRICHMENT_USAGE_ENABLED": "true",
			},
		},
		{
			name: "system-probe env wins over false",
			values: map[string]string{
				cws: "true", imageSBOM: "true", hostSBOM: "true", usage: "false",
				"agents.containers.systemProbe.env[0].name":  "DD_SBOM_ENRICHMENT_USAGE_ENABLED",
				"agents.containers.systemProbe.env[0].value": "true",
			},
			agent:       with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "false"),
			systemProbe: with(bothKinds, "DD_SBOM_ENRICHMENT_USAGE_ENABLED", "true"),
		},
		{
			name: "true on GKE Autopilot",
			values: map[string]string{
				"providers.gke.autopilot": "true", forceRender: "true",
				cws: "true", usage: "true",
			},
			agent:       map[string]string{"DD_CONTAINER_IMAGE_ENABLED": "true"},
			systemProbe: map[string]string{},
		},
		{
			name: "false on GKE Autopilot",
			values: map[string]string{
				"providers.gke.autopilot": "true", forceRender: "true",
				cws: "true", imageSBOM: "true", hostSBOM: "true", usage: "false",
			},
			agent:       map[string]string{"DD_CONTAINER_IMAGE_ENABLED": "true"},
			systemProbe: map[string]string{},
		},
		{
			name: "false on GDC",
			values: map[string]string{
				"providers.gke.gdc": "true",
				imageSBOM:           "true", hostSBOM: "true", usage: "false",
			},
			agent:       map[string]string{"DD_CONTAINER_IMAGE_ENABLED": "true"},
			systemProbe: nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]string{
				"datadog.apiKeyExistingSecret": "datadog-secret",
			}
			for k, v := range tc.values {
				values[k] = v
			}
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName:   "datadog",
				ChartPath:     "../../charts/datadog",
				ShowOnly:      []string{"templates/daemonset.yaml"},
				Values:        []string{"../../charts/datadog/values.yaml"},
				Overrides:     values,
				OverridesJson: tc.jsonValues,
			})
			require.NoError(t, err)
			var ds appsv1.DaemonSet
			common.Unmarshal(t, manifest, &ds)
			for name, want := range map[string]map[string]string{
				"agent":        tc.agent,
				"system-probe": tc.systemProbe,
			} {
				c, ok := getContainer(t, ds.Spec.Template.Spec.Containers, name)
				if want == nil {
					assert.False(t, ok, "%s container", name)
					continue
				}
				require.True(t, ok, "%s container", name)
				got := map[string]string{}
				for _, e := range c.Env {
					for _, k := range sbomEnvNames {
						if e.Name != k {
							continue
						}
						_, dup := got[k]
						assert.False(t, dup, "%s: %s set twice", name, k)
						got[k] = e.Value
					}
				}
				assert.Equal(t, want, got, name)
				if name == "agent" {
					// The agent scans the host through HOST_ROOT.
					env := getEnvVarMap(c.Env)
					if want["DD_SBOM_HOST_ENABLED"] == "true" {
						assert.Equal(t, "/host/root", env["HOST_ROOT"], "agent HOST_ROOT")
					} else {
						assert.NotContains(t, env, "HOST_ROOT", "agent HOST_ROOT")
					}
				}
			}
		})
	}
}

// TestSBOMEnvFromDatadogEnv checks that an SBOM setting the user sets in
// datadog.env, which both containers get first, resolves the same in both:
// the chart's later entry wins in each.
func TestSBOMEnvFromDatadogEnv(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":                 "datadog-secret",
			"datadog.securityAgent.runtime.enabled":        "true",
			"datadog.sbom.host.enabled":                    "true",
			"datadog.envDict.DD_SBOM_HOST_ENABLED":         "false",
			"agents.containers.systemProbe.envDict.DD_FOO": "bar",
		},
	})
	require.NoError(t, err)
	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)
	for _, name := range []string{"agent", "system-probe"} {
		c, ok := getContainer(t, ds.Spec.Template.Spec.Containers, name)
		require.True(t, ok, "%s container", name)
		assert.Equal(t, "true", getEnvVarMap(c.Env)["DD_SBOM_HOST_ENABLED"], name)
	}
}

// TestSBOMEnvAgentKeepsChartEntries checks that the agent container keeps the
// chart's SBOM settings next to the ones the user sets for it: a client-side
// helm upgrade that drops one of several entries of a name deletes them all.
func TestSBOMEnvAgentKeepsChartEntries(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides: map[string]string{
			"datadog.apiKeyExistingSecret":                         "datadog-secret",
			"datadog.sbom.host.enabled":                            "true",
			"agents.containers.agent.envDict.DD_SBOM_HOST_ENABLED": "false",
		},
	})
	require.NoError(t, err)
	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)
	c, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent")
	require.True(t, ok, "agent container")
	var values []string
	for _, e := range c.Env {
		if e.Name == "DD_SBOM_HOST_ENABLED" {
			values = append(values, e.Value)
		}
	}
	assert.Equal(t, []string{"true", "false"}, values)
}
