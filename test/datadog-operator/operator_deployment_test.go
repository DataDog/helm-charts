package datadog_operator

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/DataDog/helm-charts/test/common"
)

// This test will produce two renderings for two versions of DatadogAgent.
// Will convert v1alpha1 to v2alpha1 and compare to rendered v2alpha1.
//
// Rendering is done by Terratest, for below inputs it will run helm command:
//
// helm template --set useV2alpha1=false \
//	             --show-only "templates/datadogagent.yaml \
//	             -f ../k8s/datadog-agent-with-operator/values/staging.yaml \
//	             -f ../charts/.common_lint_values.yaml \
//	             datadog-operator "[path to the charts folder]/datadog-agent-with-operator"

const (
	SkipTest = false
)

func Test_operator_chart(t *testing.T) {
	tests := []struct {
		name       string
		command    common.HelmCommand
		assertions func(t *testing.T, manifest string)
		skipTest   bool
	}{
		{
			name: "Verify Operator 1.0 deployment",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   map[string]string{},
			},
			assertions: verifyDeployment,
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux default without site renders true",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   map[string]string{},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("true"),
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux default on AP1 renders true",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"site": "ap1.datadoghq.com",
				},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("true"),
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux default on AP2 renders true",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"site": "ap2.datadoghq.com",
				},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("true"),
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux false renders false on AP2",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"site":                          "ap2.datadoghq.com",
					"defaultDataPlaneEnabled.linux": "false",
				},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("false"),
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux default on EU site renders true",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"site": "datadoghq.eu",
				},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("true"),
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux false renders false on EU site",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"site":                          "datadoghq.eu",
					"defaultDataPlaneEnabled.linux": "false",
				},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("false"),
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux true renders true on any site",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"site":                          "datadoghq.eu",
					"defaultDataPlaneEnabled.linux": "true",
				},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("true"),
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux false renders false on AP1",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"site":                          "ap1.datadoghq.com",
					"defaultDataPlaneEnabled.linux": "false",
				},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("false"),
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux auto is accepted as true",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"site":                          "datadoghq.eu",
					"defaultDataPlaneEnabled.linux": "auto",
				},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("true"),
			skipTest:   SkipTest,
		},
		{
			name: "defaultDataPlaneEnabled linux env override is not duplicated",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"site":         "ap1.datadoghq.com",
					"env[0].name":  "DD_DEFAULT_DATA_PLANE_LINUX_ENABLED",
					"env[0].value": "false",
				},
			},
			assertions: verifyDefaultDataPlaneLinuxEnabled("false"),
			skipTest:   SkipTest,
		},
		{
			name: "statePolling enabled by default renders DD_STATE_POLLING_ENABLED true",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   map[string]string{},
			},
			assertions: verifyEnvValues("DD_STATE_POLLING_ENABLED", []string{"true"}),
			skipTest:   SkipTest,
		},
		{
			name: "statePolling disabled renders DD_STATE_POLLING_ENABLED false",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"statePolling.enabled": "false",
				},
			},
			assertions: verifyEnvValues("DD_STATE_POLLING_ENABLED", []string{"false"}),
			skipTest:   SkipTest,
		},
		{
			name: "statePolling enabled as a string renders the boolean value",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				OverridesJson: map[string]string{
					"statePolling.enabled": `"false"`,
				},
			},
			assertions: verifyEnvValues("DD_STATE_POLLING_ENABLED", []string{"false"}),
			skipTest:   SkipTest,
		},
		{
			name: "statePolling enabled null renders DD_STATE_POLLING_ENABLED true",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				OverridesJson: map[string]string{
					"statePolling.enabled": "null",
				},
			},
			assertions: verifyEnvValues("DD_STATE_POLLING_ENABLED", []string{"true"}),
			skipTest:   SkipTest,
		},
		{
			name: "statePolling key missing (reuse-values upgrade) renders DD_STATE_POLLING_ENABLED true",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				OverridesJson: map[string]string{
					"statePolling": "null",
				},
			},
			assertions: verifyEnvValues("DD_STATE_POLLING_ENABLED", []string{"true"}),
			skipTest:   SkipTest,
		},
		{
			name: "statePolling env override is not duplicated",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"env[0].name":  "DD_STATE_POLLING_ENABLED",
					"env[0].value": "false",
				},
			},
			assertions: verifyEnvValues("DD_STATE_POLLING_ENABLED", []string{"false"}),
			skipTest:   SkipTest,
		},
		{
			name: "statePolling is not rendered before Operator 1.33.0",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag": "1.32.0",
				},
			},
			assertions: verifyEnvValues("DD_STATE_POLLING_ENABLED", nil),
			skipTest:   SkipTest,
		},
		{
			name: "workloadIdentity is not rendered by default",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag": "1.34.0",
				},
			},
			assertions: verifyWorkloadIdentityEnv(nil, nil, nil),
			skipTest:   SkipTest,
		},
		{
			name: "workloadIdentity renders the org UUID and region",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":                   "1.34.0",
					"workloadIdentity.enabled":    "true",
					"workloadIdentity.orgUUID":    "00000000-0000-0000-0000-000000000000",
					"workloadIdentity.aws.region": "eu-west-1",
				},
			},
			assertions: verifyWorkloadIdentityEnv([]string{"00000000-0000-0000-0000-000000000000"}, []string{"aws"}, []string{"eu-west-1"}),
			skipTest:   SkipTest,
		},
		{
			name: "workloadIdentity without a region renders only the org UUID",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":                "1.34.0",
					"workloadIdentity.enabled": "true",
					"workloadIdentity.orgUUID": "00000000-0000-0000-0000-000000000000",
				},
			},
			assertions: verifyWorkloadIdentityEnv([]string{"00000000-0000-0000-0000-000000000000"}, []string{"aws"}, nil),
			skipTest:   SkipTest,
		},
		{
			name: "workloadIdentity env overrides are not duplicated",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":                   "1.34.0",
					"workloadIdentity.enabled":    "true",
					"workloadIdentity.orgUUID":    "00000000-0000-0000-0000-000000000000",
					"workloadIdentity.aws.region": "eu-west-1",
					"env[0].name":                 "DD_DELEGATED_AUTH_ORG_UUID",
					"env[0].value":                "11111111-1111-1111-1111-111111111111",
					"env[1].name":                 "DD_DELEGATED_AUTH_AWS_REGION",
					"env[1].value":                "us-west-2",
					"env[2].name":                 "DD_DELEGATED_AUTH_PROVIDER",
					"env[2].value":                "AWS",
				},
			},
			assertions: verifyWorkloadIdentityEnv([]string{"11111111-1111-1111-1111-111111111111"}, []string{"AWS"}, []string{"us-west-2"}),
			skipTest:   SkipTest,
		},
		{
			name: "workloadIdentity envDict overrides are not duplicated",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":                            "1.34.0",
					"workloadIdentity.enabled":             "true",
					"workloadIdentity.orgUUID":             "00000000-0000-0000-0000-000000000000",
					"workloadIdentity.aws.region":          "eu-west-1",
					"envDict.DD_DELEGATED_AUTH_ORG_UUID":   "11111111-1111-1111-1111-111111111111",
					"envDict.DD_DELEGATED_AUTH_AWS_REGION": "us-west-2",
				},
			},
			assertions: verifyWorkloadIdentityEnv([]string{"11111111-1111-1111-1111-111111111111"}, []string{"aws"}, []string{"us-west-2"}),
			skipTest:   SkipTest,
		},
		{
			name: "workloadIdentity is not rendered before Operator 1.34.0",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":                "1.33.0",
					"workloadIdentity.enabled": "true",
					"workloadIdentity.orgUUID": "00000000-0000-0000-0000-000000000000",
				},
			},
			assertions: verifyWorkloadIdentityEnv(nil, nil, nil),
			skipTest:   SkipTest,
		},
		{
			name: "secret backend options are not rendered by default",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag": "1.34.0",
				},
			},
			assertions: verifySecretBackendArgs(nil),
			skipTest:   SkipTest,
		},
		{
			name: "secret backend options render on Operator 1.34.0",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":                                "1.34.0",
					"secretBackend.type":                       "k8s.secrets",
					"secretBackend.allowedNamespaces[0]":       "shared",
					"secretBackend.allowedNamespaces[1]":       "team-a",
					"secretBackend.resourceReferences.enabled": "true",
				},
				OverridesJson: map[string]string{
					"secretBackend.config": `{"timeout":10,"name":"a \"b\""}`,
				},
			},
			assertions: verifySecretBackendArgs([]string{
				"-secretBackendType=k8s.secrets",
				`-secretBackendConfig={"name":"a \"b\"","timeout":10}`,
				"-secretAllowedNamespaces=shared,team-a",
				"-resourceSecretReferencesEnabled=true",
			}),
			skipTest: SkipTest,
		},
		{
			name: "secret reference options are not rendered before Operator 1.34.0",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":                                "1.33.0",
					"secretBackend.type":                       "k8s.secrets",
					"secretBackend.allowedNamespaces[0]":       "shared",
					"secretBackend.resourceReferences.enabled": "true",
				},
			},
			assertions: verifySecretBackendArgs([]string{"-secretBackendType=k8s.secrets"}),
			skipTest:   SkipTest,
		},
		{
			name: "secret backend type is not rendered before Operator 1.32.0",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":          "1.31.0",
					"secretBackend.type": "k8s.secrets",
				},
				OverridesJson: map[string]string{
					"secretBackend.config": `{"timeout":10}`,
				},
			},
			assertions: verifySecretBackendArgs(nil),
			skipTest:   SkipTest,
		},
		{
			name: "secret backend keys missing (reuse-values upgrade) renders",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag": "1.34.0",
				},
				OverridesJson: map[string]string{
					"secretBackend.resourceReferences": "null",
				},
			},
			assertions: verifySecretBackendArgs(nil),
			skipTest:   SkipTest,
		},
		{
			name: "Rendering all does not fail",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   map[string]string{},
			},
			assertions: verifyAll,
			skipTest:   SkipTest,
		},
		{
			name: "ExtendedDaemonSet support renders its flag when enabled on Operator 1.30.0",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":                "1.30.0",
					"supportExtendedDaemonset": "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				var deployment appsv1.Deployment
				common.Unmarshal(t, manifest, &deployment)
				operatorContainer := deployment.Spec.Template.Spec.Containers[0]
				assert.Contains(t, operatorContainer.Args, "-supportExtendedDaemonset=true")
			},
			skipTest: SkipTest,
		},
		{
			name: "ExtendedDaemonSet support does not render its flag on Operator 1.31.0",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":                "1.31.0",
					"supportExtendedDaemonset": "true",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				var deployment appsv1.Deployment
				common.Unmarshal(t, manifest, &deployment)
				operatorContainer := deployment.Spec.Template.Spec.Containers[0]
				assert.NotContains(t, operatorContainer.Args, "-supportExtendedDaemonset=false")
				assert.NotContains(t, operatorContainer.Args, "-supportExtendedDaemonset=true")
			},
			skipTest: SkipTest,
		},
		{
			name: "ExtendedDaemonSet support does not render its flag when explicitly disabled",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"supportExtendedDaemonset": "false",
				},
			},
			assertions: func(t *testing.T, manifest string) {
				var deployment appsv1.Deployment
				common.Unmarshal(t, manifest, &deployment)
				operatorContainer := deployment.Spec.Template.Spec.Containers[0]
				assert.NotContains(t, operatorContainer.Args, "-supportExtendedDaemonset=false")
				assert.NotContains(t, operatorContainer.Args, "-supportExtendedDaemonset=true")
			},
			skipTest: SkipTest,
		},
		{
			name: "livenessProbe is correctly configured",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   map[string]string{},
			},
			assertions: verifyLivenessProbe,
			skipTest:   SkipTest,
		},
		{
			name: "livenessProbe is correctly overriden",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"livenessProbe.timeoutSeconds":   "20",
					"livenessProbe.periodSeconds":    "20",
					"livenessProbe.failureThreshold": "3",
				},
			},
			assertions: verifyLivenessProbeOverride,
			skipTest:   SkipTest,
		},
		{
			name: "Watch namespaces correctly set",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"watchNamespaces":        "{common1,common2}",
					"watchNamespacesAgent":   "{dda-ns}",
					"watchNamespacesMonitor": "{monitor-ns}",
					"watchNamespacesSLO":     "{}",
				},
			},
			assertions: verifyWatchNamespaces,
			skipTest:   SkipTest,
		},
		{
			name: "Operator image tag with digest",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"image.tag":   "1.18.0@sha256:0000",
					"toolVersion": "unknown",
				},
			},
			skipTest: SkipTest,
			assertions: func(t *testing.T, manifest string) {
				var deployment appsv1.Deployment
				common.Unmarshal(t, manifest, &deployment)
				assert.Equal(t, 1, len(deployment.Spec.Template.Spec.Containers))
				operatorContainer := deployment.Spec.Template.Spec.Containers[0]
				assert.Equal(t, "registry.datadoghq.com/operator:1.18.0@sha256:0000", operatorContainer.Image)
				installToolEnv := FindEnvVarByName(operatorContainer.Env, "DD_TOOL_VERSION")
				assert.Equal(t, "unknown", installToolEnv.Value)
			},
		},
		{
			name: "untaintController disabled by default",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   map[string]string{},
			},
			skipTest: SkipTest,
			assertions: func(t *testing.T, manifest string) {
				var deployment appsv1.Deployment
				common.Unmarshal(t, manifest, &deployment)
				operatorContainer := deployment.Spec.Template.Spec.Containers[0]
				assert.Contains(t, operatorContainer.Args, "-untaintControllerEnabled=false")
				assert.NotContains(t, operatorContainer.Args, "-untaintControllerEnabled=true")
				// waitForCSIDriver flag and tuning env vars only render when the controller is enabled.
				assert.NotContains(t, operatorContainer.Args, "-untaintControllerWaitForCSIDriver=false")
				assert.Nil(t, FindEnvVarByName(operatorContainer.Env, "DD_UNTAINT_CONTROLLER_TIMEOUT"))
				assert.Nil(t, FindEnvVarByName(operatorContainer.Env, "DD_UNTAINT_CONTROLLER_EVENTS_ENABLED"))
			},
		},
		{
			name: "untaintController enabled sets flags",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"untaintController.enabled": "true",
				},
			},
			skipTest: SkipTest,
			assertions: func(t *testing.T, manifest string) {
				var deployment appsv1.Deployment
				common.Unmarshal(t, manifest, &deployment)
				operatorContainer := deployment.Spec.Template.Spec.Containers[0]
				assert.Contains(t, operatorContainer.Args, "-untaintControllerEnabled=true")
				assert.Contains(t, operatorContainer.Args, "-untaintControllerWaitForCSIDriver=false")
				// Tuning env vars are omitted (operator defaults apply) unless explicitly set.
				assert.Nil(t, FindEnvVarByName(operatorContainer.Env, "DD_UNTAINT_CONTROLLER_TIMEOUT"))
				assert.Nil(t, FindEnvVarByName(operatorContainer.Env, "DD_UNTAINT_CONTROLLER_EVENTS_ENABLED"))
			},
		},
		{
			name: "untaintController full configuration",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"untaintController.enabled":           "true",
					"untaintController.waitForCSIDriver":  "true",
					"untaintController.timeout":           "2m",
					"untaintController.schedulingTimeout": "3m",
					"untaintController.timeoutPolicy":     "keep",
					"untaintController.eventsEnabled":     "true",
				},
			},
			skipTest: SkipTest,
			assertions: func(t *testing.T, manifest string) {
				var deployment appsv1.Deployment
				common.Unmarshal(t, manifest, &deployment)
				operatorContainer := deployment.Spec.Template.Spec.Containers[0]
				assert.Contains(t, operatorContainer.Args, "-untaintControllerEnabled=true")
				assert.Contains(t, operatorContainer.Args, "-untaintControllerWaitForCSIDriver=true")

				timeout := FindEnvVarByName(operatorContainer.Env, "DD_UNTAINT_CONTROLLER_TIMEOUT")
				assert.NotNil(t, timeout)
				assert.Equal(t, "2m", timeout.Value)
				schedulingTimeout := FindEnvVarByName(operatorContainer.Env, "DD_UNTAINT_CONTROLLER_SCHEDULING_TIMEOUT")
				assert.NotNil(t, schedulingTimeout)
				assert.Equal(t, "3m", schedulingTimeout.Value)
				timeoutPolicy := FindEnvVarByName(operatorContainer.Env, "DD_UNTAINT_CONTROLLER_TIMEOUT_POLICY")
				assert.NotNil(t, timeoutPolicy)
				assert.Equal(t, "keep", timeoutPolicy.Value)
				eventsEnabled := FindEnvVarByName(operatorContainer.Env, "DD_UNTAINT_CONTROLLER_EVENTS_ENABLED")
				assert.NotNil(t, eventsEnabled)
				assert.Equal(t, "true", eventsEnabled.Value)
			},
		},
		{
			name: "datadogBYOCCluster disabled by default renders no BYOC RBAC",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   map[string]string{},
			},
			skipTest: SkipTest,
			assertions: func(t *testing.T, manifest string) {
				assert.NotContains(t, manifest, "datadog-operator-byoc")
				assert.NotContains(t, manifest, "-datadogBYOCClusterEnabled")
			},
		},
		{
			name: "datadogBYOCCluster enabled sets flag and renders BYOC RBAC",
			command: common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides: map[string]string{
					"datadogBYOCCluster.enabled": "true",
				},
			},
			skipTest: SkipTest,
			assertions: func(t *testing.T, manifest string) {
				assert.Contains(t, manifest, "-datadogBYOCClusterEnabled=true")
				assert.Contains(t, manifest, "name: datadog-operator-byoc")
			},
		},
	}

	for _, tt := range tests {
		if tt.skipTest {
			continue
		}
		t.Run(tt.name, func(t *testing.T) {
			manifest, err1 := common.RenderChart(t, tt.command)
			assert.Nil(t, err1, "can't render template", "command", tt.command)
			tt.assertions(t, manifest)
		})
	}
}

