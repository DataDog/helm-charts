package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

// TestSBOMAnalyzers renders the Agent with host and container image SBOMs.
// The chart passes the analyzers set in the values, and leaves the Agent to
// its default ones or to those of datadog.env otherwise. Kubernetes keeps the
// last of two variables with one name, so the test reads the last one.
func TestSBOMAnalyzers(t *testing.T) {
	for _, tc := range []struct {
		name          string
		jsonValues    map[string]string
		wantHost      string // empty for an unset variable
		wantContainer string
	}{
		{name: "defaults"},
		{
			name: "os",
			jsonValues: map[string]string{
				"datadog.sbom.host.analyzers":           `["os"]`,
				"datadog.sbom.containerImage.analyzers": `["os"]`,
			},
			wantHost:      "os",
			wantContainer: "os",
		},
		{
			name:       "os and languages on hosts",
			jsonValues: map[string]string{"datadog.sbom.host.analyzers": `["os","languages"]`},
			wantHost:   "os languages",
		},
		{
			name:       "analyzers in datadog.env",
			jsonValues: map[string]string{"datadog.env": `[{"name":"DD_SBOM_HOST_ANALYZERS","value":"os languages"}]`},
			wantHost:   "os languages",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":        "datadog-secret",
					"datadog.sbom.host.enabled":           "true",
					"datadog.sbom.containerImage.enabled": "true",
				},
				OverridesJson: tc.jsonValues,
			})
			require.NoError(t, err)
			var ds appsv1.DaemonSet
			common.Unmarshal(t, manifest, &ds)
			agent, ok := getContainer(t, ds.Spec.Template.Spec.Containers, "agent")
			require.True(t, ok)
			for name, want := range map[string]string{
				"DD_SBOM_HOST_ANALYZERS":            tc.wantHost,
				"DD_SBOM_CONTAINER_IMAGE_ANALYZERS": tc.wantContainer,
			} {
				got, set := lastEnvValue(agent.Env, name)
				assert.Equal(t, want != "", set, "%s set", name)
				assert.Equal(t, want, got, name)
			}
		})
	}
}

// lastEnvValue returns the value of the last variable named name in envs,
// the one the container gets.
func lastEnvValue(envs []corev1.EnvVar, name string) (string, bool) {
	for i := len(envs) - 1; i >= 0; i-- {
		if envs[i].Name == name {
			return envs[i].Value, true
		}
	}
	return "", false
}
