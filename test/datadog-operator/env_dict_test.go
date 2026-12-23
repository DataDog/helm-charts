package datadog_operator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"

	"github.com/DataDog/helm-charts/test/common"
)

func Test_env_dict(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog-operator",
		ChartPath:   "../../charts/datadog-operator",
		ShowOnly:    []string{"templates/deployment.yaml"},
		Values: []string{
			"../../charts/datadog-operator/values.yaml",
			"values/env-dict.yaml",
		},
	})
	assert.Nil(t, err, "couldn't render template")

	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	env := deployment.Spec.Template.Spec.Containers[0].Env

	count := func(name string) int {
		n := 0
		for _, e := range env {
			if e.Name == name {
				n++
			}
		}
		return n
	}

	assert.Equal(t, "list", FindEnvVarByName(env, "FROM_LIST").Value)
	assert.Equal(t, "dict", FindEnvVarByName(env, "FROM_DICT").Value)
	assert.Equal(t, &v1.EnvVarSource{FieldRef: &v1.ObjectFieldSelector{FieldPath: "status.hostIP"}},
		FindEnvVarByName(env, "DD_AGENT_HOST").ValueFrom)
	// Variables the chart sets itself are not duplicated when the user sets them in envDict.
	assert.Equal(t, 1, count("DD_STATE_POLLING_ENABLED"))
	assert.Equal(t, "false", FindEnvVarByName(env, "DD_STATE_POLLING_ENABLED").Value)
	assert.Equal(t, 1, count("DD_DEFAULT_DATA_PLANE_LINUX_ENABLED"))
	assert.Equal(t, "false", FindEnvVarByName(env, "DD_DEFAULT_DATA_PLANE_LINUX_ENABLED").Value)
}