func Test_operator_chart_defaultDataPlaneEnabled_invalid(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog-operator",
		ChartPath:   "../../charts/datadog-operator",
		ShowOnly:    []string{"templates/deployment.yaml"},
		Values:      []string{"../../charts/datadog-operator/values.yaml"},
		Overrides: map[string]string{
			"defaultDataPlaneEnabled.linux": "yes",
		},
	})
	assert.ErrorContains(t, err, `defaultDataPlaneEnabled.linux must be true or false; got "yes"`)
}

func Test_operator_chart_statePolling_invalid(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog-operator",
		ChartPath:   "../../charts/datadog-operator",
		ShowOnly:    []string{"templates/deployment.yaml"},
		Values:      []string{"../../charts/datadog-operator/values.yaml"},
		Overrides: map[string]string{
			"statePolling.enabled": "no",
		},
	})
	assert.ErrorContains(t, err, `statePolling.enabled must be true or false; got "no"`)
}

func Test_operator_chart_workloadIdentity_requiresOrgUUID(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog-operator",
		ChartPath:   "../../charts/datadog-operator",
		ShowOnly:    []string{"templates/deployment.yaml"},
		Values:      []string{"../../charts/datadog-operator/values.yaml"},
		Overrides: map[string]string{
			"workloadIdentity.enabled": "true",
		},
	})
	assert.ErrorContains(t, err, "workloadIdentity.orgUUID is required when workloadIdentity.enabled is true")
}

