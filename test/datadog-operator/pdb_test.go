package datadog_operator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/DataDog/helm-charts/test/common"
)

func Test_pod_disruption_budget_toggle(t *testing.T) {
	tests := []struct {
		name      string
		overrides map[string]string
		wantPDB   bool
	}{
		{name: "single replica", overrides: map[string]string{}, wantPDB: false},
		{name: "two replicas", overrides: map[string]string{"replicaCount": "2"}, wantPDB: true},
		{name: "two replicas, disabled", overrides: map[string]string{"replicaCount": "2", "podDisruptionBudget.enabled": "false"}, wantPDB: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := common.RenderChart(t, common.HelmCommand{
				ReleaseName: "datadog-operator",
				ChartPath:   "../../charts/datadog-operator",
				Values:      []string{"../../charts/datadog-operator/values.yaml"},
				Overrides:   tt.overrides,
			})
			assert.Nil(t, err, "couldn't render template")
			assert.Equal(t, tt.wantPDB, strings.Contains(manifest, "kind: PodDisruptionBudget"))
		})
	}
}
