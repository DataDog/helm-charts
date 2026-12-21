# Datadog changelog

## 3.292.0

* Set `DD_CONTAINER_IMAGE_ENABLED`, `DD_SBOM_ENABLED`, `DD_SBOM_CONTAINER_IMAGE_ENABLED` and `DD_SBOM_HOST_ENABLED` on the `system-probe` container too while the Agent collects SBOMs, as on the `agent` container, so that both default `sbom.enrichment.usage.enabled` from the same settings. On `system-probe`, a value the user sets for one of them through `agents.containers.systemProbe.env` or `agents.containers.systemProbe.envDict` replaces the chart's. Agents that include [DataDog/datadog-agent#59519](https://github.com/DataDog/datadog-agent/pull/59519) turn the enrichment on by default when `datadog.securityAgent.runtime.enabled` and either `datadog.sbom.containerImage.enabled` or `datadog.sbom.host.enabled` are true, outside GKE Autopilot and GDC. Other Agents leave it off. The settings on `system-probe` also fix the host SBOM, which went out without usage with `datadog.sbom.enrichment.usage.enabled` and `datadog.sbom.host.enabled` both true and config streaming off. Agent 7.86.0 added that usage, which system-probe reports when `sbom.enabled` and `sbom.host.enabled` are on in its own configuration. With config streaming off, the chart's SBOM settings reach that configuration through the environment of the `system-probe` container.
* Default `datadog.sbom.enrichment.usage.enabled` to null, which leaves the Agent default in place. `false` now sets `DD_SBOM_ENRICHMENT_USAGE_ENABLED=false` on the `agent` and `system-probe` containers, outside GKE Autopilot and GDC. The chart reads `true`, `t` and `1` as true, and `false`, `f` and `0` as false, ignoring case. Any other value, such as `"yes"`, leaves the Agent default. The old chart took any string but `""` as true, so a string the chart now reads as false, such as `"false"` or `"0"`, turns the enrichment off, and a string outside both lists, such as `on` or `off` given to `--set`, leaves the Agent default. A value set for `DD_SBOM_ENRICHMENT_USAGE_ENABLED` through `datadog.env`, `datadog.envDict`, or the `env` or `envDict` of a container, or for `sbom.enrichment.usage.enabled` in `agents.customAgentConfig` with `agents.useConfigMap`, wins over the chart value.
* Upgrade notes: values that keep the old default `false` now turn the enrichment off, over a value set through `envFrom` too. A release upgraded with `helm upgrade --reuse-values` keeps that default: upgrade with `--reset-then-reuse-values`, or add `--set datadog.sbom.enrichment.usage.enabled=null`, to take the Agent default. A copy of an older `values.yaml` carries the same key: delete it there. A value set on the `agent` container alone, through `agents.containers.agent.env` or `envDict`, for `DD_SBOM_ENRICHMENT_USAGE_ENABLED` or one of the SBOM settings above, now differs from the one system-probe gets: with `DD_SBOM_ENRICHMENT_USAGE_ENABLED=false` on the `agent` container, system-probe runs the enrichment where the Agent default turns it on, and the core agent never reads its usage. Set the chart values instead. A release that sets `DD_SBOM_ENRICHMENT_USAGE_ENABLED` through env or envDict along with `datadog.sbom.enrichment.usage.enabled: true` loses the variable on the first upgrade to this version. The chart now leaves its own entry out where the user sets the variable. Where a container loses one of several env entries with the same name, a client-side update (Helm 3, Helm 4 on a release Helm 3 installed, or `kubectl apply` without `--server-side`) deletes them all. Upgrade or apply again to restore the variable, or run this upgrade with `--force` (`--force-replace` in Helm 4) to keep it.

## 3.291.0

* Bump Datadog Operator chart dependency to 2.34.0.
* Bump Datadog CRD chart dependency to 2.27.0.
* Bump Operator image tag to 1.33.0.

## 3.290.0

* Add `datadog.gpuMonitoring.driverEvents.enabled` (default `false`, requiring Agent 7.85.0+, `datadog.gpuMonitoring.enabled` and `datadog.gpuMonitoring.privilegedMode`) to collect GPU driver events, such as NVIDIA XID errors and NVLink faults, from the kernel log. It sets `DD_GPU_MONITORING_DRIVER_EVENTS_ENABLED` on the Agent and system-probe containers, mounts the host's `/dev/kmsg` read-only into the system-probe container and adds the `SYSLOG` capability to it. The capability is added to the defaults, so a custom `agents.containers.systemProbe.securityContext` doesn't need to list it. On nodes with `kernel.dmesg_restrict=1`, opening `/dev/kmsg` needs `CAP_SYSLOG`. Linux 6.8 and earlier also accepted `CAP_SYS_ADMIN`, with a deprecation warning, but newer kernels such as 6.11 don't. The setting is ignored on GKE Autopilot and GDC.

## 3.289.1