func Test_operator_chart_workloadIdentity_rejectsBlankOrgUUID(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog-operator",
		ChartPath:   "../../charts/datadog-operator",
		ShowOnly:    []string{"templates/deployment.yaml"},
		Values:      []string{"../../charts/datadog-operator/values.yaml"},
		Overrides: map[string]string{
			"image.tag":                "1.34.0",
			"workloadIdentity.enabled": "true",
			"workloadIdentity.orgUUID": "  ",
		},
	})
	assert.ErrorContains(t, err, "workloadIdentity.orgUUID is required when workloadIdentity.enabled is true")
}

func Test_operator_chart_workloadIdentity_rejectsUnsupportedProvider(t *testing.T) {
	_, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog-operator",
		ChartPath:   "../../charts/datadog-operator",
		ShowOnly:    []string{"templates/deployment.yaml"},
		Values:      []string{"../../charts/datadog-operator/values.yaml"},
		Overrides: map[string]string{
			"image.tag":                 "1.34.0",
			"workloadIdentity.enabled":  "true",
			"workloadIdentity.orgUUID":  "00000000-0000-0000-0000-000000000000",
			"workloadIdentity.provider": "oidc",
		},
	})
	assert.ErrorContains(t, err, `workloadIdentity.provider "oidc" is not supported, supported values: "aws"`)
}

