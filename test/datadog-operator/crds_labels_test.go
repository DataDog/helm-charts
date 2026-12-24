package datadog_operator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	v1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

	"github.com/DataDog/helm-charts/test/common"
)

func Test_crds_labels(t *testing.T) {
	manifest, err := common.RenderChart(t, common.HelmCommand{
		ReleaseName: "datadog-crds",
		ChartPath:   "../../charts/datadog-crds",
		ShowOnly:    []string{"templates/datadoghq.com_datadogagents_v1.yaml"},
		Values: []string{
			"../../charts/datadog-crds/values.yaml",
			"values/crds-labels.yaml",
		},
	})
	assert.Nil(t, err, "couldn't render template")

	var crd v1.CustomResourceDefinition
	common.Unmarshal(t, manifest, &crd)
	assert.Equal(t, "my-team", crd.Labels["team"])
	assert.Equal(t, "datadog-crds", crd.Labels["release"], "crds.labels must be rendered with tpl")
	assert.Equal(t, "datadog-crds", crd.Labels["app.kubernetes.io/instance"])
}
