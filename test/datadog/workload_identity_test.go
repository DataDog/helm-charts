package datadog

import (
	"maps"
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
)

const (
	wifOrgUUID   = "11111111-2222-3333-4444-555555555555"
	wifVolume    = "datadog-workload-identity"
	wifTokenFile = "/var/run/secrets/datadoghq.com/workload-identity/token"
)

// These containers don't run delegated auth, so they must not get the token.
var wifNoTokenContainers = map[string]bool{
	"system-probe":     true,
	"agent-data-plane": true,
	"host-profiler":    true,
}

func wifOverrides(extra map[string]string) map[string]string {
	overrides := map[string]string{
		"datadog.workloadIdentity.enabled": "true",
		"datadog.workloadIdentity.orgUUID": wifOrgUUID,
		"agents.image.tag":                 "7.88.0",
		"clusterAgent.image.tag":           "7.88.0",
		"clusterChecksRunner.enabled":      "true",
		"clusterChecksRunner.image.tag":    "7.88.0",
	}
	maps.Copy(overrides, extra)
	return overrides
}

func renderWIF(t *testing.T, template string, overrides map[string]string) (string, error) {
	t.Helper()
	return common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/" + template + ".yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides:   overrides,
	})
}

func wifPodSpec(t *testing.T, template string, overrides map[string]string) corev1.PodSpec {
	t.Helper()
	manifest, err := renderWIF(t, template, overrides)
	require.NoError(t, err)
	require.NotEmpty(t, manifest, "expected %s to render without an API key", template)
	var workload struct {
		Spec struct{ Template corev1.PodTemplateSpec }
	}
	common.Unmarshal(t, manifest, &workload)
	return workload.Spec.Template.Spec
}

func assertWIFPod(t *testing.T, spec corev1.PodSpec, wantAPIKeySecret string) {
	t.Helper()
	var token *corev1.ServiceAccountTokenProjection
	for _, v := range spec.Volumes {
		if v.Name == wifVolume {
			require.NotNil(t, v.Projected)
			require.Len(t, v.Projected.Sources, 1)
			token = v.Projected.Sources[0].ServiceAccountToken
		}
	}
	require.NotNil(t, token, "expected the projected service account token volume")
	assert.Equal(t, "datadog/"+wifOrgUUID, token.Audience)
	require.NotNil(t, token.ExpirationSeconds)
	assert.EqualValues(t, 3600, *token.ExpirationSeconds)
	assert.Equal(t, "token", token.Path)

	require.NotEmpty(t, spec.Containers)
	for _, c := range spec.Containers {
		if c.Name == "fips-proxy" {
			continue
		}
		t.Run(c.Name, func(t *testing.T) {
			key, hasKey := findEnvVar(c.Env, DDApiKey)
			if wantAPIKeySecret == "" {
				assert.False(t, hasKey, "DD_API_KEY must not be set without an API key")
			} else if assert.True(t, hasKey, "DD_API_KEY must be kept as a fallback") {
				require.NotNil(t, key.ValueFrom)
				require.NotNil(t, key.ValueFrom.SecretKeyRef)
				assert.Equal(t, wantAPIKeySecret, key.ValueFrom.SecretKeyRef.Name)
			}
			for name, want := range map[string]string{
				"DD_DELEGATED_AUTH_PROVIDER":        "oidc",
				"DD_DELEGATED_AUTH_ORG_UUID":        wifOrgUUID,
				"DD_DELEGATED_AUTH_OIDC_TOKEN_FILE": wifTokenFile,
			} {
				env, ok := findEnvVar(c.Env, name)
				if assert.True(t, ok, "missing %s", name) {
					assert.Equal(t, want, env.Value, name)
				}
			}
			_, hasRefresh := findEnvVar(c.Env, "DD_DELEGATED_AUTH_REFRESH_INTERVAL_MINS")
			assert.False(t, hasRefresh, "the Agent's refresh interval default applies when unset")
			mounted := false
			for _, m := range c.VolumeMounts {
				if m.Name == wifVolume {
					mounted = true
					assert.True(t, m.ReadOnly)
					assert.Equal(t, "/var/run/secrets/datadoghq.com/workload-identity", m.MountPath)
				}
			}
			assert.Equal(t, !wifNoTokenContainers[c.Name], mounted, "token volume mount")
		})
	}
}

func Test_workloadIdentityPods(t *testing.T) {
	extra := map[string]string{
		"datadog.processAgent.processCollection":   "true",
		"datadog.securityAgent.runtime.enabled":    "true",
		"datadog.securityAgent.compliance.enabled": "true",
		"datadog.networkMonitoring.enabled":        "true",
		"datadog.hostProfiler.enabled":             "true",
	}
	for _, template := range []string{"daemonset", "cluster-agent-deployment", "agent-clusterchecks-deployment"} {
		t.Run(template, func(t *testing.T) {
			assertWIFPod(t, wifPodSpec(t, template, wifOverrides(extra)), "")
		})
	}
}

func Test_workloadIdentitySkipsAPIKeySecret(t *testing.T) {
	manifest, err := renderWIF(t, "secret-api-key", wifOverrides(nil))
	if err == nil {
		assert.Empty(t, manifest)
	} else {
		assert.Contains(t, err.Error(), "could not find template")
	}
}