* Bump default Agent, Cluster Agent, and Cluster Checks Runner to 7.86.3 ([#3184](https://github.com/DataDog/helm-charts/pull/3184)).

## 3.289.0

* Add the `K8S_NODE_NAME` environment variable, from `spec.nodeName`, to the DaemonSet `otel-agent` container, as the OpenTelemetry Helm charts do. OpenTelemetry Collector components that only watch the objects of their node, such as the `k8s_attributes` processor with `filter.node_from_env_var: K8S_NODE_NAME`, then work without extra values. The chart doesn't add it when `datadog.env`, `datadog.envDict`, `agents.containers.otelAgent.env`, or `agents.containers.otelAgent.envDict` already defines `K8S_NODE_NAME`, nor on GKE Autopilot and GDC (`providers.gke.autopilot`, `providers.gke.gdc`), whose WorkloadAllowlist doesn't permit it yet.

## 3.288.0

* Add `datadog.workloadIdentity` to authenticate the node Agent, Cluster Agent, and Cluster Checks Runners with a projected Kubernetes service account token (Workload Identity Federation, audience `datadog/<orgUUID>`). Requires `datadog.apiKey` or `datadog.apiKeyExistingSecret`: the Agents keep `DD_API_KEY` and use it until their first token exchange succeeds, so a misconfigured issuer or mapping doesn't stop data during the rollout; NOTES show how to check that workload identity is active. Requires Agent, Cluster Agent, and Cluster Checks Runner 7.88.0+ and Linux nodes; not yet supported on GKE Autopilot or GDC, or with the OTel collector or gateway.

## 3.287.1

* Bump default Agent, Cluster Agent, and Cluster Checks Runner to 7.86.2 ([#3176](https://github.com/DataDog/helm-charts/pull/3176)).

## 3.287.0

* Scan the host root for host SBOMs, as the Datadog Operator does. With `datadog.sbom.host.enabled`, the Agent container mounts the host's `/` at `/host/root`, read-only, and sets `HOST_ROOT` to it, in place of the host's `/var/lib/apk`, `/var/lib/dpkg` and `/var/lib/rpm`. Host SBOMs of Alpine, Wolfi and Chainguard OS nodes listed no package, and from Agent 7.88.0 their host scans fail. Host SBOMs now also identify Debian and give its packages purls, report Ubuntu Pro ESM, and with the languages analyzers cover the whole host.
* The Agent container can read every host file, and an autodiscovery log configuration, such as a pod annotation with `type: file`, can tail any of them. On Kubernetes 1.34 and later with `datadog.hostVolumeMountPropagation` set to `None`, the chart sets `recursiveReadOnly: IfPossible`, which takes effect with containerd 2.0 or CRI-O 1.30 and Linux 5.12. The chart starts at 1.34 because a 1.30 kubelet fails the pod on it when the runtime supports it, and the version skew policy allows 1.30 kubelets in clusters up to 1.33. Elsewhere only the top of the mount is read-only, and the host's `/proc`, `/sys`, `/run` and the other filesystems mounted under `/` stay writable through `/host/root`. With propagation `None`, the Agent container holds every host mount present when it starts, CSI volumes included, until it restarts. `HostToContainer` releases them as the host unmounts them, at the cost of `recursiveReadOnly`.
* With host SBOM on, the host scan and container image scans read the host through `/host/root`, and an absolute symbolic link there leads out of it. On nodes where `/var`, `/var/lib`, or the storage of containerd, Docker or CRI-O is such a link, as to another disk, image scans fail and host SBOMs miss the packages behind it. From Agent 7.88.0, such host scans fail too.
* With host SBOM and NVIDIA GPU monitoring on GKE COS, the chart sets `DD_GPU_NVML_LIB_PATH` to the NVIDIA library it mounts, unless `datadog.env`, `datadog.envDict`, `agents.containers.agent.env` or `agents.containers.agent.envDict` set it. It overrides a value from `envFrom` or from `gpu.nvml_lib_path` in `agents.customAgentConfig`.
* Values that mount `/host/root` in the Agent containers through `agents.volumeMounts`, or define a `hostroot` volume through `agents.volumes`, keep theirs, and a `hostroot` volume must hold the host's `/`.
* Before upgrading, allow the `/` hostPath in admission policies that allow-list hostPaths, such as Gatekeeper or Kyverno ones: otherwise they reject the new Agent pods, and nodes are left without an Agent as the DaemonSet rolls out, or they reject the DaemonSet and fail the upgrade. Releases that run CWS, USM, GPU monitoring or compliance have the volume already.

## 3.286.1

* Update `fips.image.tag` to `1.1.36` fixing CVEs and updating packages.

## 3.286.0

* Enable Agent Data Plane by default on Linux for Agent 7.84.0 and later, matching the Datadog Operator's Linux Agent Data Plane default. `datadog.dataPlane.enabled` now defaults to unset: when omitted, the chart adds the `agent-data-plane` container to the Agent DaemonSet, which takes over DogStatsD from the core Agent. The default stays off for Windows, for Agent versions before 7.84.0, when `agents.image.doNotCheckTag` or `agents.image.digest` is set (the chart can't tell the Agent version), when `datadog.dataPlane.dogstatsd.enabled` is false, when DogStatsD is disabled in the core Agent with `DD_USE_DOGSTATSD: false` in `datadog.env`, `datadog.envDict`, `agents.containers.agent.env` or `agents.containers.agent.envDict` or with `use_dogstatsd: false` in `agents.customAgentConfig`, or when `DD_DATA_PLANE_ENABLED` or `DD_DATA_PLANE_DOGSTATSD_ENABLED` is false in `agents.containers.agent.env` or `agents.containers.agent.envDict` (otherwise ADP would have no pipeline, and would exit and restart repeatedly), on GKE GDC, on GKE Autopilot clusters without WorkloadAllowlist support, and on GKE Autopilot with `agents.useConfigMap` (the Datadog WorkloadAllowlist doesn't allow the `datadog-yaml` mount in the `agent-data-plane` container). Set `datadog.dataPlane.enabled` to `false` to opt out; an explicit `true` or `false` always takes precedence. If DogStatsD is disabled some other way, such as through `envFrom` or a ConfigMap, set `datadog.dataPlane.enabled` to `false`. Like the other Agent containers, `agent-data-plane` has no default resource requests or limits outside GKE Autopilot. If the Agent's namespace has a ResourceQuota on compute resources and no LimitRange that provides defaults, set `agents.containers.agentDataPlane.resources`, or set `datadog.dataPlane.enabled` to `false`, before upgrading: otherwise the quota rejects the new Agent pods and nodes are left without an Agent as the DaemonSet rolls out.

## 3.285.1

* Run the Agent container unconfined under AppArmor only for the mount scan of container images, which needs it: with `agents.podSecurity.apparmor.enabled`, `datadog.sbom.containerImage.uncompressedLayersSupport` true and `overlayFSDirectScan` false, on an Agent before 7.87.0 or an image with `agents.image.doNotCheckTag`. The in-place scan of Agent 7.87.0 and later, and the `overlayFSDirectScan` scan of earlier Agents, read the runtime storage under the default profile. Render the runtime storage volumes and set `DD_SBOM_CONTAINER_IMAGE_OVERLAYFS_DIRECT_SCAN` when `overlayFSDirectScan` is set without `uncompressedLayersSupport`. That combination rendered the mounts without their volumes, which the API rejects. The `SYS_ADMIN` capability serves the in-place scan from Agent 7.88.0, which uses it to find the directories that a later image layer replaced in containerd images. The 3.283.1 entry said Agent 7.87.0 does.

## 3.285.0

* Apply `agents.containers.agentDataPlane.securityContext` to the `agent-data-plane` container again. It stopped being rendered in 3.163.0, so the container ran without the documented default of `readOnlyRootFilesystem: true`, unlike the other Agent containers, and overrides had no effect.
* Make Agent Data Plane internal telemetry collection opt-in with the new `datadog.dataPlane.telemetry.enabled` value, which defaults to `false`. Previously, enabling ADP always added an `openmetrics` autodiscovery check on the `agent-data-plane` container. Releases that set `datadog.dataPlane.enabled` and want to keep collecting ADP telemetry need to set `datadog.dataPlane.telemetry.enabled` to `true`.
* Fix that `openmetrics` check on Agent 7.81.0 and later. ADP 1.2.0, first bundled with Agent 7.81.0, stopped serving internal telemetry on `agents.containers.agentDataPlane.telemetryApiPort` (5102) and serves it on `agents.containers.agentDataPlane.unprivilegedApiPort` (5100) instead, so the check failed with "connection refused" and collected no ADP metrics. On those versions, the check now scrapes the unprivileged API port, and the chart no longer sets `DD_DATA_PLANE_TELEMETRY_ENABLED` and `DD_DATA_PLANE_TELEMETRY_LISTEN_ADDR`, which ADP ignores. Older Agents keep the dedicated telemetry port when telemetry is enabled.

## 3.284.0

* Add `datadog.containerLifecycle.extendedSet` (default `true`, requiring Agent 7.85.0+), which sets `DD_CONTAINER_LIFECYCLE_EXTENDED_SET` on the Agent container to enable the extended set of container lifecycle events rather than termination events only.

## 3.283.1

* Stop setting `DD_SBOM_CONTAINER_IMAGE_USE_MOUNT` on Agent 7.87.0 and later, which scan container images in place by default, from the containerd snapshotter directories that `datadog.sbom.containerImage.uncompressedLayersSupport` mounts read-only. Images with `agents.image.doNotCheckTag` keep the variable, which a 7.87.0 or later Agent ignores with a warning. The Agent container keeps the `SYS_ADMIN` capability, which the in-place scan uses to find the directories that a later image layer replaced.

## 3.283.0

* [Host Profiler] Mark the Host Profiler as Limited Availability (LA). The `host-profiler` container and its seccomp setup init container now use the official `<registry>/ddot-ebpf` image, with the tag taken from `agents.image.tag` (like the standalone `ddot-collector` image), instead of `datadog/ddot-ebpf-dev:nightly-latest`. Requires Agent 7.86.0+ unless `agents.image.doNotCheckTag` is set, and fails to render with `useFIPSAgent` since ddot-ebpf has no FIPS variant. The experimental `datadog.hostProfiler.image` option is removed and has no effect; use `registry` to pull from a mirror.

## 3.282.1

* Create the OTel Collector ClusterRole rules for the Kubernetes Attributes Processor when it uses its new name, `k8s_attributes` (or `k8s_attributes/<name>`), in `datadog.otelCollector.config` or `otelAgentGateway.config`. Previously only the deprecated `k8sattributes` name was detected, so the processor was left without permission to read pods, namespaces and replicasets. The deprecated name is still supported.

## 3.282.0

* Leave the SBOM analyzers to the Agent by default: `datadog.sbom.host.analyzers` and `datadog.sbom.containerImage.analyzers` now default to `[]`, in place of `["os"]`, and the chart sets `DD_SBOM_HOST_ANALYZERS` and `DD_SBOM_CONTAINER_IMAGE_ANALYZERS` only from analyzers set in the values. Released Agents default to `["os"]`, so their scans stay the same, except where the analyzers come from `datadog.env`, `datadog.envDict`, `datadog.envFrom`, `agents.containers.agent.envFrom` or `agents.customAgentConfig`: the old default overrode those, and they now take effect. A release that sets either variable through `datadog.env`, `datadog.envDict`, `agents.containers.agent.env` or `agents.containers.agent.envDict` loses it on the first `helm upgrade` to this version: Helm's client-side upgrade (Helm 3, and Helm 4 on a release Helm 3 installed) patches away every entry of a name the chart stops listing. The next `helm upgrade`, or this one with `--force`, restores it. To pin OS packages alone, set the analyzers to `["os"]`.

## 3.281.3

* Mount the container and pod log volumes in the DaemonSet `otel-agent` container when `datadog.otelCollector.logs.enabled` is true and the OTel Collector config uses the File Log Receiver under its new name, `file_log` (or `file_log/<name>`). Previously only the deprecated `filelog` name was detected, so the receiver couldn't read `/var/log/pods` and `/var/log/containers`. The deprecated name is still supported.

## 3.281.2

* Use the `otlp_http` exporter name instead of its deprecated alias `otlphttp` in the default DaemonSet OTel config generated when `otelAgentGateway.enabled` is true and `datadog.otelCollector.config` is empty, for Agent 7.76.0+ (OTel Collector v0.144.0+) and when `agents.image.doNotCheckTag` is true. Older Agent images keep `otlphttp`, which their Collector requires.

## 3.281.1

* Bump default Agent, Cluster Agent, and Cluster Checks Runner to 7.86.1.

## 3.281.0

* Add `datadog.gpuMonitoring.tracing.enabled` to inject the GPU tracer into pods labeled `admission.datadoghq.com/gpu.enabled: "true"` through the Cluster Agent admission controller (`DD_GPU_TRACING_ENABLED`, requires Cluster Agent 7.85.0+ and `datadog.gpuMonitoring.enabled`). `datadog.gpuMonitoring.tracing.ddTraceVersions` selects the injected tracer versions (`DD_GPU_TRACING_TRACER_VERSIONS`).

## 3.280.0

* Add `datadog.gpuMonitoring.vendor` (`nvidia` by default, or `amd`) to select the GPU vendor, as `features.gpu.vendor` does in the Datadog Operator. With `amd`, the Agent pods get no NVIDIA-only settings (`NVIDIA_VISIBLE_DEVICES`, `DD_ENABLE_NVML_DETECTION`, `CAP_MKNOD`, the NVIDIA device and driver library mounts), `datadog.gpuMonitoring.runtimeClassName: nvidia` is treated as no RuntimeClass, and on Agent 7.86.0+ the AMD GPU check is enabled (`DD_GPU_AMD_ENABLED`, `AMD_VISIBLE_DEVICES`). Unknown vendors fall back to `nvidia` with a warning; GKE Autopilot and GDC ignore `vendor`. No change on upgrade: `nvidia` is the default.

## 3.279.2

* Update `fips.image.tag` to `1.1.35` fixing CVEs and updating packages.

## 3.279.1

* Bump default Agent, Cluster Agent, and Cluster Checks Runner to 7.86.0 ([#3033](https://github.com/DataDog/helm-charts/pull/3033)).

## 3.279.0

* Add `datadog.kueue.events.enabled` and `datadog.kaiScheduler.events.enabled` to send the Kueue Workload and KAI PodGroup events from the Cluster Agent leader (`job_scheduler_events` check, requires Cluster Agent 7.87.0+). The Kueue check is then configured with `collect_workload_events: false`. The chart does not configure the `kai_scheduler` check: set `collect_podgroup_events: false` on your own instances.

## 3.278.0

* Enable the Cluster Agent Private Action Runner's built-in Kubernetes remediation actions when `clusterAgent.privateActionRunner.k8sRemediationEnabled` is true, in addition to granting their RBAC. Extend remediation permissions for deployment rollback, StatefulSets, pod deletion, autoscalers, Jobs, and CronJobs. Requires a Cluster Agent image supporting `private_action_runner.kubernetes_remediations_enabled`.

## 3.277.0

* Add opt-in liveness and readiness probes to the DaemonSet `otel-agent` container (`enabled: false` by default). Set `agents.containers.otelAgent.livenessProbe.enabled: true` and/or `agents.containers.otelAgent.readinessProbe.enabled: true` to activate. When enabled, probes perform an HTTP GET on `healthPort` (default 13133, configurable via `agents.containers.otelAgent.healthPort`). The OTel config must define the `health_check` extension on `0.0.0.0:<healthPort>` and enable it in `service.extensions`; the extension auto-added by the DDOT converter binds to `localhost` and is not reachable by the kubelet.

## 3.276.0

* Bump Datadog Operator chart dependency to 2.33.0.
* Bump Datadog CRD chart dependency to 2.26.0.
* Bump Operator image tag to 1.32.0.

## 3.275.1

* Set `DD_DISCOVERY_ENABLED=false` on the Agent container when Service Discovery resolves to disabled on Linux (for example `datadog.discovery.enabled: false`). The Agent defaults `discovery.enabled` to true on Linux since 7.79.0, and `system-probe.yaml` is only mounted when system-probe is deployed, so the Agent kept polling a missing system-probe socket and logged `failed to get services` errors every minute. A user-provided `DD_DISCOVERY_ENABLED` in `datadog.env`, `datadog.envDict`, `agents.containers.agent.env` or `agents.containers.agent.envDict` takes precedence.

## 3.275.0

* Bump datadog-csi-driver dependency version to `0.9.0`

## 3.274.0

* Add `datadog.kubernetesEvents.eventCollectionMode` to configure the `event_collection_mode` of the `kubernetes_apiserver` check (`poll` or `watch`). Requires Cluster Agent 7.81.1+.

## 3.273.1

* Mount the host's `/etc/passwd` read-only at `/host/etc/passwd` in eligible process containers for Agent >= 7.86.0, including 7.86.0+ prereleases. Older or unknown images, `agents.image.doNotCheckTag`, and GKE Autopilot keep `/etc/passwd` (with `agents.image.digest`, the tag still decides the version), and security mounts are unchanged. Autopilot support follows once a WorkloadAllowlist permitting `/host/etc/passwd` is published. Gohai username lookup remains a known limitation; see the README's process passwd mounts section.

## 3.273.0

* [PROF-16651][Host-Profiler] align runasroot setting with operator ([#3074](https://github.com/DataDog/helm-charts/pull/3074)).

## 3.272.0

* Add `cumulativetodelta` to the converter features of the OTel Agent Gateway and of the OTel Agent DaemonSet in the Gateway setup, and set `DD_OTELCOLLECTOR_GATEWAY_DAEMONSET=true` on that DaemonSet. The DaemonSet then converts cumulative metrics to delta before they reach the Gateway, so deltas stay correct with any number of Gateway replicas; the Gateway converts metrics sent to it directly, which is correct with one replica (the default). Requires Agent 7.83.0 or newer for the Gateway and an Agent release with DataDog/datadog-agent#59235 for the DaemonSet; older images ignore these settings.

## 3.271.0

* Config sync now uses the Agent IPC unix socket instead of the `agent_ipc` TCP port on linux, when the agent image supports it (7.85.0+): `DD_AGENT_IPC_USE_SOCKET` is set instead of `DD_AGENT_IPC_PORT` on the Agent, OTel Agent, host profiler and system-probe containers. The socket is created in the shared run_path volume mounted across the agent containers, which is also mounted in system-probe when config sync is enabled for direct send. Windows, GKE Autopilot, GKE GDC and older agent images keep the TCP port.

## 3.270.1

* Deprecate `datadog.systemProbe.bpfDebug`. This setting would not work correctly with released datadog-agent images.

## 3.270.0

* `datadog.privateActionRunner.splitEnabled` now defaults to `true` on Agent 7.84.0+. Set `splitEnabled: false` to opt back into the monolithic runner.

## 3.269.2

* Fix OTel CI values files: set `include` on the `filelog` receivers in `agent-otel-collector-logs-values.yaml`, which newer OTel Agent versions require, and use the all-zeros fake API key, which the Agent skips validating, where the collector config sets its own `api.key`. Pin Helm 3 in the `install-chart` CI job ([#3057](https://github.com/DataDog/helm-charts/pull/3057)).

## 3.269.1

* Disable config streaming by default to restore per-container Agent environment settings. Set `datadog.configStream.enabled: true` to opt in explicitly.

## 3.269.0

* Add `datadog.privateActionRunner.packetCapture.enabled` to run remote packet captures through the node Private Action Runner (requires Agent 7.86.0+, Linux only; ignored on older Agents or when `datadog.privateActionRunner.enabled` is false). It runs the System Probe with `packet_capture` enabled and the `SYS_ADMIN`, `SYS_RESOURCE`, `NET_ADMIN`, `NET_RAW` and `IPC_LOCK` capabilities, and shares with the runner, read-only, a socket that serves only packet capture, never the full System Probe socket. Captures see the node's traffic only with `agents.useHostNetwork: true`; otherwise they see only the Agent pod's network namespace. Floating tags such as `latest` or `7` resolve to the chart default Agent version (7.84.6), and tags that are not versions are not trusted, so the feature stays off unless `agents.image.tag` is 7.86.0+ or `agents.image.doNotCheckTag` is set; when pinning `agents.image.digest`, set `agents.image.doNotCheckTag: true`, since the tag, not the digest, decides the version. Add `com.datadoghq.remoteaction.pcap.runCapture` to `datadog.privateActionRunner.actionsAllowlist` to let workflows run captures; the chart does not add it.

## 3.268.0

* Replace `datadog.jemalloc.enabled` with `datadog.jemalloc.disable` (default `false`). Agent 7.87.0+ Linux images enable jemalloc by default. Set `datadog.jemalloc.disable: true` to override `LD_PRELOAD` with `/opt/lib/nosys.so` for the node core Agent, trace-agent, process-agent, security-agent, system-probe, and enabled Cluster Check Runners. Explicit environment overrides continue to take precedence. Remove the old `datadog.jemalloc.enabled` setting from your values. Disabling jemalloc is not supported on GKE Autopilot; the chart rejects `datadog.jemalloc.disable: true` on Autopilot.

## 3.267.1

* Update `fips.image.tag` to `1.1.33` fixing CVEs and updating packages.

## 3.267.0

* Add `datadog.kaiScheduler.enabled` to enable KAI Scheduler PodGroup collection in the Cluster Agent, which tags pods with their KAI workload and queue, and grant the Cluster Agent `list` and `watch` on KAI PodGroups (requires Agent and Cluster Agent 7.86.0+). With `datadog.gpuMonitoring.enabled`, it also maps KAI fractional GPUs to the containers using them.

## 3.266.1

* Remove the experimental label from the `csi` value of `datadog.apm.instrumentation.injectionMode`. CSI injection is generally available.

## 3.266.0

* Grant the `kubernetes_state_core` check list/watch on `resource.k8s.io` `resourceclaims`, `resourceslices` and `devicetaintrules` when the Cluster Agent (or the Cluster Checks Runner, when `datadog.kubeStateMetricsCore.useClusterCheckRunners` is set) is 7.85.0+, so users can enable Dynamic Resource Allocation metrics by adding these collectors to `kubernetes_state_core.yaml` in `clusterAgent.confd`. The chart does not add the collectors itself.
* Mount the host `/var/run/cdi` directory read-only at `/host/var/run/cdi` in the Agent container when `datadog.gpuMonitoring.enabled` is set, so the Agent can attribute GPUs to pods that use DRA.

## 3.265.0

* Add `datadog.kubernetesActions.communication.remoteConfiguration.enabled` and `datadog.kubernetesActions.communication.privateActionRunner.enabled` to choose how the Cluster Agent receives Kubernetes actions. Both are enabled by default, so `datadog.kubernetesActions.enabled: true` alone uses both channels; disable `privateActionRunner` for Remote Configuration only. Enabling `privateActionRunner` enables the Cluster Agent Private Action Runner automatically.
* Kubernetes Actions now requires Cluster Agent 7.84.0 or greater (previously 7.79.0); `datadog.kubernetesActions` is ignored on older versions. On Cluster Agent 7.86.0+, disabling `remoteConfiguration` turns off the Remote Configuration channel, and disabling `privateActionRunner` keeps Kubernetes actions out of the Private Action Runner.
* Grant the Cluster Agent the Kubernetes Actions RBAC for rollback deployment (`replicasets`: get, list).

## 3.264.0

* Add `datadog.configStream.enabled` to control whether the Trace Agent, Process Agent, Security Agent and System Probe take their configuration from the Agent. Unset follows the Agent version, enabled from 7.85.0 onwards; an explicit value overrides it. The settings the chart mirrors onto the Agent container are gated on the same value, so the chart and the Agent cannot disagree.
* Set the per-remote-agent log levels (`DD_SECURITY_AGENT_LOG_LEVEL`, `DD_PROCESS_CONFIG_LOG_LEVEL`, `DD_APM_LOG_LEVEL`, `DD_SYSTEM_PROBE_LOG_LEVEL`) on the Agent container when the corresponding `agents.containers.<name>.logLevel` is set. Under config streaming the remote agents take their log level from the Agent.
* Mirror the settings that were rendered only on a remote agent's container -- five `DD_COMPLIANCE_CONFIG_*` and three `DD_RUNTIME_SECURITY_CONFIG_*` on the Security Agent, six `DD_NETWORK_PATH_*` on the Process Agent -- onto the Agent container, so config streaming carries them.
* Exclude GKE Autopilot and GDC from the Agent container's `DD_COMPLIANCE_CONFIG_ENABLED` unless `datadog.securityAgent.compliance.runInSystemProbe` is set, matching the Security Agent's own gate. Without this, streaming would start compliance in the Security Agent on platforms where the chart disables it.
* Set `DD_RUNTIME_SECURITY_CONFIG_ENABLED` and `DD_RUNTIME_SECURITY_CONFIG_DIRECT_SEND_FROM_SYSTEM_PROBE` on the Agent container, mirroring the existing compliance pair. Agent 7.85.0+ streams configuration from the Agent to the Security Agent and System Probe and discards their local environment, so without this the Security Agent received the default (`false`) for `runtime_security_config.enabled` and exited with all components deactivated, crash-looping the pod.

## 3.263.2

* Pass the pod name to the node Agent using the Kubernetes downward API.

## 3.263.1

* Fix CSPM host benchmarks run in system-probe (`datadog.securityAgent.compliance.runInSystemProbe`), which evaluated no rule on RPM-based nodes, ran their SCE checks against the system-probe container, and aborted on FIPS hosts.
* Allow `chroot`, `fchdir`, `mlock` and `munlock` in the system-probe seccomp profile when host benchmarks run in system-probe.

## 3.263.0

* Leave `datadog.traceroute.enabled` unset by default and render `traceroute.enabled` in `system-probe.yaml` only when it is set. With Agent 7.84.0+, system-probe then enables traceroute automatically when Network Path dynamic tests are enabled, which lets Network Path basic dynamic tests run on hosts with `datadog.networkMonitoring.enabled`. Set `datadog.traceroute.enabled: false` to keep traceroute disabled.

## 3.262.0

* Add `datadog.dataSecurity.enabled` (default `false`) to enable Data Security scans scheduled from Datadog. Available with Agent 7.84.3 or newer. Enabling it also enables Remote Configuration on the node Agent when `remoteConfiguration.enabled` is true.

## 3.261.1

* Bump default Agent, Cluster Agent, and Cluster Checks Runner to 7.84.6 ([#2994](https://github.com/DataDog/helm-charts/pull/2994)).
* Bump Datadog Operator chart dependency to 2.31.0 and Operator image tag to 1.31.2.

## 3.261.0

* Add a `tracefs` (`/sys/kernel/tracing`) volume and `system-probe` mount when `providers.talos.enabled` is set.
* Fix NPM, USM, OOM kill, TCP queue length, and CWS failing to load their eBPF probes on Talos.

## 3.260.1

* Update `fips.image.tag` to `1.1.32` fixing CVEs and updating packages.

## 3.260.0

* Add `datadog.kueue.enabled` to enable Kueue metadata collection in the Cluster Agent and the Kueue check (requires Agent and Cluster Agent 7.82.0+). The check runs as an endpoints check against each Kueue controller pod and requires `datadog.clusterChecks.enabled`. Use `datadog.kueue.metricsService` to point it at a non-default Kueue metrics Service, and `datadog.kueue.collectWorkloadEvents` to disable Workload lifecycle events and the node Agent read access to Kueue Workloads.

## 3.259.1

* Fix OTel Agent Gateway pod failing to start when `agents.useConfigMap` is enabled: add the missing `datadog-yaml` volume and mount the config directory read-write so the `datadog.yaml` subPath mount can be created ([#2980](https://github.com/DataDog/helm-charts/pull/2980)).

## 3.259.0

* Add opt-in `datadog.jemalloc.enabled` for the Linux node core Agent, trace-agent, system-probe, and enabled Cluster Check Runners, with explicit environment overrides taking precedence.

## 3.258.1

* Extend config sync (`DD_AGENT_IPC_PORT` / `DD_AGENT_IPC_CONFIG_REFRESH_INTERVAL`) to CWS direct send and compliance running in `system-probe`, alongside the CNM direct send case it already covered. `system-probe` submits these payloads itself and cannot resolve an `ENC[...]` secret handle, so without config sync a secret-backed `datadog.apiKey` would prevent it from shipping CWS events or compliance findings.
* Carry the CWS and CSPM configuration onto the `system-probe` execution path. The `runtimepoliciesdir` and `complianceconfigdir` ConfigMap volumes, the compliance host mounts (`hostroot`, `cgroups`, `passwd`, `group`), `HOST_ROOT`, `hostPID`, and the `DD_COMPLIANCE_CONFIG_CHECK_INTERVAL` / `XCCDF_ENABLED` / `HOST_BENCHMARKS_ENABLED` / `CONTAINER_INCLUDE` / `CONTAINER_EXCLUDE` settings were all gated on the `security-agent` container existing, so they were dropped once CWS and CSPM moved into `system-probe`. With a custom `datadog.securityAgent.runtime.policies.configMap` this rendered a DaemonSet mounting an undeclared volume, which the API server rejects on apply.
* Stop gating the Cluster Agent's compliance settings on the `security-agent` container. `DD_COMPLIANCE_CONFIG_ENABLED`, `DD_COMPLIANCE_CONFIG_CHECK_INTERVAL`, and the custom benchmarks ConfigMap mount are part of the CSPM feature, not of a node execution path, and were silently lost when `datadog.securityAgent.compliance.runInSystemProbe` was enabled - disabling the Kubernetes-level compliance checks.

## 3.258.0

* Bump Datadog Operator chart dependency to 2.30.0.
* Bump Operator image tag to 1.31.1.

## 3.257.2

* Use `cp -rf` in the Cluster Agent `init-volume` init container so it can run again in the same pod, e.g. after an in-place node reboot, without failing on read-only files such as `private-action-runner/script-config.yaml`.

## 3.257.1

* Bump default Agent, Cluster Agent, and Cluster Checks Runner to 7.84.3 ([#2978](https://github.com/DataDog/helm-charts/pull/2978)).

## 3.257.0

* Grant the Cluster Agent read access to KubeAI custom resources collected by the orchestrator explorer.

## 3.256.0

* Collect Gateway API and Gateway API Inference Extension custom resources by default.

## 3.255.0

* Bump Datadog Operator chart dependency to 2.28.0.
* Bump Datadog CRD chart dependency to 2.25.0.
* Bump Operator image tag to 1.31.0.

## 3.254.1

* Update `fips.image.tag` to `1.1.31` fixing CVEs and updating packages.

## 3.254.0

* Bump the Datadog CSI Driver chart dependency to 0.18.0. On GKE Autopilot with WorkloadAllowlist, the CSI driver now gets APM registry authentication (`datadog-csi-driver.apm.pullSecrets`) and `global.apmRegistryAllowList`. This also fixes the CSI DaemonSet rejection on GKE Autopilot when `global.apmRegistryAllowList` is set.

## 3.253.2

* Bump default Agent, Cluster Agent, and Cluster Checks Runner to 7.84.2 ([#2961](https://github.com/DataDog/helm-charts/pull/2961)).

## 3.253.1

* Grant the Cluster Agent read access to Gateway API Inference Extension InferencePools collected by Orchestrator Explorer.

## 3.253.0

- Add `datadog.kubeStateMetricsCore.shardingEnabled` (default `false`) to split the `kubernetes_state_core` check into three check instances (pods, nodes, and all other resources), each dispatched as a separate cluster check. Only takes effect when `datadog.kubeStateMetricsCore.useClusterCheckRunners` is true and the Cluster Agent is 7.83.0 or newer, which is the first version where sharding coexists safely with the `cluster_aggregates_only` collection mode ([datadog-agent#54126](https://github.com/DataDog/datadog-agent/pull/54126)). Note that label joins do not cross shard boundaries: because pods and nodes are split into separate shards, enabling this drops six node-derived tags from pod metrics — `kube_region`, `kube_zone`, `container_runtime_version`, `kernel_version`, `kubelet_version`, and `os_image`.

## 3.252.1

* Bump default Agent, Cluster Agent, and Cluster Checks Runner to 7.84.1 ([#2956](https://github.com/DataDog/helm-charts/pull/2956)).

## 3.252.0

* Grant the Cluster Agent read access to KServe custom resources collected by the orchestrator explorer.

## 3.251.1

* Expose `datadog.apm.instrumentation.onDemand` (default `true`) and set `DD_APM_INSTRUMENTATION_ON_DEMAND` on the Cluster Agent.
* Enable Cluster Agent Remote Configuration when the admission controller is enabled and on-demand SSI is on, so `APM_POLICIES` Remote Config rules work without `clusterAgent.admissionController.remoteInstrumentation.enabled`.

## 3.251.0

- Grant the Cluster Agent `get` access to `pods/log` to run the getPodLogs action.

## 3.250.4

- Update the default Agent, Cluster Agent, and Cluster Checks Runner image version to 7.84.0.

## 3.250.3

- Disable Service Discovery on Cluster Checks Runners to prevent requests to the unavailable system-probe socket ([#2943](https://github.com/DataDog/helm-charts/issues/2943)).

## 3.250.2

* Internal cleanup: Use get-agent-version for semverCompare ([#2885](https://github.com/DataDog/helm-charts/pull/2885)).

## 3.250.1

- Allow the Cluster Agent to collect stats from Cluster Checks Runners when network policies are enabled.

## 3.250.0

- Announce an upcoming change in Agent 7.85: when config streaming is enabled, remote-agent configuration overrides must be set on the core Agent instead of `agents.containers.<name>.{env,envDict,envFrom}`. This release adds notice only ([#2933](https://github.com/DataDog/helm-charts/pull/2933)).

## 3.249.0

* [NETPATH-1165] Add `datadog.networkPath.collector.filters` to configure ordered include and exclude filters for dynamic Network Path tests. This option requires a stable Datadog Agent 7.83.2 or newer.

## 3.248.1

- Grant the Cluster Agent `get` access to Secrets named `datadog-secret` when Agent sidecar injection is enabled.

## 3.248.0

- Add support for Helm Actions in addion to Kube Actions

## 3.247.0

* [Host Profiler][PROF-15459] add feature option to deploy as dd-agent ([#2894](https://github.com/DataDog/helm-charts/pull/2894)).

## 3.246.0

- Support node_kubelet KSM check configuration, including Cluster Checks Runner version validation when runners are used ([#2917](https://github.com/DataDog/helm-charts/pull/2917)).

## 3.245.2

- Update `fips.image.tag` to `1.1.30` fixing CVEs and updating packages.

## 3.245.1

- Configure the Core Agent for Private Action Runner split mode.

## 3.245.0

- Add an option to choose between StatefulSet or Deployment for OTel gateways ([#2906](https://github.com/DataDog/helm-charts/pull/2906)).

## 3.244.0

- Bump Datadog Operator chart dependency to 2.26.0.
- Bump Datadog CRD chart dependency to 2.24.0.
- Bump Operator image tag to 1.30.0.

## 3.243.0

- Add support for the Private Action Runner in split deployment mode.

## 3.242.0

- Grant the Cluster Agent read access to KubeRay and NVIDIA Dynamo custom resources collected by the orchestrator explorer.

## 3.241.0

- Enable the DatadogInstrumentation CRD controller (`datadog.instrumentationCrd.enabled`) by default for all Agent versions at or above 7.82.0, and install its CRD without unrelated Datadog CRDs.

## 3.240.5

- DDOT should use the same tag as the agent unless overriden ([#2876](https://github.com/DataDog/helm-charts/pull/2876)).

## 3.240.4

- default to true for direct send if doNotCheckTag ([#2861](https://github.com/DataDog/helm-charts/pull/2861)).

## 3.240.3

- Update the default Agent, Cluster Agent, and Cluster Checks Runner image version to 7.82.3.

## 3.240.2

- [PROF-15646] selinux annotation on install-seccomp ([#2873](https://github.com/DataDog/helm-charts/pull/2873)).

## 3.240.1

- Fix `otel-agent` (and other Agent DaemonSet containers) intermittently failing to start with `StartError` / exit code 128 and `mkdirat .../etc/datadog-agent/auth: read-only file system`. The `auth-token` volume is mounted nested inside the read-only `config` volume, so the container runtime could not create the `auth` mountpoint. It is now pre-created by the `init-volume` init container instead of relying on the `agent` container being started first.

## 3.240.0

- Enable config sync by default when CNM direct send is active, by setting `DD_AGENT_IPC_PORT` (`5009`) and `DD_AGENT_IPC_CONFIG_REFRESH_INTERVAL` (`60`) on the Agent and System Probe containers when `datadog.networkMonitoring.enabled` or `datadog.serviceMonitoring.enabled` is `true` on Agent 7.81.0+. Direct send makes System Probe submit network payloads itself, and System Probe cannot resolve an `ENC[...]` secret handle, so without config sync a secret-backed `datadog.apiKey` prevented the network tracer from starting. These values match the ones already set for the OTel Agent and Host Profiler.

## 3.239.1

- Add `datadog.appsec.injector.rbac.create` (default `true`).

## 3.239.0

- Add `operator.untaintController.enabled` (default `false`). When enabled, the node Agent DaemonSet tolerates the `agent.datadoghq.com/not-ready=presence:NoSchedule` startup taint and the Datadog Operator untaint controller is enabled to remove that taint once the Agent is ready. Requires Operator v1.28.0+. See [documentation](https://github.com/DataDog/datadog-operator/blob/main/docs/untaint_controller.md) for more details.

## 3.238.0

- Update `datadog-csi-driver` chart dependency from `0.15.0` to `0.17.0`:
  - `0.16.0`: set CSI driver image to `1.3.0`.
  - `0.16.1`: migrate CSI registrar image from `k8s.gcr.io` to `registry.k8s.io`.
  - `0.17.0`: set CSI driver image to `1.4.0` and add `apm.pullSecrets` for downloading SSI libraries from private registries.

## 3.237.1

- Update `fips.image.tag` to `1.1.29` fixing CVEs and updating packages.

## 3.237.0

- Default `datadog.logs.autoMultiLineDetection` to `true`. Automatic multi-line log detection (V2) is now enabled by default. See https://docs.datadoghq.com/agent/logs/auto_multiline_detection/ To restore the previous behavior, set `datadog.logs.autoMultiLineDetection: false`.
- Fix `DD_LOGS_CONFIG_AUTO_MULTI_LINE_DETECTION` being rendered twice with conflicting values when both `datadog.logs.autoMultiLineDetection` and a manual override via `datadog.env`, `datadog.envDict`, `agents.containers.agent.env`, or `agents.containers.agent.envDict` set the same variable. The chart-driven entry is now skipped if the user already supplies one via any of those.
- Add a `helm install`/`helm upgrade` NOTES.txt notice when `datadog.logs.autoMultiLineDetection` is enabled, explaining the change and how to disable it.

## 3.236.0

- [CONTP-1968] Require Agent and Cluster Agent version 7.82.0 or later before enabling the DatadogInstrumentation CRD controller.

## 3.235.0

- Bump Datadog Operator chart dependency to 2.25.0.
- Bump Datadog CRD chart dependency to 2.23.0.
- Bump Operator image tag to 1.29.0.

## 3.234.0

- [PROF-15441][Host Profiler] add SELinuxOptions.type defaults and setting for host profiler ([#2808](https://github.com/DataDog/helm-charts/pull/2808)).

## 3.233.0

- [PROF-15317] allow helm to use logging seccomp ([#2775](https://github.com/DataDog/helm-charts/pull/2775)).

## 3.232.0

- Deprecate the GPU monitoring eBPF probes. They are now disabled by default even when `datadog.gpuMonitoring.privilegedMode` is enabled, and are expected to be removed in a future release.
- Add `datadog.gpuMonitoring.enableEbpfProbes` (defaults to `false`) to control `gpu_monitoring.enable_ebpf_probes` in the system-probe config and `DD_GPU_MONITORING_ENABLE_EBPF_PROBES` on the core Agent container, for users who need to opt back in to the deprecated behavior.

## 3.231.9

- Mount run socket for host profiler/ ddot ([#2802](https://github.com/DataDog/helm-charts/pull/2802)).

## 3.231.7

- DDOT: Explicitely disable standalone mode ([#2809](https://github.com/DataDog/helm-charts/pull/2809)).

## 3.231.7

- Add `endpointslices` to the `kubernetes_state_core` check's collector list, and grant the corresponding RBAC permissions.

## 3.231.6

- Add `privateActionRunner.apiKeyOnlyEnrollment` for node agent and cluster agent, wiring it to `api_key_only_enrollment` in the PAR ConfigMap and `DD_PRIVATE_ACTION_RUNNER_API_KEY_ONLY_ENROLLMENT` in the cluster agent deployment respectively.

## 3.231.5

- Add kubernetes use endpointslice config to the node Agent.

## 3.231.4

- Mount GKE COS NVIDIA driver libraries at system-probe's `HOST_ROOT` path so GPU monitoring can find NVML when `providers.gke.cos=true`.

## 3.231.3

- Update Default Agent Version to 7.81.1.

## 3.231.2

- Update the Go Dynamic Instrumentation cache volume mount to `/opt/datadog-agent/run/system-probe/dynamic-instrumentation`, matching the Agent's relocation of that writable state out of `/tmp`, so the SymDB upload cache, probe tombstone, and decompressed debug info persist across container restarts again.

## 3.231.1

- Fix `DD_LOGS_ENABLED` not being propagated to the `trace-agent` container, which caused Dynamic Instrumentation (Live Debugger) and Exception Replay payloads to be silently dropped when `datadog.logs.enabled` is `true`.

## 3.231.0

- [PROF-15238] Seccomp toggle for Host Profiler ([#2755](https://github.com/DataDog/helm-charts/pull/2755)).

## 3.230.1

- Update `fips.image.tag` to `1.1.28` fixing CVEs and updating packages.

## 3.230.0

- Bump Datadog Operator chart dependency to 2.24.0.
- Bump Datadog CRD chart dependency to 2.22.0.
- Bump Operator image tag to 1.28.0.

## 3.229.1

- Mount GKE COS NVIDIA driver libraries into the Agent and system-probe containers when GPU monitoring is enabled with `providers.gke.cos=true`.

## 3.229.0

- Add `agents.instanceLabelOverride`, `clusterAgent.instanceLabelOverride`, and `clusterChecksRunner.instanceLabelOverride` to override the `app.kubernetes.io/instance` label on the corresponding workloads. Useful to restore the pre-3.140.0 value when callers (e.g. NetworkPolicies) match on that label.

## 3.228.0

- Enable Remote Configuration on the Cluster Agent when `datadog.kubernetesActions.enabled` is set. The Kubernetes Actions product receives its configuration over Remote Configuration, so `DD_REMOTE_CONFIGURATION_ENABLED` is now set to `true` on the Cluster Agent whenever Kubernetes Actions is enabled (alongside the existing admission controller remote instrumentation, private action runner, and workload autoscaling triggers).

## 3.227.1

- default to CNM direct send if >=7.81.0 ([#2742](https://github.com/DataDog/helm-charts/pull/2742)).

## 3.227.0

- Add `providers.flatcar.enabled` for Flatcar Container Linux. Flatcar's read-only `/usr` caused `system-probe` to fail with `failed to mkdir "/usr/src": read-only file system`; enabling this flag skips the host `/usr/src` mount, as on GKE Autopilot/COS.

## 3.226.0

- Add `agents.containers.agent.command` value to override the default `agent run` entrypoint of the agent container. When unset, the agent container continues to run `agent run` as before. Setting this value on GKE Autopilot or GDC is rejected at template render time to avoid breaking the Datadog WorkloadAllowlist constraint.

## 3.225.1

- Update `fips.image.tag` to `1.1.27` fixing CVEs and updating packages.

## 3.225.0

- Always render the App & API Protection (AppSec) injector cluster-agent RBAC, regardless of `datadog.appsec.injector.enabled`. This keeps the cluster-agent's permissions to clean up the resources its injector controller created (Envoy Gateway `Backend`/`EnvoyExtensionPolicy`, Istio `EnvoyFilter`, Gateway API `ReferenceGrant`, copied `ConfigMap`s, and `Gateway` patches) when the feature is disabled, preventing orphaned resources.

## 3.224.0

- Add `datadog.kubernetesActions.enabled` to enable the Kubernetes Actions feature on the Cluster Agent. When set to `true`, the chart sets `DD_KUBEACTIONS_ENABLED=true` on the Cluster Agent and creates a ClusterRole/ClusterRoleBinding granting permission to delete pods and patch deployments for remediation. Requires Cluster Agent version 7.79.0 or greater.

## 3.223.4

- Grant the Cluster Agent `backends` (`gateway.envoyproxy.io`) RBAC permissions (`get`, `create`, `delete`) when `datadog.appsec.injector.enabled` is set. This is required for the Envoy Gateway App & API Protection (AppSec) UDS sidecar mode, which creates and deletes a `Backend` resource for the ext_proc endpoint.

## 3.223.3

- Bump the default App & API Protection (AppSec) sidecar processor image tag (`datadog.appsec.injector.sidecar.imageTag`) from `v2.6.0` to `v2.8.2`.

## 3.223.2

- Clarify `datadog.env` and `datadog.envDict` that environment variables set with these options only propagate to the node Agent containers only.

## 3.223.1

- Update Default Agent Version to 7.80.1.

## 3.223.0

- [CONTP-1710] Install DatadogInstrumentation CRD and add RBAC permissions when controller is enabled ([#2717](https://github.com/DataDog/helm-charts/pull/2717)).

## 3.222.0

- Add RBAC rules for Gateway API, service mesh, and ingress controller CRD collection, gated behind `datadog.orchestratorExplorer.networkCRDs.enabled`.

## 3.221.0

- Bump Datadog Operator chart dependency to 2.23.0.
- Bump Datadog CRD chart dependency to 2.21.0.
- Bump Operator image tag to 1.27.0.

## 3.220.0

- [Host Profiler] Remove seccomp configmap and use profile baked into image ([#2698](https://github.com/DataDog/helm-charts/pull/2698)).

## 3.219.0

- Update `datadog-csi-driver` chart dependency from `0.13.0` to `0.15.0`:
  - `0.14.0`: annotate `CSIDriver` with `csi.datadoghq.com/apm-enabled` for SSI injection gating.
  - `0.15.0`: enable SSI on GKE Autopilot.

## 3.218.0

- [CONTP-1682] Include v1.0.5 GKE Autopilot Allowlist: operator and otelCollector feature gates support ([#2674](https://github.com/DataDog/helm-charts/pull/2674)).

## 3.217.3

- Preserve the floating `latest` tag for the standalone DDOT Collector image when `datadog.otelCollector.useStandaloneImage=true` and the Agent image is configured as `latest`, `latest-jmx`, or `latest` with `agents.image.tagSuffix=jmx`.

## 3.217.2

- Update `fips.image.tag` to `1.1.26` fixing CVEs and updating packages.

## 3.217.1

- Add Cluster Check Dispatching option for the Orchestrator Check ([#2606](https://github.com/DataDog/helm-charts/pull/2606)).

## 3.217.0

- Add cluster-agent helm support for AppSec ingress-nginx injection: new ClusterRole rules (`networking.k8s.io/ingressclasses`, cluster-wide `configmaps`) gated by `datadog.appsec.injector.enabled`, new `datadog.appsec.injector.nginx.moduleMountPath` value, and `ingress-nginx` added to the supported `datadog.appsec.injector.proxies` list.

## 3.216.0

- Expose `datadog.autoscaling.workload.inPlaceVerticalScaling.enabled` to enable in-place vertical scaling for Workload Autoscaling.

## 3.215.3

- Admission controller registry (`DD_ADMISSION_CONTROLLER_CONTAINER_REGISTRY`) now follows `registryMigrationMode`, aligning it with Agent image pulls. Set `registryMigrationMode: ""` to revert to the previous site-specific registry, or set `clusterAgent.admissionController.containerRegistry` explicitly to override.

## 3.215.2

- Grant the cluster-agent `get`/`list`/`watch` on `csidrivers.storage.k8s.io` so the admission controller can auto-detect the Datadog CSI driver for SSI library injection. The rule is rendered whenever `clusterAgent.admissionController.enabled` is `true`.

## 3.215.1

- Add `datadog.kubeStateMetricsCore.useApiServerCache` to enable the use of the API server cache in the Kube Metrics Core check.

## 3.215.0

- Add `datadog.discovery.serviceMap.enabled` configuration to control Discovery Service Map

## 3.214.1

- Update `fips.image.tag` to `1.1.25` fixing CVEs and updating packages.

## 3.214.0

- Update datadog-csi-driver chart dependency version to support configuring labels and resources requests and limits on csi driver node server pods.

## 3.213.4

- Propagate `DD_DOGSTATSD_PORT` to the system-probe container so it keeps submitting its metrics over UDP when the DogStatsD port is changed.

## 3.213.3

- [GKE Autopilot] Add `agent-data-plane` to WorkloadAllowlist by referencing exemption v1.0.4 when `datadog.dataPlane.enabled=true` ([#2605](https://github.com/DataDog/helm-charts/pull/2605)).

## 3.213.2

- Add `appProtocol` field to OTLP service ports (`otlpgrpcport` and `otlphttpport`) so that Envoy-based service meshes (Istio, Gloo, etc.) correctly identify gRPC and HTTP protocols on the local-traffic service.
- Update `fips.image.tag` to `1.1.24` fixing CVEs and updating packages.

## 3.213.0

- Bump `get-agent-version` fallback for `agents.image.tag: latest` (and `"7"`) from `7.67.0` to `7.78.3`. Floating tags now behave consistently with the chart's default tag in every version-gated feature: service discovery defaulting auto-enables `system-probe-lite`, Agent Data Plane no longer fails its `< 7.74.0` guard, the `-fips-full` and standalone DDOT FIPS image guards no longer fail, and the `DD_USE_DOGSTATSD` toggle for ADP matches the `^7.75.0-0` branch.

## 3.212.0

- Add `global.apmRegistryAllowList` and pass it to the cluster-agent admission controller for `DatadogLibrary` volumes.

## 3.211.0

- feat(datadog): default agent to 7.78.3 ([#2647](https://github.com/DataDog/helm-charts/pull/2647)).

## 3.210.0

- [PROF-14068] Remove privileges for host-profiler ([#2586](https://github.com/DataDog/helm-charts/pull/2586)).

## 3.209.0

- feat(datadog): add autoscaling DPACP CRD support ([#2561](https://github.com/DataDog/helm-charts/pull/2561)).

## 3.208.2

- Remove bogus setsidaccept4 from system-probe seccomp profile ([#2636](https://github.com/DataDog/helm-charts/pull/2636)).

## 3.208.1

- Allow `writev`, `shutdown`, and `chown` syscalls in the system-probe seccomp profile, required by `system-probe-lite`.

## 3.208.0

- Add cluster autoscaling RBAC permissions.

## 3.207.0

- Add cluster agent RBAC permissions required for cluster-profile-aware workload autoscaling: `datadogpodautoscalerclusterprofiles` CRD access for reading and writing cluster-wide scaling profiles; `statefulsets` and `argoproj.io/rollouts` get/list/watch/patch to read workload metadata and trigger rollouts; `namespaces` get/list/watch to resolve namespace-scoped profiles.

## 3.206.0

- Bump Datadog Operator chart dependency to 2.22.0.
- Bump Datadog CRD chart dependency to 2.20.0.
- Bump Operator image tag to 1.26.0.

## 3.205.0

- enable discovery by default on supported agent versions ([#2598](https://github.com/DataDog/helm-charts/pull/2598)).

## 3.204.0

- Add `pods/resize`, `pods/eviction` roles to the cluster agent deployment when autoscaling workloads is enabled.

## 3.203.0

- Add `datadog.sbom.enrichment.usage.enabled` to enable runtime "package in use" SBOM enrichment via system-probe (Agent 7.79.0+).

## 3.202.6

- Update `fips.image.tag` to `1.1.23` fixing CVEs and updating packages.

## 3.202.5

- Default `datadog.dataPlane.dogstatsd.enabled` to `true` so that setting `datadog.dataPlane.enabled: true` is sufficient to route DogStatsD to ADP ([#2604](https://github.com/DataDog/helm-charts/pull/2604)).

## 3.202.4

- TON-347: Replace imgix image URLs with DRUIDS equivalent ([#2608](https://github.com/DataDog/helm-charts/pull/2608)).

## 3.202.3

- [CSPM] add new configuration to run CSPM within system-probe

## 3.202.2

- Use the standard Agent image for the `agent-data-plane` container instead of the dedicated `agent-data-plane` image, matching the Datadog Operator behavior.

## 3.202.1

- Update datadog-csi-driver chart dependency version to fix a CSI Driver startup failure bug on gke autopilot. [Release v1.2.2](https://github.com/DataDog/datadog-csi-driver/pull/78)

## 3.202.0

- Add `clusterAgent.privateActionRunner.k8sRemediationEnabled` to create the ClusterRole and ClusterRoleBinding required for k8s remediation actions ([#2592](https://github.com/DataDog/helm-charts/pull/2592)).

## 3.201.8

- Fix deployment issues when using an agent image tag that contains the string `latest` when `doNotCheckTag` is not set due to the semverCompare for `controllerrevisions` in `kube-state-metrics-core-rbac.yaml`.

## 3.201.7

- [CONS-8251] Service is not needed when node agent is disabled ([#2575](https://github.com/DataDog/helm-charts/pull/2575)).
- [PROF-14062] Rename the profiler in the datadog-agent, helm, operator ([#2568](https://github.com/DataDog/helm-charts/pull/2568)).

## 3.201.5

- Update Default Agent Version to 7.78.0.

## 3.201.4

- Update `check-cluster-name` pre-install hook regex to allow cluster names containing underscores or starting with a digit, and improve the failure message ([#2428](https://github.com/DataDog/helm-charts/pull/2428)).

## 3.201.3

- Update `fips.image.tag` to `1.1.22` fixing CVEs and updating packages.

## 3.201.2

- [OTAGENT-920] Set DD_OTELCOLLECTOR_INSTALLATION_METHOD on otel-agent container ([#2528](https://github.com/DataDog/helm-charts/pull/2528)).

## 3.201.1

- Remove optional run subcommand ([#2547](https://github.com/DataDog/helm-charts/pull/2547)).

## 3.201.0

- Remove collector config from host profiler ([#2535](https://github.com/DataDog/helm-charts/pull/2535)).

## 3.200.1

- Extend `registryMigrationMode: auto` to all US1 users (remove APM gate). Admission controller registry (`DD_ADMISSION_CONTROLLER_CONTAINER_REGISTRY`) remains excluded from migration.

## 3.200.0

- Bump Datadog Operator chart dependency to 2.21.0.
- Bump Datadog CRD chart dependency to 2.18.0.
- Bump Operator image tag to 1.25.0.

## 3.199.2

- DDOT FIPS with an incompatible version: fail instead of falling back to non-FIPS ([#2527](https://github.com/DataDog/helm-charts/pull/2527)).

## 3.199.1

- [PROF-14075] add profiling preset to upstream otel Helm config follow up ([#2526](https://github.com/DataDog/helm-charts/pull/2526)).

## 3.199.0

- [CXP-2639] Remove `DD_PROCESS_CONFIG_RUN_IN_CORE_AGENT_ENABLED` envvar override check and cleanup. Remove the envvar from cluster-checks-runner and otel-agent-gateway defaults. Remove `datadog.processAgent.runInCoreAgent` yaml-mapper mapping. When `doNotCheckTag` is true, assume the agent supports run-in-core-agent.

## 3.198.0

- Update datadog-csi-driver chart dependency version to support configuring `priorityClass` on csi driver node server pods.

## 3.197.2

- [PAR] Add host mounts, NET_RAW capability, and restrictedShellAllowedPaths to node-agent PAR container ([#2517](https://github.com/DataDog/helm-charts/pull/2517)).

## 3.197.1

- Re-enable `registryMigrationMode: "auto"` after rollback (#2457) with the following scope:
  - **Migrated in `auto` mode**: AP1, AP2, US5, EU1, and US1 **without APM** (`datadog.apm.enabled=false` and `datadog.apm.portEnabled=false`). Agent, Cluster Agent, and init container images are pulled from `registry.datadoghq.com`.
  - **Not migrated in `auto` mode (requires `all`)**: US1 with APM enabled. Will be enabled in a follow-up PR.
  - **Not migrated at all in this PR**: `DD_ADMISSION_CONTROLLER_CONTAINER_REGISTRY`, which controls images injected by the admission controller (APM library injection, Agent sidecar injection, CWS instrumentation). These images will be migrated in a follow-up PR.

## 3.197.0

- Allow using the fips variant of the otel collector image in the daemonset ([#2366](https://github.com/DataDog/helm-charts/pull/2366)).

## 3.196.0

- [CONTP-1259] Enable kubernetes use endpointslice config by default ([#2503](https://github.com/DataDog/helm-charts/pull/2503)).

## 3.195.3

- TON-XXXX: Update Default Agent Version to 7.77.1 ([#2507](https://github.com/DataDog/helm-charts/pull/2507)).

## 3.195.2

- Disable `registryMigrationMode` by setting default to `""`, reverting all sites to their previous site-specific registries. This is a rollback due to stale `v1` tags on `registry.datadoghq.com` causing outdated tracer versions to be injected.

## 3.195.1

- Gate `KILL` capability on `system-probe` when `securityAgent.runtime.enforcement.enabled=true` and `securityAgent.runtime.enabled=true`.

## 3.195.0

- Extend `registryMigrationMode: "auto"` to US1 (`datadoghq.com`) users with APM disabled (the default). If you experience image pull issues, set `registryMigrationMode: ""` to revert to the previous registry.

## 3.194.0

- [CONTP-1361] add admission controller probe configuration ([#2449](https://github.com/DataDog/helm-charts/pull/2449)).

## 3.193.0

- Add `datadog.appsec.injector.mode`, `datadog.appsec.injector.sidecar.*` values to configure the AppSec sidecar processor (image, ports, resource requests/limits, body parsing limit). Add `istio-gateway` as a valid `datadog.appsec.injector.proxies` value. Add `networking.istio.io/gateways` RBAC rule to the cluster-agent ClusterRole for Istio Gateway support.

## 3.192.1

- Add IPC env vars to core agent when full host profiler is enabled.

## 3.192.0

- Add Private Action Runner support in Node Agent as a sidecar container with configuration options for self-enrollment, manual credentials, and existing secrets.

## 3.191.1

- fix(gke_autopilot): Use pointerdir volume for GKE autopilot clusters ([#2495](https://github.com/DataDog/helm-charts/pull/2495)).

## 3.190.1

- Add log volume to full host profiler ([#2461](https://github.com/DataDog/helm-charts/pull/2461)).

## 3.191.0

- Extend `registryMigrationMode: "auto"` to all EU1 (`datadoghq.eu`) users regardless of APM configuration. If you experience image pull issues, set `registryMigrationMode: ""` to revert to the previous registry.

## 3.190.0

- Extend `registryMigrationMode: "auto"` to EU1 (`datadoghq.eu`) users with `datadog.apm.enabled: false` (the default). If you experience image pull issues, set `registryMigrationMode: ""` to revert to the previous registry.

## 3.189.0

- Add `datadog.kubernetesEvents.maxEventsPerRun` and `datadog.kubernetesEvents.kubernetesEventResyncPeriodS` for kubernetes event collection.

## 3.188.0

- Enable remote configuration by default on cluster check runners ([#2473](https://github.com/DataDog/helm-charts/pull/2473)).

## 3.187.0

- Extend `registryMigrationMode: "auto"` to US5 (`us5.datadoghq.com`) users. If you experience image pull issues, set `registryMigrationMode: ""` to revert to the previous registry.

## 3.186.0

- Add liveness and readiness probes to the OTel Agent Gateway deployment. Probes are **opt-in** (`enabled: false` by default). Set `otelAgentGateway.containers.otelAgent.livenessProbe.enabled: true` and/or `otelAgentGateway.containers.otelAgent.readinessProbe.enabled: true` to activate. When enabled, probes perform an HTTP GET on `healthPort` (default 13133, configurable via `otelAgentGateway.containers.otelAgent.healthPort`). The OTel config must expose the `health_check` extension on that port; the generated default config (used when `otelAgentGateway.config` and `otelAgentGateway.configMap` are unset) does this automatically.

## 3.185.1

- [OTAGENT-886] Set `deployment_type` for DDOT Gateway deployments ([#2470](https://github.com/DataDog/helm-charts/pull/2470)).

## 3.185.0

- Bump Datadog Operator chart dependency to 2.19.1, image tag to 1.24.0.

## 3.184.0

- Extend `registryMigrationMode: "auto"` to AP2 (`ap2.datadoghq.com`) users. If you experience image pull issues, set `registryMigrationMode: ""` to revert to the previous registry.

## 3.183.0

- Extend `registryMigrationMode: "auto"` to all AP1 (`ap1.datadoghq.com`) users regardless of APM configuration.

## 3.182.0

- Add `registryMigrationMode` to control gradual migration of default image registry to `registry.datadoghq.com`, replacing site-specific regional mirrors (GCR, ACR). Defaults to `"auto"`, which currently enables `registry.datadoghq.com` for the AP1 site (`ap1.datadoghq.com`) when `datadog.apm.enabled` is `false` (the default). More sites will be enabled in future releases. Set to `""` to disable. GKE Autopilot, GKE GDC, US1-FED, and US3 clusters are excluded.

## 3.181.1

- [datadog] Update system-probe seccomp profile to fix container creation issue on OpenShift

## 3.181.0

- [datadog/chart] Support DCA Sidecar TLS Config ([#2432](https://github.com/DataDog/helm-charts/pull/2432)).

## 3.180.0

- Update Cluster Agent RBAC to include `update` verb when autoscaling is enabled.

## 3.179.0

- Add experimental support for host profiler.

## 3.178.2

- Remove comments for deprecated autodiscovery configurations under `agents.customAgentConfig`.

## 3.178.1

- [datadog/datadog] Update default Agent version to 7.76.1 ([#2420](https://github.com/DataDog/helm-charts/pull/2420)).

## 3.178.0

- Add `datadog.networkMonitoring.dnsMonitoringPorts` option to configure custom DNS monitoring ports for network performance monitoring.

## 3.177.0

- Add Private Action Runner support in Cluster Agent with configuration options for self-enrollment, manual credentials, and existing secrets.

## 3.176.1

- Include the Datadog Extension by default in daemon otel agents when DDOT Gateway is enabled.

## 3.176.0

- Support 'image_volume' for apm.instrumentation.injectionMode

## 3.175.2

- Revert "Remove envvar ovveride for controlling whether process checks run in core or process agent" ([#2402](https://github.com/DataDog/helm-charts/pull/2402)).

## 3.175.1

- [CASCL-864] Add RBAC for eks.amazonaws.com NodeClass CRD ([#2397](https://github.com/DataDog/helm-charts/pull/2397)).

## 3.175.0

- [datadog] Add namespace restriction support to kubernetes_state_core check ([#2407](https://github.com/DataDog/helm-charts/pull/2407)).

## 3.174.0

- Add Helm-Operator migration Kubernetes job. This feature is in preview ([#2319](https://github.com/DataDog/helm-charts/pull/2319)).

## 3.173.1

- Fix endpoint-config ConfigMap name collision when the datadog chart is deployed as multiple aliased sub-charts in a wrapper chart.

## 3.173.0

- [CONTP] feat(rbac): Add endpointslices read permissions to node agent ([#2399](https://github.com/DataDog/helm-charts/pull/2399)).

## 3.172.0

- Add `datadog.systemProbe.maxConnectionStateBuffered` option to configure the maximum number of concurrent connections for Cloud Network Monitoring.

## 3.171.2

- Update `fips.image.tag` to `1.1.21` fixing CVEs and updating packages.

## 3.171.1

- Remove unnecessary `namespace` metadata from the ClusterRole used for the autoscaling feature

## 3.171.0

- Add native `secretBackend.type` and `secretBackend.config` fields for configuring built-in secret backend types.

## 3.170.2

- [datadog/datadog] Update default Agent version to 7.75.4 ([#2390](https://github.com/DataDog/helm-charts/pull/2390)).

## 3.170.1

- Add a warning note to the documentation for `datadog.securityAgent.runtime.useSecruntimeTrack`.

## 3.170.0

- Update datadog-csi-driver chart dependency version.

## 3.169.0

- Update Datadog Operator dependency to 2.18.0 for Operator image tag 1.23.0.

## 3.168.0

- Update datadog-csi-driver chart dependency version.

## 3.167.0

- Add new config option to allow sending CWS events directly from the system-probe

## 3.166.5

- Conditionally set env vars to match datadog-operator: logs, prometheusScrape, process-agent

## 3.166.4

- Update datadog-csi-driver chart dependency version.

## 3.166.3

- [CXP-2640][helm] Remove envvar ovveride for controlling whether process checks run in core or process agent ([#2339](https://github.com/DataDog/helm-charts/pull/2339)).

## 3.166.2

- Remove RBAC grants when App & API Protection is not enabled.

## 3.166.1

- Disable trace-loader on GKE Autopilot.

## 3.166.0

- change injectionMode default value from 'auto' to '' ([#2331](https://github.com/DataDog/helm-charts/pull/2331)).

## 3.165.1

- Update `fips.image.tag` to `1.1.19` fixing CVEs and updating packages.

## 3.165.0

- Deprecate `securityAgent.runtime.fimEnabled` config value.

## 3.164.1

- Rename `kubernetesKubeServiceNewBehavior` to `kubernetesKubeServiceIgnoreReadiness`. _Note: This feature requires Cluster Agent `7.76.0` that is not released yet._

## 3.164.0

- Bump default Datadog Operator image tag to 1.22.0.
- [BREAKING] Temporarily disable datadogGenericResource and datadogSLO controllers by default.

## 3.163.1

- Update default Agent version to 7.75.0 ([#2326](https://github.com/DataDog/helm-charts/pull/2326)).

## 3.163.0

- [AGTMETRICS-393] Update Agent Data Plane support to reflect new "Data Plane" terminology. ([#2313](https://github.com/DataDog/helm-charts/pull/2313)).

## 3.162.0

- Add injectionMode option for APM instrumentation ([#2308](https://github.com/DataDog/helm-charts/pull/2308)).

## 3.161.2

- Update Cluster Agent RBAC to allow watch on `*.karpenter.sh` if cluster scaling is enabled.

## 3.161.1

- Update Cluster Agent RBAC to allow list/watch on `source.toolkit.fluxcd.io/*`, `kustomize.toolkit.fluxcd.io/*`, `argoproj.io/*` if the orchestrator check is enabled.

## 3.161.0

- Update Datadog Operator dependency to 2.17.0 for image tag 1.22.0.

  Datadog Operator chart v2.17.0 [release notes](https://github.com/DataDog/helm-charts/releases/tag/datadog-operator-2.17.0).

  Datadog Operator v1.22.0 [release notes](https://github.com/DataDog/datadog-operator/releases/tag/v1.22.0).

## 3.160.4

- Add "watch" permission for role bindings and cluster role bindings in the Cluster Agent RBAC when the CSPM feature is enabled.

## 3.160.3

- Update `fips.image.tag` to `1.1.18` fixing CVEs and updating packages.

## 3.160.2

- Add DD_KUBERNETES_KUBE_SERVICE_IGNORE_READINESS flag to alter `kube_service` tag behavior.

## 3.160.1

- Update default Agent version to 7.74.0 ([#2285](https://github.com/DataDog/helm-charts/pull/2285)).

## 3.160.0

- Use agent version as default image tag for DDOT Gateway when `otelAgentGateway.image.tag` is not specified.
- Remove an unreleased field from DDOT gateway default config: `extensions.datadog.deployment_type`.

## 3.159.1

- Add support for wildcards in `kind` field of KSM RBAC.

## 3.159.0

- [AGENTRUN-908] Run the trace-loader process in trace-agent container if available ([#2267](https://github.com/DataDog/helm-charts/pull/2267)).

## 3.158.4

- Fix a typo in DDOT gateway default config: extension -> extensions.

## 3.158.3

- Fix Prometheus internal metrics in DDOT's default config: increase the scraping interval from 10s to 60s, and exclude billable custom metrics.

## 3.158.2

- Fix DCA/CCR confd configMap volume. Fixes issue [#2243](https://github.com/DataDog/helm-charts/issues/2243)

## 3.158.1

- Use DD exporter's sending queue instead of the batch processor ([#2263](https://github.com/DataDog/helm-charts/pull/2263)).

## 3.158.0

- deprecate `datadog.processAgent.runInCoreAgent` ([#2265](https://github.com/DataDog/helm-charts/pull/2265)).

## 3.157.6

- Expose the datadog.securityAgent.runtime.enforcement.enabled parameter and adjust the capabilities and seccomp profile accordingly.

## 3.157.5

- Fix part-of label truncation.

## 3.157.4

- Fix appKey and appKeyExistingSecret reference in cluster-agent deployment

## 3.157.3

- Fix appKey secret creation needed by datadog-operator subchart.

## 3.157.2

- Rename endpoint configmap to properly support multiple releases and the operator subchart.

## 3.157.1

- Allow `datadog.tags` to convert the spaces to underscores on individual tags that contain spaces.

## 3.157.0

- Enable Datadog Operator chart dependency ([#2112](https://github.com/DataDog/helm-charts/pull/2112)).

## 3.156.3

- Fix mounts of `/host/run/systemd` and pod-resources socket in system-probe container when GPU monitoring.

## 3.156.2

- Add `ftruncate` and `ftruncate64` syscalls to system-probe seccomp profile when GPU monitoring is enabled and `datadog.gpuMonitoring.configureCgroupPerms` is set to `true`.

## 3.156.1

- Add `kubeVersionOverride` parameter to support GitOps tools like FluxCD that don't expose the real cluster Kubernetes version to Helm templates. This resolves issues where HPA resources (like `otelAgentGateway.autoscaling`) were skipped due to incorrect version detection.

## 3.156.0

- Improve the default configs of DDOT Gateway:
  - Include the infra attributes processor by default in daemon otel agents.
  - Include the datadog extension by default in gateway otel agents.
  - If user provides a gateway config that does not have the datadog extension, automatically add it to user's config.

## 3.155.1

- Change default value for `datadog.workload.autoscaling.enabled` to be empty. Fixes issue [#2241](https://github.com/DataDog/helm-charts/issues/2241) in chart 3.154.1.

## 3.155.0

- Allow activation of cluster autoscaling.

## 3.154.1

- Expose `datadog.workload.autoscaling.enabled` parameter.

## 3.154.0

- Add a field to enable the kubelet orchestrator check

## 3.153.0

- Add support for App & API Protection injector configuration for proxies (Envoy Gateway, Istio) via `datadog.appsec.injector` settings.

## 3.152.0

- Add flags to enable control plane monitoring in EKS/OpenShift clusters.

## 3.151.3

- Update default Agent version to 7.73.0 ([#2232](https://github.com/DataDog/helm-charts/pull/2232)).

## 3.151.2

- Add DD_OTELCOLLECTOR_GATEWAY_MODE env variable to indicate Gateway deployment mode

## 3.151.1

- Reapply add datadog endpoint configMap.
- Fix endpoint-config ConfigMap to respect fullnameOverride.

## 3.151.0

- Add new CEL workload exclude configuration: `datadog.celWorkloadExclude` and `clusterAgent.celWorkloadExcude`.

## 3.150.0

- Enables `readOnlyRootFilesystem` by default for all datadog agent containers while addressing the issue preventing
  Remote Configuration from working.

## 3.149.3

- Add `/metrics` RBAC permission to DCA ClusterRole.

## 3.149.2

- Reverts `readOnlyRootFilesystem` default on all Datadog Agent containers (https://github.com/DataDog/helm-charts/pull/2150) as it prevents Remote Configuration from working as expected. We recommend updating to this version if you are using `3.148.0` to `3.149.1` included.

## 3.149.1

- [datadog] Default to Agent/Cluster-Agent 7.72.4 ([#2210](https://github.com/DataDog/helm-charts/pull/2210)).

## 3.149.0

- Update version of Datadog CRDs to 2.13.1 to pick up changes to DatadogPodAutoscaler

## 3.148.2

- Fix Kube State Metrics Core templates to respect `doNotCheckTag` flag before calling `semverCompare` on image tags.

## 3.148.1

- Make the chart compatible with older Helm versions such as `3.5.4`:
  - Make security-agent helper template on a single line to avoid unclosed action errors.
  - In the registry helper, defaults to `datadoghq.com` when `datadog.site` is undefined to not compare `nil` and `""`
  - In `NOTES.txt`, check if `clusterAgent.admissionController.configMode` is defined before comparing with `"csi"`

## 3.148.0

- Enable readOnlyRootFilesystem by default on all Datadog Agent containers.

## 3.147.2

- Truncate part-of label values to be under 63 characters.

## 3.147.1

- Revert datadog endpoint configMap.

## 3.147.0

- Add controllerrevisions to default resource collection and rbac when agent version is 7.72.0 or later.

## 3.146.4

- Add datadog endpoint configMap.

## 3.146.3

- Fix templating granular roles defined in `datadog.secretBackend.roles` by removing the checksum annotation

## 3.146.2

- Fix templating error when creating sbom analyzers config with multiple values.

## 3.146.1

- Fix templating error when upgrading to version 3.144.0

## 3.146.0

- Add `datadog.dynamic_instrumentation_go.enabled` to enable the dynamic instrumentation module.
- Add an `emptyDir` volume mount to the system probe for `/tmp/datadog-agent/system-probe/dynamic-instrumentation`.

## 3.145.1

- [CONS-7793] Add necessary RBAC for ArgoRollout to be provide read access to the admission controller.

## 3.145.0

- Add SBOM analyzer configurations: `datadog.sbom.host.analyzers` and `datadog.sbom.containerImage.analyzers`.

## 3.144.1

- Fix system-probe mounts for CWS, adding missing /host/root and /host/sys/fs/cgroup
- Add unit tests for workload protection

## 3.144.0

- Add `app.kubernetes.io/part-of` label to the agent, cluster-agent, and cluster-checks-runner pods.

## 3.143.0

- Add configs on init containers in OTel Agent Gateway: `otelAgentGateway.initContainers.securityContext` and `otelAgentGateway.initContainers.resources`.
- The image of OTel Agent Gateway is now configured with `otelAgentGateway.image` rather than `agents.image`.
- Fix the default replicas of OTel Agent Gateway to match documentation (default is 1).
- Update the OTel Agent Gateyway Deployment checksum annotation to use the full content of `otel-gateway-configmap.yaml`. Also allow to pass in the checksum of an existing ConfigMap with `otelAgentGateway.configMap.checksum`.

## 3.142.0

- Update Agent to 7.72.1 ([#2142](https://github.com/DataDog/helm-charts/pull/2142)).

## 3.141.2

- Fix system-probe rendering when empty security context rendered by helper ([#2137](https://github.com/DataDog/helm-charts/pull/2137)).

## 3.141.1

- Support autoscaling using Horizontal Pod Autoscaler (HPA) in OTel Agent Gateway, configured by `otelAgentGateway.autoscaling`.

## 3.141.0

- Bump Datadog CSI Driver chart dependency version.

## 3.140.1

- Revert addition of `timer_create` syscall to system-probe seccomp profile.

## 3.140.0

- Update agent, cluster-agent, and cluster-checks-runner pod labels ([#2111](https://github.com/DataDog/helm-charts/pull/2111)).

## 3.139.4

- Add `timer_create` syscall to system-probe seccomp profile.

## 3.139.3

- Restart Datadog pods after a change has been made to `datadog.secretBackend.roles`.

## 3.139.2

- Respect a few config to env var mappings in OTel Agent Gateway: datadog.site -> DD_SITE, datadog.dd_url -> DD_DD_URL, datadog.clusterName -> DD_CLUSTER_NAME, datadog.tags -> DD_TAGS.

## 3.139.1

- Fix system-probe volumes on Talos Linux ([#2105](https://github.com/DataDog/helm-charts/pull/2105)).

## 3.139.0

- Update default Agent version to `7.71.2` ([#2103](https://github.com/DataDog/helm-charts/pull/2103)).

## 3.138.3

- Add `mknod` related capabilities to system-probe and agent containers when GPU monitoring is enabled.

## 3.138.2

- [AGENTONB-2589] Fix Cluster-Agent high availability warning when the proper PDB syntax is used ([#2099](https://github.com/DataDog/helm-charts/pull/2099)).

## 3.138.1

- Update `fips.image.tag` to `1.1.17` fixing CVEs and updating packages.

## 3.138.0

- [CONTP-977] Bump Datadog CSI Driver chart dependency version. ([#2042](https://github.com/DataDog/helm-charts/pull/2042)).

## 3.137.3

- Mount `/var/run/nvidia-container-devices/all` on the agent container when GPU monitoring is enabled, support environments where `NVIDIA_VISIBLE_DEVICES` is not accepted by the NVIDIA container runtime.

## 3.137.2

- [CASCL-610] Add require RBAC ArgoRollout support ([#2074](https://github.com/DataDog/helm-charts/pull/2074)).

## 3.137.1

- Fix indentations in DDOT Gateway templates.

## 3.137.0

- Upgrade default Agent version to `7.71.1`.

## 3.136.2

- Add deprecation notice for `datadog.processAgent.runInCoreAgent`

## 3.136.1

- Support RBAC in OTel Agent Gateway. RBAC is required by OTel k8s attributes processor and load balancing exporter.

## 3.136.0

- Add Deployment, Service and ConfigMap for OTel Agent Gateway, configured by `otelAgentGateway`.

## 3.135.4

- Allow security-agent to create unix socket in the sysprobe shared folder used to forward security events.

## 3.135.3

- Fix AppArmor profile for agent and system-probe containers on GKE.

## 3.135.2

- Pass APM and DSD hostSocketPath to Cluster Agent deployment.
- Clarify seting `csi.enabled` to `true` will install the CSI driver subchart automatically and warn users not to install the CSI driver separately when enabled to avoid conflicts.

## 3.135.1

- Added `datadog.kubelet.fineGrainedAuthorization` flag, allowing for finer grained kubelet API authorization.

# 3.135.0

- Upgrade default Agent version to `7.70.2`.

# 3.134.0

- Deprecates `createPodDisruptionBudget` setting in favour of `pdb` block, allowing you to configure `minAvailable` or `maxUnavailable` for the Cluster Agent and Cluster Checks Runners. Using solely `<component>.pdb.create` without specifying `minAvailable`/`maxUnavailable` will create the same PodDisruptionBudget as the previous option.

## 3.133.0

- Revert changes in 3.131.4 because the configuration is going to be deprecated.

## 3.132.1

- Support lifecycle handlers for the agent via `agents.lifecycle` in GKE Autopilot.

## 3.132.0

- Add `datadog-csi-driver` as a dependency of the `datadog-agent` chart to allow installing Datadog CSI Driver automatically when csi is enabled.

## 3.131.4

- Enable the orchestrator check to collect the following custom resources if autoscaling is enabled: `karpenter.azure.com/*`, `karpenter.k8s.aws/*`, `karpenter.sh/*`, and `argoproj.io/rollouts`.

## 3.131.3

- Update Cluster Agent RBAC to allow list/watch on `karpenter.azure.com/*`, `karpenter.k8s.aws/*`, `karpenter.sh/*` and `argoproj.io/rollouts` if the orchestrator check is enabled.

## 3.131.2

- Add support for otel agent in GKE autopilot.

## 3.131.1

- Update `fips.image.tag` to `1.1.16` fixing CVEs and updating packages.

## 3.131.0

- Upgrade default Agent version to `7.69.3`.

## 3.130.1

- Mount `/host/run` when `datadog.gpuMonitoring.configureCgroupPerms` is set to `true`.

## 3.130.0

- Update Cluster Agent RBAC to allow list/watch on all Datadog custom resources if the orchestrator check is enabled.

## 3.129.0

- Add:
  - `datadog.networkPath.collector.pathtestContextsLimit`
  - `datadog.networkPath.collector.pathtestInterval`
  - `datadog.networkPath.collector.pathtestMaxPerMinute`
  - `datadog.networkPath.collector.pathtestTTL`
  - `datadog.networkPath.collector.workers`

## 3.128.0

- Update:
  - `datadog.gpuMonitoring.enabled` enables only the gpum core-check
- Add:
  - `datadog.gpuMonitoring.privilegedMode` enables system-probe GPU Probe for advanced metrics

## 3.127.2

- Clean up GKE provider references for enabling process checks in core agent.

## 3.127.1

- Update `fips.image.tag` to `1.1.15` fixing CVEs and updating packages.

## 3.127.0

- Add:
  - `datadog.securityAgent.runtime.containerInclude`
  - `datadog.securityAgent.runtime.containerExclude`
  - `datadog.securityAgent.compliance.containerInclude`
  - `datadog.securityAgent.compliance.containerExclude`

## 3.126.1

- Update `fips.image.tag` to `1.1.14` fixing CVEs and updating packages.

## 3.126.0

- Upgrade default Agent version to `7.68.3`.

## 3.125.0

- Add `datadog.sbom.containerImage.containerInclude` and
  `datadog.sbom.containerImage.containerExclude` to allow targeting specific
  container images for SBOM generation.

## 3.124.0

- Add `datadog.networkPath.connectionsMonitoring.enabled`, which enables Network Path's "Network traffic paths" feature.

## 3.123.3

- Add otel config to args rather than command

## 3.123.2

- add support for enabling csi driver globally and as admission controller config mode.

## 3.123.1

- Fix a breaking change introduced in `3.121.0`. If users set `-full` suffix directly in `agents.image.tag` when using OpenTelemetry Collector. The chart now gracefully handles this scenario:
  - When `datadog.otelCollector.useStandaloneImage=true` (default) and agent version < 7.67.0: Falls back to using the agent image (legacy behavior).
  - When `datadog.otelCollector.useStandaloneImage=true` (default) and agent version >= 7.67.0: Fails with a clear error message and actionable solutions .
- Fix documentation of `datadog.otelCollector.useStandaloneImage` to clarify that `agents.image.tagSuffix` must be set to `full` (not `-full`).
- Mention `full` in the `tagSuffix` documentation.

## 3.123.0

- Update RBAC for CRDs metric collection ([#1949](https://github.com/DataDog/helm-charts/pull/1949)).

## 3.122.1

- Fix bug from 3.118.2 where Daemonset templates render with errors when container-level securityContexts are configured.

## 3.122.0

- Support a lifecycle handler for the agent via `agents.lifecycle`.
- Support a termination grace period for the agent via `agents.terminationGracePeriodSeconds`.

## 3.121.0

- Add `datadog.otelCollector.useStandaloneImage` to configure the `otel-agent` container to use the new `ddot-collector` image, defaulted to `true`.
  /!\ If `datadog.otelCollector.enabled` is set to `true`, please ensure you can pull the image `{{- agents.image.registry -}}/ddot-collector:{{- agents.image.tag}}` (i.e. `gcr.io/datadoghq/ddot-collector:7.67.0`).

## 3.120.2

- Add support for passing multiple collector configs for Otel agent (`otelCollector.configMap.items`)

## 3.120.1

- Added ports for gRPC and HTTP OTLP ingest in NetworkPolicy and CiliumNetworkPolicy when `datadog.networkPolicy.create` and `datadog.networkPolicy.flavor` are configured respectively as `"kubernetes"` or `"cilium"`.

## 3.120.0

- `apm.instrumentation.targets` supports `valueFrom`.

## 3.118.7

- Upgrade default Agent version to `7.67.0`.

## 3.118.6

- Update `fips.image.tag` to `1.1.13` fixing CVEs and updating packages.

## 3.118.5

- Enable `DD_USE_DOGSTATSD` when JMX image is used for the cluster check runners.

## 3.118.4

- Update `fips.image.tag` to `1.1.12` fixing CVEs and updating packages.

## 3.118.3

- Update `process_config.run_in_core_agent.enabled` to `false` on the cluster check worker.

## 3.118.2

- fix seccomp/apparmor for agent container ([#1901](https://github.com/DataDog/helm-charts/pull/1901)).

## 3.118.1

- Update `datadog-crds` dependency to `2.8.0`

## 3.118.0

- Enable local fallback by default when workload autoscaling is enabled.

## 3.117.4

- Upgrade default Agent version to `7.66.1` (compatible with Kubernetes 1.33+).

## 3.117.3

- Update `fips.image.tag` to `1.1.11` fixing CVEs and updating packages.

## 3.117.2

- Do not mount `/etc/passwd` from host on `agent` container if running unprivileged to prevent incorrect user running the Agent.

## 3.117.1

- Add default resource limits for system-probe container on GKE Autopilot

## 3.117.0

- Add support for Agent Data Plane.

## 3.116.3

- Add an option to configure KSM static tags.

## 3.116.2

- Add an option to configure KSM custom resource metrics collection

## 3.116.1

- (chore) Clean up CI values files for datadog chart ([#1878](https://github.com/DataDog/helm-charts/pull/1878)).

## 3.116.0

- Add support for OTel Agent port protocols. The `datadog.otelCollector.ports` now allows to specify the protocol (`TCP`/`UDP`) for each port. This enables support for UDP receivers such as StatsD.
- The `agents.containers.otelAgent.ports` allows to expose additional ports (e.g., for zPages, debugging, or custom extensions) on the `otel-agent` container.

## 3.115.0

- Add support for `secretBackend.refreshInterval` in chart/datadog.

## 3.114.6

- Upgrade default Agent version to `7.65.2`.

## 3.114.5

- Update default system-probe memory and CPU requests and limits.

## 3.114.4

- use securityContext for AppArmor on k8s 1.30+ ([#1865](https://github.com/DataDog/helm-charts/pull/1865)).

## 3.114.3

- Show ERROR log if the chart is installed with different values for `datadog.dogstatsd.hostSocketPath` and `datadog.apm.hostSocketPath` while having same parent directories for `datadog.dogstatsd.socketPath` and `datadog.apm.socketPath`.

## 3.114.2

- Upgrade default Agent version to `7.65.1`.

## 3.114.1

- Fix default cluster checks runner container resources for GKE Autopilot.

## 3.114.0

- Add a new parameter `useFIPSAgent` to use FIPS-compliant images for the Agent and DCA.

## 3.113.0

- Add configuration option for `datadog.kubelet.useApiServer` to get the pod list from the API Server instead of the Kubelet. Disabled by default. This option requires Agent **7.65.0+**.

## 3.112.0

- Upgrade default Agent version to `7.65.0`.

## 3.111.1

- Update `fips.image.tag` to `1.1.10` fixing CVEs and updating packages.

## 3.111.0

- Add support for using an existing/external ConfigMap to configure the DDOT Collector.

## 3.110.16

- Fix otel-agent container template to respect config `otelCollector.enabled` in values.yaml

## 3.110.15

- Upgrade default Agent anf Cluster-Agent versions to `7.64.3`.

## 3.110.14

- Fix `replicationcontrollers` apiGroup ([#1821](https://github.com/DataDog/helm-charts/pull/1821)).

## 3.110.13

- Defaults `DD_CLOUD_PROVIDER_METADATA` to `["gcp"]` when the GKE Autopilot provider is used, to avoid polling other cloud providers for metadata.

## 3.110.12

- add syscalls to system-probe seccomp to fix k3s ([#1811](https://github.com/DataDog/helm-charts/pull/1811)).

## 3.110.11

- Update GKE Autopilot setup to ensure that the system-probe container is disabled by default.
- Add autopilot.gke.io/no-connect pod annotation as a workaround for bug in GKE Autopilot versions > 1.32.1-gke.1729000 and < 1.32.2-gke.1652000.

## 3.110.10

- Fix missing permission error for `replicationcontrollers` when using the admission controller with pods owned `ReplicationControllers` instead of `ReplicaSets`.

## 3.110.9

- Add `DD_ENABLE_NVML_DETECTION` env var to the agent container to enable NVML detection when GPU monitoring is enabled.

## 3.110.8

- Update docs for Single Step to remove the preview tag.

## 3.110.7

- The `gpuMonitoring.runtimeClassName` option now allows specifying an empty runtime class to avoid changing the runtime class of the agent pod.

## 3.110.6

- Add `podisruptionbudgets` RBAC to the Cluster Agent for orchestrator explorer.

## 3.110.5

- Update `fips.image.tag` to `1.1.9` fixing CVEs

## 3.110.4

- Propagate trace/process-Agents specific configuration parameters to the core Agent to accurately reflect the metadata payload.

## 3.110.3

- Update `datadog-crds` dependency to `2.5.1` and auto-activate datadogpodautoscalers collection in orchestrator.

## 3.110.2

- Fix bug preventing using the `datadog.apm.errorTrackingStandalone.enabled` configuration.

## 3.110.1

- Mount the pod-resources socket only when `datadog.gpuMonitoring.enabled` is set to `true`.

## 3.110.0

- Validation has been added for values under `datadog.apm.instrumentation`. Additional or incorrect values will fail a helm install or upgrade operation.

## 3.109.2

- Add `auth-token` mount to `process-agent` on Windows.

## 3.109.1

- Add `datadog.traceroute.enabled`, which turns on the `traceroute` system-probe module for Network Path.

## 3.109.0

- Mount `datadog.otelCollector.logs.enabled` to support additional RBAC permissions required by OTel components that are not included by default with `otel-agent`.
- Add support for additional volume mounts in `otel-agent` via `agents.containers.otelAgent.volumeMounts`.

## 3.108.0

- Add `datadog.apm.errorTrackingStandalone.enabled` setting to enable the Error Tracking for backend services.

## 3.107.0

- Add `datadog.otelCollector.featureGates` configuration to pass feature gates to the embedded collector.

## 3.106.1

- Add default container resource values for GKE Autopilot

## 3.106.0

- Target based workload selection for Single Step Instrumentation has been added in preview (requires Cluster Agent 7.64.0+)

## 3.105.0

- Add `datadog.discovery.networkStats.enabled` configuration to control Service Discovery network stats collection.

## 3.104.0

- Add `datadog.otelCollector.rbac.create` to control creation additional ClusterRole for `otel-agent` required by Kubernetes Attributes processor.
- Add `datadog.otelCollector.rbac.rules` to support additional RBAC permissions required by OTel components that are not included by default with `otel-agent`.

## 3.103.1

- Update `fips.image.tag` to `1.1.8` fixing CVEs

## 3.103.0

- Upgrade default Agent version to `7.63.3`.

## 3.102.0

- Add a mount for the Kubernetes PodResources socket.

## 3.101.1

- Add the `NVIDIA_VISIBLE_DEVICES` environment variable to the containers when GPU monitoring is enabled: if the NVIDIA k8s device plugin does not support volume mounts for requesting devices (controlled by the `accept-nvidia-visible-devices-as-volume-mount` setting) we need to request devices via the environment variable.

## 3.101.0

- Add multiple Universal Service Monitoring configurations support.
  - `datadog.serviceMonitoring.tls.go.enabled` to control Go TLS monitoring.
  - `datadog.serviceMonitoring.tls.istio.enabled` to control Istio TLS monitoring.
  - `datadog.serviceMonitoring.tls.nodejs.enabled` to control Node.js TLS monitoring.
  - `datadog.serviceMonitoring.tls.native.enabled` to control native (openssl, libssl, gnutls) TLS monitoring.
  - `datadog.serviceMonitoring.httpMonitoringEnabled` to control HTTP monitoring.
  - `datadog.serviceMonitoring.http2MonitoringEnabled` to control HTTP/2 & gRPC monitoring.

## 3.100.0

- Enable `system-probe` container on GKE Autopilot (requires GKE 1.32.1-gke.1729000 or later).

## 3.99.0

- Upgrade default Agent version to `7.63.2`.

## 3.98.1

- Fixes bug that causes `DD_KUBERNETES_ANNOTATIONS_AS_TAGS` env var to be incorrectly set to the merged value of `.Values.datadog.kubernetesResourcesLabelsAsTags` and `.Values.datadog.kubernetesResourcesAnnotationsAsTags`.

## 3.98.0

- Add AllowlistSynchronizer custom resource for new GKE Autopilot WorkloadAllowlists. Requires GKE version 1.32.
  1-gke.1729000 or later.

## 3.97.0

- Update apm.instrumentation documentation from beta to preview.

## 3.96.0

- Upgrade default Agent version to `7.63.0`.

## 3.95.0

- Fix a bug where setting `datadog.containerImageCollection.enabled` to `false` does not disable image collection.

## 3.94.0

- Support adding labels to the Agent service account via `agents.rbac.serviceAccountAdditionalLabels`.
- Support adding labels to the Cluster Agent service account via `clusterAgent.rbac.serviceAccountAdditionalLabels`.
- Support adding labels to the Cluster Checks Runner service account via `clusterChecksRunner.rbac.serviceAccountAdditionalLabels`.

## 3.93.0

- Revert "Add a mount for the Kubernetes PodResources socket."

## 3.92.0

- Add a mount for the Kubernetes PodResources socket.

## 3.91.0

- Add support for GPU monitoring

## 3.90.5

- Update `fips.image.tag` to `1.1.7` updating openSSL version to 3.0.16

## 3.90.4

- Fix RBAC rendering and map merge when `datadog.kubernetesResourcesAnnotationsAsTags` and/or `datadog.kubernetesResourcesLabelsAsTags` are used.

## 3.90.3

- Defaults `registry` to `gcr.io/datadoghq` when setting `datadog.site: us3.datadoghq.com` and deploying on GKE Autopilot (`providers.gke.autopilot: true`).

## 3.90.2

- Adds env vars `DD_AGENT_IPC_PORT` and `DD_AGENT_IPC_CONFIG_REFRESH_INTERVAL` when Otel Agent is enabled and adds flag `--sync-delay=30s` to otel agent.

## 3.90.1

- Add rule to clusterrole to allow the node agent to query the EKS control plane metrics API

## 3.90.0

- Set default `Agent` and `Cluster-Agent` version to `7.62.0`.

## 3.89.0

- Add `clusterAgent.kubernetesApiserverCheck.disableUseComponentStatus` to disable `use_component_status` option for kubernetes_apiserver check.

## 3.88.3

- Mount /var/lib/containers to generate SBOMs for CRI-O.

## 3.88.2

- Disable running process check in core Agent by default feature for GKE Autopilot, as it is not supported.

## 3.88.1

- Disable SBOM monitoring features for GKE Autopilot, as they are not supported

## 3.88.0

- Set default `Agent` and `Cluster-Agent` version to `7.61.0`.

## 3.87.2

- Add cgroups mount in system-probe for USM, NPM and Service Discovery matching the datadog-operator.

## 3.87.1

- Add the ability to set the image tag to use for the APM Injector.

## 3.87.0

- Launch `otel-agent` with the `--core-config` switch pointing to the main agent configuration. Note that this affects the OTel Agent beta images, early beta image releases with version tag `<7.59.0-v.1.2.0` will experience issues and should remain on older helm chart versions for their deployments. For regular users not deploying the `otel-agent` beta images, this should be a NOOP.

## 3.86.0

- Add `delete` permission for `datadog-webhook` Admission Registration RBACs.

## 3.85.0

- Add `datadog.discovery.enabled` configuration to control service-discovery.

## 3.84.4

- Propagate the `datadog.site` option to the default `datadog.otelCollector` configuration.

## 3.84.3

- Added the configuration value `clusterAgent.admissionController.kubernetes_admission_events.enabled` to enabled/disable the Kubernetes Admission Events feature.

## 3.84.2

- Add `endpointslices.discovery.k8s.io` to the list of resources to collect in the Cluster Agent RBAC.
- Add configuration option for `datadog.kubernetesUseEndpointSlices` to map Kubernetes services to endpoint slices instead of endpoints. Disabled by default.

## 3.84.1

- Remove deployments.apps example of `datadog.kubernetesResourcesLabelsAsTags` and `datadog.kubernetesResourcesAnnotationsAsTags` since it's not implemented yet

## 3.84.0

- Set the default value of `datadog.processAgent.runInCoreAgent` to `true`.

## 3.83.1

- Add /sys/fs/bpf to system-probe volume mounts

## 3.83.0

- Added the configuration value `datadog.disablePasswdMount` to disable mounting the `/etc/passwd` path from the host filesystem. This option should be used when the underlying OS does not have these files (e.g., Talos OS).
- Added the configuration value `datadog.disableDefaultOsReleasePaths` to disable mounting the default "os-release" file paths from the host filesystem (e.g., `/etc/redhat-release`, `/etc/fedora-release`, etc.). Note that this change does not affect the `datadog.osReleasePath` option. To avoid mounting the `/etc/os-release` host path, set the `datadog.osReleasePath` configuration value to an empty string. This option should be used when the underlying OS does not have these files (e.g., Talos OS).
- Add `providers.talos.enabled` to simplify agent deployment configuration on Talos OS.

## 3.82.0

- Add `pods/exec` RBAC to the `Cluster-Agent` when needed and inject the service account name of the `Cluster-Agent` as environment variable.

## 3.81.2

- Fix ci values.yaml files name to be taken into account by the ci job.

## 3.81.1

- Update default `fips.image.tag` to `1.1.6`, which updates PCRE2 version to 10.44 and HAProxy version to 2.4.28

## 3.81.0

- Add a new option to disable hostPorts for the trace-agent with `datadog.apm.useLocalService`. This option enables K8s clusters with hostPort and hostPath volumes restrictions to use the K8s local service to send traces.

## 3.80.0

- Add `datadog.admissionController.validation` and `datadog.admissionController.mutation` to enable/disable the admission controller validation and mutation webhooks.

## 3.79.1

- Document how to use `datadog.envDict` option with the `--set` helm's flag.

## 3.79.0

- Add Logs Collection support for Google GKE on GDC

## 3.78.0

- Set default `Agent` and `Cluster-Agent` version to `7.59.0`.

## 3.77.3

- Update version required for datadog.processAgent.runInCoreAgent and remove experimental status.

## 3.77.2

- Add the ability to include Security Contexts at the container level for Cluster Checks Runners.

## 3.77.1

- Modify command that removes the default conf.d directory from the Cluster Checks Runners and only removes the default YAML files.

## 3.77.0

- Add experimental support for overlayfs direct scan for SBOMs

## 3.76.3

- Add `podisruptionbudgets` RBAC to the Cluster Agent.

## 3.76.2

- Fix warning message displayed when installing/upgrading the Agent with OTel collector.
- Add preview message in values.yaml file.

## 3.76.1

- Gate `datadog.sbom.containerImage.uncompressedLayersSupport` feature behind `datadog.sbom.containerImage.enabled`: if the latter is not enabled (default), do not modify template based on `datadog.sbom.containerImage.uncompressedLayersSupport`.

## 3.76.0

- Set `datadog.sbom.containerImage.uncompressedLayersSupport` to `true` by default.

## 3.75.0

- Set default `Agent` and `Cluster-Agent` version to `7.58.0`.

## 3.74.6

- Fix error message for when System Probe is enabled on GKE Autopilot

## 3.74.5

- Add configuration option for `datadog.KubernetesEvents.sourceDetectionEnabled` to map Kubernetes events to integration sources based on controller names. Disabled by default.

## 3.74.4

- Define `admission_controller.container_registry` regardless of `clusterAgent.admissionController.agentSidecarInjection` feature status.

## 3.74.3

- Do not mount `/usr/lib/sysimage/rpm` (reverts https://github.com/DataDog/helm-charts/pull/1541): in some operating systems such as Bottlerocket, `/usr` is `read-only`, preventing the Agent from being deployed when `datadog.sbom.host.enabled` is set to `true` as kubelet cannot create the directory at this location if it does not exist.

## 3.74.2

- Mount `/usr/lib/sysimage/rpm` in the Agent DaemonSet when using host SBOM feature (required on hosts running Amazon Linux distributions).

## 3.74.1

- Pass components env variables to the cluster checks runner deployment pod spec.

## 3.74.0

- Simplify OTel Agent OOTB pipelines:
  - Remove `traces/otlp` pipeline from the default OTel Agent config
  - Add `infaattributes` processor and `datadog` exporter to the `traces` pipeline.

## 3.73.3

- Fix a few typos on OTel Agent configs.

## 3.73.2

- Add `admissionregistration.k8s.io/v1/validatingwebhookconfigurations` RBACs to the Cluster Agent.

## 3.73.1

- Add role-based access control rules to Datadog Cluster Agent to read k8s resources annotations and labels to create tags.

## 3.73.0

- Add Azure Container Registry, enabled automatically when targeting `us3.datadoghq.com`.

## 3.72.1

- Add configuration option for `datadog.KubernetesEvents.filteringEnabled` to only include pre-defined allowed events. Disabled by default.

## 3.72.0

- Set default `Agent` and `Cluster-Agent` version to `7.57.2`.

## 3.71.2

- Add `datadog.kubernetesResourcesLabelsAsTags` to assign Kubernetes Resources Labels as tags in the tagger
- Add `datadog.kubernetesResourcesAnnotationsAsTags` to assign Kuberenetes Resources Annotations as tags in the tagger

## 3.71.1

- Update `fips.image.tag` to `1.1.5` updating openSSL version to 3.0.15

## 3.71.0

- Add `datadog.profiling` section to configure Continuous Profiler. Disabled by default.

## 3.70.7

- Set default `Agent` and `Cluster-Agent` version to `7.56.2`.

## 3.70.6

- Add private beta note for OTel Collector.

## 3.70.5

- Set default `Agent` and `Cluster-Agent` version to `7.56.1`.

## 3.70.4

- Improve support for `processAgent.runInCoreAgent` feature.

## 3.70.3

- Update `fips.image.tag` to `1.1.4`

## 3.70.2

- Add admission controller port to cilium network policy for the cluster agent

## 3.70.1

- Fix datadog.kubelet.coreCheckEnabled conditional statement to accept false value

## 3.70.0

- Set default `Agent` and `Cluster-Agent` version to `7.56.0`.

## 3.69.3

- Update `datadog-crds` dependency to `1.7.2`.

## 3.69.2

- Allow activation of autoscaling.

## 3.69.1

- Set default `Agent` and `Cluster-Agent` version to `7.55.2`.

## 3.69.0

- Add support OTel Agent container. OTel Agent is Datadog's distribution of OTel collector.

## 3.68.2

- Fix datadog.containerLifecycle.enabled conditional statement to accept false value

## 3.68.1

- Add automatic detection for enablement of process agent container.

## 3.68.0

- Set default `Agent` and `Cluster-Agent` version to `7.55.1`.

## 3.67.5

- Add support for `processAgent.runInCoreAgent` as an experimental feature.

## 3.67.4

- Overwrite the securityContext for the `seccomp-setup` initContainer with `agents.containers.initContainers.securityContext`.

## 3.67.3

- Make sure that disabling CSPM host benchmarks is propagated to the agent.

## 3.67.2

- Remove startup probe for `Agent` in GKE AutoPilot due to deployment restrictions

## 3.67.1

- Update `fips.image.tag` to `1.1.3`

## 3.67.0

- Add startup probe for `Agent`, `Cluster-Agent` and `Cluster-Check-Runner`.

## 3.66.1

- Add 'datadog.namespaceAnnotationsAsTags' to assign namespace annotations as tags on pod entities in the tagger.

## 3.66.0

- Set default `Agent` and `Cluster-Agent` version to `7.54.0`.

## 3.65.3

- Add RBAC rules for collection of StorageClass and LimitRange resources in the Orchestrator Explorer.

## 3.65.2

- Do not enable live process collection by default when language detection is enabled for `APM SSI`.

## 3.65.1

- Make sure the security agent is aware of `datadog.securityAgent.runtime.useSecruntimeTrack`.

## 3.65.0

- Default `datadog.securityAgent.runtime.useSecruntimeTrack` to `true`, sending CWS events directly to the new secruntime track (and to the new agent events explorer).

## 3.64.1

- Add `datadog.securityAgent.runtime.useSecruntimeTrack` config to start sending CWS events directly to the new secruntime track (and to the new agent events explorer).

## 3.64.0

- Add `datadog.originDetectionUnified.enabled` setting to enable unified origin detection for container tagging. Disabled by default

## 3.63.0

- Set kubelet core check to be enabled by default

## 3.62.1

- Update `fips.image.tag` to `1.1.2`

## 3.62.0

- Add `datadog.asm` section to configure various features of the ASM Security Product. Disabled by default

## 3.61.0

- Add `datadog.kubelet.core_check` option to configure whether the kubelet core check should be used
  Note: this requires agent/cluster agent version 7.53.0+

## 3.60.0

- Set default `Agent` and `Cluster-Agent` version to `7.53.0`

## 3.59.7

- Add configuration option to specify clusterAgent.admissionController.containerRegistry, which defaults to registry
- No longer set `DD_ADMISSION_CONTROLLER_AGENT_SIDECAR_CONTAINER_REGISTRY` to registry as a fallback,
  that option is implicit from us now setting the higher level `clusterAgent.admissionController.containerRegistry`.

## 3.59.6

- Add configuration option datadog.apm.instrumentation.skipKPITelemetry.

## 3.59.5

- Set default `Agent` and `Cluster-Agent` version to `7.52.1`.

## 3.59.4

- Add language detection enable option for `APM` instrumentation.

## 3.59.3

- Add `contimage-intake.datadoghq.com` & `contlcycle-intake.datadoghq.com` endpoints to the `Agent` cilium network policy.

## 3.59.2

- Disable language detection reporting by default in Cluster Agent with Agent 7.52+.

## 3.59.1

- Add support for configuring Agent sidecar injection using Admission Controller.

## 3.59.0

- Set default `Agent` and `Cluster-Agent` version to `7.52.0`.

## 3.58.1

- Fix typo in PodSecurityPolicy warning note.

## 3.58.0

- Change configuration options for APM Instrumentation. Starting from Agent and Cluster-Agent version `7.51.0` APM Instrumentation needs to be configured using the following configuration options:
- `datadog.apm.instrumentation.enabled` - set to `true` to enable automatic instrumentation.
- `datadog.apm.instrumentation.enabledNamespaces` - optional; list of namespaces to enable automatic instrumentation in. If not provided, every namespace in the cluster will be instrumented.
- `datadog.apm.instrumentation.disabledNamespaces` - optional; list of namespaces to disable automatic instrumentation in.

## 3.57.3

- Exclude agent, cluster agent and agent clusterchecks pods from injection from the admission controller.

## 3.57.2

- Add `networkpolicies` default permission for the cluster agent.

## 3.57.1

- Allow configuring CWS security profile based auto suppression feature and enable it by default.

## 3.57.0

- Set default `Agent` and `Cluster-Agent` version to `7.51.0`.

## 3.56.0

- Allow templating of `datadog.clusterName`.

## 3.55.0

- Modify `datadog.dogstatsd.originDetection` to also support container tagging for origin detection enabled clients.

## 3.54.2

- Set `DD_APM_ENABLED` value in the core agent container to properly report its value.

## 3.54.1

- Migrate from `kubeval` to `kubeconform` for ci chart validation.

## 3.53.3

- Update `fips.image.tag` to `1.1.1`

## 3.53.2

- Exclude agent pod from labels injection from the admission controller.

## 3.53.1

- Update `fips.image.tag` to `1.1.0`

## 3.53.0

- Add `otlp.logs.enabled` option to datadog agent to set the `DD_OTLP_CONFIG_LOGS_ENABLED` env variable.

## 3.52.0

- Allow configuring CWS security profile features and enable drift events by default

## 3.51.2

- Use correct kpi-telemetry-configmap in Cluster Agent and Trace Agent.

## 3.51.1

- Parametrize the name of kpi-telemetry-configmap.

## 3.51.0

- Add `DD_INSTRUMENTATION_INSTALL_TIME`, `DD_INSTRUMENTATION_INSTALL_ID`, `DD_INSTRUMENTATION_INSTALL_TYPE` env variables to the Trace and Cluster agents to support APM Telemetry KPIs.

## 3.50.5

- Add option to use containerd snapshotter to generate SBOMs.

## 3.50.4

- Mount host files for proper OS detection in SBOMs.

## 3.50.3

- Set default `Agent` and `Cluster-Agent` version to `7.50.3`.

## 3.50.2

- Support automatic registry selection based on `datadog.site` on GKE Autopilot.

## 3.50.1

- Set default `Agent` and `Cluster-Agent` version to `7.50.2`.

## 3.50.0

- Set default `Agent` and `Cluster-Agent` version to `7.50.1`.

## 3.49.9

- Update `fips.image.tag` to `1.0.1`

## 3.49.8

- Mount host package manager database when host SBOM is enabled.

## 3.49.7

Fix NOTES warning for APM Instrumentation

## 3.49.6

Get rid of the old GODEBUG=x509ignoreCN=0 hack that is not effective anymore in lastest versions of the agent.

## 3.49.5

- Fix registry selection with GKE Autopilot until new registries are allowed.

## 3.49.4

- Exclude a namespace with Datadog resources from APM Single Step Instrumentation

## 3.49.3

- Fix NOTES warning for APM Instrumentation when apm.intrumentation.disabledNamespaces is set

## 3.49.2

- Fix check for APM Instrumentation when apm.intrumentation.disabledNamespaces is set

## 3.49.1

- Update `fips.image.tag` to `1.0.0`

## 3.49.0

- Beta: Add `datadog.apm.instrumentation` section to configure APM Single Step Instrumentation

## 3.48.0

- Set default `Agent` and `Cluster-Agent` version to `7.49.1`.

## 3.47.2

- Fix CI following enabling container image collection by default.

## 3.47.1

- Fix `registry` being ignored even if set.

## 3.47.0

- `registry` is now set automatically adapted based on `datadog.site` value. Still default to `gcr.io/datadoghq` if not set.

## 3.46.0

- Enable container image collection by default.

## 3.45.0

- Separate values for `DD_CONTAINER_INCLUDE` and `DD_CONTAINER_EXCLUDE` in `Agent` and `Cluster-Agent`
  Note: this requires agent/cluster agent version 7.50.0+

## 3.44.1

- Fix local agent Kubernetes service to include APM traceport

## 3.44.0

- Remove buggy `chmod` directive in the init container of the cluster agent.

## 3.43.2

- Remove line break in helpers tpl file that prevents the chart from rendering in older Helm versions.

## 3.43.1

- Fix docstring typos and remove unneeded lines.

## 3.43.0

- Default `Agent` and `Cluster-Agent` to `7.49.0` version.

## 3.42.1

- Bump FIPS proxy OpenSSL version to 3.0.12

## 3.42.0

- Allow enabling SBOM collection for host and container images.

## 3.41.0

- Enable container lifecycle events collection by default.

## 3.40.4

- Add the option `clusterAgent.metricsProvider.registerAPIService` to allow user to disable registering external-metrics server as an `APIService`

## 3.40.3

- Default `Agent` and `Cluster-Agent` to `7.48.1` version.

## 3.40.2

- Gate `PodSecurityPolicy` RBAC for k8s versions which no longer support this deprecated API.

## 3.40.1

- Add support for initContainer volume mounts

## 3.40.0

- Default `Agent` and `Cluster-Agent` to `7.48.0` version.

## 3.39.3

- Omit cluster check and leader election in orchestrator check configuration if custom resources are provided

## 3.39.2

- Support custom resources and custom resource definitions collection in orchestrator explorer

## 3.39.1

- Add `kubeStateMetricsCore.collectConfigMaps` config field to the Agent

## 3.39.0

- Add a new parameter `datadog.leaderElectionResource` to select which resource lock to use in the leader election. Can be `leases(s)` in agent 7.47+, `configmap(s)`, or empty for auto detection.

## 3.38.4

- Add `orchestrator_explorer.enabled` for the Agent

## 3.38.3

- Update `fips.image.tag` to `0.6.0`

## 3.38.2

- Skip references to PodSecurityPolicy where the support of this API has been dropped.

## 3.38.1

- Enable Remote Config by default on the host agent only

## 3.38.0

- Default `Agent` and `Cluster-Agent` to `7.47.1` version.

## 3.37.1

- Temporarily revert enabling Remote Config by default

## 3.37.0

- Rename `datadog.securityAgent.compliance.xccdf.enabled` parameter to `datadog.securityAgent.compliance.host_benchmarks.enabled`.

## 3.36.4

- Disable Remote Config on the cluster checks runner

## 3.36.3

- Mount `/etc/passwd` in process agent only if `datadog.processAgent.processCollection` or `datadog.processAgent.processDiscovery` is enabled.

## 3.36.2

- Update `fips.image.tag` to `0.5.5` which upgrades HAProxy to 2.4.24 and zlib to 1.3

## 3.36.1

- Add option to enable CWS security profiles (runtime anomaly detection)

## 3.36.0

- Enable Remote Config by default

## 3.35.2

- Fix Agent Service Account Name used in `RoleBinding` for Secret Backend permissions when in GKE Autopliot

## 3.35.1

- Add permissions to curl `/metrics/slis` to agent cluster role.

## 3.35.0

- Default `Agent` and `Cluster-Agent` to `7.47.0` version.

## 3.34.3

- Fix extra empty line in helmchecks, issue [#953](https://github.com/DataDog/helm-charts/issues/953).

## 3.34.2

- Add containerPort 8000/TCP to `cluster-agent` deployment for Admission Controller.

## 3.34.1

- Fix `clusterAgent.admissionController.webhookName` RBAC to avoid restricting `create` by resource name.

## 3.34.0

- Introduced a new parameter `clusterAgent.admissionController.webhookName` for selecting the name of the mutating webhook.
- Narrowed the admission controller's RBAC scope in the cluster agent to only include a single resourceName, specifically `clusterAgent.admissionController.webhookName`.

## 3.33.10

- Avoid creating the `DD_PROVIDER_KIND` environment variable twice for containers.

## 3.33.9

- Add `fips.customFipsConfig` parameter to allow configuring FIPS proxy sidecar `datadog-fips-proxy.cfg` using a ConfigMap.

## 3.33.8

- Remove `mountPropagation` for `/etc/os-release` files.

## 3.33.7

- Add additional intakes into `CiliumNetworkPolicy` for node Agent and Cluster Check Runner for profiling, network monitoring, dbm, and remote config

## 3.33.6

- Ensure the core agent is aware that CSPM is enabled (for inventories purposes).

## 3.33.5

- Daemonset includes `logdatadog` volume when rendered for `targetSystem: "windows"`

## 3.33.4

- Update `fips.image.tag` to `0.5.4` increasing the health checks interval from 2 to 10 seconds in the FIPS compliant side car container

## 3.33.3

- Remove `datadog.dataStreamsMonitoring.enabled` parameter.

## 3.33.2

- Add emptyDir and volumeMounts for Agent log files in Windows containers to fix log file access

# 3.33.0

- Default `Agent` and `Cluster-Agent` to `7.46.0` version.

## 3.32.8

- Always set the Remote Configuration environment variable

## 3.32.7

- Update the cluster agent network policy to allow telemetry submission.

## 3.32.6

- Fix cluster agent pod failing to start when securityContext is set.

## 3.32.5

- Fix comment for datadog.kubernetesEvents.collectedEventTypes in values.yaml.

## 3.32.4

- Add futimens, utime, utimes and utimensat syscalls to system-probe seccomp.

## 3.32.3

- Allows configuration of `dogstatsd.tagCardinality` independent of `dogstatsd.originDetection`.

## 3.32.2

- Set the `priority` field of the OpenShift’s SCC to `null` in order to not have a higher priority than the OpenShift 4.11+ default `restricted-v2` SCC.

## 3.32.1

- Add AP1 Site Comment at `value.yaml`.
- Fix CVE in the FIPS compliant side car container

## 3.32.0

- Add a new preferred parameter to enable Remote Configuration on both the agent and the cluster agent.

## 3.31.0

- Default `Agent` and `Cluster-Agent` to `7.45.0` version.

## 3.30.10

- Updated pointerdir mountPath for Windows deployments.

## 3.30.9

- Pass its pod name to the cluster-agent. This is used by cluster agent 7.46+ to make leader election work when using host network.

## 3.30.8

- Update `fips.image.tag` to `0.5.2` version

## 3.30.7

- Fix Windows support of `agents.customAgentConfig` to avoid bind mount of a file.

## 3.30.6

- Adds `datadog.kubeStateMetricsCore.collectApiServicesMetrics` (`false` by default) to collect apiservices metrics in Kube State Metrics Core.
  Note: APIServices metrics collection requires Cluster Agent 7.45.0+.

## 3.30.5

- Add `list` and `watch` permissions of `apiservices` resources for the `kubernetes_state_core` check.

## 3.30.4

- Remove USM private beta comments.

## 3.30.3

- Remove resourceName field from `create` permission of `leases` in `cluster-agent-rbac`.

## 3.30.2

- Add `get`, `create`, `update` permissions of `leases` to `cluster-agent-rbac`.

## 3.30.1

- Remove guidance that users must manually convert tag syntax for `labelsAsTags`

## 3.30.0

- Add `datadog.dataStreamsMonitoring.enabled` parameter to enable Data Stream Monitoring.

## 3.29.3

- Add `inotify_add_watch`, `inotify_init`, `inotify_init1`, and `inotify_rm_watch` to the default seccomp profile of system-probe.

## 3.29.2

- Default `Agent` and `Cluster-Agent` to `7.44.1` version.

## 3.29.1

- Add `customresourcedefinitions` option to enable CRD metrics collection in KSM Core.

## 3.29.0

- Add `datadog.securityAgent.compliance.xccdf.enabled` parameter to enable XCCDF feature in CSPM.

## 3.28.1

- Add `memfd_create` syscall to seccomp profile for system-probe.

## 3.28.0

- Adding support to use a FIPS compliant side car container in the Datadog Cluster Agent, the Datadog Agent, and the Datadog Cluster Check Runners pods.

## 3.27.0

- Default `Agent` and `Cluster-Agent` to `7.44.0` version.

## 3.26.2

- Adds statx syscall to seccomp for system-probe

## 3.26.1

- Add support for `topologySpreadConstraints` in pod templates

## 3.26.0

- Default `Agent` and `Cluster-Agent` to `7.43.2` version.

## 3.25.5

- Adds securityContext and resource annotations for initContainers in cluster agent

## 3.25.4

- Add `list` and `watch` permissions of `customresourcedefinitions` to `kube-state-metrics-core-rbac`.

## 3.25.3

- Remote Config is now enabled even if the Cluster Agent is disabled.

## 3.25.2

- Fix a bug with `datadog.remoteConfiguration.enabled` where Remote Config was only enabled for the main agent container but not other containers such as the trace-agent.

## 3.25.1

- Fix CI to unblock release of charts

## 3.25.0

- Automatically collect Security Profiles when CWS is enabled.

## 3.24.0

- Move `kube-state-metrics` default image registry from k8s.gcr.io to registry.k8s.io.

## 3.23.0

- Injects additional environment variables in the Cluster Agent
- Add `clusterAgent.rbac.flareAdditionalPermissions` parameter to enable user Helm values retrieval in DCA flare (`true` by default)

## 3.22.0

- Auto-configure `clusterAgent.admissionController.configMode` based on `datadog.apm.socketEnabled|portEnabled`.

## 3.21.0

- Add `datadog.remoteConfiguration.enabled` parameter to enable remote configuration.

## 3.20.3

- Fix command script in linux init container to prevent blocking deployment in GKE Autopilot on Rapid release channel.
- Only mount DogStatsD socket in non-Autopilot environments.

## 3.20.2

- Fix R/W volume mounts for CRI on Windows

## 3.20.1

- Fix command args in linux init container to prevent blocking deployment in GKE Autopilot.

## 3.20.0

- Enable CWS network detections by default.

## 3.19.2

- Fix R/W volume mounts in init containers on Windows

## 3.19.1

- Mount emptyDir volumes in `/etc/datadog-agent` and `/tmp` to allow the cluster-agent to write files in those
  locations with read-only root filesystem.

## 3.19.0

- Declare `readOnly` in volumeMounts.

## 3.18.0

- Default `Agent` and `Cluster-Agent` image tags to `7.43.1`.

## 3.17.1

- Fix Cilium egress rules to kube-apiserver entities.

## 3.17.0

- Add the following configurations which allow environment variables to be defined in a dictionary:
  - `agents.containers.agent.envDict`
  - `agents.containers.processAgent.envDict`
  - `agents.containers.securityAgent.envDict`
  - `agents.containers.systemProbe.envDict`
  - `agents.containers.traceAgent.envDict`
  - `clusterAgent.envDict`
  - `clusterChecksRunner.envDict`
  - `datadog.envDict`

## 3.16.2

- Mount an emptyDir volume in `/opt/datadog-agent/run` to allow the cluster-agent to write files in that location
  with read-only root filesystem.

## 3.16.1

- Fix `cluster-agent` deployment to allow the cluster-agent to write file in `/var/log/datadog` when it runs with
  read-only root filesystem.

## 3.16.0

- Add new checksum to cluster agent deployment base on all cluster-agent configmap configuration.

## 3.15.0

- Beta: Enable remote configuration if `clusterAgent.admissionController.remoteInstrumentation` is enabled.

## 3.14.0

- Make the root filesystem of the cluster agent container read only by default

## 3.13.0

- Beta: Support APM library injection with Remote Configuration.

## 3.12.0

- Add `automountServiceAccountToken` option to configure automatic mounting of ServiceAccount's API credentials

## 3.11.0

- Default `Agent` and `Cluster-Agent` image tags to `7.43.0`.

## 3.10.9

- Default `Agent` and `Cluster-Agent` image tags to `7.42.2`.

## 3.10.8

- Fix `cluster-agent` SCC, remove duplicate `users` field.

## 3.10.7

- Default `Agent` and `Cluster-Agent` image tags to `7.42.1`.

## 3.10.6

- Includes the imagePullPolicy key for the seccomp-setup container template

## 3.10.5

- Only expose the shared volume for the auth-token in non autopilot environments.

## 3.10.4

- Fix documentation for `agents.containers.traceAgent.env` and `agents.containers.securityAgent.env`

## 3.10.3

- Fix default `hostPid` value set to true on Windows.
- Fix auth token path value on Windows.

## 3.10.1

- Fix: add missing `DAC_READ_SEARCH` capability in agent PSP and SCC (openshift)

## 3.10.0

- Default `Agent` and `Cluster-Agent` image tags to `7.42.0`.

## 3.9.0

- Set processDiscovery to be true by default

## 3.8.1

- Update docs for `datadog.otlp.receiver.protocols.grpc.endpoint`

## 3.8.0

- Add `providers.gke.cos` option to prevent `/usr/src` from being mounted on COS

## 3.7.3

- Add support for Secret Annotations using `datadog.SecretAnnotations` helm value

## 3.7.2

- Rename dogstatsd port on the Agent Service to match the name of the dogstatsd port in the Agent pod (`dogstatsd -> dogstatsdport`).

## 3.7.1

- Add required capability to system-probe in order to make the `auth_token` file readable.

## 3.7.0

- Add `datadog.kubernetesEvents.*` options to configure new Kubernetes unbundling events feature.
  (This parameter exists only in agent 7.42.0 and above and cluster-agent 7.42.0 and above.)
- Add `datadog.clusterTagger.*` options to configure the Kubernetes cluster-tagger feature.
  (This parameter exists only in agent 7.42.0 and above and cluster-agent 7.42.0 and above.)
- Create `components-common-env` to define shared environment variable between "agent" and "cluster-agent" containers, and refactor `containers-common-env`.

## 3.6.9

- Add `auth_token` to all the containers.

## 3.6.8

- Add missing RBAC rules for collection of Vertical Pod Autoscaler resources in the Orchestrator Explorer.

## 3.6.7

- Default `Agent` and `Cluster-Agent` image tags to `7.41.1`.

## 3.6.6

- Fix missing volumeMount in `security-agent` container when `datadog.kubelet.hostCAPath` is provided.

## 3.6.5

- Fix missing Cluster Agent configuration in `security-agent` if CSPM is not actived.

## 3.6.4

- Change nesting for `providers.aks.enabled` parameter in Helm template.

## 3.6.3

- Add `datadog.kubeStateMetricsCore.annotationsAsTags` that expose the `annotations_as_tags` parameter of the KSM core check.
  This parameter exists only in agent 7.42.0 and above and cluster-agent 7.42.0 and above.

# 3.6.2

- Add CRDs to the cluster agent RBAC to be able to collect them using the Orchestrator Explorer.

## 3.6.1

- Add `providers.aks.enabled` parameter to activate specific configuration options for AKS.

## 3.6.0

- Update "Agent" and "Cluster-Agent" versions to `7.41.0` by default.

## 3.5.2

- Fix API Key check in NOTES.txt following change of default value for `datadog.apiKey`.
- Fix failure if PSP activated in Kubernetes 1.25 (PSP have been removed).

## 3.5.1

- Removing default value placeholder for the API Key in the values.yaml.

## 3.5.0

- Remove runtime compilation-related config values `enableKernelHeaderDownload` and `enableRuntimeCompiler` in the system-probe.

## 3.4.0

- Add `datadog.systemProbe.btfPath` for mounting user-provided BTF files (see datadog-agent PRs #13962 and #14096 for more context).

## 3.3.3

- Add a warning note to alert users about suboptimal configuration of Cluster Checks Runner.

## 3.3.2

- Fix GKE Autopilot mounts in the `trace-agent` container and `hostPid` setting for the Agent pods

## 3.3.1

- Remove `mountPropagation` for `*-release` files in `/etc`. It is not needed for individual files.

## 3.3.0

- Add datadog.hostPID option and deprecate datadog.dogstatsd.hostPID.

## 3.2.2

- Mount `/host/proc` and `/host/sys/fs/cgroup` in trace-agent container for better support of container tagging

## 3.2.1

- Default "Agent" and "Cluster-Agent" image tag to `7.40.1`.

## 3.2.0

- Default "Agent" and "Cluster-Agent" image tag to `7.40.0`.

## 3.1.11

- Allow disabling use of the Host Port when enabling OTLP Ingest for Agent
- Add OTLP Ingest ports to Agent Service, to be used when Host Port is disabled

## 3.1.10

- Default "Agent" and "Cluster-Agent" image tag to `7.39.2`.

## 3.1.9

- Add `faccessat` to system-probe seccomp profile.

## 3.1.8

- Add `clone3` and `rseq` to system-probe seccomp profile.

## 3.1.7

- Fix the configuration of the default seccomp profile for system-probe

## 3.1.6

- Fix usage of `generate-security-context` helper.

## 3.1.5

- Use `securityContext.seccompProfile` instead of annotations for system-probe on kubernetes 1.19+.

## 3.1.4

- Default "Agent" and "Cluster-Agent" image tag to `7.39.1`.

## 3.1.3

- Add `datadog.helmCheck.valuesAsTags` option to collect helm values and use them as tags.

## 3.1.2

- Add `datadog.securityAgent.runtime.activityDump.enabled` configuration to enable CWS activity dumps.

## 3.1.1

- Set default value for `datadog.systemProbe.enableKernelHeaderDownload` to `true`

## 3.1.0

- Default Agent image to `7.39.0`.
- Default Cluster-Agent image to `7.39.0`. Cluster-Agent versioning is now aligned with the Agent.

## 3.0.4

- Fix preventing mounting os-release in GKE autopilot for all containers.

## 3.0.3

- Add `faccessat2` to allowed actions in system-probe seccomp profile.

## 3.0.2

- Allow disabling kubeStateMetricsCore rbac creation.

## 3.0.1

- Add `datadog.systemProbe.enableDefaultKernelHeadersPaths` option that allows
  to choose whether to mount the default kernel headers paths.

## 3.0.0

- Minimum version of the Agent supported is 7.36.0 and minimum version of the Cluster Agent supported is 1.20.0.
- Disable the legacy KSM check and enable the KSM core check by default.
- Drop support for Helm 2.

## 2.37.9

- Add `DD_PROMETHEUS_SCRAPE_VERSION` to Cluster Agent to match Agent version

## 2.37.8

- Fix the volumeMount duplication in `system-probe` container if `datadog.osReleasePath` value
  corresponds to one of the default os-release-paths automatically mounted.
- Add the option to disable the default os-release path mount linked to `system-probe` container.

## 2.37.7

- Fix Windows nodes deployment: do not mount `container-host-release-volumemounts` if
  the `targetSystem` is "Windows".

## 2.37.6

- Add `chmod` to allowed actions in system-probe seccomp profile

## 2.37.5

- Mount host release files for proper host OS detection

## 2.37.4

- Add `digest` as a configurable value for all datadog images used

## 2.37.3

- Update default agent image version tag to `7.38.2`.
- Rename view CI values.yaml files to be executed by the CI.

## 2.37.2

- Set traced_cgroups_count default value to 0 in the system-config file for CWS.

## 2.37.1

- Default Datadog Agent image to `7.38.1`.

## 2.37.0

- Default Datadog Agent image to `7.38.0`.
- Default Datadog Cluster Agent image to `1.22.0`.

## 2.36.9

- Add `/etc/dnf/vars` and `/etc/yum/vars` to the default package management directories mounted for kernel header downloading.

## 2.36.8

- Add `datadog.clusterName` on clusterCheckRunner pods

## 2.36.7

- Add `priorityPreemptionPolicyValue` as a configurable value on the Agent charts

## 2.36.6

- Fix GKE Autopilot installation. The `process-agent` command must
  use the `-config` argument to be compliant with the Datadog Agent's
  GKE Autopilot security profile.

## 2.36.5

- Use `regexFind` in favor of `mustRegexFind` to support helm2.

## 2.36.4

- Support `commonlabels` configuration to be able to add common labels on all resources created by the chart.

## 2.36.3

- Fix usage of deprecated command flags in the process-agent.

## 2.36.2

- Documentation updates to comments in some agent templates

## 2.36.1

- Add `datadog.otlp` section to configure OTLP ingest.

## 2.36.0

- Default Datadog Agent image to `7.37.1`.
- Default Datadog Cluster Agent image to `1.21.0`.

## 2.35.6

- Fix `include` in clusterchecks deployment template.

## 2.35.5

- Allow cross-DCA communication in DCA `NetworkPolicy` and `CiliumNetworkPolicy`

## 2.35.4

- Fix comments in `values.yaml` to allow a seamless `helm-docs` update.

## 2.35.3

- Add `openat2` to system-probe seccomp profile to fix issues with opening files.

## 2.35.2

- Update RBACs and the default check configuration to collect ingress metrics in Kube State Metrics Core.
  Note: Ingress metrics collection requires Cluster Agent 1.21+.

## 2.35.1

- Fix Cluster-Agent SCC creation on openshift 3.x.

## 2.35.0

- The Admission Controller is now enabled by default.

## 2.34.6

- Avoid the error `<eq .Values.clusterAgent.admissionController.configMode "service">: error calling eq: incompatible types for comparison` that can happen in older helm versions.

## 2.34.5

- Add `datadog.securityAgent.runtime.fimEnabled` configuration to enable CWS File Integrity Monitoring.

## 2.34.4

- Add `clusterAgent.admissionController.failurePolicy` configuration to set the failure policy for dynamic admission control

## 2.34.3

- Introduce `clusterAgent.admissionController.configMode` (requires Cluster Agent `1.20+`). It allows choosing the kind of configuration to be injected ("hostip", "service", or "socket").

## 2.34.2

- Default Cluster Agent image to `1.20.0`.

## 2.34.1

- Add the `datadog.secretBackend.enableGlobalPermissions` value, which when set to `false`, does not allow Datadog agents to read all secrets in all clusters. Defaults to `true`.
- Add the `datadog.secretBackend.roles` value, which creates `Role` and `RoleBinding` for each namespace defined. Allows for opt-in read permissions for secrets in those namespaces.

## 2.34.0

- Default Datadog Agent image to `7.36.1`.

## 2.33.8

- Add `datadog.securityAgent.runtime.network.enabled` configuration to enable CWS network events.

## 2.33.7

- Fix inaccurate documentation example for `datadog.kubeStateMetricsCore.labelsAsTags`.

## 2.33.6

- Add `renameat2` to system-probe seccomp profile to fix issues with renaming files.

## 2.33.5

- Make the DCA leader election ConfigMap name depend on the Helm release name. (Requires DCA 1.21+)

## 2.33.4

- Improves help message when only `.datadog.containerInclude` is defined but no `.datadog.containerExclude`

## 2.33.3

- Add enableKernelHeaderDownload configuration option to system-probe.

## 2.33.2

- Add `revisionHistoryLimit` to set the number of old ReplicaSets in the Deployment.

## 2.33.1

- Default Datadog Agent image to `7.35.2`.

## 2.33.0

_**Warning:**_ From this version onwards, on GKE Autopilot, only one "datadog" Helm chart release is allowed by Kubernetes namespace due to the following new constraints:

- On GKE Autopilot, hardcode the "Agent" DaemonSet serviceAccountName.
- On GKE Autopilot, hardcode the "Install Info" ConfigMap name.

## 2.32.6

- Add `verticalpodautoscalers` in `kubernetes_state_core.yaml.default` to enable collection in KSM Core by default

## 2.32.5

- Fix process detection, by adding `kill` syscall with signal `0` to system-probe seccomp profile.

## 2.32.4

- Update `cluster-agent` image to the latest stable version: `1.19.0`

## 2.32.3

- Fix Go CPU profiling, by adding `setitimer` to system-probe seccomp profile.

## 2.32.2

- Fix scheduling of Helm check due to missing `helm.yaml` in Cluster Agent `confd`.

## 2.32.1

- Remove usage of `concat` to restore compatibility with Helm2.

## 2.32.0

- Default Datadog Agent image to `7.35.0`.

## 2.31.1

- Improves how securityContext are set depending on the `targetSystem` option (fix #590).

## 2.31.0

- Add `datadog.prometheusScrape.version` parameter to choose the version of the openmetrics check that the Prometheus auto-discovery should instantiate by default.
  It now defaults to `2`, which requires an agent 7.34+.
  It can be explicitely set to `1` to restore the behaviour of previous versions.

## 2.30.21

- Add `datadog.kubelet.podLogsPath` to customize hostPath mounted in to get Kubernetes PODs logs.

## 2.30.20

- Update "agents are spinning up" message to point towards the new Events Explorer

## 2.30.19

- Update documentation for enabling NPM.

## 2.30.18

- Enforce use of `root` user for the node agent.

## 2.30.17

- Add `datadog.helmCheck.collectEvents` to enable event collection in the Helm check.

## 2.30.16

- Default Datadog CRD chart to `0.4.7`.

## 2.30.15

- Default Datadog Agent image to `7.34.0`.
- Default Datadog Cluster-Agent image to `1.18.0`.

## 2.30.14

- Default Datadog Agent image to `7.33.1`.

## 2.30.13

- Feat: Add `shareProcessNamespace` parameter.

## 2.30.12

- Add an option to remove the container runtime socket access.

## 2.30.11

- Fix CiliumNetworkPolicy: Allow sending support flares.

## 2.30.10

- Fix scheduling of Helm check. It's no longer scheduled on a daemonset agent.

## 2.30.9

- Add RBAC rules for Roles, RoleBindings, ClusterRoles, ClusterRoleBindings and ServiceAccounts in order to collect them in the Orchestrator Explorer from the Cluster-agent.

## 2.30.8

- Add option to enable Helm Check (requires Agent 7.35.0+ and Cluster Agent 1.19.0+).

## 2.30.7

- Add ingress RBAC rules for the Cluster Agent to collect ingress resources in the Orchestrator Explorer. (Feature available starting Cluster Agent v1.19)

## 2.30.6

- Fix syntax of agents.podAnnotations to be aligned with other podAnnotations setting.

## 2.30.5

- Add a new note to recommand to the Cluster Agent in HA mode when the `admission-controller` or the `metrics provider` are enabled.

## 2.30.4

- Add PV and PVC RBAC rules for the Cluster Agent in order to collect new resources in the Orchestrator Explorer.

## 2.30.3

- Add `datadog.logs.autoMultiLineDetection` parameter to setup automatic multi-line log detection
  See [https://docs.datadoghq.com/agent/logs/advanced_log_collection/?tab=configurationfile#automatic-multi-line-aggregation](https://docs.datadoghq.com/agent/logs/advanced_log_collection/?tab=configurationfile#automatic-multi-line-aggregation)
  This new option requires an agent 7.32+.

## 2.30.2

- rename the APM port in the local traffic policy service from `apm` to `traceport`

## 2.30.1

- clusterAgent.tolerations documented in values.yaml

## 2.30.0

- Default Datadog Agent image to `7.33.0`.
- Default Datadog Cluster-Agent image to `1.17.0`.

## 2.29.0

- Add `agents.podSecurity.allowedUnsafeSysctls` parameter

## 2.28.15

- Remove unused configuration option from system_probe.yaml to address error message: `Unknown key in config file: runtime_security_config.debug`

## 2.28.14

- Update cluster-agent's podAntiAffinity from required to preferred

## 2.28.13

- Do not declare the volumes for `/etc/*-release` if there is no `system-probe`.
  Only the `system-probe` container mounts them.

## 2.28.12

- Fix some typos in comments

## 2.28.11

- Fix deprecation warning in examples caused by the `datadog.apm.enabled` parameter

## 2.28.10

- Update confd examples for the mysql integration

## 2.28.9

- Fix Cluster-Agent SCC creation on openshift 3.x. : remove unset parameters.

## 2.28.8

- Fix `PodDisruptionBudget` api version definition when using `helm template`.

## 2.28.7

- Fix environment variables to be quoted correct with a loop and `quote` instead of `toYaml`.

## 2.28.6

- Update `PodDisruptionBudget` api version to get rid of `policy/v1beta1 PodDisruptionBudget is deprecated in v1.21+, unavailable in v1.25+; use policy/v1 PodDisruptionBudget` warning.

## 2.28.5

- Default Datadog Agent image to `7.32.4`.

## 2.28.4

- Add a new configuration section `datadog.secretBackend`.
- Configuring `datadog.secretBackend.command="/readsecret_multiple_providers.sh"` will add the secret permissions required by the `/readsecret_multiple_providers.sh` helper.

## 2.28.3

- Update `agents.podSecurity.capabilities` to contain all `agents.containers.systemProbe.securityContext.capabilities`.

## 2.28.2

- Fix conflict between `clusterAgent.confd` and `clusterAgent.advancedConfd`: merge the 2 ConfigMaps.

## 2.28.1

- Fix `CAP_CHOWN` capability configuration for system-probe.

## 2.28.0

- Create priority Class to better support environments such as GKE Autopilot.

## 2.27.10

- Add `CAP_CHOWN` to the list of capabilities for system-probe.

## 2.27.9

- Adds `systemProbe.enableRuntimeCompiler`, `systemProbe.mountPackageManagementDirs` and `systemprobe.runtimeCompilationAssetDir` to configure eBPF runtime compiler in the system-probe.
- Adds `systemProbe.mountPackageManagementDirs` to configure what volumes are mounted in the system-probe for runtime compilation.
- Adds `systemProbe.osReleasePath` to configure what volume is mounted in the system-probe for host OS detection.
- Adds renameat, symlinkat and flock to the allow syscalls in the system-probe's seccomp profile.

## 2.27.8

- Default Datadog Agent image to `7.32.3`.

## 2.27.7

- Nothing

## 2.27.6

- Default Datadog Agent image to `7.32.2`.

## 2.27.5

- Fix bugs that prevented running the ksm core check as a cluster check.

## 2.27.4

- Do not allow unsupported configs with the security agent in windows environments.
- Ensure autoconf/extra config files are mounted in windows environments.

## 2.27.3

- Fix CiliumNetworkPolicy: Update toFQDNs policy to include `agent-http-intake` endpoint.
- Fix CiliumNetworkPolicy: Update toFQDNs to include `api` endpoint.

## 2.27.2

- Expose the `labels_as_tags` parameter of the KSM core check.
  This parameter exists only in agent 7.32.0 and above and cluster-agent 1.16.0 and above.

# 2.27.1

- Update README.md to clarify Helm 2 vs. Helm 3 instructions.
- Fix typos in README.md in `How to join a Cluster Agent from another helm chart deployment (Linux)`.
- Fixes a port number typo for the `datadog.apm.portEnabled` option from 8216 to 8126.

# 2.27.0

- Introduce `processAgent.processDiscovery` to configure `DD_PROCESS_AGENT_DISCOVERY_ENABLED`

## 2.26.5

- Add `verticalpodautoscalers` RBACs when `datadog.kubeStateMetricsCore.enabled` is `true`

## 2.26.4

- Update API/APP keys secret management documentation.

## 2.26.3

- Update CRDs version to `0.4.5` (reduced size)

## 2.26.2

- Add support for Universal Service Monitoring (currently under private Beta)

## 2.26.1

- Update CRDs version to `0.4.4`

## 2.26.0

- Default Datadog Agent image to `7.32.1`.

## 2.25.0

- Adding the following `agents.daemonsetAnnotations`, `clusterAgent.deploymentAnnotation` and `clusterChecksRunner.deploymentAnnotations` parameters to allow custom annotations on the agent's deployments/daemonsets to be setup

## 2.24.1

- Fix typo in variable name : `agents.localService.forceLocalServiceEnabled`

## 2.24.0

- Default Datadog Agent image to `7.32.0`.
- Default Datadog Cluster Agent image to `1.16.0`.

## 2.23.6

- Add `datadog.expvarPort` parameter to customize the default expvar default port to not conflict with the default clusteragent metrics port if running in hostNetwork mode.
- Defined cluster-agent containerPort `agentmetrics` to expose the default port, which is set to 5000 and already defined in the `NetworkPolicy` for the cluster-agent.

## 2.23.5

Change OpenShift SCC priorities from 10 to 8 to avoid conflicts with OpenShift Auth operator.

## 2.23.4

- Add a new configuration field `datadog.providers.eks.ec2.useHostnameFromFile` to allow use of host's `/var/lib/cloud/data/instance-id` for hostname detection.

## 2.23.3

- Add `agents.localService` parameters to customize the internal traffic policy service name and force its creation of Kubernetes 1.21.

## 2.23.2

- Add an `agents.podSecurity.defaultApparmor` setting to allow customizing the default AppArmor profile used by all containers but `system-probe`.

## 2.23.1

- Fix APM reporting via `trace-agent` hostPort if `datadog.apm.enabled: true`.

## 2.23.0

- Add new option to the Kubernetes State Metrics Core feature to run the Cluster Check on Cluster Check Workers. This option is meant to be leveraged in large clusters.

## 2.22.18

- Do not configure `trace-agent` hostPort if `datadog.apm.portEnabled: false`.

## 2.22.17

- Update general installation documentation and add how to disable APM.

## 2.22.16

- Support containerd on windows node with logs enabled.

## 2.22.15

- Add a new configuration field `datadog.kubeStateMetricsCore.collectSecretMetrics` to allow disabling the collection of `kubernetes_state.secret.*` metrics by the `kubernetes_state_core` check.

## 2.22.14

- Apply security context capabilities to security-agent only if compliance is enabled.

## 2.22.13

- Add configurable conntrack_init_timeout to sysprobe config.

## 2.22.12

- Replace the `prometheus` check targetting the Datadog Cluster Agent by the new `datadog_cluster_agent` integration. (Requires Datadog Agent 7.31+)

## 2.22.11

- Adds missing configuration option `DD_STRIP_PROCESS_ARGS` for the process agent.

## 2.22.10

- Default Datadog Agent image to `7.31.1`.
- Default Datadog Cluster Agent image to `1.15.1`.

## 2.22.9

- Makes the runtime socket configurable when running on Windows instead of defaulting to `\\.\pipe\docker_engine`.

## 2.22.8

- Add a service with local [internal traffic policy](https://kubernetes.io/docs/concepts/services-networking/service-traffic-policy/) for traces and dogstatsd.
  This works only on Kubernetes 1.22 or more recent.

## 2.22.7

- Add a default required pod anti-affinity for the cluster agent.

## 2.22.6

- Adds missing configuration option for `DD_KUBERNETES_NAMESPACE_LABELS_AS_TAGS`.

## 2.22.5

- Add support for using `envFrom` on all container definitions.

## 2.22.4

- Cluster Agent: `DD_TAGS` are included even when Datadog is not set as metrics provider.

## 2.22.3

- CiliumNetworkPolicy: Grant access to the agent to ECS container agent via localhost.

## 2.22.2

- Bind mount host /etc/os-release in system probe container.

## 2.22.1

- Fix CiliumNetworkPolicy `port` field.

## 2.22.0

- Default Datadog Agent image to 7.31.0.
- Default Datadog Cluster Agent image to 1.15.0.

## 2.21.5

- Update descriptions for securityAgent configuration.

## 2.21.4

- Fix condition for including `sysprobe-socket-dir` and `sysprobe-config` volume mounts for `agent`.

## 2.21.3

- Default Datadog Agent image to 7.30.1.

## 2.21.2

- Fix Dogstatsd UDS socket configuration with a HostVolume when `useSocketVolume: true`.

## 2.21.1

- Disable by default UDS socket for dogstastd and apm on GKE autopilot.

## 2.21.0

- Enable APM by default with using a Unix Domain socket for communication.

## 2.20.4

- Skip KSM network policy creation when KSM creation is disabled.

## 2.20.3

- Add `agents.image.tagSuffix` and `clusterChecksRunner.image.tagSuffix` to be able to request JMX or Windows servercore images without having to explicitly specify the full version.

## 2.20.2

- Add an additional way to configure cluster check allowing multiple configs for the same check.

## 2.20.1

- Add Statefulsets RBAC rules for the Cluster Agent in order to collect new resources in the Orchestrator Explorer.

## 2.20.0

- Update default Agent image tag to `7.30.0`
- Update default Cluster-Agent image tag to `1.14.0`

## 2.19.9

- Print a configuration notice to clarify the containers filtering behavior when a misconfiguration is detected.

## 2.19.8

- Update `datadog-crds` to `0.3.2`.

## 2.19.7

- Fix test value files in datadog/ci directory.

## 2.19.6

- Update `agent` image tag to `7.29.1`.
- Update `clusterChecksRunner` image tag to `7.29.1`.

## 2.19.5

- Update link toe `kube-state-metrics` in README.md.

## 2.19.4

- Fix `runtimesocket` volumeMount for the `trace-agent` on windows deployment.

## 2.19.3

- Fix condition defining `should-enable-k8s-resource-monitoring`, which toggles the orchestrator explorer feature.

## 2.19.2

- Fix `dsdsocket` volumeMount for the `trace-agent` on windows deployment.

## 2.19.1

- Fix chart release process after updating the `kube-state-metrics` chart registry.

## 2.19.0

- Move to the new `kube-state-metrics` chart registry, but keep the version `2.13.2`.

## 2.18.2

- Update `kube-state-metrics` requirement chart documentation.
- Add missing `DD_TAGS` envvar in `cluster-agent` deployment (Fix #304).

## 2.18.1

- Honor `doNotCheckTag` in Env AD detection, preventing install failures with custom images using non semver tags.

## 2.18.0

- Configure and activate the Dogstatsd UDS socket in an "emptyDir" volume by default. It will allow JMX-Fetch to use UDS by default.

## 2.17.1

- Update `cluster-agent` image tag to `1.13.1`.

## 2.17.0

- Update `agent` image tag to `7.29.0`.
- Update `cluster-agent` image tag to `1.13.0`.

## 2.16.6

- Support template expansion for `clusterAgent.podAnnotations`
- Support template expansion for `clusterAgent.rbac.serviceAccountAnnotations`

## 2.16.5

- Remove other way of detecting OpenShift cluster as it's not supported by Helm2.

## 2.16.4

- Rename the `Role` and `RoleBinding` of the Datadog Cluster Agent to avoid edge cases where `helm upgrade` can fail because of object name conflict.

## 2.16.3

- Add Daemonsets RBAC rules for the Cluster Agent in order to collect new resources in the Orchestrator Explorer.

## 2.16.2

- Document Autodiscovery management parameters: `datadog.containerExclude`, `datadog.containerInclude`, `datadog.containerExcludeMetrics`, `datadog.containerIncludeMetrics`, `datadog.containerExcludeLogs` and `datadog.containerIncludeLogs`.
- Introduce `datadog.includePauseContainer` to control autodiscovery of pause containers.
- Introduce a deprecation noticed for the undocumented and long deprecated `datadog.acInclude` and `datadog.acExclude`.

## 2.16.1

- Use the pod name as cluster check runner ID to allow deploying multiple cluster check runners on the same node. (Requires agent 7.27.0+)

## 2.16.0

- Always mount `/var/log/containers` for the Datadog Agent to better handle logs file scanning with short-lived containers. (See [datadog-agent#8143](https://github.com/DataDog/datadog-agent/pull/8143))

## 2.15.6

- Set `GODEBUG=x509ignoreCN=0` to revert Agent SSL certificates validation to behaviour to Golang <= 1.14. Notably it fixes issues with Kubelet certificates on AKS with Agent >= 7.28.

## 2.15.5

- Add RBAC rules for the Cluster Agent in order to collect new resources in the Orchestrator Explorer.

## 2.15.4

- Bump Agent version to `7.28.1`.

## 2.15.3

- Fix Cilium network policies.

## 2.15.2

- OpenShift: Automatically use built-in SCCs instead of failing if create SCC option is not used

## 2.15.1

- Add parameter `clusterAgent.rbac.serviceAccountAnnotations` for specifying annotations for dedicated ServiceAccount for Cluster Agent.
- Add parameter `agents.rbac.serviceAccountAnnotations` for specifying annotations for dedicated ServiceAccount for Agents.
- Support template expansion for `agents.podAnnotations`

## 2.15.0

- Bump Agent version to `7.28.0`.

## 2.14.0

- Improve resources labels with kubermetes/helm standard labels.

## 2.13.3

- Add `datadog.checksCardinality` field to configure `DD_CHECKS_TAG_CARDINALITY`.
- Add a reminder to set the `datadog.site` field if needed.

## 2.13.2

- Fix `YAML parse error on datadog/templates/daemonset.yaml` when autopilot is enabled.
- Fix "README.md" generation.

## 2.13.1

- Fix Kubelet connection on GKE-autopilot environment: force `http` endpoint to retrieves pods information.

## 2.13.0

- Update `kube-state-metrics` chart version to `2.13.2` that include `kubernetes/kube-state-metrics#1442` fix for `helm2`.

## 2.12.4

- Fix missing namespaces in chart templates

## 2.12.3

- Added `datadog.ignoreAutoConfig` config option to ignore `auto_conf.yaml` configurations.

## 2.12.2

- The Datadog Cluster Agent's Admission Controller now uses a `Role` to watch secrets instead of a `ClusterRole`. (Requires Datadog Cluster Agent v1.12+)

## 2.12.1

- Add more kube-state-metrics core check documentation

## 2.12.0

- Update the Cluster Agent version to `1.12.0`
- Support kube-state-metrics core check (Requires Datadog Cluster Agent v1.12+)

## 2.11.6

- Improve support for environment autodiscovery by removing explicit setting of `DOCKER_HOST` by default with Agent 7.27+.
  Starting Agent 7.27, the recommended setup is to never set `datadog.dockerSocketPath` or `datadog.criSocketPath`, except if your setup is using non-standard paths.

## 2.11.5

- Remove comment in the `seccomp` json profile, which is break the json parsing.

## 2.11.4

- Add missing system calls to system-probe `seccomp` profile.

## 2.11.3

- Update the documentation with the new path of the `kube-state-metrics` chart

## 2.11.2

- Update `agent.customAgentConfig` config example in the `values.yaml`: removes reference to APM configuration.

## 2.11.1

- Enable `collectDNSStats` by default

## 2.11.0

- Bump Agent version to `7.27.0`.
- Support configuring advanced openmetrics check parameters via `datadog.prometheusScrape.additionalConfigs`.

## 2.10.14

- Add Kubelet `hostCAPath` and `agentCAPath` parameters to automatically mount and use CA cert from host filesystem for Kubelet connection.
- Fix default value for DCA hostNetwork

## 2.10.13

- Fix `security-agent-feature` helper function to support `helm2`.
- Fix `provider-labels` helper function to support `helm2`.
- Fix `provider-env` helper function to support `helm2`.

## 2.10.12

- Add the possibility to specify securityContext for cluster-agent containers

## 2.10.11

- Fix RBAC needed for the external metrics provider for the future release of the DCA.

## 2.10.10

- Fix system-probe version check when using `datadog.networkMonitoring.enabled`

## 2.10.9

- Add the possibility to specify a priority class name for the cluster checks runner pods.

## 2.10.8

- When node agents are joining an existing DCA managed by another Helm release, we must control if they should be eligible to cluster checks dispatch or not depending on whether CLC have been deployed with the external DCA.

## 2.10.7

- Fix bug regarding using "Metric collection with Prometheus annotations".

## 2.10.6

- Add provider labels on pods, warning on dogstatsd with UDS on GKE Autopilot.

## 2.10.5

- Increase default `datadog.systemProbe.maxTrackedConnections` to 131072.

## 2.10.4

- Fix several bugs with OpenShift SCC and hostNetwork.

## 2.10.3

- Bump version of KSM chart to get rid of `rbac.authorization.k8s.io/v1beta1 ClusterRole is deprecated in v1.17+, unavailable in v1.22+; use rbac.authorization.k8s.io/v1` warnings

## 2.10.2

- Use an EmptyDir volume shared between all the agents for logs so that `agent flare` can gather the logs of all of them.

## 2.10.1

- Remove the cluster-id configmap mount for process-agent. (Requires Datadog Agent 7.25+ and Datadog Cluster Agent 1.11+, otherwise collection of pods for the Kubernetes Resources page will fail).

## 2.10.0

- Remove the cluster-id configmap mount for process-agent. (Requires Datadog Agent 7.26+ and Datadog Cluster Agent 1.11+, otherwise collection of pods for the Kubernetes Resources page will fail).

## 2.9.11

- Allow system-probe container to send flares by adding main agent config file to container.

## 2.9.10

- Support configuring Prometheus Autodiscovery. (Requires Datadog Agent 7/6.26+ and Datadog Cluster Agent 1.11+).

## 2.9.9

- Update "agent" image tag to `7.26.0` and "cluster-agent" to `1.11.0`.
- Fix nit comments

## 2.9.8

- Make pod collection for the Kubernetes Explorer work with an external Cluster Agent deployment.

## 2.9.7

- Allow cluster-agent to override metrics provider endpoint with `clusterAgent.metricsProvider.endpoint`.

## 2.9.6

- Add missing `NET_RAW` capability to `System-probe` to support `CVE-2020-14386` mitigation.

## 2.9.5

- Fix typo in variable name. `agents.podSecurity.capabilities` replaces `agents.podSecurity.capabilites`.

## 2.9.4

- Remove uses of `systemProbe.enabled`.

## 2.9.3

- Enable support for GKE Autopilot.

## 2.9.2

- Fixed a bug where `datadog.leaderElection` would not configure the cluster-agent environment variable `DD_LEADER_ELECTION` correctly.

## 2.9.1

- add `datadog.systemProbe.conntrackMaxStateSize` and `datadog.systemProbe.maxTrackedConnections`.

## 2.9.0

- Remove `systemProbe.enabled` config param in favor of `networkMonitoring.enabled`, `securityAgent.runtime.enabled`, `systemProbe.enableOOMKill`, and `systemProbe.enableTCPQueueLength`.
- Fix bug preventing network monitoring to be disabled by setting `datadog.networkMonitoring.enabled` to `false`.

## 2.8.6

- Add support for Service Topology to target the Datadog Agent via a kubernetes service instead of host ports. This will allow sending traces and custom metrics without using host ports. Note: Service Topology is a new Kubernetes feature, it's still in alpha and disabled by default.

## 2.8.5

- Allow `namespaces` in RBAC for `kubernetes_namespace_labels_as_tags`.

## 2.8.4

- Grant access to the `Lease` objects.
  `Lease` objects can be read by the `kube_scheduler` and `kube_controller_manager` checks on agent 7.27+ on Kubernetes clusters 1.14+.

## 2.8.3

- Fix potential duplicate `DD_KUBERNETES_KUBELET_TLS_VERIFY` env var due to new parameter `kubelet.tlsVerify`. Parameter has now 3 states and env var won't be added if not set, improving backward compatibility.
- Fix activation of Cluster Checks while Cluster Agent is disabled.
- Change default value for `clusterAgent.metricsProvider.useDatadogMetrics` from `true` to `false` as it may trigger CRD ownership issues in several situations.

## 2.8.2

- Open port 5000/TCP for ingress on cluster agent for Prometheus check from the agent.

## 2.8.1

- Fix `datadog.kubelet.tlsVerify` value when set to `false`

## 2.8.0

- Enable the orchestrator explorer by default.

## 2.7.2

- Add a new fields `datadog.kubelet.host` (to override `DD_KUBERNETES_KUBELET_HOST`) and `datadog.kubelet.tlsVerify` (to toggle kubelet TLS verification)

## 2.7.1

- Open port 8000/TCP for ingress on cluster agent for Admission Controller communication.

## 2.7.0

- Changes default values to activate a maximum of built-in features to ease configuration.
  Notable changes:
  - Cluster Agent, cluster checks and event collection are activated by default
  - DatadogMetrics CRD usage is activated by default if ExternalMetrics are used
  - Dogstatsd non-local traffic is activated by default (hostPort usage is not)
- Bump Agent version to `7.25.0` and Cluster Agent version to `1.10.0`
- Introduce `.registry` parameter to quickly change registry for all Datadog images. Image name is retrieved from `.image.name`, however setting `.image.repository` still allows to override per image, ensuring backward compatibility

## 2.6.15

- Add `ports` options to all Agent containers to allow users to add any binding they'd like for integrations

## 2.6.14

- Opens port 6443/TCP on kube-state-metrics netpol.

## 2.6.13

- Opens ports 6443/TCP and 53/UDP for egress on cluster agent.
- Adds PodSecurityPolicy support for Cluster Agents.

## 2.6.12

- Mount `/etc/passwd` as `readOnly` in the `process-agent`.

## 2.6.11

- Adds `unconfined` as a default value for `agents.podSecurity.apparmorProfiles`. It now aligns with `datadog.systemProbe.apparmor` default value.
- Updates `hostPID` for PodSecurityPolicy, bringing it in line with SCC.

## 2.6.10

- Allow cluster-agent to access apps/daemonsets when admissionController is enabled.

## 2.6.9

- Add `/tmp` in Agent POD as an emptyDir to allow VOLUME removal from Agent Dockerfile
- Clarify documentation of `datadog.dogstatsd.nonLocalTraffic`

## 2.6.8

- Fix `helm lint` by renaming YAML files lacking metadata info.

## 2.6.7

- Change the default agent version to `7.24.1`

## 2.6.6

- Add `agents.containers.systemProbe.securityContext` option.

## 2.6.5

- Make sure all agents are rolled out on API key update and the Cluster agents on Application key update.

## 2.6.4

- Fix agent container volumeMounts when oom kill check or tcp queue length check is enabled.

## 2.6.3

- Add a new field `datadog.dogstatsd.tags` to configure `DD_DOGSTATSD_TAGS`.

## 2.6.2

- Make sure KSM deploys on Linux nodes

## 2.6.1

- Fix `process-agent` and `trace-agent` communication with the `cluster-agent`: When the `cluster-agent` is activated,
  the agents should communicated with the `cluster-agent` to retrived tags like `kube_service` instead of communicating
  directly with the Kubernetes API-Server.

## 2.6.0

- deprecates `systemProbe.enabled` in favor of `networkMonitoring.enabled`, `securityAgent.runtime.enabled`, `systemProbe.enableOOMKill`, and `systemProbe.enableTCPQueueLength`.
- fixes a bug where network performance monitoring would be enabled if any systemProbe feature was enabled.

## 2.5.5

- Add CiliumNetworkPolicy

## 2.5.4

- Supports `clusterChecksRunner` pod annotations

## 2.5.3

- Add "datadog-crds" chart as dependency. It is used to install the `DatadogMetrics` CRD if needed.

## 2.5.2

- Change `datadog.tags` to a `tpl` value

## 2.5.0

- Use `gcr.io` instead of Dockerhub
- Change the default agent version `7.23.1`
- Change the default cluster agent version `1.9.1`
- Change the default cluster checks runner version `7.23.1`

## 2.4.39

- Fixed a bug where `networkMonitoring.enabled` would not configure the process-agent correctly, causing network data to not be reported.

## 2.4.38

- Move the kube-state-metrics subchart from google's helm registry to charts.helm.sh/stable.

## 2.4.37

- Fix incorrect link for Event Collection in `values.yaml`.

## 2.4.36

- Fix `should-enable-system-probe` helper function to support `helm2`.

## 2.4.35

- Add options to set pod and container securityContext

## 2.4.34

- Add `datadog.networkMonitoring` section to allow the system-probe to be run without network performance monitoring. Deprecates `systemProbe.enabled`.

## 2.4.33

- Introduce overall cluster-name limit of 80
- Remove character limit of single parts of the cluster-name

## 2.4.32

- The `agents.volumeMounts` option is now properly propagated to all agent containers.

## 2.4.31

- Support adding labels to the Agent pods and daemonset via `agents.additionalLabels`.
- Support adding labels to the Cluster Agent pods and deployment via `clusterAgent.additionalLabels`.
- Support adding labels to the Cluster Checks Runner pods and deployment via `clusterChecksRunner.additionalLabels`.

## 2.4.30

- Refactor liveness and readiness probes with helpers to allow user overrides with other types of probes or disabling
  probes entirely.
- Introduce `clusterChecksRunner.healthPort` default setting.
- Use health port defaults instead of hardcoded values.

## 2.4.29

- Add `common-env-vars` to `system-probe` container

## 2.4.28

- Make sure we rollout Agent/CLC/DCA when an upgrade is done (thus triggering a change in token secret)

## 2.4.27

- Remove port defaults from liveness/readiness probes and show error notices on misconfiguration if user overrides are supplying custom node settings.

## 2.4.26

- Revert to Helm2 hash in `requirements.yaml` to retain compatibility with Helm 2

## 2.4.25

- Update default `datadog/agent` image tag to `7.23.0`
- Update default `datadog/cluster-agent` image tag to `1.9.0`

## 2.4.24

- Fix the Cluster Agent's network policy (allow ingress from node Agents)
- Add kube-state-metrics network policy

## 2.4.23

- Add `datadog.envFrom` parameter to support passing references to secrets and/or configmaps for environment
  variables, instead of passing one by one.

## 2.4.22

- Add automatic README.md generation from `Values.yaml`

## 2.4.21

- Change `securityContext` variable name to `seLinuxContext` allow setting the PSP/SCC seLinux `type` or `rule`. Backward compatible.

## 2.4.20

- Add NetworkPolicy ingress rules for dogstatsd and APM

## 2.4.19

- Add NetworkPolicy
  Add the following parameters to control the creation of NetworkPolicy:
  - `agents.networkPolicy.create`
  - `clusterAgent.networkPolicy.create`
  - `clusterChecksRunner.networkPolicy.create`
    The NetworkPolicy managed by the Helm chart are designed to work out-of-the-box on most setups.
    In particular, the agents need to connect to the datadog intakes. NetworkPolicy can be restricted
    by IP but the datadog intake IP cannot be guaranteed to be stable.
    The agents are also susceptible to connect to any pod, on any port, depending on the "auto-discovery" annotations
    that can be dynamically added to them.

## 2.4.18

- Fix `config` volume not being mounted in clusterChecksRunner pods.

## 2.4.17

- Update default `Agent` and `Cluster-Agent` image tags: `7.22` and `1.18`.

## 2.4.16

- Add `External Metric` Aggregator config on Chart.

## 2.4.15

- Add `agents.podSecurity.apparmor.enabled` flag (defaulted to `true`).

## 2.4.14

- Fix external metrics on GKE due to Google fix on recent versions (introduced in 2.4.1).

## 2.4.13

- fix Agent `PodSecurityPolicy` with `hostPorts` definition, and missing RBAC.

## 2.4.12

- Add `compliance` and `runtime` `security-agent` support.

## 2.4.11

- Add `NET_BROADCAST` capability for `system-probe`.

## 2.4.10

- Add `scrubbing` option for helm charts to "Orchestrator Explorer" support.

## 2.4.9

- Add `DD_DOGSTATSD_TAG_CARDINALITY` capability.

## 2.4.8

- Fix, Only try to mount `/lib/modules` and `/usr/src` when needed.

## 2.4.7

- Add `eventfd` and `eventfd2` to allowed syscalls for `system-probe`.

## 2.4.6

- Fix Windows deployment support (fixes #15).

## 2.4.5

- Add mount propagation option for `hostVolumes`.

## 2.4.4

- Fix typo in `allowHostPorts`.
- Add support of `MustRunAs` in Agent `PodSecurityPolicy` and `SecurityContextConstraints`.

## 2.4.3

- Fix `Cluster-Agent` RBAC to collect new resources for the "Orchestrator Explorer" support.

## 2.4.2

- Add `install_info` file.

## 2.4.1

- Fix MetricsProvider RBAC setup on GKE clusters

## 2.4.0

- First release on github.com/datadog/helm-charts

## 2.3.41

- Fix issue with Kubernetes <= 1.14 and Cluster Agent's External Metrics Provider (must be 443)

## 2.3.40

- Update documentation for resource requests & limits default values.

## 2.3.39

- Propagate `datadog.checksd` to the clusterchecks runner to support custom checks there.

## 2.3.38

- Add support of DD\_CONTAINER\_{INCLUDE,EXCLUDE}\_{METRICS,LOGS}

## 2.3.37

- Add NET\_BROADCAST capability

## 2.3.36

- Bump default Agent version to `7.21.1`

## 2.3.35

- Add support for configuring the Datadog Admission Controller

## 2.3.34

- Add support for scaling based on `DatadogMetric` CRD

## 2.3.33

- Create new `datadog.podSecurity.securityContext` field to fix windows agent daemonset config.

## 2.3.32

- Always add os in nodeSelector based on `targetSystem`

## 2.3.31

- Fixed daemonset template for go 1.14

## 2.3.29

- Change the default port for the Cluster Agent's External Metrics Provider
  from 443 to 8443.
- Document usage of `clusterAgent.env`

## 2.3.28

- fix daemonset template generation if `datadog.securityContext` is set to `nil`

## 2.3.27

- add systemProbe.collectDNSStats option

## 2.3.26

- fix PodSecurityContext configuration

## 2.3.25

- Use directly .env var YAML block for all agents (was already the case for Cluster Agent)

## 2.3.24

- Allow enabling Orchestrator Explorer data collection from the process-agent

## 2.3.23

- Add the possibility to create a `PodSecurityPolicy` or a `SecurityContextConstraints` (Openshift) for the Agent's Daemonset Pods.

## 2.3.22

- Remove duplicate imagePullSecrets
- Fix DataDog location to useConfigMap in docs
- Adding explanation for metricsProvider.enabled

## 2.3.21

- Fix additional default values in `values.yaml` to prevent errors with Helm 2.x

## 2.3.20

- Fix process-agent <> system-probe communication

## 2.3.19

- Fix the container-trace-agent.yaml template creates invalid yaml when `useSocketVolume` is enabled.

## 2.3.18

- Support arguments in the cluster-agent container `command` value

## 2.3.17

- grammar edits to datadog helm docs!
- Typo in log config

## 2.3.16

- Add parameter `clusterChecksRunner.rbac.serviceAccountAnnotations` for specifying annotations for dedicated ServiceAccount for Cluster Checks runners.
- Add parameters `clusterChecksRunner.volumes` and `clusterChecksRunner.volumeMounts` that can be used for providing a secret backend to Cluster Checks runners.

## 2.3.15

- Mount kernel headers in system-probe container
- Fix the mount of the `system-probe` socket in core agent
- Add parameters to enable eBPF based checks

## 2.3.14

- Allow overriding the `command` to run in the cluster-agent container

## 2.3.13

- Use two distinct health endpoints for liveness and readiness probes.

## 2.3.12

- Fix endpoints checks scheduling between agent and cluster check runners
- Cluster Check Runner now runs without s6 (similar to other agents)

## 2.3.11

- Bump the default version of the agent docker images

## 2.3.10

- Add dnsConfig options to all containers

## 2.3.9

- Add `clusterAgent.podLabels` variable to add labels to the Cluster Agent Pod(s)

## 2.3.8

- Fix templating errors when `clusterAgent.datadog_cluster_yaml` is being used.

## 2.3.7

- Fix an agent warning at startup because of a deprecated parameter

## 2.3.6

- Add `affinity` parameter in `values.yaml` for cluster agent deployment

## 2.3.5

- Add `DD_AC_INCLUDE` and `DD_AC_EXCLUDE` to all containers
- Add "Unix Domain Socket" support in trace-agent
- Add new parameter to specify the dogstatsd socket path on the host
- Fix typos in values.yaml
- Update "tags:" example in values.yaml
- Add "rate_limit_queries_*" in the datadog.cluster-agent prometheus check configuration

## 2.3.4

- Fix default values in `values.yaml` to prevent warnings with Helm 2.x

## 2.3.3

- Allow pre-release versions as docker image tag

## 2.3.2

- Update the DCA RBAC to allow it to create events in the HPA

## 2.3.1

- Update the example for `datadog.securityContext`

## 2.3.0

- Mount the directory containing the CRI socket instead of the socket itself
  This is to handle the cases where the docker daemon is restarted.
  In this case, the docker daemon will recreate its docker socket and,
  if the container bind-mounted directly the socket, the container would
  still have access to the old socket instead of the one of the new docker
  daemon.
  ⚠ This version of the chart requires an agent image 7.19.0 or more recent

## 2.2.12

- Adding resources for `system-probe` init container

## 2.2.11

- Add documentations around secret management in the datadog helm chart. It is to upstream
  requested changes in the IBM charts repository: [https://github.com/IBM/charts/pull/690#discussion_r411702458](https://github.com/IBM/charts/pull/690#discussion_r411702458)
- update `kube-state-metrics` dependency
- uncomment every values.yaml parameters for IBM chart compliancy

## 2.2.10

- Remove `kubeStateMetrics` section from `values.yaml` as not used anymore

## 2.2.9

- Fixing variables description in README and Migration documentation (#22031)
- Avoid volumes mount conflict between `system-probe` and `logs` volumes in the `agent`.

## 2.2.8

- Mount `system-probe` socket in `agent` container when system-probe is enabled

## 2.2.7

- Add "Cluster-Agent" `Event` `create` RBAC permission

## 2.2.6

- Ensure the `trace-agent` computes the same hostname as the core `agent`.
  by giving it access to all the elements that might be used to compute the hostname:
  the `DD_CLUSTER_NAME` environment variable and the docker socket.

## 2.2.5

- Fix RBAC

## 2.2.4

- Move several EnvVars to `common-env-vars` to be accessible by the `trace-agent` #21991.
- Fix discrepancies migration-guide and readme reporded in #21806 and #21920.
- Fix EnvVars with integer value due to yaml. serialization, reported by #21853.
- Fix .Values.datadog.tags encoding, reported by #21663.
- Add Checksum to `xxx-cluster-agent-config` config map, reported by #21622 and contribution #21656.

## 2.2.3

- Fix `datadog.dockerOrCriSocketPath` helper #21992

## 2.2.2

- Fix indentation for `clusterAgent.volumes`.

## 2.2.1

- Updating `agents.useConfigMap` and `agents.customAgentConfig` parameter descriptions in the chart and main readme.

## 2.2.0

- Add Windows support
- Update documentation to reflect some changes that were made default
- Enable endpoint checks by default in DCA/Agent

## 2.1.2

- Fixed a bug where `DD_LEADER_ELECTION` was not set in the config init container, leading to a failure to adapt
  config to this environment variable.

## 2.1.1

- Add option to enable WPA in the Cluster Agent.

## 2.1.0

- Changed the default for `processAgent.enabled` to `true`.

## 2.0.14

- Fixed a bug where the `trace-agent` runs in the same container as `dd-agent`

## 2.0.13

- Fix `system-probe` startup on latest versions of containerd.
  Here is the error that this change fixes:

  ```State:
      Reason:       CrashLoopBackOff
    Last State:     Terminated
      Reason:       StartError
      Message:      failed to create containerd task: OCI runtime create failed: container_linux.go:349: starting container process caused "close exec fds: ensure /proc/self/fd is on procfs: operation not permitted": unknown
      Exit Code:    128
  ```

## 2.0.11

- Add missing syscalls in the `system-probe` seccomp profile

## 2.0.10

- Do not enable the `cri` check when running on a `docker` setup.

## 2.0.7

- Pass expected `DD_DOGSTATSD_PORT` to datadog-agent rather than invalid `DD_DOGSTATD_PORT`

## 2.0.6

- Introduces `procesAgent.processCollection` to correctly configure `DD_PROCESS_AGENT_ENABLED` for the process agent.

## 2.0.5

- Honor the `datadog.env` parameter in all containers.

## 2.0.4

- Honor the image pull policy in init containers.
- Pass the `DD_CRI_SOCKET_PATH` environment variable to the config init container so that it can adapt the agent config based on the CRI.

## 2.0.3

- Fix templating error when `agents.useConfigMap` is set to true.
- Add DD\_APM\_ENABLED environment variable to trace agent container.

## 2.0.2

- Revert the docker socket path inside the agent container to its standard location to fix #21223.

## 2.0.1

- Add parameters `datadog.logs.enabled` and `datadog.logs.containerCollectAll` to replace `datadog.logsEnabled` and `datadog.logsConfigContainerCollectAll`.
- Update the migration document link in the `Readme.md`.

### 2.0.0

- Remove Datadog agent deployment configuration.
- Cleanup resources labels, to fit with recommended labels.
- Cleanup useless or unused values parameters.
- each component have its own RBAC configuration (create,configuration).
- container runtime socket update values configuration simplification.
- `nameOverride` `fullnameOverride` is now optional in values.yaml.
