package datadog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/DataDog/helm-charts/test/common"
)

const (
	DDAgentIpcPort                  = "DD_AGENT_IPC_PORT"
	DDAgentIpcUseSocket             = "DD_AGENT_IPC_USE_SOCKET"
	DDAgentIpcConfigRefreshInterval = "DD_AGENT_IPC_CONFIG_REFRESH_INTERVAL"
)

type ExpectedIpcEnv struct {
	ipcPort                  string
	ipcUseSocket             string
	ipcConfigRefreshInterval string
}

func Test_otelAgentConfigs(t *testing.T) {
	defaultIpcEnv := ExpectedIpcEnv{ipcPort: "5009", ipcConfigRefreshInterval: "60"}
	if defaultAgentVersionMeetsConstraint(t, ">= 7.85.0-0") {
		defaultIpcEnv = ExpectedIpcEnv{ipcUseSocket: "true", ipcConfigRefreshInterval: "60"}
	}

	tests := []struct {
		name           string
		command        common.HelmCommand
		assertions     func(t *testing.T, manifest string, expectedIpcEnv ExpectedIpcEnv)
		expectedIpcEnv ExpectedIpcEnv
	}{
		{
			name: "no ipc provided",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":  "datadog-secret",
					"datadog.appKeyExistingSecret":  "datadog-secret",
					"datadog.otelCollector.enabled": "true",
				},
			},
			expectedIpcEnv: defaultIpcEnv,
			assertions:     verifyOtelAgentEnvVars,
		},
		{
			name: "agent with unix socket support uses the socket",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":  "datadog-secret",
					"datadog.appKeyExistingSecret":  "datadog-secret",
					"datadog.otelCollector.enabled": "true",
					"agents.image.tag":              "7.85.0",
				},
			},
			expectedIpcEnv: ExpectedIpcEnv{
				ipcUseSocket:             "true",
				ipcConfigRefreshInterval: "60",
			},
			assertions: verifyOtelAgentEnvVars,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, tt.command)
			assert.Nil(t, err, "couldn't render template")
			tt.assertions(t, manifest, tt.expectedIpcEnv)
		})
	}
}

func verifyOtelAgentEnvVars(t *testing.T, manifest string, expectedIpcEnv ExpectedIpcEnv) {
	var deployment appsv1.DaemonSet
	common.Unmarshal(t, manifest, &deployment)
	// otel agent
	otelAgentContainer, ok := getContainer(t, deployment.Spec.Template.Spec.Containers, "otel-agent")
	assert.True(t, ok)
	coreEnvs := getEnvVarMap(otelAgentContainer.Env)
	assert.Equal(t, expectedIpcEnv.ipcPort, coreEnvs[DDAgentIpcPort])
	assert.Equal(t, expectedIpcEnv.ipcUseSocket, coreEnvs[DDAgentIpcUseSocket])
	assert.Equal(t, expectedIpcEnv.ipcConfigRefreshInterval, coreEnvs[DDAgentIpcConfigRefreshInterval])

	// core agent
	coreAgentContainer, ok := getContainer(t, deployment.Spec.Template.Spec.Containers, "agent")
	assert.True(t, ok)
	coreEnvs = getEnvVarMap(coreAgentContainer.Env)
	assert.Equal(t, expectedIpcEnv.ipcPort, coreEnvs[DDAgentIpcPort])
	assert.Equal(t, expectedIpcEnv.ipcUseSocket, coreEnvs[DDAgentIpcUseSocket])
	assert.Equal(t, expectedIpcEnv.ipcConfigRefreshInterval, coreEnvs[DDAgentIpcConfigRefreshInterval])
}

