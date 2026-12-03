package datadog

import (
	"os"
	"testing"

	semver "github.com/Masterminds/semver"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type imageValues struct {
	Image struct {
		Tag string `yaml:"tag"`
	} `yaml:"image"`
}

type defaultImageValues struct {
	Agents       imageValues `yaml:"agents"`
	ClusterAgent imageValues `yaml:"clusterAgent"`
}

func getDefaultImageValues(t *testing.T) defaultImageValues {
	t.Helper()

	valuesFile, err := os.ReadFile("../../charts/datadog/values.yaml")
	require.NoError(t, err, "couldn't read chart values")

	var values defaultImageValues
	require.NoError(t, yaml.Unmarshal(valuesFile, &values), "couldn't parse chart values")

	return values
}

func getDefaultAgentTag(t *testing.T) string {
	t.Helper()

	tag := getDefaultImageValues(t).Agents.Image.Tag
	require.NotEmpty(t, tag, "expected a default agent tag in values.yaml")

	return tag
}

func getDefaultClusterAgentTag(t *testing.T) string {
	t.Helper()

	tag := getDefaultImageValues(t).ClusterAgent.Image.Tag
	require.NotEmpty(t, tag, "expected a default cluster agent tag in values.yaml")

	return tag
}

func versionMeetsConstraint(t *testing.T, version, constraint string) bool {
	t.Helper()

	parsedVersion, err := semver.NewVersion(version)
	require.NoError(t, err)

	required, err := semver.NewConstraint(constraint)
	require.NoError(t, err)

	return required.Check(parsedVersion)
}

func defaultAgentVersionMeetsConstraint(t *testing.T, constraint string) bool {
	t.Helper()

	return versionMeetsConstraint(t, getDefaultAgentTag(t), constraint)
}

func defaultClusterAgentVersionMeetsConstraint(t *testing.T, constraint string) bool {
	t.Helper()

	return versionMeetsConstraint(t, getDefaultClusterAgentTag(t), constraint)
}