func verifyDeployment(t *testing.T, manifest string) {
	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	assert.Equal(t, 1, len(deployment.Spec.Template.Spec.Containers))
	operatorContainer := deployment.Spec.Template.Spec.Containers[0]
	assert.Equal(t, v1.PullPolicy("IfNotPresent"), operatorContainer.ImagePullPolicy)
	// The default image tag should always track the chart's own appVersion,
	// exposed on the Deployment via the "app.kubernetes.io/version" label -
	// this catches a release bump that updates one but not the other.
	version := deployment.Labels["app.kubernetes.io/version"]
	assert.NotEmpty(t, version, "app.kubernetes.io/version label should be set")
	assert.Equal(t, "registry.datadoghq.com/operator:"+version, operatorContainer.Image)
	assert.NotContains(t, operatorContainer.Args, "-webhookEnabled=false")
	assert.NotContains(t, operatorContainer.Args, "-webhookEnabled=true")
	assert.NotContains(t, operatorContainer.Args, "-supportExtendedDaemonset=false")
	assert.NotContains(t, operatorContainer.Args, "-supportExtendedDaemonset=true")
	assert.Nil(t, FindEnvVarByName(operatorContainer.Env, "DD_REGISTRY_OVERRIDE_ASIA"))
	assert.Nil(t, FindEnvVarByName(operatorContainer.Env, "DD_REGISTRY_OVERRIDE_EU"))
	assert.Nil(t, FindEnvVarByName(operatorContainer.Env, "DD_REGISTRY_OVERRIDE_DEFAULT"))
	assert.Nil(t, FindEnvVarByName(operatorContainer.Env, "DD_REGISTRY_OVERRIDE_AZURE"))
}

