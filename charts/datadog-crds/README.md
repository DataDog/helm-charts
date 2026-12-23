# Datadog CRDs

![Version: 2.28.0-dev.1](https://img.shields.io/badge/Version-2.28.0--dev.1-informational?style=flat-square) ![AppVersion: 1](https://img.shields.io/badge/AppVersion-1-informational?style=flat-square)

This chart was designed to allow other "datadog" charts to share `CustomResourceDefinitions` such as the `DatadogMetric`.

## How to use Datadog Helm repository

You need to add this repository to your Helm repositories:

```
helm repo add datadog https://helm.datadoghq.com
helm repo update
```

## Prerequisites

This chart can be used with Kubernetes `1.11+` or OpenShift `3.11+` since  `CustomResourceDefinitions` are supported starting with these versions.
But the recommended Kubernetes versions are `1.16+`.

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| crds.annotations | object | `{}` | Annotations to add to all CRD resources. Useful for tools like ArgoCD that require specific annotations on CRDs |
| crds.datadogAgentInternals | bool | `false` | Set to true to deploy the DatadogAgentInternals CRD |
| crds.datadogAgentProfiles | bool | `false` | Set to true to deploy the DatadogAgentProfiles CRD |
| crds.datadogAgents | bool | `false` | Set to true to deploy the DatadogAgents CRD |
| crds.datadogBYOCClusters | bool | `false` | Set to true to deploy the DatadogBYOCClusters CRD. Requires the DatadogObservabilityPipelinesWorkers CRD |
| crds.datadogCSIDrivers | bool | `false` | Set to true to deploy the DatadogCSIDrivers CRD |
| crds.datadogDashboards | bool | `false` | Set to true to deploy the DatadogDashboards CRD |
| crds.datadogGenericResources | bool | `false` | Set to true to deploy the DatadogGenericResources CRD |
| crds.datadogInstrumentations | bool | `false` | Set to true to deploy the DatadogInstrumentations CRD |
| crds.datadogMetrics | bool | `false` | Set to true to deploy the DatadogMetrics CRD |
| crds.datadogMonitors | bool | `false` | Set to true to deploy the DatadogMonitors CRD |
| crds.datadogObservabilityPipelinesWorkers | bool | `false` | Set to true to deploy the DatadogObservabilityPipelinesWorkers CRD |
| crds.datadogPodAutoscalerClusterProfiles | bool | `false` | Set to true to deploy the DatadogPodAutoscalerClusterProfiles CRD |
| crds.datadogPodAutoscalers | bool | `false` | Set to true to deploy the DatadogPodAutoscalers CRD |
| crds.datadogSLOs | bool | `false` | Set to true to deploy the DatadogSLO CRD |
| crds.labels | object | `{}` | Labels to add to all CRD resources (rendered with tpl) |
| fullnameOverride | string | `""` | Override the fully qualified app name |
| keepCrds | string | `nil` | Instruct Helm to skip deleting CRD resources when a helm operation (such as helm uninstall, helm upgrade or helm rollback) would result in its deletion. These resources will become orphaned unless another Helm installation is instructed to take ownership of the resources using the `--take-ownership` flag. For more details: https://helm.sh/docs/howto/charts_tips_and_tricks/#tell-helm-not-to-uninstall-a-resource |
| nameOverride | string | `""` | Override name of app |

## Developers

### How to update CRDs

```shell
./update-crds.sh <datadog-operator-tag>
```
