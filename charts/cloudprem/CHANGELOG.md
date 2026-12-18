# Changelog

## 0.7.1

* Update Docker image to `v0.1.38`.
* Add `indexer.serviceTrafficDistribution` to set the indexer Service's [`trafficDistribution`](https://kubernetes.io/docs/reference/networking/virtual-ips/#traffic-distribution) (e.g. `PreferSameZone`, or `PreferClose` on Kubernetes < 1.34), keeping traffic from in-cluster senders such as the intake or Observability Pipelines Workers in their zone. Unset by default. Only set it when senders are spread across zones like the indexers: each zone's requests then stay on that zone's indexers whatever their load, while the HPA scales on the average across all zones.
* Tune the default indexer and compactor HPAs. The indexer HPA scales up by the larger of 50% or 4 pods every 30s and scales down after a 300s window by the larger of 25% or 3 pods per minute, with no scale-up tolerance and a 10% scale-down tolerance. The compactor HPA targets 75% CPU, scales up by up to 100% every 15s, and scales down after a 300s window. HPA `tolerance` fields are only rendered on Kubernetes 1.35+, where the `HPAConfigurableTolerance` feature gate is enabled by default.
* Add `indexer.indexingMode` (`standard` by default, or `dedicated`). `dedicated`: each stream of incoming data is indexed by its own capacity, and the cluster grows and shrinks that capacity with traffic. This produces fewer, larger splits (lower S3 request and compaction cost) and reacts to load changes within seconds. Meant to run with indexer autoscaling (`indexer.autoscaling.enabled`); on a fixed-size cluster, traffic spikes are absorbed as backpressure instead of new capacity. With `standard`, rendered manifests are unchanged. With `dedicated` (presets in `indexing-modes.yaml`):
  * The node config `ingest_api` gets the dedicated presets (24 MiB shard throughput limit, 1000 GiB burst limit, and faster shard scale-up and scale-down). Keys set in `config.ingest_api` take precedence, and preset WAL sizes still apply.
  * The control plane gets `QW_DEFAULT_LOAD_PER_SHARD=3200`, `QW_ENABLE_LOCAL_SINGLE_SHARD_PIPELINES=true` and `QW_ENABLE_CLUSTER_PIPELINE_CAP=true`. A value from `control_plane.extraEnv` or `environment` takes precedence.
  * Indexers get `QW_TOKIO_BLOCKING_RUNTIME_NUM_THREADS` at twice the CPU request (or the CPU limit when no request is set) rounded up to whole cores, from `indexer.resources` or the `indexer.podSize` preset. A value from `indexer.extraEnv` or `environment` takes precedence.
  * Requires image `v0.1.38` or newer. The chart fails to render with an older semver `image.tag`.

## 0.7.0

* Update Docker image to `v0.1.37`.
* **Indexer sizing:** lower the indexer WAL budget (`ingest_api.max_queue_memory_usage`) for `large` (1.5 → 0.8 GiB), `xlarge` (3.6 → 2.4 GiB) and `2xlarge` (8.1 → 7.2 GiB), and raise it for `4xlarge` (17.1 → 21.6 GiB). The WAL disk budget (`max_queue_disk_usage`) stays at 2× the WAL memory.
* Sizing-map indexers now get a CPU limit rounded up from their CPU request to the next whole core: `2000m`, `4000m`, `8000m`, and `16000m` for `large` through `4xlarge`. CPU requests, searchers, and explicit `indexer.resources` overrides are unchanged.
* **Breaking**: remove the `6xlarge` and `8xlarge` indexer pod sizes. Searcher sizes are unchanged.
* Change the default document clustering (`config.docs_clustering`) to group logs by `source` and `service` together, then by `status`, then by tokenized `message`. The structure fingerprint is no longer used, and `service` now distinguishes logs when `source` is not set.

## 0.6.0

* Update Docker image to `v0.1.36`.

* Enable Chitchat digest compression by default (`config.gossip_protocol_version: 1`). **Upgrade action required for clusters running Pomsky older than v0.1.33:** keep `config.gossip_protocol_version: 0` while upgrading every node to v0.1.33 or newer, then set it to `1`. Older nodes cannot read V1 gossip messages.