func verifyAll(t *testing.T, manifest string) {
	assert.True(t, manifest != "")
}

func verifyLivenessProbe(t *testing.T, manifest string) {
	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	assert.Equal(t, 1, len(deployment.Spec.Template.Spec.Containers))
	operatorContainer := deployment.Spec.Template.Spec.Containers[0]
	assert.Equal(t, "/healthz/", operatorContainer.LivenessProbe.HTTPGet.Path)
}

func verifyLivenessProbeOverride(t *testing.T, manifest string) {
	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	assert.Equal(t, 1, len(deployment.Spec.Template.Spec.Containers))
	operatorContainer := deployment.Spec.Template.Spec.Containers[0]
	assert.Equal(t, "/healthz/", operatorContainer.LivenessProbe.HTTPGet.Path)
	assert.Equal(t, int32(20), operatorContainer.LivenessProbe.PeriodSeconds)
	assert.Equal(t, int32(20), operatorContainer.LivenessProbe.TimeoutSeconds)
	assert.Equal(t, int32(3), operatorContainer.LivenessProbe.FailureThreshold)
}

func verifyWatchNamespaces(t *testing.T, manifest string) {
	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	assert.Equal(t, 1, len(deployment.Spec.Template.Spec.Containers))
	operatorContainer := deployment.Spec.Template.Spec.Containers[0]
	watchNsEnv := FindEnvVarByName(operatorContainer.Env, "WATCH_NAMESPACE")
	agentNsEnv := FindEnvVarByName(operatorContainer.Env, "DD_AGENT_WATCH_NAMESPACE")
	monitorNsEnv := FindEnvVarByName(operatorContainer.Env, "DD_MONITOR_WATCH_NAMESPACE")
	sloNsEnv := FindEnvVarByName(operatorContainer.Env, "DD_SLO_WATCH_NAMESPACE")
	dapNsEnv := FindEnvVarByName(operatorContainer.Env, "DD_AGENT_PROFILE_WATCH_NAMESPACE")

	assert.Equal(t, "common1,common2", watchNsEnv.Value)
	assert.Equal(t, "dda-ns", agentNsEnv.Value)
	assert.Equal(t, "monitor-ns", monitorNsEnv.Value)
	assert.Equal(t, "", sloNsEnv.Value)
	assert.Nil(t, dapNsEnv)
}

