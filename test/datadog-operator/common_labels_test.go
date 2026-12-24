package datadog_operator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/DataDog/helm-charts/test/common"
)

func Test_common_labels(t *testing.T) {
	templates := []string{
		"templates/deployment.yaml",
		"templates/service_account.yaml",
		"templates/clusterrole.yaml",
		"templates/clusterrole_binding.yaml",
		"templates/pod_disruption_budget.yaml",
		"templates/secret_api_key.yaml",
		"templates/secret_application_key.yaml",
	}
	for _, tpl := range templates {
		t.Run(tpl, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{tpl},
				Values: []string{
					"../../charts/datadog-operator/values.yaml",
					"values/common-labels.yaml",
				},
			})
			assert.Nil(t, err, "couldn't render template")

			var obj metav1.PartialObjectMetadata
			common.Unmarshal(t, manifest, &obj)
			assert.Equal(t, "my-team", obj.Labels["team"])
			assert.False(t, strings.Contains(obj.Labels["image_tag"], "{{"), "commonLabels must be rendered with tpl")
			assert.NotEmpty(t, obj.Labels["image_tag"])
		})
	}
}
