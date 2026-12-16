package datadog

import (
	"testing"

	"github.com/DataDog/helm-charts/test/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

const (
	cwsAdditionalEndpoints = "DD_RUNTIME_SECURITY_CONFIG_ENDPOINTS_ADDITIONAL_ENDPOINTS"
	cwsUseHTTP             = "DD_RUNTIME_SECURITY_CONFIG_ENDPOINTS_USE_HTTP"
	cwsLogsURL             = "DD_RUNTIME_SECURITY_CONFIG_ENDPOINTS_LOGS_DD_URL"
)

// securityAgentRuntimeEnv sets dual-shipping settings on the security-agent container, as the
// dual-shipping docs describe, plus one unrelated variable that must stay on that container only.
var securityAgentRuntimeEnv = map[string]string{
	"datadog.apiKeyExistingSecret":                                                             "datadog-secret",
	"datadog.securityAgent.runtime.enabled":                                                    "true",
	"agents.containers.securityAgent.env[0].name":                                              cwsAdditionalEndpoints,
	"agents.containers.securityAgent.env[0].valueFrom.secretKeyRef.name":                       "cws-dual-shipping",
	"agents.containers.securityAgent.env[0].valueFrom.secretKeyRef.key":                        "endpoints",
	"agents.containers.securityAgent.env[1].name":                                              cwsUseHTTP,
	"agents.containers.securityAgent.env[1].value":                                             "true",
	"agents.containers.securityAgent.env[2].name":                                              "DD_SECURITY_AGENT_ONLY",
	"agents.containers.securityAgent.env[2].value":                                             "1",
	"agents.containers.securityAgent.envDict.DD_RUNTIME_SECURITY_CONFIG_ENDPOINTS_LOGS_DD_URL": "cws-proxy:443",
}

func renderAgentContainers(t *testing.T, overrides map[string]string) map[string]corev1.Container {
	t.Helper()
	values := map[string]string{}
	for k, v := range securityAgentRuntimeEnv {
		values[k] = v
	}
	for k, v := range overrides {
		values[k] = v
	}
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog",
		ChartPath:   "../../charts/datadog",
		ShowOnly:    []string{"templates/daemonset.yaml"},
		Values:      []string{"../../charts/datadog/values.yaml"},
		Overrides:   values,
	})
	require.NoError(t, err)
	var ds appsv1.DaemonSet
	common.Unmarshal(t, manifest, &ds)
	containers := map[string]corev1.Container{}
	for _, c := range ds.Spec.Template.Spec.Containers {
		containers[c.Name] = c
	}
	return containers
}

func envByName(t *testing.T, c corev1.Container) map[string]corev1.EnvVar {
	t.Helper()
	env := map[string]corev1.EnvVar{}
	for _, e := range c.Env {
		_, dup := env[e.Name]
		assert.False(t, dup, "%s sets %s more than once", c.Name, e.Name)
		env[e.Name] = e
	}
	return env
}

func Test_securityAgentRuntimeEnvWithDirectSend(t *testing.T) {
	containers := renderAgentContainers(t, map[string]string{
		"datadog.securityAgent.runtime.directSendFromSystemProbe": "true",
	})
	assert.NotContains(t, containers, "security-agent")
	require.Contains(t, containers, "system-probe")
	env := envByName(t, containers["system-probe"])

	require.Contains(t, env, cwsAdditionalEndpoints)
	require.NotNil(t, env[cwsAdditionalEndpoints].ValueFrom)
	assert.Equal(t, "cws-dual-shipping", env[cwsAdditionalEndpoints].ValueFrom.SecretKeyRef.Name)
	assert.Equal(t, "endpoints", env[cwsAdditionalEndpoints].ValueFrom.SecretKeyRef.Key)
	assert.Equal(t, "true", env[cwsUseHTTP].Value)
	assert.Equal(t, "cws-proxy:443", env[cwsLogsURL].Value)
	assert.NotContains(t, env, "DD_SECURITY_AGENT_ONLY")
}

func Test_securityAgentRuntimeEnvWithoutDirectSend(t *testing.T) {
	containers := renderAgentContainers(t, nil)
	require.Contains(t, containers, "security-agent")
	require.Contains(t, containers, "system-probe")
	assert.Contains(t, envByName(t, containers["security-agent"]), cwsAdditionalEndpoints)
	env := envByName(t, containers["system-probe"])
	for _, name := range []string{cwsAdditionalEndpoints, cwsUseHTTP, cwsLogsURL} {
		assert.NotContains(t, env, name)
	}
}

func Test_securityAgentRuntimeEnvKeepsSystemProbeSettings(t *testing.T) {
	containers := renderAgentContainers(t, map[string]string{
		"datadog.securityAgent.runtime.directSendFromSystemProbe": "true",
		"agents.containers.systemProbe.env[0].name":               cwsLogsURL,
		"agents.containers.systemProbe.env[0].value":              "system-probe-proxy:443",
		"agents.containers.systemProbe.envDict." + cwsUseHTTP:     "false",
		"datadog.env[0].name":                                     cwsAdditionalEndpoints,
		"datadog.env[0].value":                                    "[]",
	})
	env := envByName(t, containers["system-probe"])
	assert.Equal(t, "system-probe-proxy:443", env[cwsLogsURL].Value)
	assert.Equal(t, "false", env[cwsUseHTTP].Value)
	assert.Equal(t, "[]", env[cwsAdditionalEndpoints].Value)
	assert.Nil(t, env[cwsAdditionalEndpoints].ValueFrom)
}
