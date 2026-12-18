{{/*
Expand the name of the chart.
*/}}
{{- define "quickwit.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create the Quickwit image reference. An immutable digest takes precedence over
the configured tag and the chart appVersion.
*/}}
{{- define "quickwit.image" -}}
{{- if .Values.image.digest -}}
{{- printf "%s@%s" .Values.image.repository .Values.image.digest -}}
{{- else -}}
{{- printf "%s:%s" .Values.image.repository (.Values.image.tag | default .Chart.AppVersion | toString) -}}
{{- end -}}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "quickwit.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Default Quickwit cluster ID.
*/}}
{{- define "quickwit.defaultClusterID" -}}
{{- printf "%s-%s" .Release.Namespace (include "quickwit.fullname" .) -}}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "quickwit.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Custom labels
*/}}
{{- define "quickwit.additionalLabels" -}}
{{- if .Values.additionalLabels }}
{{ toYaml .Values.additionalLabels }}
{{- end }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "quickwit.labels" -}}
helm.sh/chart: {{ include "quickwit.chart" . }}
{{ include "quickwit.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- include "quickwit.additionalLabels" . }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "quickwit.selectorLabels" -}}
app.kubernetes.io/name: {{ include "quickwit.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Datadog BYOC telemetry intake host.
*/}}
{{- define "quickwit.byocTelemetryHost" -}}
{{- if has .Values.datadog.site (list "datadoghq.com" "datadoghq.eu" "ddog-gov.com") -}}
{{- printf "app.%s" .Values.datadog.site -}}
{{- else -}}
{{- .Values.datadog.site -}}
{{- end -}}
{{- end }}

{{/*
Searcher Selector labels
*/}}
{{- define "quickwit.searcher.selectorLabels" -}}
{{ include "quickwit.selectorLabels" . }}
app.kubernetes.io/component: searcher
{{- end }}

{{/*
Janitor Selector labels
*/}}
{{- define "quickwit.janitor.selectorLabels" -}}
{{ include "quickwit.selectorLabels" . }}
app.kubernetes.io/component: janitor
{{- end }}

{{/*
Metastore Selector labels
*/}}
{{- define "quickwit.metastore.selectorLabels" -}}
{{ include "quickwit.selectorLabels" . }}
app.kubernetes.io/component: metastore
{{- end }}

{{/*
Read-only metastore Selector labels
*/}}
{{- define "quickwit.metastore_ro.selectorLabels" -}}
{{ include "quickwit.selectorLabels" . }}
app.kubernetes.io/component: metastore-ro
{{- end }}

{{/*
Control Plane Selector labels
*/}}
{{- define "quickwit.control_plane.selectorLabels" -}}
{{ include "quickwit.selectorLabels" . }}
app.kubernetes.io/component: control-plane
{{- end }}

{{/*
Indexer Selector labels
*/}}
{{- define "quickwit.indexer.selectorLabels" -}}
{{ include "quickwit.selectorLabels" . }}
app.kubernetes.io/component: indexer
{{- end }}

{{/*
Intake Selector labels
*/}}
{{- define "quickwit.intake.selectorLabels" -}}
{{ include "quickwit.selectorLabels" . }}
app.kubernetes.io/component: intake
{{- end }}

{{/*
Intake container ports
*/}}
{{- define "quickwit.intake.ports" -}}
- name: dd-agent
  containerPort: 8181
  protocol: TCP
- name: http-ingest
  containerPort: 8282
  protocol: TCP
- name: otlp-grpc
  containerPort: 8383
  protocol: TCP
- name: otlp-http
  containerPort: 8384
  protocol: TCP
{{- if .Values.signals.metrics.enabled }}
- name: connections
  containerPort: 8585
  protocol: TCP
{{- end }}
- name: api
  containerPort: 8686
  protocol: TCP
- name: host-meta
  containerPort: 8787
  protocol: TCP
- name: inv-meta
  containerPort: 8788
  protocol: TCP
{{- end }}

{{/*
VolumeAttributesClass name for the indexer.
*/}}
{{- define "quickwit.indexer.vacName" -}}
{{- printf "%s-indexer-vac" .Release.Name }}
{{- end }}

{{/*
VolumeAttributesClass name for the searcher.
*/}}
{{- define "quickwit.searcher.vacName" -}}
{{- printf "%s-searcher-vac" .Release.Name }}
{{- end }}

{{/*
VolumeAttributesClass apiVersion, auto-detected from cluster capabilities.
*/}}
{{- define "quickwit.volumeAttributesClass.apiVersion" -}}
{{- if .Capabilities.APIVersions.Has "storage.k8s.io/v1/VolumeAttributesClass" -}}
storage.k8s.io/v1
{{- else if .Capabilities.APIVersions.Has "storage.k8s.io/v1beta1/VolumeAttributesClass" -}}
storage.k8s.io/v1beta1
{{- else -}}
{{- fail "VolumeAttributesClass is not available on this cluster (requires Kubernetes >= 1.31)" }}
{{- end -}}
{{- end }}

{{/*
HPA behavior. `tolerance` is dropped before Kubernetes 1.35, where the API server discards it by default.
Usage: include "quickwit.hpaBehavior" (dict "behavior" .Values.<component>.autoscaling.behavior "context" .)
*/}}
{{- define "quickwit.hpaBehavior" -}}
{{- $behavior := deepCopy .behavior -}}
{{- if not (semverCompare ">=1.35-0" .context.Capabilities.KubeVersion.Version) -}}
{{- range $direction := list "scaleUp" "scaleDown" -}}
{{- with get $behavior $direction -}}
{{- $_ := unset . "tolerance" -}}
{{- end -}}
{{- end -}}
{{- end -}}
{{- toYaml $behavior -}}
{{- end }}

{{/*
Compactor Selector labels
*/}}
{{- define "quickwit.compactor.selectorLabels" -}}
{{ include "quickwit.selectorLabels" . }}
app.kubernetes.io/component: compactor
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "quickwit.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "quickwit.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
Quickwit ports
*/}}
{{- define "quickwit.ports" -}}
- name: rest
  containerPort: 7280
  protocol: TCP