func Test_ddotCollectorImage(t *testing.T) {
	tests := []struct {
		name         string
		command      common.HelmCommand
		expectError  bool
		errorMessage string
		assertion    func(t *testing.T, manifest string)
	}{
		{
			name: "useStandaloneImage true with agent version 7.67.0",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7.67.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.67.0")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.67.0")
			},
		},
		{
			name: "useStandaloneImage true with agent version 7.68.0",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7.68.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.68.0")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.68.0")
			},
		},
		{
			name: "useStandaloneImage true with latest agent tag",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "latest",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:latest")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:latest")
			},
		},
		{
			name: "useStandaloneImage true with latest-jmx agent tag",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "latest-jmx",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:latest-jmx")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:latest")
			},
		},
		{
			name: "useStandaloneImage true with latest agent tag and jmx tagSuffix",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "latest",
					"agents.image.tagSuffix":                   "jmx",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:latest-jmx")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:latest")
			},
		},
		{
			name: "useStandaloneImage true with floating 7 agent tag",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7")
			},
		},
		{
			name: "useStandaloneImage true with floating 7-jmx agent tag",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7-jmx",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7-jmx")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7")
			},
		},
		{
			name: "useStandaloneImage true with floating 7 agent tag and jmx tagSuffix",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7",
					"agents.image.tagSuffix":                   "jmx",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7-jmx")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7")
			},
		},
		{
			name: "useStandaloneImage true with latest agent tag and full tagSuffix",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "latest",
					"agents.image.tagSuffix":                   "full",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:latest-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:latest")
			},
		},
		{
			name: "useStandaloneImage true with latest agent tag and FIPS",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "latest",
					"useFIPSAgent":                             "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:latest-fips")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:latest-fips")
			},
		},
		{
			name: "useStandaloneImage true with latest agent tag, jmx tagSuffix and FIPS",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "latest",
					"agents.image.tagSuffix":                   "jmx",
					"useFIPSAgent":                             "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:latest-fips-jmx")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:latest-fips")
			},
		},
		{
			name: "useStandaloneImage true with latest agent tag, full tagSuffix and FIPS",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "latest",
					"agents.image.tagSuffix":                   "full",
					"useFIPSAgent":                             "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:latest-fips-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:latest-fips")
			},
		},
		{
			name: "useStandaloneImage true with floating 7 agent tag and full tagSuffix",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7",
					"agents.image.tagSuffix":                   "full",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7")
			},
		},
		{
			name: "useStandaloneImage true with floating 7 agent tag and FIPS",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7",
					"useFIPSAgent":                             "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7-fips")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7-fips")
			},
		},
		{
			name: "useStandaloneImage true with floating 7 agent tag, jmx tagSuffix and FIPS",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7",
					"agents.image.tagSuffix":                   "jmx",
					"useFIPSAgent":                             "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7-fips-jmx")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7-fips")
			},
		},
		{
			name: "useStandaloneImage true with floating 7 agent tag, full tagSuffix and FIPS",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7",
					"agents.image.tagSuffix":                   "full",
					"useFIPSAgent":                             "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7-fips-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7-fips")
			},
		},
		{
			name: "useStandaloneImage true with agent version 7.66.0 should fail",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7.66.0",
				},
			},
			expectError:  true,
			errorMessage: "datadog.otelCollector.useStandaloneImage is only supported for agent versions 7.67.0+",
		},
		{
			name: "useStandaloneImage true with tagSuffix full should still use the standalone image without the tagSuffix",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tagSuffix":                   "full",
					"agents.image.tag":                         "7.67.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.67.0-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.67.0")
			},
		},
		{
			name: "useStandaloneImage false with tagSuffix full",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "false",
					"agents.image.tagSuffix":                   "full",
					"agents.image.tag":                         "7.66.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.66.0-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/agent:7.66.0-full")
			},
		},
		{
			name: "useStandaloneImage false without tagSuffix full should not fail even if the tag is broken",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "false",
					"agents.image.tag":                         "7.67.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.67.0")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/agent:7.67.0")
			},
		},
		{
			name: "useStandaloneImage false with incorrect tagSuffix should fail",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "false",
					"agents.image.tagSuffix":                   "full",
					"agents.image.tag":                         "7.66.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.66.0-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/agent:7.66.0-full")
			},
		},
		{
			name: "useStandaloneImage false with -full suffix in tag should use agent image",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "false",
					"agents.image.tag":                         "7.67.0-full",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.67.0-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/agent:7.67.0-full")
			},
		},
		{
			name: "useStandaloneImage true with -full suffix in tag and version >= 7.67.0 should fail",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7.67.0-full",
				},
			},
			expectError:  true,
			errorMessage: "Setting `7.X.Y-full` in `agents.image.tag` with `datadog.otelCollector.useStandaloneImage=true` is not supported for agent versions >= 7.67.0.",
		},
		{
			name: "useStandaloneImage true with FIPS and version below 7.78 should fail",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"useFIPSAgent":                             "true",
					"agents.image.tag":                         "7.77.0",
				},
			},
			expectError:  true,
			errorMessage: "The standalone FIPS ddot-collector image is not available before 7.78.0",
		},
		{
			name: "useStandaloneImage true with FIPS and version 7.78 should use fips image",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"useFIPSAgent":                             "true",
					"agents.image.tag":                         "7.78.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.78.0-fips")
			},
		},
		{
			name: "useStandaloneImage true with FIPS and version below 7.78 and doNotCheckTag should succeed",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"useFIPSAgent":                             "true",
					"agents.image.tag":                         "7.77.0",
					"agents.image.doNotCheckTag":               "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.77.0-fips")
			},
		},
		{
			name: "useStandaloneImage true with -full suffix in tag and version < 7.67.0 should use agent image",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7.66.0-full",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.66.0-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/agent:7.66.0-full")
			},
		},
		{
			name: "useStandaloneImage true with non-semver agent tag and doNotCheckTag should use the agent tag",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "custom-build",
					"agents.image.doNotCheckTag":               "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:custom-build")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:custom-build")
			},
		},
		{
			name: "useStandaloneImage true with agent version below 7.67 and doNotCheckTag should use the standalone image",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7.66.0",
					"agents.image.doNotCheckTag":               "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.66.0")
			},
		},
		{
			name: "useStandaloneImage true with non-semver -full agent tag and doNotCheckTag should use agent image",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "custom-build-full",
					"agents.image.doNotCheckTag":               "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:custom-build-full")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/agent:custom-build-full")
			},
		},
		{
			name: "otelCollector.image.tag overrides the agent tag",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7.78.0",
					"datadog.otelCollector.image.tag":          "7.79.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.78.0")
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.79.0")
			},
		},
		{
			name: "otelCollector.image.tag below 7.67 should fail",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7.78.0",
					"datadog.otelCollector.image.tag":          "7.66.0",
				},
			},
			expectError:  true,
			errorMessage: "datadog.otelCollector.useStandaloneImage is only supported for agent versions 7.67.0+",
		},
		{
			name: "otelCollector.image repository and non-semver tag with otelCollector.image.doNotCheckTag",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":              "datadog-secret",
					"datadog.appKeyExistingSecret":              "datadog-secret",
					"datadog.otelCollector.enabled":             "true",
					"datadog.otelCollector.useStandaloneImage":  "true",
					"agents.image.tag":                          "7.78.0",
					"datadog.otelCollector.image.repository":    "registry.example.com/team/ddot-collector",
					"datadog.otelCollector.image.tag":           "custom-build",
					"datadog.otelCollector.image.doNotCheckTag": "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyAgentImage(t, manifest, "registry.datadoghq.com/agent:7.78.0")
				verifyOtelImage(t, manifest, "registry.example.com/team/ddot-collector:custom-build")
			},
		},
		{
			name: "otelCollector.image.digest takes precedence over the tag",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"agents.image.tag":                         "7.78.0",
					"datadog.otelCollector.image.digest":       "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
			},
		},
		{
			name: "otelCollector.image.tag 7.78 with FIPS and agent version below 7.78 should use fips image",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":             "datadog-secret",
					"datadog.appKeyExistingSecret":             "datadog-secret",
					"datadog.otelCollector.enabled":            "true",
					"datadog.otelCollector.useStandaloneImage": "true",
					"useFIPSAgent":                             "true",
					"agents.image.tag":                         "7.77.0",
					"datadog.otelCollector.image.tag":          "7.78.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyOtelImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.78.0-fips")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, tt.command)

			if tt.expectError {
				assert.Error(t, err, "expected an error but got none")
				if err != nil {
					assert.Contains(t, err.Error(), tt.errorMessage, "error message should contain expected text")
				}
			} else {
				assert.NoError(t, err, "expected no error but got: %v", err)
				if err == nil && tt.assertion != nil {
					tt.assertion(t, manifest)
				}
			}
		})
	}
}

