package datadog_operator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"

	"github.com/DataDog/helm-charts/test/common"
)

func Test_image_repository_tpl(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog-operator",
		ChartPath:   "../../charts/datadog-operator",
		ShowOnly:    []string{"templates/deployment.yaml"},
		Values: []string{
			"../../charts/datadog-operator/values.yaml",
			"values/image-repository-tpl.yaml",
		},
	})
	assert.Nil(t, err, "couldn't render template")

	var deployment appsv1.Deployment
	common.Unmarshal(t, manifest, &deployment)
	assert.Equal(t, "registry.example.com/mirror/operator:1.33.0", deployment.Spec.Template.Spec.Containers[0].Image)
}
