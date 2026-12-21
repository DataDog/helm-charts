# Datadog changelog

## 1.3.2

* Update private location image version to `1.77.0`.

## 1.3.1

* Update private location image version to `1.76.3`.

## 1.3.0

* Set `automountServiceAccountToken: false` on the single-container Deployment, matching the multi-container Deployment. The worker reads its config from a mounted Secret and never calls the Kubernetes API, so it does not need a ServiceAccount token. Dropping the token means a compromise of the worker container cannot use it to reach the Kubernetes API.

## 1.2.2

* Multi-container: `traceroute-server` listens on `127.0.0.1:3765` instead of every interface, so only containers in the pod can reach it. Its liveness and readiness probes run `wget` in the container, because an HTTP probe to the pod IP cannot reach loopback. The worker calls it on `http://127.0.0.1:3765`.
* Multi-container: `browser-pool` no longer gets `POD_IP`, so images that bind the daemon and its per-browser proxies to the advertised address listen on `127.0.0.1` only. Older images keep listening on every interface and now advertise `127.0.0.1`, which the worker reaches in the shared pod network. Its probes run `wget` in the container. The worker calls it on `http://127.0.0.1:9444`.
* No values change.

## 1.2.1

* Update private location image version to `1.76.0`.

## 1.2.0

* Add `allowCriticalInfraRequests` (default `false`). It sets `DATADOG_ALLOW_CRITICAL_INFRA_REQUESTS` on the worker, which blocks requests to Vault, Consul, Nomad, the Kubernetes API, kubelet, etcd and Docker Engine unless it is `true`. The variable overrides `allowCriticalInfraRequests` in the configuration file. Requires a private location image version >= 1.77.0 to take effect; older images ignore it.
* Add `multiContainer.networkPolicy.criticalInfraIPRanges`, blocked in the multi-container NetworkPolicy when `allowCriticalInfraRequests` is `false`. It is empty by default. Add your Vault, Kubernetes API server or cloud metadata addresses to block them at the network level.

## 1.1.0

* `multiContainer.networkPolicy.create` now defaults to `true`. Multi-container installs must set `multiContainer.networkPolicy.dns.to`, or set `create: false` to manage egress without the chart policy. Installs that already set `create` render the same as before. Single-container installs are unchanged.

## 1.0.1

* Mount the worker config with mode `0440` in the single-container Deployment. The worker reads it through group 0, or `podSecurityContext.fsGroup` when set. With `supplementalGroupsPolicy: Strict`, set `podSecurityContext.fsGroup`.

## 1.0.0

* Add opt-in `multiContainer.enabled` to run the worker, `deno-executor`, `browser-pool` and `traceroute-server` as separate containers in one pod. No container uses `sudo`, `NET_ADMIN` or `allowPrivilegeEscalation`. Every container sets `readOnlyRootFilesystem`, `runAsNonRoot`, drops all capabilities (`traceroute-server` keeps `NET_RAW`) and uses the `RuntimeDefault` seccomp profile. Requires a private location image version >= 1.75.0. Nothing changes when `multiContainer.enabled` is `false`.
* `podSecurityContext` and `securityContext` are merged over the hardened defaults of the multi-container pod and worker container. The `net.ipv4.ping_group_range` sysctl follows `securityContext.runAsGroup` (default 501) unless explicitly supplied; duplicate sysctl names are rejected.
* Add opt-in `multiContainer.podSecurity.securityContextConstraints.create` to create an OpenShift SCC for the multi-container pod, named `<fullname>-<namespace>` so releases in different namespaces do not collide.
* Require an explicit `multiContainer.networkPolicy.create` boolean: `true` creates a pod-wide egress policy with reserved ranges blocked by default and explicit DNS destinations on `dns.ports` (default 53 UDP/TCP; set 5353 on OpenShift), which other destinations cannot use on Kubernetes >= 1.25; `false` leaves enforcement to the operator. Support additional egress exceptions and document CNI/ICMP limitations.

## 0.17.34

* Update private location image version to `1.75.0`.

## 0.17.33

* Update private location image version to `1.74.0`.

## 0.17.32

* Update private location image version to `1.73.0`.

## 0.17.31

* Update private location image version to `1.72.0`.

## 0.17.30

* Update private location image version to `1.71.0`.

## 0.17.29

* Update private location image version to `1.70.0`.

## 0.17.28

* Update private location image version to `1.69.1`.

## 0.17.27

* Update private location image version to `1.69.0`.

## 0.17.26

* Update private location image version to `1.68.0`.

## 0.17.25

* Mount an `emptyDir` at `/run` on the worker pod so s6-overlay's preinit can chown its runtime directory on clusters that mount the container root read-only (OpenShift, FIPS-hardened pod security standards, `securityContext.readOnlyRootFilesystem: true`). Without this, s6 fails to start with `s6-overlay-suexec: fatal: child failed with exit code 111` because `s6-chown: fatal: unable to chown /run: Read-only file system`.

## 0.17.24

* Update private location image version to `1.67.0`.

## 0.17.23