func Test_workloadIdentityKeepsAPIKeyAsFallback(t *testing.T) {
	overrides := wifOverrides(map[string]string{"datadog.apiKey": "0123456789abcdef0123456789abcdef"})
	manifest, err := renderWIF(t, "secret-api-key", overrides)
	require.NoError(t, err)
	var secret corev1.Secret
	common.Unmarshal(t, manifest, &secret)
	assert.Equal(t, "datadog", secret.Name)
	assert.Contains(t, secret.Data, "api-key")

	existing := wifOverrides(map[string]string{"datadog.apiKeyExistingSecret": "my-api-key"})
	for _, template := range []string{"daemonset", "cluster-agent-deployment", "agent-clusterchecks-deployment"} {
		t.Run(template+"/datadog.apiKey", func(t *testing.T) {
			assertWIFPod(t, wifPodSpec(t, template, overrides), "datadog")
		})
		t.Run(template+"/apiKeyExistingSecret", func(t *testing.T) {
			assertWIFPod(t, wifPodSpec(t, template, existing), "my-api-key")
		})
	}
}

func Test_workloadIdentityEndpointConfigNamesOnlyExistingSecret(t *testing.T) {
	tests := []struct {
		name  string
		extra map[string]string
		want  string
	}{
		{name: "no API key", extra: nil, want: ""},
		{name: "datadog.apiKey", extra: map[string]string{"datadog.apiKey": "0123456789abcdef0123456789abcdef"}, want: "datadog"},
		{name: "apiKeyExistingSecret", extra: map[string]string{"datadog.apiKeyExistingSecret": "my-api-key"}, want: "my-api-key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := renderWIF(t, "datadog-endpoint-configmap", wifOverrides(tt.extra))
			require.NoError(t, err)
			var cm corev1.ConfigMap
			common.Unmarshal(t, manifest, &cm)
			assert.Equal(t, tt.want, cm.Data["api-key-secret-name"])
		})
	}
}

func Test_workloadIdentitySCCAllowsProjectedVolumes(t *testing.T) {
	manifest, err := renderWIF(t, "agent-scc", wifOverrides(map[string]string{
		"agents.podSecurity.securityContextConstraints.create": "true",
	}))
	require.NoError(t, err)
	var scc struct {
		Volumes []string `json:"volumes"`
	}
	common.Unmarshal(t, manifest, &scc)
	assert.Contains(t, scc.Volumes, "projected")
}

func Test_workloadIdentityRejectsUnsupportedConfigs(t *testing.T) {
	tests := []struct {
		name     string
		template string
		extra    map[string]string
		wantErr  string
	}{
		{"missing org UUID", "daemonset", map[string]string{"datadog.workloadIdentity.orgUUID": ""}, "requires datadog.workloadIdentity.orgUUID"},
		{"malformed org UUID", "daemonset", map[string]string{"datadog.workloadIdentity.orgUUID": "not-a-uuid"}, "orgUUID must be a UUID"},
		{"windows", "daemonset", map[string]string{"targetSystem": "windows"}, "only supported on Linux"},
		{"old Agent", "daemonset", map[string]string{"agents.image.tag": "7.87.0"}, "requires Agent 7.88.0"},
		{"old Cluster Agent", "cluster-agent-deployment", map[string]string{"clusterAgent.image.tag": "7.87.0"}, "requires Cluster Agent 7.88.0"},
		{"old Cluster Checks Runner", "agent-clusterchecks-deployment", map[string]string{"clusterChecksRunner.image.tag": "7.87.0"}, "requires Cluster Checks Runner 7.88.0"},
		{"short token lifetime", "daemonset", map[string]string{"datadog.workloadIdentity.expirationSeconds": "300"}, "at least 600"},
		{"zero refresh interval", "daemonset", map[string]string{"datadog.workloadIdentity.refreshIntervalMins": "0"}, "refreshIntervalMins must be at least 1"},
		{"GKE Autopilot", "daemonset", map[string]string{"providers.gke.autopilot": "true"}, "not supported on GKE Autopilot"},
		{"GKE GDC", "daemonset", map[string]string{"providers.gke.gdc": "true"}, "not supported on GKE Autopilot or GDC"},
		{"OTel collector", "daemonset", map[string]string{"datadog.otelCollector.enabled": "true"}, "does not support the OTel collector"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := renderWIF(t, tt.template, wifOverrides(tt.extra))
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}

	t.Run("refresh interval longer than the token lifetime", func(t *testing.T) {
		spec := wifPodSpec(t, "daemonset", wifOverrides(map[string]string{
			"datadog.workloadIdentity.expirationSeconds":   "600",
			"datadog.workloadIdentity.refreshIntervalMins": "60",
		}))
		for _, c := range spec.Containers {
			if c.Name == "fips-proxy" {
				continue
			}
			env, ok := findEnvVar(c.Env, "DD_DELEGATED_AUTH_REFRESH_INTERVAL_MINS")
			if assert.True(t, ok, "%s: missing refresh interval", c.Name) {
				assert.Equal(t, "60", env.Value, c.Name)
			}
		}
	})

	t.Run("joining an existing Cluster Agent skips its version check", func(t *testing.T) {
		_, err := renderWIF(t, "daemonset", wifOverrides(map[string]string{
			"existingClusterAgent.join": "true",
			"clusterAgent.image.tag":    "7.87.0",
		}))
		require.NoError(t, err)
	})

	t.Run("doNotCheckTag allows a prerelease Agent", func(t *testing.T) {
		_, err := renderWIF(t, "daemonset", wifOverrides(map[string]string{
			"agents.image.tag":           "7.88.0-rc.1-custom",
			"agents.image.doNotCheckTag": "true",
		}))
		require.NoError(t, err)
	})
}