func verifyDefaultDataPlaneLinuxEnabled(expected string) func(t *testing.T, manifest string) {
	return func(t *testing.T, manifest string) {
		var deployment appsv1.Deployment
		common.Unmarshal(t, manifest, &deployment)
		operatorContainer := deployment.Spec.Template.Spec.Containers[0]
		var values []string
		for _, env := range operatorContainer.Env {
			if env.Name == "DD_DEFAULT_DATA_PLANE_LINUX_ENABLED" {
				values = append(values, env.Value)
			}
		}
		assert.Equal(t, []string{expected}, values)
	}
}

func verifyEnvValues(name string, expected []string) func(t *testing.T, manifest string) {
	return func(t *testing.T, manifest string) {
		var deployment appsv1.Deployment
		common.Unmarshal(t, manifest, &deployment)
		operatorContainer := deployment.Spec.Template.Spec.Containers[0]
		var values []string
		for _, env := range operatorContainer.Env {
			if env.Name == name {
				values = append(values, env.Value)
			}
		}
		assert.Equal(t, expected, values)
	}
}

// verifySecretBackendArgs checks the secret-generic-connector and secret reference args, in order.
func verifyWorkloadIdentityEnv(orgUUID, provider, region []string) func(t *testing.T, manifest string) {
	return func(t *testing.T, manifest string) {
		verifyEnvValues("DD_DELEGATED_AUTH_ORG_UUID", orgUUID)(t, manifest)
		verifyEnvValues("DD_DELEGATED_AUTH_PROVIDER", provider)(t, manifest)
		verifyEnvValues("DD_DELEGATED_AUTH_AWS_REGION", region)(t, manifest)
	}
}