func verifyOtelImage(t *testing.T, manifest string, expectedImage string) {
	var deployment appsv1.DaemonSet
	common.Unmarshal(t, manifest, &deployment)

	otelAgentContainer, ok := getContainer(t, deployment.Spec.Template.Spec.Containers, "otel-agent")
	assert.True(t, ok, "should find otel-agent container")

	assert.Equal(t, expectedImage, otelAgentContainer.Image, "should use exact expected otel image")
}

func Test_ddotCollectorGatewayImage(t *testing.T) {
	tests := []struct {
		name         string
		command      common.HelmCommand
		expectError  bool
		errorMessage string
		assertion    func(t *testing.T, manifest string)
	}{
		{
			name: "gateway with FIPS and version below 7.78 should fail",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/otel-agent-gateway-deployment.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret": "datadog-secret",
					"datadog.appKeyExistingSecret": "datadog-secret",
					"otelAgentGateway.enabled":     "true",
					"useFIPSAgent":                 "true",
					"agents.image.tag":             "7.77.0",
				},
			},
			expectError:  true,
			errorMessage: "The standalone FIPS ddot-collector gateway image is not available before 7.78.0",
		},
		{
			name: "gateway with FIPS and version 7.78 should use fips image",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/otel-agent-gateway-deployment.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret": "datadog-secret",
					"datadog.appKeyExistingSecret": "datadog-secret",
					"otelAgentGateway.enabled":     "true",
					"useFIPSAgent":                 "true",
					"agents.image.tag":             "7.78.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyGatewayImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.78.0-fips")
			},
		},
		{
			name: "gateway with FIPS and version below 7.78 and doNotCheckTag should succeed",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/otel-agent-gateway-deployment.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret":         "datadog-secret",
					"datadog.appKeyExistingSecret":         "datadog-secret",
					"otelAgentGateway.enabled":             "true",
					"useFIPSAgent":                         "true",
					"agents.image.tag":                     "7.77.0",
					"otelAgentGateway.image.doNotCheckTag": "true",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyGatewayImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.77.0-fips")
			},
		},
		{
			name: "gateway with FIPS and custom image tag and version below 7.78 should fail",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/otel-agent-gateway-deployment.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret": "datadog-secret",
					"datadog.appKeyExistingSecret": "datadog-secret",
					"otelAgentGateway.enabled":     "true",
					"useFIPSAgent":                 "true",
					"agents.image.tag":             "7.80.0",
					"otelAgentGateway.image.tag":   "7.77.0",
				},
			},
			expectError:  true,
			errorMessage: "The standalone FIPS ddot-collector gateway image is not available before 7.78.0",
		},
		{
			name: "gateway with FIPS and custom image tag above 7.78 should use fips image",
			command: common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/otel-agent-gateway-deployment.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides: map[string]string{
					"datadog.apiKeyExistingSecret": "datadog-secret",
					"datadog.appKeyExistingSecret": "datadog-secret",
					"otelAgentGateway.enabled":     "true",
					"useFIPSAgent":                 "true",
					"agents.image.tag":             "7.76.0",
					"otelAgentGateway.image.tag":   "7.78.0",
				},
			},
			expectError: false,
			assertion: func(t *testing.T, manifest string) {
				verifyGatewayImage(t, manifest, "registry.datadoghq.com/ddot-collector:7.78.0-fips")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, tt.command)

			if tt.expectError {
				assert.Error(t, err, "expected an error but got none")
				if err != nil {
					assert.Contains(t, err.Error(), tt.errorMessage, "error message should contain expected text")
				}
			} else {
				assert.NoError(t, err, "expected no error but got: %v", err)
				if err == nil && tt.assertion != nil {
					tt.assertion(t, manifest)
				}
			}
		})
	}
}

