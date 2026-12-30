package datadog_operator

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	appsv1 "k8s.io/api/apps/v1"

	"github.com/DataDog/helm-charts/test/common"
)

func Test_image_version(t *testing.T) {
	tests := []struct {
		name          string
		overrides     map[string]string
		wantUntaint   bool
		wantImageTail string
	}{
		// 1.27.0 predates -untaintControllerEnabled (>= 1.28): the flag must not be rendered.
		{name: "version below 1.28", overrides: map[string]string{}, wantUntaint: false, wantImageTail: ":custom-build-1"},
		{name: "version at 1.28", overrides: map[string]string{"customVersion": "1.28.0"}, wantUntaint: true, wantImageTail: ":custom-build-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				ShowOnly:    []string{"templates/deployment.yaml"},
				Values: []string{
					"../../charts/datadog-operator/values.yaml",
					"values/image-version.yaml",
				},
				Overrides: tt.overrides,
			})
			assert.Nil(t, err, "couldn't render template")

			var deployment appsv1.Deployment
			common.Unmarshal(t, manifest, &deployment)
			container := deployment.Spec.Template.Spec.Containers[0]
			assert.Equal(t, tt.wantUntaint, slices.Contains(container.Args, "-untaintControllerEnabled=false"))
			assert.Equal(t, "registry.datadoghq.com/operator"+tt.wantImageTail, container.Image)
		})
	}
}