func verifySecretBackendArgs(expected []string) func(t *testing.T, manifest string) {
	prefixes := []string{"-secretBackendType=", "-secretBackendConfig=", "-secretAllowedNamespaces=", "-resourceSecretReferencesEnabled="}
	return func(t *testing.T, manifest string) {
		var deployment appsv1.Deployment
		common.Unmarshal(t, manifest, &deployment)
		var args []string
		for _, arg := range deployment.Spec.Template.Spec.Containers[0].Args {
			for _, prefix := range prefixes {
				if strings.HasPrefix(arg, prefix) {
					args = append(args, arg)
				}
			}
		}
		assert.Equal(t, expected, args)
	}
}

func Test_operator_untaint_controller_rbac(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		wantPatch bool
	}{
		{
			name:      "untaintController disabled -- no nodes patch rule",
			overrides: map[string]string{},
			wantPatch: false,
		},
		{
			name:      "untaintController enabled -- nodes patch rule present",
			overrides: map[string]string{"untaintController.enabled": "true"},
			wantPatch: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/clusterrole.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   tt.overrides,
			})
			assert.Nil(t, err, "couldn't render template")

			var clusterRole rbacv1.ClusterRole
			common.Unmarshal(t, manifest, &clusterRole)
			assert.Equal(t, tt.wantPatch, hasNodesPatchRule(clusterRole.Rules),
				"unexpected presence of nodes patch rule")
		})
	}
}

func Test_operator_csi_driver_rbac(t *testing.T) {
	tests := []struct {
		name       string
		overrides  map[string]string
		wantWrites bool
	}{
		{
			name:       "datadogCSIDriver disabled -- read-only on csidrivers",
			overrides:  map[string]string{"datadogCSIDriver.enabled": "false"},
			wantWrites: false,
		},
		{
			name:       "datadogCSIDriver enabled -- write verbs on csidrivers too",
			overrides:  map[string]string{"datadogCSIDriver.enabled": "true"},
			wantWrites: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/clusterrole.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   tt.overrides,
			})
			assert.Nil(t, err, "couldn't render template")

			var clusterRole rbacv1.ClusterRole
			common.Unmarshal(t, manifest, &clusterRole)

			// The operator passes these permissions on to the Cluster Agent, which
			// needs them whatever datadogCSIDriver.enabled is set to.
			assert.True(t, coversClusterAgentCSIDriversGrant(clusterRole.Rules),
				"csidrivers read permissions should always be granted")
			assert.Equal(t, tt.wantWrites, hasCSIDriversWriteVerb(clusterRole.Rules),
				"unexpected presence of write verbs on csidrivers")
		})
	}
}

