{{/* vim: set filetype=mustache: */}}
{{/*
Expand the name of the chart.
*/}}
{{- define "datadog-operator.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "datadog-operator.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- $name := default .Chart.Name .Values.nameOverride -}}
{{- if contains $name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "datadog-operator.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/*
Common labels
*/}}
{{- define "datadog-operator.labels" -}}
app.kubernetes.io/name: {{ include "datadog-operator.name" . }}
helm.sh/chart: {{ include "datadog-operator.chart" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- include "datadog-operator.commonLabels" . }}
{{- end -}}

{{/*
User-defined labels added to every resource. Values are rendered with tpl.
*/}}
{{- define "datadog-operator.commonLabels" -}}
{{- with .Values.commonLabels }}
{{ tpl (toYaml .) $ }}
{{- end }}
{{- end -}}

{{/*
Create the name of the service account to use
*/}}
{{- define "datadog-operator.serviceAccountName" -}}
{{ default (include "datadog-operator.fullname" .) .Values.serviceAccount.name }}
{{- end -}}

{{/*
Return the value for a given data key in the datadog endpoint-config ConfigMap.
Tries <releaseName>-endpoint-config by name first (standard installs), then falls
back to label-based discovery (aliased installs). If multiple ConfigMaps match,
picks the alphabetically first by name for deterministic behavior.
TODO: make the target aliased endpoint-config configMap user-configurable.
*/}}
{{- define "get-endpoint-config-data-key" -}}
{{- $ctx := index . 0 }}
{{- $key := index . 1 }}
{{- $ns := $ctx.Release.Namespace -}}
{{- $cm := lookup "v1" "ConfigMap" $ns (printf "%s-endpoint-config" $ctx.Release.Name) -}}
{{- if not $cm -}}
  {{- $matchingCMs := dict -}}
  {{- $matchingNames := list -}}
  {{- $allCMs := lookup "v1" "ConfigMap" $ns "" -}}
  {{- if $allCMs -}}
    {{- range $item := $allCMs.items -}}
      {{- $labels := default dict $item.metadata.labels -}}
      {{- if and (eq (default "" (get $labels "datadoghq.com/component")) "endpoint-config") (eq (default "" (get $labels "app.kubernetes.io/instance")) $ctx.Release.Name) -}}
        {{- $matchingNames = append $matchingNames $item.metadata.name -}}
        {{- $_ := set $matchingCMs $item.metadata.name $item -}}
      {{- end -}}
    {{- end -}}
  {{- end -}}
  {{- if $matchingNames -}}
    {{- $sorted := sortAlpha $matchingNames -}}
    {{- $winner := index $sorted 0 -}}
    {{- $cm = get $matchingCMs $winner -}}
  {{- end -}}
{{- end -}}
{{- if $cm -}}
  {{- default "" (get $cm.data $key) -}}
{{- end -}}
{{- end -}}

{{/*
Return true if value for a given key in the datadog endpoint-config ConfigMap is valid.
*/}}
{{- define "is-valid-endpoint-config-data" -}}
{{- $ctx := index . 0 }}
{{- $key := index . 1 }}
{{- $val := include "get-endpoint-config-data-key" (list $ctx $key) -}}
{{- if gt (len $val) 0 -}}
true
{{- else -}}
false
{{- end -}}
{{- end -}}

{{/*
Return true if DD_API_KEY env var should be set.
*/}}
{{- define "should-set-dd-api-key" -}}
{{- if or .Values.apiKey .Values.apiKeyExistingSecret (eq (include "is-valid-endpoint-config-data" ( list . "api-key-secret-name")) "true") -}}
true
{{- else -}}
false
{{- end -}}
{{- end -}}

{{/*
Return true if DD_APP_KEY env var should be set.
*/}}
{{- define "should-set-dd-app-key" -}}
{{- if or .Values.appKey .Values.appKeyExistingSecret (eq (include "is-valid-endpoint-config-data" ( list . "app-key-secret-name")) "true") -}}
true
{{- else -}}
false
{{- end -}}
{{- end -}}

{{/*
Return apiKey secret name to be used based on provided values.
Priority for determining secret name:
1. .Values.apiKey
2. .Values.apiKeyExistingSecret
3. api-key-secret-name from endpoint-config configMap
*/}}
{{- define "datadog-operator.apiKeySecretName" -}}
{{- if and (eq (include "is-valid-endpoint-config-data" (list . "api-key-secret-name")) "true") (not .Values.apiKey) (not .Values.apiKeyExistingSecret) }}
{{- (include "get-endpoint-config-data-key" (list . "api-key-secret-name")) }}
{{- else }}
{{- $fullName := printf "%s-apikey" (include "datadog-operator.fullname" .) -}}
{{- default $fullName .Values.apiKeyExistingSecret -}}
{{- end -}}
{{- end -}}

{{/*
Return appKey secret name to be used based on provided values.
Priority for determining secret name:
1. .Values.appKey
2. .Values.appKeyExistingSecret
3. app-key-secret-name from endpoint-config configMap
*/}}
{{- define "datadog-operator.appKeySecretName" -}}
{{- if and (eq (include "is-valid-endpoint-config-data" (list . "app-key-secret-name")) "true") (not .Values.appKey) (not .Values.appKeyExistingSecret) }}
{{- (include "get-endpoint-config-data-key" (list . "app-key-secret-name")) }}
{{- else }}
{{- $fullName := printf "%s-appkey" (include "datadog-operator.fullname" .) -}}
{{- default $fullName .Values.appKeyExistingSecret -}}
{{- end -}}
{{- end -}}