- name: grpc
  containerPort: 7281
  protocol: TCP
- name: discovery
  containerPort: 7282
  protocol: UDP
- name: cloudprem
  containerPort: 7283
  protocol: TCP
- name: health
  containerPort: 7284
  protocol: TCP
{{- end }}


{{/*
Quickwit environment
*/}}
{{- define "quickwit.environment" -}}
- name: KUBERNETES_NAMESPACE
  valueFrom:
    fieldRef:
      fieldPath: metadata.namespace
- name: KUBERNETES_COMPONENT
  valueFrom:
    fieldRef:
      fieldPath: metadata.labels['app.kubernetes.io/component']
- name: KUBERNETES_POD_NAME
  valueFrom:
    fieldRef:
      fieldPath: metadata.name
- name: KUBERNETES_NODE_NAME
  valueFrom:
    fieldRef:
      fieldPath: spec.nodeName
- name: KUBERNETES_POD_IP
  valueFrom:
    fieldRef:
      fieldPath: status.podIP
- name: KUBERNETES_LIMITS_CPU
  valueFrom:
    resourceFieldRef:
      containerName: {{ .Chart.Name }}
      resource: limits.cpu
- name: KUBERNETES_LIMITS_MEMORY
  valueFrom:
    resourceFieldRef:
      containerName: {{ .Chart.Name }}
      resource: limits.memory
- name: KUBERNETES_REQUESTS_CPU
  valueFrom:
    resourceFieldRef:
      containerName: {{ .Chart.Name }}
      resource: requests.cpu
- name: QW_NUM_CPUS
  valueFrom:
    resourceFieldRef:
      containerName: {{ .Chart.Name }}
      resource: requests.cpu
- name: KUBERNETES_REQUESTS_MEMORY
  valueFrom:
    resourceFieldRef:
      containerName: {{ .Chart.Name }}
      resource: requests.memory
- name: QW_CONFIG
  value: {{ .Values.configLocation }}
- name: QW_CLUSTER_ID
  value: {{ .Values.config.cluster_id | default (include "quickwit.defaultClusterID" .) | quote }}
- name: QW_NODE_ID
  value: "$(KUBERNETES_POD_NAME)"
- name: QW_AVAILABILITY_ZONE
  valueFrom:
    fieldRef:
      fieldPath: metadata.labels['topology.kubernetes.io/zone']
- name: QW_PEER_SEEDS
  value: {{ include "quickwit.fullname" . }}-headless
- name: QW_ADVERTISE_ADDRESS
  value: "$(KUBERNETES_POD_IP)"