func Test_operator_extended_daemonset_rbac(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		wantEDS   bool
	}{
		{
			name:      "supportExtendedDaemonset disabled -- no EDS rules",
			overrides: map[string]string{"supportExtendedDaemonset": "false", "image.tag": "1.30.0"},
			wantEDS:   false,
		},
		{
			name:      "supportExtendedDaemonset enabled on Operator 1.30.0 -- EDS rules present",
			overrides: map[string]string{"supportExtendedDaemonset": "true", "image.tag": "1.30.0"},
			wantEDS:   true,
		},
		{
			name:      "supportExtendedDaemonset enabled on Operator 1.31.0 -- no EDS rules",
			overrides: map[string]string{"supportExtendedDaemonset": "true", "image.tag": "1.31.0"},
			wantEDS:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/clusterrole.yaml"},
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   tt.overrides,
			})
			assert.Nil(t, err, "couldn't render template")

			var clusterRole rbacv1.ClusterRole
			common.Unmarshal(t, manifest, &clusterRole)
			assert.Equal(t, tt.wantEDS, hasDatadogRule(clusterRole.Rules, "extendeddaemonsets", "create", "delete", "get", "list", "patch", "update", "watch"),
				"unexpected presence of extendeddaemonsets rule")
			assert.Equal(t, tt.wantEDS, hasDatadogRule(clusterRole.Rules, "extendeddaemonsetreplicasets", "delete", "get", "list", "watch"),
				"unexpected presence of extendeddaemonsetreplicasets rule")
		})
	}
}

func hasDatadogRule(rules []rbacv1.PolicyRule, resource string, verbs ...string) bool {
	for _, rule := range rules {
		if containsString(rule.APIGroups, "datadoghq.com") && containsString(rule.Resources, resource) && grantsAll(rule.Verbs, verbs) {
			return true
		}
	}
	return false
}

// coversClusterAgentCSIDriversGrant reports whether the rules cover the
// csidrivers permissions the operator grants to the Cluster Agent: list and
// watch on every object, and get on the Datadog CSI driver. Without that
// coverage the API server rejects the grant as a privilege escalation.
func coversClusterAgentCSIDriversGrant(rules []rbacv1.PolicyRule) bool {
	return hasCSIDriversRule(rules, nil, "list", "watch") &&
		hasCSIDriversRule(rules, []string{"k8s.csi.datadoghq.com"}, "get")
}

// hasCSIDriversRule reports whether a csidrivers rule scoped to resourceNames
// grants every one of verbs.
func hasCSIDriversRule(rules []rbacv1.PolicyRule, resourceNames []string, verbs ...string) bool {
	for _, rule := range rules {
		if !isCSIDriversRule(rule) || !slices.Equal(rule.ResourceNames, resourceNames) {
			continue
		}
		if grantsAll(rule.Verbs, verbs) {
			return true
		}
	}
	return false
}

// hasCSIDriversWriteVerb reports whether any csidrivers rule grants a verb
// other than the read ones. Defined as the complement of the read verbs so it
// also catches wildcards and verbs added later.
func hasCSIDriversWriteVerb(rules []rbacv1.PolicyRule) bool {
	for _, rule := range rules {
		if !isCSIDriversRule(rule) {
			continue
		}
		for _, verb := range rule.Verbs {
			if !containsString([]string{"get", "list", "watch"}, verb) {
				return true
			}
		}
	}
	return false
}

func isCSIDriversRule(rule rbacv1.PolicyRule) bool {
	return containsString(rule.APIGroups, "storage.k8s.io") && containsString(rule.Resources, "csidrivers")
}

func grantsAll(got, want []string) bool {
	for _, verb := range want {
		if !containsString(got, verb) {
			return false
		}
	}
	return true
}

func hasNodesPatchRule(rules []rbacv1.PolicyRule) bool {
	for _, rule := range rules {
		if !containsString(rule.APIGroups, "") || !containsString(rule.Resources, "nodes") {
			continue
		}
		if len(rule.Verbs) == 1 && rule.Verbs[0] == "patch" {
			return true
		}
	}
	return false
}

func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func FindEnvVarByName(envs []v1.EnvVar, name string) *v1.EnvVar {
	for i, env := range envs {
		if env.Name == name {
			return &envs[i]
		}
	}
	return nil
}