{{/*
Return the appropriate apiVersion for PodDisruptionBudget policy APIs.
*/}}
{{- define "policy.poddisruptionbudget.apiVersion" -}}
{{- if or (.Capabilities.APIVersions.Has "policy/v1/PodDisruptionBudget") (semverCompare ">=1.21" .Capabilities.KubeVersion.Version) -}}
"policy/v1"
{{- else -}}
"policy/v1beta1"
{{- end -}}
{{- end -}}

{{/*
Check operator image tag version.
The optional (undocumented) `image.version` value, rendered with tpl, takes precedence: it lets a parent chart
using non-semver image tags (for example mirrored or internal builds) provide the Operator version used by the
compatibility checks. When it is unset or renders empty, the image tag (or the chart appVersion with
doNotCheckTag) is used as before.
*/}}
{{- define "check-image-tag" -}}
{{- $version := "" -}}
{{- with (.Values.image).version -}}
{{- $version = tpl (toString .) $ | trim -}}
{{- end -}}
{{- if $version -}}
{{- $version -}}
{{- else if not .Values.image.doNotCheckTag -}}
{{- $tag := .Values.image.tag -}}
{{- $parts := split "@" $tag -}}
{{- index $parts "_0"}}
{{- else -}}
{{ "1.34.0-rc.1" }}
{{- end -}}
{{- end -}}

{{/*
Return "true" or "false" for DD_DEFAULT_DATA_PLANE_LINUX_ENABLED.
"auto" was the 2.32.0 default; keep accepting it as an alias for true.
*/}}
{{- define "default-data-plane-linux-enabled" -}}
{{- $mode := toString .Values.defaultDataPlaneEnabled.linux -}}
{{- if eq $mode "auto" -}}
true
{{- else if or (eq $mode "true") (eq $mode "false") -}}
{{- $mode -}}
{{- else -}}
{{- fail (printf "defaultDataPlaneEnabled.linux must be true or false; got %q" $mode) -}}
{{- end -}}
{{- end -}}

{{/*
Return the user-set statePolling.enabled value, or "" when unset. Tolerates a
missing statePolling key (for example, `helm upgrade --reuse-values` from a chart
release that predates it).
*/}}
{{- define "state-polling-enabled-value" -}}
{{- $statePolling := .Values.statePolling | default dict -}}
{{- $enabled := get $statePolling "enabled" -}}
{{- if not (kindIs "invalid" $enabled) -}}
{{- toString $enabled | lower -}}
{{- end -}}
{{- end -}}

{{/*
Return "true" or "false" for DD_STATE_POLLING_ENABLED. Unset defaults to "true".
*/}}
{{- define "state-polling-enabled" -}}
{{- $mode := include "state-polling-enabled-value" . | default "true" -}}
{{- if or (eq $mode "true") (eq $mode "false") -}}
{{- $mode -}}
{{- else -}}
{{- fail (printf "statePolling.enabled must be true or false; got %q" $mode) -}}
{{- end -}}
{{- end -}}

{{/*
Return "true" if the user sets the given environment variable in .Values.env or .Values.envDict.
Usage: include "user-env-sets" (list . "DD_STATE_POLLING_ENABLED")
*/}}
{{- define "user-env-sets" -}}
{{- $ctx := index . 0 -}}
{{- $name := index . 1 -}}
{{- $found := hasKey (default dict $ctx.Values.envDict) $name -}}
{{- range $ctx.Values.env -}}
{{- if eq .name $name -}}
{{- $found = true -}}
{{- end -}}
{{- end -}}
{{- $found -}}
{{- end -}}

{{/*
Return "true" if workloadIdentity.enabled is set. Tolerates a missing
workloadIdentity key (for example, `helm upgrade --reuse-values`). Fails the
render when orgUUID is missing or the provider is not supported.
*/}}
{{- define "workload-identity-provider" -}}
{{- $wi := .Values.workloadIdentity | default dict -}}
{{- $wi.provider | default "aws" | toString | trim | lower -}}
{{- end -}}

{{- define "workload-identity-requested" -}}
{{- $wi := .Values.workloadIdentity | default dict -}}
{{- if $wi.enabled -}}
{{- if not (trim (toString ($wi.orgUUID | default ""))) -}}
{{- fail "workloadIdentity.orgUUID is required when workloadIdentity.enabled is true" -}}
{{- end -}}
{{- $provider := include "workload-identity-provider" . -}}
{{- if ne $provider "aws" -}}
{{- fail (printf "workloadIdentity.provider %q is not supported, supported values: \"aws\"" $provider) -}}
{{- end -}}
true
{{- else -}}
false
{{- end -}}
{{- end -}}

{{/*
Return "true" if the Operator authenticates its API calls with workload
identity: requested, and supported by the image (Operator 1.34.0+).
*/}}
{{- define "workload-identity-enabled" -}}
{{- and (eq (include "workload-identity-requested" .) "true") (semverCompare ">=1.34.0-0" (include "check-image-tag" .)) -}}
{{- end -}}