- name: QW_CLUSTER_ENDPOINT
  value: http://{{ include "quickwit.fullname" $ }}-metastore.{{ $.Release.Namespace }}.svc.{{ .Values.clusterDomain }}:7280
{{- if .Values.azure.tenantId }}
- name: AZURE_TENANT_ID
  value: {{ .Values.azure.tenantId | quote }}
{{- end }}
{{- if .Values.azure.clientId }}
- name: AZURE_CLIENT_ID
  value: {{ .Values.azure.clientId | quote }}
{{- end }}
{{- if .Values.azure.clientSecretRef }}
- name: AZURE_CLIENT_SECRET
  valueFrom:
    secretKeyRef:
      name: {{ .Values.azure.clientSecretRef.name }}
      key: {{ .Values.azure.clientSecretRef.key }}
{{- end }}
{{- if .Values.azure.storageAccount.name }}
- name: QW_AZURE_STORAGE_ACCOUNT
  value: {{ .Values.azure.storageAccount.name | quote }}
{{- end }}
{{- if .Values.azure.storageAccount.accessKeySecretRef }}
- name: QW_AZURE_STORAGE_ACCESS_KEY
  valueFrom:
    secretKeyRef:
      name: {{ .Values.azure.storageAccount.accessKeySecretRef.name }}
      key: {{ .Values.azure.storageAccount.accessKeySecretRef.key }}
{{- end}}
{{- if .Values.signals.metrics.enabled }}
- name: QW_ENABLE_DATAFUSION_ENDPOINT
  value: "true"
{{- end }}
- name: CP_DOGSTATSD_SERVER_HOST
{{- if .Values.dogstatsdServer.host.value }}
  value: {{ .Values.dogstatsdServer.host.value | quote }}
{{- else if .Values.dogstatsdServer.host.valueFrom }}
  valueFrom:
      {{- toYaml .Values.dogstatsdServer.host.valueFrom | nindent 4 }}
{{- end }}
- name: CP_DOGSTATSD_SERVER_PORT
  value: {{ .Values.dogstatsdServer.port | quote }}
- name: CP_ENABLE_REVERSE_CONNECTION
  value: {{ .Values.cloudprem.reverseConnection.enabled | quote }}
- name: CP_MIN_SHARDS
  value: {{ .Values.cloudprem.index.minShards | quote }}
- name: DD_SITE
  value: {{ .Values.datadog.site | quote }}
{{- if or .Values.datadog.apiKey .Values.datadog.apiKeyExistingSecret }}
- name: DD_API_KEY
  valueFrom:
    secretKeyRef:
      {{- if .Values.datadog.apiKeyExistingSecret }}
      name: {{ .Values.datadog.apiKeyExistingSecret }}
      {{- else }}
      name: {{ include "quickwit.fullname" . }}-api-key-secret
      {{- end }}
      key: api-key
{{- end }}
{{- if .Values.datadog.byocTelemetry.enabled }}
{{- $byocTelemetryHost := include "quickwit.byocTelemetryHost" . }}
{{- $clusterID := .Values.config.cluster_id | default (include "quickwit.defaultClusterID" .) }}
- name: QW_ENABLE_OPENTELEMETRY_OTLP_EXPORTER
  value: "true"
- name: BYOC_TELEMETRY_ENABLED
  value: "true"
- name: OTEL_RESOURCE_ATTRIBUTES
  value: {{ printf "cluster_id=%s,node_id=$(QW_NODE_ID),kube_node=$(KUBERNETES_NODE_NAME),component=$(KUBERNETES_COMPONENT),chart.version=%s" $clusterID .Chart.Version | quote }}
- name: OTEL_EXPORTER_OTLP_PROTOCOL
  value: "http/protobuf"
- name: OTEL_EXPORTER_OTLP_LOGS_ENDPOINT
  value: {{ printf "https://%s/api/unstable/byoc-telemetry-intake/v1/logs" $byocTelemetryHost | quote }}
- name: OTEL_EXPORTER_OTLP_METRICS_TEMPORALITY_PREFERENCE
  value: "delta"
- name: OTEL_EXPORTER_OTLP_METRICS_ENDPOINT
  value: {{ printf "https://%s/api/unstable/byoc-telemetry-intake/v1/metrics" $byocTelemetryHost | quote }}
- name: OTEL_EXPORTER_OTLP_TRACES_ENDPOINT
  value: {{ printf "https://%s/api/unstable/byoc-telemetry-intake/v1/traces" $byocTelemetryHost | quote }}
- name: OTEL_TRACES_SAMPLER
  value: "parentbased_traceidratio"
- name: OTEL_TRACES_SAMPLER_ARG
  value: "0.2"
- name: IMAGE_NAME
  value: {{ .Values.image.repository }}