func verifyGatewayImage(t *testing.T, manifest string, expectedImage string) {
	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)

	otelAgentContainer, ok := getContainer(t, deployment.Spec.Template.Spec.Containers, "otel-agent")
	assert.True(t, ok, "should find otel-agent container")

	assert.Equal(t, expectedImage, otelAgentContainer.Image, "should use exact expected gateway image")
}

func verifyAgentImage(t *testing.T, manifest string, expectedImage string) {
	var deployment appsv1.DaemonSet
	common.Unmarshal(t, manifest, &deployment)

	agentContainer, ok := getContainer(t, deployment.Spec.Template.Spec.Containers, "agent")
	assert.True(t, ok, "should find otel-agent container")

	assert.Equal(t, expectedImage, agentContainer.Image, "should use exact expected agent image")
}

func Test_otelAgentK8sNodeName(t *testing.T) {
	tests := []struct {
		name          string
		overrides     map[string]string
		expectedValue string
		expectedField string
	}{
		{
			name:          "K8S_NODE_NAME from spec.nodeName by default",
			overrides:     map[string]string{},
			expectedField: "spec.nodeName",
		},
		{
			name: "K8S_NODE_NAME defined by the user in agents.containers.otelAgent.env isn't duplicated",
			overrides: map[string]string{
				"agents.containers.otelAgent.env[0].name":  "K8S_NODE_NAME",
				"agents.containers.otelAgent.env[0].value": "custom",
			},
			expectedValue: "custom",
		},
		{
			name: "K8S_NODE_NAME defined by the user in datadog.envDict isn't duplicated",
			overrides: map[string]string{
				"datadog.envDict.K8S_NODE_NAME": "custom",
			},
			expectedValue: "custom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret":  "datadog-secret",
				"datadog.appKeyExistingSecret":  "datadog-secret",
				"datadog.otelCollector.enabled": "true",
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
			assert.Nil(t, err, "couldn't render template")

			var daemonset appsv1.DaemonSet
			common.Unmarshal(t, manifest, &daemonset)
			otelAgentContainer, ok := getContainer(t, daemonset.Spec.Template.Spec.Containers, "otel-agent")
			assert.True(t, ok)

			count := 0
			for _, envVar := range otelAgentContainer.Env {
				if envVar.Name != "K8S_NODE_NAME" {
					continue
				}
				count++
				if tt.expectedField != "" {
					if assert.NotNil(t, envVar.ValueFrom) && assert.NotNil(t, envVar.ValueFrom.FieldRef) {
						assert.Equal(t, tt.expectedField, envVar.ValueFrom.FieldRef.FieldPath)
					}
				} else {
					assert.Equal(t, tt.expectedValue, envVar.Value)
				}
			}
			assert.Equal(t, 1, count, "K8S_NODE_NAME must be defined once in the otel-agent container")
		})
	}
}

