package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
)

func Test_gpuTracing(t *testing.T) {
	enabled := map[string]string{
		"datadog.gpuMonitoring.enabled":         "true",
		"datadog.gpuMonitoring.tracing.enabled": "true",
	}

	tests := []struct {
		name               string
		overrides          map[string]string
		want               bool
		wantTracerVersions string
	}{
		{
			name: "disabled by default",
		},
		{
			name:      "enabled with GPU monitoring",
			overrides: enabled,
			want:      true,
		},
		{
			name: "tracer versions are passed as JSON",
			overrides: merge(enabled, map[string]string{
				"datadog.gpuMonitoring.tracing.ddTraceVersions.c":      "0",
				"datadog.gpuMonitoring.tracing.ddTraceVersions.python": "3",
			}),
			want:               true,
			wantTracerVersions: `{"c":"0","python":"3"}`,
		},
		{
			name: "tracer versions are ignored when tracing is disabled",
			overrides: map[string]string{
				"datadog.gpuMonitoring.enabled":                        "true",
				"datadog.gpuMonitoring.tracing.ddTraceVersions.python": "3",
			},
		},
		{
			name: "ignored without GPU monitoring",
			overrides: map[string]string{
				"datadog.gpuMonitoring.tracing.enabled": "true",
			},
		},
		{
			name: "ignored without the admission controller",
			overrides: merge(enabled, map[string]string{
				"clusterAgent.admissionController.enabled": "false",
			}),
		},
		{
			name: "ignored below the minimum Cluster Agent version",
			overrides: merge(enabled, map[string]string{
				"clusterAgent.image.tag": "7.84.0",
			}),
		},
		{
			name: "prerelease versions are accepted",
			overrides: merge(enabled, map[string]string{
				"clusterAgent.image.tag": "7.85.0-rc.1",
			}),
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := merge(map[string]string{
				"datadog.apiKeyExistingSecret": "datadog-secret",
				"datadog.appKeyExistingSecret": "datadog-secret",
				"clusterAgent.image.tag":       "7.85.0",
			}, tt.overrides)

			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides:   overrides,
			})
			require.NoError(t, err, "couldn't render chart")

			var deployment appsv1.Deployment
			require.True(t, decodeK8sResource(t, manifest, "Deployment", "datadog-cluster-agent", &deployment))
			dca, found := getContainer(t, deployment.Spec.Template.Spec.Containers, "cluster-agent")
			require.True(t, found)

			env := getEnvVarMap(dca.Env)
			value, set := env["DD_GPU_TRACING_ENABLED"]
			assert.Equal(t, tt.want, set)
			if tt.want {
				assert.Equal(t, "true", value)
			}

			versions, set := env["DD_GPU_TRACING_TRACER_VERSIONS"]
			assert.Equal(t, tt.wantTracerVersions != "", set)
			assert.Equal(t, tt.wantTracerVersions, versions)
		})
	}
}

func merge(maps ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}