- name: IMAGE_TAG
  value: {{ .Values.image.tag }}
{{- end }}
{{- if .Values.enableStandaloneCompactors }}
- name: QW_ENABLE_STANDALONE_COMPACTORS
  value: "true"
{{- end }}
{{- with (include "quickwit.environmentDefaults" .Values.environment) }}
{{ . }}
{{- end }}
{{- end }}

{{/*
Merge default environment variables (NO_COLOR, QW_DISABLE_INGEST_V1, QW_DISABLE_TELEMETRY,
QW_LOG_FORMAT, QW_RANDOM_SPLIT_PREFIX) with user-provided values. Supports both legacy map
and list formats.
User-provided values take precedence over defaults.
Defaults are stored as a list (not a dict) to guarantee deterministic rendering order
and avoid spurious rollouts from manifest drift.
*/}}
{{- define "quickwit.environmentDefaults" -}}
{{- $defaults := list (dict "name" "NO_COLOR" "value" "true") (dict "name" "QW_DISABLE_INGEST_V1" "value" "true") (dict "name" "QW_DISABLE_TELEMETRY" "value" "true") (dict "name" "QW_LOG_FORMAT" "value" "DDG") (dict "name" "QW_RANDOM_SPLIT_PREFIX" "value" "true") (dict "name" "QW_ENABLE_LOCALITY_AWARE_SCHEDULING" "value" "true") -}}
{{- $envs := list -}}
{{- $keys := list -}}
{{- if kindIs "map" . -}}
{{- range $key, $value := . -}}
{{- $envs = append $envs (dict "name" $key "value" ($value | toString)) -}}
{{- $keys = append $keys $key -}}
{{- end -}}
{{- else -}}
{{- range . -}}
{{- $envs = append $envs . -}}
{{- $keys = append $keys .name -}}
{{- end -}}
{{- end -}}
{{- range $defaults -}}
{{- if not (has .name $keys) -}}
{{- $envs = append $envs . -}}
{{- end -}}
{{- end -}}
{{- with $envs -}}
{{- toYaml . -}}
{{- end -}}
{{- end }}

{{/*
Render default environment variables whose names are absent from all override sources.
Arguments: defaults (map or list), overrides (list of map or list environment sources).
Only defaults are emitted; callers render user-provided environment variables separately.
List defaults retain their order; map defaults are rendered in key order.
*/}}
{{- define "quickwit.renderEnvDefaults" -}}
{{- $overridden := dict -}}
{{- range .overrides -}}
{{- range (include "quickwit.renderEnv" . | fromYamlArray) -}}
{{- $_ := set $overridden .name true -}}
{{- end -}}
{{- end -}}
{{- $envs := list -}}
{{- range (include "quickwit.renderEnv" .defaults | fromYamlArray) -}}
{{- if not (hasKey $overridden .name) -}}
{{- $envs = append $envs . -}}
{{- end -}}
{{- end -}}
{{- with $envs -}}
{{- toYaml . -}}
{{- end -}}
{{- end }}

{{- define "quickwit.indexer.blockingRuntimeNumThreads" -}}
{{- $sizingMap := .Files.Get "sizing-map.yaml" | fromYaml -}}
{{- $resources := .Values.indexer.resources | default (index $sizingMap .Values.indexer.podSize | default dict).resources | default dict -}}
{{- $cpu := dig "cpu" (dig "cpu" "" ($resources.limits | default dict)) ($resources.requests | default dict) | toString -}}
{{- $cores := ternary (divf (trimSuffix "m" $cpu) 1000) (float64 $cpu) (hasSuffix "m" $cpu) -}}
{{- $threads := mul (ceil $cores) 2 -}}
{{- if gt $threads 0 }}{{ $threads }}{{ end -}}
{{- end }}

{{/*
Render environment variables as a Kubernetes env list from map or list input.
Map format (legacy): { KEY: VALUE }
List format (recommended): [{ name: KEY, value: VALUE, valueFrom: ... }]
*/}}
{{- define "quickwit.renderEnv" -}}
{{- if kindIs "map" . -}}
{{- $envList := list -}}
{{- range $key, $value := . -}}
{{- $envList = append $envList (dict "name" $key "value" ($value | toString)) -}}
{{- end -}}
{{- if $envList -}}
{{- toYaml $envList -}}
{{- end -}}
{{- else -}}
{{- with . -}}
{{- toYaml . -}}
{{- end -}}
{{- end -}}
{{- end }}