* TON-347: Replace imgix image URLs with DRUIDS equivalent ([#2608](https://github.com/DataDog/helm-charts/pull/2608)).

## 0.17.22

* Update private location image version to `1.66.0`.

## 0.17.21

* Update private location image version to `1.65.0`.

## 0.17.20

* Update private location image version to `1.64.0`.

## 0.17.19

* Update private location image version to `1.63.0`.

## 0.17.18

* Update private location image version to `1.62.0`.

## 0.17.17

* Update private location image version to `1.61.0`.

## 0.17.16

* Add support for namespaces

## 0.17.15

* Update private location image version to `1.60.0`.

## 0.17.14

* Update private location image version to `1.59.2`.

## 0.17.13

* Update private location image version to `1.59.1`.

## 0.17.12

* Update private location image version to `1.59.0`.

## 0.17.11

* Update private location image version to `1.58.0`.

## 0.17.10

* Update private location image version to `1.57.0`.

## 0.17.9

* Update private location image version to `1.56.1`.

## 0.17.8

* Update private location image version to `1.56.0`.

## 0.17.7

* Update private location image version to `1.55.0`.

## 0.17.6

* Add optional annotations for service account.

## 0.17.5

* Update private location image version to `1.54.0`.

## 0.17.4

* Update private location image version to `1.53.0`.

## 0.17.3

* Update private location image version to `1.52.0`.

## 0.17.2

* Update private location image version to `1.51.0`.

## 0.17.1

* Update private location image version to `1.50.0`.

## 0.17.0

* Add `podDisruptionBudget` to allow creating and configuring PodDisruptionBudget for deployment.

## 0.16.4

* Update private location image version to `1.49.0`.

## 0.16.3

* Add dnsConfig to DD private location Pod

## 0.16.2

* Update private location image version to `1.48.0`.

## 0.16.1

* Update private location image version to `1.47.0`.

## 0.16.0

* Add `podLabels` value to allow setting labels that only appear on the pods managed by the deployment.

## 0.15.31

* Fix `env` indentation in Deployment template.

## 0.15.30

* Fix `envFrom` indentation in Deployment template.

## 0.15.29

* Update Kubernetes deployment template to set `DATADOG_WORKER_ENABLE_STATUS_PROBES` environment variable when `enableStatusProbes` value is defined.

## 0.15.28

* Update private location image version to `1.46.0`.

## 0.15.27

* Update private location image version to `1.45.0`.

## 0.15.26

* Migrate from `kubeval` to `kubeconform` for ci chart validation.

## 0.15.25

* Update private location image version to `1.44.0`.

## 0.15.24

* Clarify the usage of `configSecret`

## 0.15.23

* Add `priorityClassName` value to specify PriorityClass for pods.

## 0.15.22

* Update private location image version to `1.43.0`.

## 0.15.21

* Update private location image version to `1.42.0`.

## 0.15.20

* Support `dnsPolicy` configuration.

## 0.15.19

* Update private location image version to `1.41.0`.

## 0.15.18

* Update private location image version to `1.40.0`.

## 0.15.17

* Update private location image version to `1.39.0`.

## 0.15.16

* Update private location image version to `1.38.0`.

## 0.15.15

* Update private location image version to `1.37.0`.

## 0.15.14

* Update private location image version to `1.36.0`.

## 0.15.13

* Update private location image version to `1.35.0`.

## 0.15.12

* Update private location image version to `1.34.1`.

## 0.15.11

* Update private location image version to `1.34.0`.

## 0.15.10

* Update private location image version to `1.33.0`.

## 0.15.9

* Fix commonLabels duplicated in Deployment.

## 0.15.8

* Update private location image version to `1.32.0`.

## 0.15.7

* Update private location image version to `1.31.1`.

## 0.15.6

* Update private location image version to `1.31.0`.

## 0.15.5

* Update private location image version to `1.29.0`.

## 0.15.4

* Support `commonLabels` for resources from Kubernetes deployment

## 0.15.3

* Support `commonlabels` configuration to be able to add common labels on all resources created by the chart.

### 0.15.2

* Update private location image version to `1.28.0`.

### 0.15.1

* Update private location image version to `1.27.0`.

### 0.15.0

* Do not default to `configFile` value for configuration to allow using `extraVolumes` to mount configuration files

### 0.14.4

* Update private location image version to `1.26.0`.

### 0.14.3

* Update private location image version to `1.25.0`.

### 0.14.2

* Add ability to template the ConfigMap/Secret name.

### 0.14.1

* Update private location image version to `1.24.0`.

### 0.14.0

* Replace deprecated liveness probe mechanism with the HTTP-based one.
* Add readiness probe using the HTTP-based mechanism.
* Add `enableStatusProbes` value to enable/disable both liveness and readiness probes. Minimal private location image version required: `1.12.0`.

### 0.13.4

* Update private location image version to `1.23.0`.

### 0.13.3

* Update private location image version to `1.22.0`.

### 0.13.2

* Update private location image version to `1.21.0`.

### 0.13.1

* Update private location image version to `1.20.0`.

### 0.13.0

* Add extra mount (`extraVolumes` and `extraVolumeMounts` ) for supporting private root CA certificates as described in <https://docs.datadoghq.com/synthetics/private_locations/configuration/#private-root-certificates>.

### 0.12.1

* Update private location image version to `1.19.0`.

### 0.12.0

* Add support for adding HostAliases to private location pods.

### 0.11.1

* Update private location image version to `1.18.1`.

### 0.11.0

* Update private location image version to `1.18.0`.

### 0.10.0

* Update private location image version to `1.17.0`.

### 0.9.1

* Nothing

### 0.9.0

* Update private location image version to `1.16.0`.

### 0.8.0

* Update private location image version to `1.14.0`.

### 0.7.0

* Update private location image version to `1.13.0`.

### 0.6.0

* Use secret instead of Config Map for `configFile`.
* Added `configSecret` to support passing the json config using a Secret.

### 0.5.0

* Update private location image version to `1.11.0`.

### 0.4.0

* Add 'envFrom' and 'env' to support configuration via environment variables

### 0.3.0

* Added `configConfigMap` to support passing the json config using a Config Map.
* Update the Synthetics Private Location version to `1.10.0`

### 0.2.0

* Use `gcr.io` instead of `Dockerhub`

### 0.1.0

* Initial version