* **Breaking**: default `indexer.podManagementPolicy` to `Parallel`. **Upgrade action required:** existing indexer StatefulSets must either keep `indexer.podManagementPolicy: OrderedReady` or be migrated. See [Upgrading indexers to `Parallel`](README.md#upgrading-indexers-to-parallel).

## 0.5.6

* Update Docker image to `v0.1.35`.
* Always export `QW_CLUSTER_ID` to CloudPrem pods, using `config.cluster_id` when set. Previously the variable was only set when `config.cluster_id` was empty.
* Report the Kubernetes node name as the `kube_node` OpenTelemetry resource attribute instead of `host.name`. EC2 default node names (`ip-<private-ip>.ec2.internal`) are only unique within a VPC, so as `host.name` they could be resolved to an unrelated host through Datadog host aliasing, which swapped the `host` tag and attached that host's tags to CloudPrem telemetry.

## 0.5.5

* Fix load-estimation configuration: set `QW_DISABLE_LOAD_ESTIMATION=true` on searchers instead of indexers by default. Explicit overrides remain supported.

## 0.5.4

* Restore the CloudPrem component name in OpenTelemetry resource attributes (`component`).

## 0.5.3

* Update Docker image to `v0.1.34`.
* Enable locality-aware scheduling by default with `QW_ENABLE_LOCALITY_AWARE_SCHEDULING=true`.
* Use readiness checks for startup probes, remove default readiness probes, and set liveness probe timeouts to 5 seconds.
* Populate availability zone from pod labels regardless of Kubernetes version.
* Set `QW_DISABLE_LOAD_ESTIMATION=true` and `QW_ENABLE_IN_MEMORY_INDEXING=true` on indexers by default. A value from `indexer.extraEnv` or `environment` takes precedence.
* Set `QW_INDEXING_MAX_WRITE_THROUGHPUT` on indexers based on `indexer.podSize`, scaled with the CPU request. The variable is not set when `indexer.resources` is set, and a value from `indexer.extraEnv` or `environment` takes precedence.

* Support immutable image digests and numeric image tags.
* Default metastore PostgreSQL connections to a minimum of 10 and maximum of 50.
* Increase compactor termination grace period to 300 seconds.

## 0.5.2

* Update Docker image to `v0.1.33`.
* Enable document clustering by default (`config.docs_clustering`) so indexers group similar logs together for better compression, using structure plus `source`, `status`, and tokenized `message` fingerprints.
* Set indexer `QW_INGEST_DECOMMISSION_TIMEOUT` and standalone-compactor `QW_COMPACTOR_DECOMMISSION_TIMEOUT` to 90% of each workload's `terminationGracePeriodSeconds` so decommission finishes before Kubernetes sends SIGKILL (from oss/main, quickwit-oss/helm-charts#184).

## 0.5.1

* Add the CloudPrem component name to OpenTelemetry resource attributes.

## 0.5.0

* **Breaking**: remove the `medium` pod size. `indexer.podSize` / `searcher.podSize` now accept `large`, `xlarge`, `2xlarge`, `4xlarge`, `6xlarge`, and `8xlarge` only; rendering fails with an explicit error if any other size is set. Move to `large` before upgrading.
* **Breaking**: lower the CPU and memory requests/limits of every pod size so a pod fits on its intended node alongside Kubernetes system components. Each preset now subtracts the [GKE node reservation](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/plan-node-sizes#resource_reservations) plus 250m CPU / 512Mi memory for DaemonSets and add-ons, rounded down to the nearest 100m/100Mi — for example `xlarge` goes from `4` CPU / `16Gi` to `3600m` / `13100Mi`. Quickwit's memory tuning parameters (caches, ingest queues, concurrent split searches) are rescaled to match the reduced allocation. Pods previously sized to their full node capacity should now schedule where they were pending; see the pod size table in the README for the full mapping.
* Add Helm chart version as an OpenTelemetry resource attribute (`chart.version`).
* Enable a metastore `PodDisruptionBudget` (`maxUnavailable: 1`) by default so at most one metastore replica is voluntarily disrupted at a time (node drains, Karpenter consolidation, etc.), preventing all metastores from being terminated at once.
* Add a global `dnsConfig` applied to every workload and default DNS resolver `ndots` to `1`, avoiding unnecessary cluster search-domain lookups for qualified external hostnames and reducing CoreDNS traffic.
* Add `indexer.persistentVolume.volumeAttributesClassName` and `searcher.persistentVolume.volumeAttributesClassName` to reference a `VolumeAttributesClass` managed outside the chart. When set, the name is used directly on the volume claim template and takes precedence over the class the chart creates from `volumeAttributesClass`, so volume attributes such as IOPS and throughput can be tuned without the chart owning the object.

## 0.4.8

* Lower indexer HorizontalPodAutoscaler CPU target from 80% to 70% and remove the 60s scale-up stabilization window so indexers scale out immediately under load.

## 0.4.7

* Enable random split prefixes by default for all Quickwit processes with `QW_RANDOM_SPLIT_PREFIX=true`.
* Add HorizontalPodAutoscaler support for compactors
* Preserve an explicit `use_metastore_read_replica` setting instead of always defaulting it to `true`, allowing a read-only metastore to be disabled safely without disrupting searchers still using it.

## 0.4.6

* Update Docker image to `v0.1.32`.
* Add `metastore_ro` values to deploy a read-only metastore replica pool (dedicated Deployment, PDB, and Service) for scaling metastore reads independently of the writer.
* Add `enableStandaloneCompactors` cluster-wide flag and a dedicated compactor Deployment/PDB/Service; when enabled, indexers stop merging locally and the janitor drives compaction via the dedicated workers instead.
* Disable ingest v1 by default (`QW_DISABLE_INGEST_V1=true`), overridable via `environment`.
* Route BYOC service traces to the Datadog telemetry intake, gated the same way as logs and metrics (via `datadog.byocTelemetry.enabled`), sampled at a fixed 20% rate.
* Use a dedicated `health` port for liveness/startup probes instead of the `rest` port.

## 0.4.5

* Update Docker image to `v0.1.31`.
* Add `indexer.volumeAttributesClass` and `searcher.volumeAttributesClass` values to provision a Kubernetes `VolumeAttributesClass` for the indexer/searcher persistent volumes, allowing tuning of volume attributes such as IOPS and throughput. Disabled by default; requires Kubernetes >= 1.31 and a mandatory `driverName` when enabled.
* Fix the Kubernetes advertise address by setting the `KUBERNETES_POD_IP` environment variable from the pod IP (`status.podIP`) instead of the pod name.

## 0.4.4

* Disable `serviceAccount.automountServiceAccountToken` by default to reduce token exposure on pods that don't need Kubernetes API access.
* Enable `securityContext.readOnlyRootFilesystem` by default across all workloads for defense-in-depth hardening.

## 0.4.3

* Add global `volumes` and `volumeMounts` values that apply to all components, merged with the existing per-component `extraVolumes`/`extraVolumeMounts`.
* Add global `topologySpreadConstraints` applied to all workload pods and merged with per-component topology spread constraints.
* Merge upstream Quickwit Helm chart version 0.8.5.

## 0.4.2

* Update Docker image to `v0.1.29`.
* Add Kubernetes node name as an OpenTelemetry resource attribute (`host.name`).
* Stop setting the `CP_RETENTION_PERIOD` environment variable. The `cloudprem.index.retention` value is now ignored and deprecated; it will be removed in a future release. Retention can now be set per index from the UI.

## 0.4.1

* Update Docker image to `v0.1.28`.
* Enable `datadog.byocTelemetry.enabled` by default.
* Expose pomsky-intake host metadata forwarders. New container/service ports `host-meta` (8787) and `inv-meta` (8788) for the agent's `POST /intake` and `POST /api/v1/metadata` payloads, plus ingress rules routing those paths to the new ports. Gated by `intake.forwardHostMetadata.enabled` (default `true`); disable when the agent is dual-shipping to BYOC and SaaS to avoid duplicate host metadata writes.

## 0.4.0

* Update Docker image to `v0.1.26`.
* Add intake service: new `intake` deployment, service, configmap, HPA, PDB, and ingress (disabled by default; enable with `intake.enabled=true`) for accepting Datadog Agent and OTLP traffic ([#74](https://github.com/DataDog/pomsky-helm-charts/pull/74)).
* Add top-level `signals` config (`logs`, `metrics`, `traces`) to gate intake ingress paths and the indexes the cloudprem binary creates on startup. Defaults: logs enabled, metrics and traces disabled.

## 0.3.3

* TON-347: Replace imgix image URLs with DRUIDS equivalent ([#2608](https://github.com/DataDog/helm-charts/pull/2608)).

## 0.3.2

* Update Docker image to `v0.1.25`

## 0.3.1

* Remove unnecessary `datadog-values.yaml` file

## 0.3.0

* Update Docker image to `v0.1.24`

## 0.2.4

* Update Docker image to `v0.1.23`
* Set default `QW_LOG_FORMAT` to `DDG`
* Remove default CPU limits from all components
* Fix default environment variables (`NO_COLOR`, `QW_DISABLE_TELEMETRY`, `QW_LOG_FORMAT`) not being applied when `environment` is empty

## 0.2.3

* Add support for annotations on searcher PersistentVolumeClaim (`searcher.persistentVolume.annotations`)
* Merge upstream Quickwit Helm chart version 0.8.4

## 0.2.2

* Update Docker image to `v0.1.22`

## 0.2.1

* Add support for annotations on indexer PersistentVolumeClaim (`indexer.persistentVolume.annotations`)
* Propagate global `annotations` and `podAnnotations` to index/source creation jobs
* Conditionally render services based on component `enabled` flag
* Merge upstream Quickwit Helm chart version 0.8.3

## 0.2.0

* Update Docker image to `v0.1.21`
* Add auto-configuration based on pod size (`podSize`)
* Merge upstream Quickwit Helm chart version 0.8.1
  * **Breaking:** Component-specific `affinity` values (e.g. `searcher.affinity`) now take precedence over global `affinity`. Previously, global values took precedence.

## 0.1.15

* Read availability zone using Kubernetes Downward API
* Disable self-export and ingest of traces by default

## 0.1.14

* Add support for PodDisruptionBudget for metastore

## 0.1.13

* Update Docker image to `v0.1.16`
* Update resource requests and limits to match new sizing recommendations
* Add support for customizing cluster ID
* Add support for `topologySpreadConstraints`

## 0.1.12

* Use Docker image version `v0.1.15`
* Fix indentation under control plane resources section

## 0.1.11

* Fix typo in `valueFrom` defining API key environment variable
* Use latest Docker image including new ingest latency metric and minor bugfixes

## 0.1.10

* Enable reverse connection by default
* Parse syslog-formatted events natively

## 0.1.9

* Add support for reverse connection
* Add tokenizer that behaves like the one used in the SaaS products
* Improve CPU utilization for configurations with fewer than 4 vCPUs
* Export metrics from CloudPrem pods to Datadog Agent or DogStatsD server
* Add sensible defaults for indexer resources
* Add ability to set retention period from the helm chart values
* Improve observability
* Fix bug occurring with TableView widget

## 0.1.8

* Add support for Azure

## 0.1.7

* Add support for autoscaling via Horizontal Pod Autoscaler (HPA) for the indexer and search StatefulSets.

## 0.1.6

* Add support for NGINX Ingress Controller

## 0.1.5

* Introduce `aws.partition` parameter to support service account role ARNs in China regions.

## 0.1.4

* Enable preprocessing by default
* Fix some field remapping issues (most notably, remap `msg` field)
* Fix document tiebreaker
* Fix index/source creation bootstrap job

## 0.1.3

* Add a config parameter to keep-alive connections. By default, it is enabled.
* Isolate CloudPrem gRPC endpoint as a different server running on a different port, to reduce risks of misconfiguration.
For backward compatibility, the CloudPrem endpoint is still available on the regular gRPC port too.
* Add average aggregation
* Support missing options on the attribute remapper:
    * tags can be used as a source and target via `source_type`/`target_type`
    * `target_format` tries to cast attributes into `string`, `integer` or `double`
    * `override_on_conflict`: override if the attribute/tag already exists
* Remap all core attributes in the preprocessing step (remapping did not cover all aliases before)

## 0.1.2

* Add pipelinesConfig property to values.yaml https://github.com/DataDog/pomsky-helm-charts/pull/4
* Fix sort order for same-second documents
* Indexing pomsky's traces in pomsky by default

## 0.1.1

* Load index config from file instead of inline definition
* Switch to gRPC health check for public ALB
* Upgrade image to v0.1.1

## 0.1.0

* Initial version