func Test_ddotCollectorImageOverrides(t *testing.T) {
	const digest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
	tests := []struct {
		name      string
		overrides map[string]string
		// otelImage is empty when the provider has no otel-agent container
		otelImage string
		ipcSocket bool
	}{
		{
			name:      "collector tag without IPC socket support uses TCP",
			overrides: map[string]string{"agents.image.tag": "7.86.2", "datadog.otelCollector.image.tag": "7.84.0"},
			otelImage: "registry.datadoghq.com/ddot-collector:7.84.0",
		},
		{
			name:      "collector tag with IPC socket support uses the socket",
			overrides: map[string]string{"agents.image.tag": "7.86.2", "datadog.otelCollector.image.tag": "7.85.0"},
			otelImage: "registry.datadoghq.com/ddot-collector:7.85.0",
			ipcSocket: true,
		},
		{
			name:      "collector digest applies with a -full agent tag",
			overrides: map[string]string{"agents.image.tag": "7.86.2-full", "datadog.otelCollector.image.digest": digest},
			otelImage: "registry.datadoghq.com/ddot-collector@" + digest,
			ipcSocket: true,
		},
		{
			name: "GKE Autopilot with WorkloadAllowlist",
			overrides: map[string]string{
				"providers.gke.autopilot":           "true",
				"datadog.envDict.HELM_FORCE_RENDER": "true",
				"datadog.otelCollector.image.tag":   "7.80.0",
			},
			otelImage: "gcr.io/datadoghq/ddot-collector:7.80.0",
		},
		{
			name: "GKE Autopilot without WorkloadAllowlist",
			overrides: map[string]string{
				"providers.gke.autopilot":           "true",
				"datadog.envDict.HELM_FORCE_RENDER": "false",
				"datadog.otelCollector.image.tag":   "7.80.0",
			},
			otelImage: "gcr.io/datadoghq/ddot-collector:7.80.0",
		},
		{
			name:      "GKE GDC has no otel-agent container",
			overrides: map[string]string{"providers.gke.gdc": "true", "datadog.otelCollector.image.tag": "7.80.0"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overrides := map[string]string{
				"datadog.apiKeyExistingSecret":             "datadog-secret",
				"datadog.appKeyExistingSecret":             "datadog-secret",
				"datadog.otelCollector.enabled":            "true",
				"datadog.otelCollector.useStandaloneImage": "true",
			}
			for key, value := range tt.overrides {
				overrides[key] = value
			}
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog",
				ChartPath:   "../../charts/datadog",
				ShowOnly:    []string{"templates/daemonset.yaml"},
				Values:      []string{"../../charts/datadog/values.yaml"},
				Overrides:   overrides,
			})
			if !assert.NoError(t, err) {
				return
			}

			var daemonset appsv1.DaemonSet
			common.Unmarshal(t, manifest, &daemonset)
			otelAgent, ok := getContainer(t, daemonset.Spec.Template.Spec.Containers, "otel-agent")
			assert.Equal(t, tt.otelImage != "", ok)
			if !ok {
				return
			}
			assert.Equal(t, tt.otelImage, otelAgent.Image)

			// the Agent and the collector have to agree on the IPC transport
			coreAgent, ok := getContainer(t, daemonset.Spec.Template.Spec.Containers, "agent")
			assert.True(t, ok)
			for _, container := range []corev1.Container{coreAgent, otelAgent} {
				env := map[string]string{}
				for _, variable := range container.Env {
					env[variable.Name] = variable.Value
				}
				_, useSocket := env[DDAgentIpcUseSocket]
				_, usePort := env[DDAgentIpcPort]
				assert.Equal(t, tt.ipcSocket, useSocket, container.Name)
				assert.Equal(t, !tt.ipcSocket, usePort, container.Name)
			}
		})
	}
}
