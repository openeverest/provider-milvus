# Milvus Provider

> [!WARNING]
> **Pre-alpha.** OpenEverest v2 and this provider are under active development. CRD schemas,
> chart values and defaults change frequently, including in breaking ways, and there is no
> supported upgrade path between versions yet. Not for production use.

<!-- TODO(sdk): remove the pre-alpha banner and the status badge at v2 GA. -->

[![Status](https://img.shields.io/badge/status-pre--alpha-orange)](https://github.com/openeverest/openeverest)
[![CI](https://github.com/openeverest/provider-milvus/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/openeverest/provider-milvus/actions/workflows/ci.yaml)
[![Release](https://img.shields.io/github/v/release/openeverest/provider-milvus)](https://github.com/openeverest/provider-milvus/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/openeverest/provider-milvus.svg)](https://pkg.go.dev/github.com/openeverest/provider-milvus)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)

Run **Milvus** on Kubernetes through [OpenEverest](https://github.com/openeverest/openeverest),
backed by the [Milvus Operator](https://github.com/zilliztech/milvus-operator).

## What this is

OpenEverest providers translate a single, technology-agnostic `Instance` custom resource into
the native custom resources of an upstream Kubernetes operator — for databases, but equally
for caches, message queues, object storage, or model-serving runtimes. This repository is the
provider for Milvus: it owns the technology-specific knowledge — topologies, versions,
parameters, backup wiring — so that users, the API server, and the UI stay technology-agnostic.

> [!IMPORTANT]
> **This provider is not standalone.** It requires an OpenEverest installation (core CRDs and
> controller) in the cluster. Installing this chart on its own does nothing.
> See [Install OpenEverest](https://openeverest.io/documentation/current/quick-install.html).

```mermaid
flowchart LR
    U([User / API / UI]) -->|creates| I["Instance<br/>core.openeverest.io"]
    I --> P["provider-milvus<br/>(this repository)"]
    P -->|reconciles into| O["Operator CR<br/>milvus.io"]
    O --> W["Upstream operator"]
    W --> R[("Workloads, Services,<br/>Secrets, PVCs")]
    P -->|status, endpoints,<br/>credentials| I
```

The provider watches `Instance` resources whose `spec.providerRef.name` is
`milvus`, and reports workload health back onto `Instance.status`. It never
manages pods directly — all lifecycle work is delegated to the operator.

## Compatibility

<!-- TODO(provider): keep this table accurate for every release. -->

| provider-milvus | OpenEverest | Operator | Kubernetes |
|---|---|---|---|
| `0.6.x` | `2.0.0-alpha.2` | `1.3.13` | `1.32` – `1.36` |
| `0.5.x` | `2.0.0-alpha.1` | `1.3.13` | `1.30` – `1.36` |
| `0.4.x` | `>= 2.0.0` | `1.3.11` | `1.30` – `1.36` |
| `0.3.x` | `>= 2.0.0` | `1.3.11` | `1.30` – `1.34` |
| `0.2.x` | `>= 2.0.0` | `1.3.9` | `1.30` – `1.34` |
| `0.1.x` | `>= 2.0.0` | `1.3.9` | `1.30` – `1.34` |

Each chart also names the OpenEverest it is built for, in the `openeverest.io/contract-version`
annotation of its `Chart.yaml`, which `make generate` writes. A Helm install on an OpenEverest
that does not serve that version fails, and a build applied any other way waits, unready, until
OpenEverest serves it; see [Installation](#installation).

## Capabilities

What you can do to a running instance through the `Instance` API. Upgrading the
provider itself is covered under [Installation](#installation).

| Capability | Status | Notes |
|---|---|---|
| Provisioning | ✅ | Standalone and cluster topologies |
| Horizontal scaling | ✅ | Per-component replica counts; CPU/memory autoscaling for proxy, data and query nodes; scale-in is held while a loaded collection needs the nodes |
| Vertical scaling (CPU / memory) | ✅ | Per-component resource limits |
| Version upgrades | ✅ | `spec.version`; the operator performs the rolling update |
| Custom configuration | ✅ | Milvus engine config via component `parameters.configuration` |
| Authentication | ✅ | A `root` credential is generated and published to the connection Secret |
| Network exposure | ✅ | ClusterIP, NodePort or LoadBalancer via the component `service` |
| Pod scheduling | ✅ | Per-component `schedulingPolicy` (affinity, tolerations, node selector, topology spread, scheduler); not applied to bundled dependencies |
| Pod customization | ✅ | Per-component `parameters.pod`: annotations, env, volumes, volume mounts, container security context, init containers |
| Monitoring | ✅ | Native metrics endpoints of every Milvus component, published in `status.monitoring.sources` for monitoring extensions (`spec.monitoring.destinations`) or your own scraper |
| Health checks | ✅ | `Ready` needs Milvus and its etcd, object storage and message stream healthy and every pod ready; `Available` stays `True` through rollouts and reduced redundancy; per-component probe tuning via `parameters.probes` |
| TLS | ✅ | gRPC and REST over TLS via `spec.parameters.tls`, with a generated certificate, your own, or one from a cert-manager issuer; no mutual TLS or TLS between Milvus components yet |

Stateful workloads additionally report:

| Capability | Status | Notes |
|---|---|---|
| Persistent storage | ✅ | Bundled object storage (MinIO) sized via `topology.parameters.dependencies.storage.persistence.size`, or external object storage via `storage.external`; Milvus components are stateless and take no `storage` |
| Storage expansion | ❌ | |
| Backups (on demand) | ✅ | `milvus-backup` BackupClass; runs the upstream [milvus-backup](https://github.com/zilliztech/milvus-backup) tool into an S3-compatible BackupStorage |
| Backups (scheduled) | ✅ | Cron schedules in `spec.backup`, run as CronJobs, with count- or time-based retention |
| Point-in-time recovery | ❌ | |
| Restore | ✅ | Into an existing instance or a new one (`spec.dataSource`); needs Milvus 2.6.12 or newer |

## Installation

The provider chart is published as an OCI artifact:

```bash
helm install provider-milvus \
  oci://ghcr.io/openeverest/charts/provider-milvus \
  --version <chart-version> \
  --namespace everest-system
```

- The Milvus operator is bundled as a chart dependency and is installed automatically.
- The chart registers an admission webhook, so an invalid `Instance` is rejected when it is
  written, with every error and its field path. So is a change a running instance cannot
  take, such as switching topology, shrinking the object storage or downgrading Milvus. Its
  serving certificate is generated by the chart and kept across upgrades; set
  `admission.certManager.enabled=true` to have cert-manager issue it, or supply one through
  `admission.certs`. If the provider is down, writes are admitted and the `Instance` reports
  the errors in its `Ready` condition. Problems with objects the `Instance` names, such as a
  missing TLS certificate Secret, never reject it: `kubectl` prints a
  warning, and the `Instance` waits with reason `InvalidReference` until they are fixed. The
  same goes for scaling query or streaming nodes below the replicas of a loaded collection.
- With Helm or Flux, the install fails, before anything is applied, when the OpenEverest in the
  cluster does not serve the OpenEverest the chart is built for, and the error names the
  OpenEverest it needs. Argo CD, and any tool that applies pre-rendered manifests, renders the
  chart without reading the cluster, so that check passes there. Whichever tool applies it, a
  new build of the provider that the installed OpenEverest does not support stays alive but
  unready until OpenEverest does, and a Warning Event on the `Provider` says why (see
  [Troubleshooting](#troubleshooting)). Under the default `RollingUpdate` strategy, the
  previous build, if any, keeps serving meanwhile.
- To install anyway, set `compatibility.acknowledge.coreVersion` to the OpenEverest version the
  cluster runs, which the error also names. The chart writes it on the `Provider`, its
  `BackupClass` and the presets as `openeverest.io/compatibility-acknowledged`, and the
  provider reads it on its `Provider` at startup, so it lets a held build start too. It holds
  on that release and on later ones that keep its contract, such as its patch releases, and
  expires with the first OpenEverest release that changes the contract, which is checked again.
- The chart sets no annotation for any tool itself: `openeverest.annotations` adds annotations
  to the `Provider`, its `BackupClass` and the presets, such as
  `argocd.argoproj.io/sync-wave: "-1"` to have Argo CD apply them before the provider's
  `Deployment` and the bundled operator.

Upgrade and uninstall:

```bash
helm upgrade provider-milvus oci://ghcr.io/openeverest/charts/provider-milvus
helm uninstall provider-milvus --namespace everest-system
```

Uninstalling the chart does **not** delete running `Instance` resources or their data.

Upgrading from `0.2.x` moves the bundled operator to 1.3.11. Milvus pods of
existing instances restart once; their bundled MinIO is left as is, while new
instances get its successor, Silo.

Upgrading to the release with the monitoring contract stops the provider from creating
PodMonitors. `topology.parameters.monitoring.prometheus` is deprecated: it is still accepted,
with a warning, but has no effect, and the upgrade deletes the `<instance>-metrics` PodMonitor
it created. To keep scraping, list a monitoring destination on the Instance or create your own
PodMonitor (see [Monitor it](#monitor-it)), then drop the parameter. Upgrade OpenEverest core
first: a provider that predates the monitoring contract drops `spec.monitoring` from the
Instances it updates.

Upgrading from `0.4.x` moves the bundled operator to 1.3.13. Only instances that
set a container `securityContext` in `parameters.pod` restart once, as the
operator now applies it to the config init container too.

## Usage

Verify that the provider registered itself:

```bash
kubectl get providers.core.openeverest.io milvus
```

Create an instance:

```yaml
apiVersion: core.openeverest.io/v1alpha1
kind: Instance
metadata:
  name: milvus-standalone
spec:
  providerRef:
    name: milvus
  topology:
    type: standalone          # optional; standalone is the default
  components:
    standalone:
      type: milvus
      replicas: 1
      resources:
        limits:
          cpu: "1"
          memory: 4Gi
```

Component names are defined by this provider — see [definition/provider.yaml](definition/provider.yaml).
`spec.version` and `spec.topology` are optional; the provider defaults apply. More
examples (including a full cluster topology) live in [examples/](examples/).

Watch it come up:

```bash
kubectl get instance milvus-standalone -w
```

### Connect

Authentication is enabled by default. On first boot the provider generates a
random password for the built-in `root` user and publishes the connection
details to the Secret referenced by `.status.connectionSecretRef` (named
`milvus-standalone-conn`):

```bash
# host, port, username, password, uri and a ready-to-use root:<password> token
kubectl get secret milvus-standalone-conn \
  -o go-template='{{range $k,$v := .data}}{{$k}}={{$v | base64decode}}{{"\n"}}{{end}}'
```

From your workstation, port-forward the service and connect with pymilvus:

```bash
kubectl port-forward svc/milvus-standalone-milvus 19530:19530
```

```python
from pymilvus import MilvusClient

client = MilvusClient(uri="http://localhost:19530", token="root:<password>")
client.create_collection("demo", dimension=8)
```

### Rotate the root password

The root password lives in the `<instance>-credentials` Secret. Change its
`password` key and the provider updates the `root` user in Milvus once the
instance is healthy, then publishes the new password to the connection Secret:

```bash
kubectl patch secret milvus-standalone-credentials --type merge \
  -p '{"stringData":{"password":"<new-password>"}}'
```

Leave `appliedPassword` alone: it is the password Milvus currently accepts, and
the provider needs it to authenticate the change. Until the rotation lands,
the connection Secret keeps the old, working password.

### Expose it outside the cluster

Set the service type on the client-facing component (`standalone` for standalone,
`proxy` for cluster). The connection details then report the external address
automatically:

```yaml
spec:
  components:
    standalone:
      type: milvus
      service:
        serviceType: LoadBalancer   # or NodePort
```

- **ClusterIP** (default) — reachable only inside the cluster.
- **LoadBalancer** — the connection host is the load balancer address once assigned.
- **NodePort** — the connection host is a node address paired with the assigned node port.

### Encrypt client connections with TLS

Turn TLS on with the instance-wide `tls` parameter. Milvus then serves the gRPC
API (port 19530) and the REST API (moved to port 8443: Milvus cannot share a
TLS port between them) over TLS only:

```yaml
spec:
  parameters:
    tls:
      mode: requireTLS                 # disabled (default) | requireTLS
      # Pick one certificate source, or neither to have one generated:
      certificateSecretName: my-tls    # tls.crt, tls.key and ca.crt
      issuer:                          # cert-manager
        name: corp-ca
        kind: ClusterIssuer            # Issuer (default) | ClusterIssuer, or an external kind
        group: cert-manager.io         # default; an external issuer's group, e.g. awspca.cert-manager.io
      additionalNames:                 # extra DNS names for generated and issued certificates
        - milvus.example.com
```

- **Certificates** are, in order of precedence:
  1. your Secret, `certificateSecretName`. Its subject alternative names must cover
     the names clients use, and `<instance>-milvus.<namespace>.svc`, which the provider
     and backup Jobs connect to. Leave out `ca.crt` when a public CA signed it;
  2. a cert-manager `issuer`: the provider requests a `Certificate` for the instance's
     names, written to `<instance>-tls-issued`;
  3. otherwise a certificate from a CA the provider creates for the instance
     (`<instance>-tls-ca`, valid for 10 years), written to `<instance>-tls`. It is valid
     for a year and re-issued 30 days before it expires, under the same CA.

  Issued certificates cover `localhost`, the instance's Service in every form
  (`<instance>-milvus`, `.<namespace>`, `.svc`, `.svc.cluster.local`), the published
  host of a LoadBalancer or NodePort service, and `additionalNames`.
- **`additionalNames`** are DNS names only (`*.` wildcards allowed), not IP addresses,
  and cannot be combined with `certificateSecretName`, whose certificate carries its own
  names. The UI does not show them yet; set them in the Instance YAML.
- **`issuer.group`** selects an external cert-manager issuer (AWS Private CA, Google CAS,
  …); it goes into the `Certificate`'s `issuerRef.group`. `kind` must be `Issuer` or
  `ClusterIssuer` only for the default `cert-manager.io` group.
- **Changes roll out by themselves.** Milvus reads its certificate only at startup, so a
  new certificate (a renewal, a different source, a new published host) restarts the
  standalone pod or the proxies; so does turning TLS on or off. Changing
  `additionalNames` on a running instance is held as a `RollingRestart` maintenance
  action (`tls-names-<hash>`) until you approve it in `spec.maintenance.approved` (or
  allow it with `autoApproveUpTo: RollingRestart`); until then the certificate keeps its
  current names.
- **Clients** verify the instance and authenticate with their password, without a client
  certificate. The connection Secret's `uri` turns to `https://`, and `ca.crt` carries
  the CA (omitted for a public CA):

  ```python
  client = MilvusClient(uri="https://<host>:19530", token="root:<password>",
                        server_pem_path="ca.crt")
  ```

  Issued certificates cover `localhost`, so a port-forward works as is; with your own
  certificate, pass `server_name=` one of its names.
- The provider's own calls (root password rotation, the scale-in check) and the
  `milvus-backup` Jobs switch to TLS with the instance.

#### Bring your own CA

Have cert-manager sign the instance's certificate with your company CA, and connect to
an external name with full verification:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: company-ca
spec:
  ca:
    secretName: company-ca   # tls.crt and tls.key of your CA, in the cert-manager namespace
```

Then point the instance at it ([examples/instance-tls-issuer.yaml](examples/instance-tls-issuer.yaml)):

```yaml
spec:
  parameters:
    tls:
      mode: requireTLS
      issuer:
        name: company-ca
        kind: ClusterIssuer
      additionalNames:
        - milvus.company.com
```

Point `milvus.company.com` at the instance (for example a LoadBalancer service), and
clients that trust the company CA verify it without extra configuration.

#### Migrating from earlier versions

- `additionalNames` no longer accept IP addresses. An Instance that lists one is
  rejected on its next update: remove the IPs (a names change, so it needs maintenance
  approval) and connect through a DNS name instead.
- `issuer.group` is new and defaults to `cert-manager.io`, so existing Instances keep
  their certificates.

Not supported yet ([#88](https://github.com/openeverest/provider-milvus/issues/88)): mutual TLS (client certificates; `milvus-backup` cannot present one
to the REST API) and TLS between Milvus components or to the bundled etcd and object
storage.

### Customize component pods

`parameters.pod` adds pod-level settings to one component, e.g. to attach an
SR-IOV/RDMA secondary network to the query nodes:

```yaml
spec:
  components:
    queryNode:
      type: milvus
      resources:
        limits:
          nvidia.com/gpu: "1"
          rdma/hca: "1"
      parameters:
        pod:
          annotations:
            k8s.v1.cni.cncf.io/networks: sriov-rdma
          securityContext:
            capabilities:
              add: ["IPC_LOCK"]
```

`volumes`, `securityContext` and `initContainers` take Kubernetes objects and
are validated when the instance is reconciled.

### Split a component across node pools

`parameters.groups` runs `proxy`, `dataNode`, `queryNode` or `streamingNode` as
several independently placed workloads, e.g. query nodes on two GPU models.
Groups inherit the component's image, resources and pod settings; the
component's `replicas`, when set, must equal the groups' total:

```yaml
spec:
  components:
    queryNode:
      type: milvus
      replicas: 6
      parameters:
        groups:
          - name: l40s
            replicas: 4
            nodeSelector:
              nvidia.com/gpu.product: NVIDIA-L40S
          - name: h200
            replicas: 2
            nodeSelector:
              nvidia.com/gpu.product: NVIDIA-H200
```

### Scale and autoscale

Change a component's `replicas` to scale it; the standalone topology always
runs one replica. `parameters.autoscaling` on `proxy`, `dataNode` or
`queryNode` adds a HorizontalPodAutoscaler that keeps at least `replicas` pods
and adds up to `maxReplicas` under load. Targets are percentages of the
component's resource requests (its limits when no requests are set), so the
component needs CPU or memory resources; without a target it aims at 80% CPU.
Autoscaling cannot be combined with `groups`, and the Kubernetes metrics API
(metrics-server) must be available.

```yaml
spec:
  components:
    queryNode:
      type: milvus
      replicas: 2
      resources:
        limits:
          cpu: "2"
          memory: 8Gi
      parameters:
        autoscaling:
          maxReplicas: 6
          targetCPUUtilization: 70
```

Every replica of a loaded collection needs a query node and a streaming node
of its own. Lowering `queryNode` or `streamingNode` replicas (or the
autoscaling minimum) below the replica count of a loaded collection is held:
the Instance waits with reason `InvalidReference`, naming the collection, and
the change goes through once you release the collection, or reload it with
fewer replicas, or put the replicas back.

### Bring your own etcd and object storage

To keep Milvus data outside the cluster, point Milvus at existing services
directly. With
`useIAM` the pods authenticate through the ServiceAccount's cloud identity
(e.g. EKS IRSA); otherwise `credentialsSecret` names a Secret with the keys
`accesskey` and `secretkey`. `rootPath` lets several instances share one etcd
or bucket. The object store (bundled or external, endpoint and bucket) and
`rootPath` cannot be changed after creation:

```yaml
spec:
  topology:
    type: cluster
    parameters:
      dependencies:
        etcd:
          external: true
          endpoints: ["etcd-0.etcd:2379", "etcd-1.etcd:2379", "etcd-2.etcd:2379"]
          rootPath: vectors-prod
        storage:
          external: true
          type: S3
          endpoint: s3.us-east-1.amazonaws.com:443
          useSSL: true
          bucket: vectors
          region: us-east-1
          cloudProvider: aws
          useIAM: true
          serviceAccountName: milvus-s3
```

### Monitor it

Every Milvus component serves Prometheus metrics itself, on its `metrics`
port (9091) at `/metrics`. Once Milvus is up, the provider lists these
endpoints in the Instance's `status.monitoring.sources.metrics`, one per
component, with the pod selector, port, path and scheme to scrape:

```bash
kubectl get instance <name> -o jsonpath='{.status.monitoring.sources.metrics}'
```

They are always on: listing a destination, or setting
`spec.monitoring.sources.metrics.policy`, restarts nothing. The bundled etcd,
MinIO and Pulsar are not listed.

**Send metrics with a monitoring extension.** Install an extension such as
[monitoring-prometheus](https://github.com/openeverest/monitoring-prometheus),
create a destination of its class in the Instance's namespace, and list it on
the Instance. The extension creates the scrape objects (for Prometheus, a
`PodMonitor`) and the Instance reports the destination's readiness under
`status.monitoring.destinations`:

```yaml
apiVersion: monitoring.openeverest.io/v1alpha1
kind: MonitoringDestination
metadata:
  name: prometheus
spec:
  classRef:
    name: prometheus
  authentication:
    mode: Anonymous
  parameters:
    interval: 30s
    podMonitorLabels:
      release: kube-prometheus-stack
---
apiVersion: core.openeverest.io/v1alpha1
kind: Instance
metadata:
  name: my-milvus
spec:
  # ...
  monitoring:
    destinations:
      - name: prometheus
        destinationRef:
          name: prometheus
```

Removing the entry removes what the extension created for it.

**Scrape them yourself.** A collector OpenEverest does not configure (your own
`PodMonitor`, Grafana Alloy, a Datadog agent) can scrape the published
endpoints directly, without a destination. For the Prometheus Operator:

```yaml
apiVersion: monitoring.coreos.com/v1
kind: PodMonitor
metadata:
  name: my-milvus
spec:
  selector:
    matchLabels:
      core.openeverest.io/instance: my-milvus
  podTargetLabels:
    - core.openeverest.io/component
  podMetricsEndpoints:
    - port: metrics
      path: /metrics
```

### Check health

The provider reports what it observes about Milvus; OpenEverest turns that into
the `Instance`'s conditions, the same way for every provider. `status.phase` is
only `Pending` (never served clients), `Provisioned` or `Terminating`: gate on
the conditions instead, e.g. `kubectl wait --for=condition=Ready instance/<name>`.

| Fact | How this provider determines it |
|---|---|
| **Converged** (`Ready`) | The operator reports Milvus `Healthy` for the latest spec (read past the cache), no rollout is pending, the checks on etcd, object storage and the message stream pass, every Milvus component and bundled dependency (etcd, MinIO, Pulsar) has all its pods ready, the client endpoint is resolved and no restore runs. Until then the `Ready` message says what is waited for, e.g. `serving with reduced redundancy: etcd 2/3 ready, queryNode 1/2 ready`. |
| **Available** | `True` while Milvus is `Healthy` with a resolved endpoint and every workload has a ready pod, including during a rollout or a restore. `False` with `ComponentsNotReady` (a workload has no ready pod), `EndpointPending` (no load balancer or NodePort address yet) or `Stopped`; `Unknown` with `DependencyNotReady` when an operator check on a dependency fails. |
| **Problems** | `StoppedOutsideOpenEverest`: the operator reports the Milvus CR stopped, which an `Instance` cannot ask for. |
| **Operations** | `Upgrading` (`UpgradingVersion`) while the operator rolls out a new Milvus image; `Restoring` (`RestoringBackup`) while a `Restore` into the instance runs. OpenEverest reports the seeding of a new instance from `spec.dataSource` itself. |
| **Connection details** | Published once clients can connect, and kept current while a change rolls out or a restore runs; not before the seeding of a new instance has finished. |
| **Desired pods** per component | `replicas` (default 1), or the sum of the component's `groups`; left out for an autoscaled component. |

The operator records the image it runs only once every component is ready and
updated, so `Upgrading` covers the instance-wide version; a version pinned on
one component rolls out as a plain change.

Per-component pod counts are in `status.components`.

Milvus containers get the operator's startup, liveness and readiness probes on
the health port. Tune their timing per component with `parameters.probes`,
e.g. to give query nodes loading large collections more than the default
3 minutes to start. Unset fields keep the defaults; changing probes rolls the
component's pods.

```yaml
spec:
  components:
    queryNode:
      parameters:
        probes:
          startup:
            failureThreshold: 60   # 60 x 10s = 10 minutes
          readiness:
            periodSeconds: 10
```

### Back up and restore

Backups use the `milvus-backup` BackupClass. For each Backup, Restore or
deletion the provider runs the upstream milvus-backup CLI as a Job in the
instance's namespace (`<backup>-mb`, `<restore>-mr`, `<backup>-md`); its log is
the place to look when one fails. Backups copy the collections' data and index
definitions into the BackupStorage's bucket under the instance's backup path,
`<prefix>/backups/<namespace>/<instance>/<instance-uid>/<storage>`, and
restores rebuild the indexes.

```yaml
apiVersion: backup.openeverest.io/v1alpha1
kind: Backup
metadata:
  name: before-reindex
spec:
  origin:
    type: Instance
    instanceRef:
      name: my-milvus
  classRef:
    name: milvus-backup
  storageRef:
    name: my-s3            # an s3 BackupStorage in the same namespace
  parameters:
    collections: "default.docs"   # optional; empty backs up every collection
---
apiVersion: backup.openeverest.io/v1alpha1
kind: Restore
metadata:
  name: undo-reindex
spec:
  instanceRef:
    name: my-milvus
  dataSource:
    type: Backup
    backup:
      backupRef:
        name: before-reindex
```

- A restore replaces each collection in the backup with its backed-up contents.
  Collections that are not in the backup are left alone. Set
  `parameters.collectionSuffix` to restore next to the existing collections
  instead.
- Restores need Milvus 2.6.12 or newer: older 2.6 releases corrupt the
  restored data (milvus-io/milvus#48114). Backups work on every version.
- A new instance can start from a backup with `spec.dataSource`; it must list
  the backup's storage in `spec.backup.storages`. The instance stays
  `Restoring` until the data is in.
- Writes during a backup are not frozen: each collection is consistent with
  itself, but not with the others.
- Only one backup, restore or deletion runs per instance at a time; the others
  wait in `Pending`.
- A restore from another instance's backup needs that instance to still
  exist: its UID is part of the backup path.
- milvus-backup verifies TLS against the system trust store only, so
  BackupStorages that set `tls.insecureSkipVerify` or `tls.ca` are rejected.

#### Scheduled backups

Schedules live on the instance. Each enabled schedule becomes a CronJob
(`<instance>-<schedule>`), and every run shows up as a Backup named after its
Job, with `spec.scheduleName` set:

```yaml
spec:
  backup:
    enabled: true
    classRef:
      name: milvus-backup
    storages:
      - storageRef:
          name: my-s3
        schedules:
          - name: nightly
            enabled: true
            cron: "0 3 * * *"       # standard 5-field cron, in UTC
            retention:
              type: count          # or type: time with duration: 7d / 2w / 1m
              count: 7
            parameters:
              collections: "default.*"
```

- Retention deletes the oldest successful runs of each schedule, together
  with their data unless the Backup's `deletionPolicy` is `Retain`. Only the
  newest 3 failed runs per schedule are kept. Backups taken on demand, and
  runs of a schedule that was removed, are never deleted by retention.
- Disabling or removing a schedule deletes its CronJob; its Backups stay.
- Schedules are suspended while the instance is being restored or seeded.
  A run that would have started then is skipped, not delayed.
- Runs that overlap are skipped. Scheduled runs do not wait for on-demand
  backups, restores or deletions of the same instance; on-demand ones do wait
  for scheduled runs.

## Topologies

<!-- TODO(sdk): these blocks are hand-maintained until `provider-sdk generate` fills them
     from definition/. Until then, update them whenever definition/ changes. -->

<!-- BEGIN GENERATED: topologies -->
| Topology | Default | Description |
|---|---|---|
| `standalone` | ✅ | Single-process Milvus; smallest footprint, ideal for experimentation |
| `cluster` | | Independently scalable components; Woodpecker (default) or Pulsar as the message stream |
<!-- END GENERATED: topologies -->

## Versions

<!-- BEGIN GENERATED: versions -->
| Version bundle | Default |  |
|---|---|---|
| `2.6.27` | ✅ | |
| `2.6.27-gpu` | | GPU build of every component |
| `2.6.25` | | |
| `2.6.25-gpu` | | GPU build of every component |
| `2.6.15` | | |
| `2.6.15-gpu` | | GPU build of every component |
| `2.6.11` | | |
| `2.6.10` | | |
<!-- END GENERATED: versions -->

Source of truth: [definition/versions.yaml](definition/versions.yaml).

GPU bundles only switch images; request GPUs per component with
`resources.limits["nvidia.com/gpu"]` and place the pods with `schedulingPolicy`.
`spec.components.<name>.image` overrides a single component's image (e.g. a
registry mirror). Components sharing one image are upgraded one at a time in
the operator's dependency order (`imageUpdateMode: rollingUpgrade`); components
on different images are updated all at once (`all`), because the ordered
upgrade can only finish once every component runs the same image. The Instance
reports `Updating`, with the operator's progress, until the rollout completes.

Versions only move forward. Milvus migrates its metadata when it upgrades, so
a version older than the one deployed — for the bundle or for a single pinned
component — is rejected, and so is reverting an upgrade that has already started.

Any newer bundle can be applied directly; all bundles are Milvus 2.6 patch
releases. The Milvus operator ships inside the provider chart, so upgrading the
chart upgrades the operator as well.

## Configuration

- **Chart values:** [charts/provider-milvus/values.yaml](charts/provider-milvus/values.yaml)
- **Instance parameters:** per-component and per-topology `parameters` schemas, defined under
  [definition/](definition/) and published on the `Provider` resource
  (`kubectl get provider milvus -o yaml`). The API server and the UI validate
  user input against these schemas.

Worth knowing:

- **Object storage size** — `topology.parameters.dependencies.storage.persistence.size`
  sizes the bundled MinIO and can only grow. The Milvus components keep their
  data in the object storage and take no storage of their own.
- **Storage class** — `topology.parameters.dependencies.storageClassName` sets the
  StorageClass of every bundled dependency volume (etcd, MinIO, and Pulsar in
  cluster mode). Empty uses the cluster default. It is fixed at creation.
- **Message stream** — cluster instances keep their write-ahead log in the object
  storage (Woodpecker) unless `dependencies.messageStreamType` is `pulsar`. It is
  fixed at creation, like the topology and the etcd and storage `rootPath`.
- **Engine configuration** — `parameters.configuration` on a component takes Milvus
  YAML (e.g. `log.level`), merged into the Milvus configuration.
- **Coordinator HA** — more than one `mixCoord` replica runs active-standby.
- **Sizing** — a Milvus component needs a limit of at least 100m CPU and 512Mi
  memory, and a dependency volume at least 1Gi; a request above its limit is
  rejected. The UI takes CPU in cores, fractions included (`1.5`), and memory and
  volume sizes in Gi, and writes them as quantity strings; a value it did not
  change keeps its stored form (for example `3584Mi`). It refuses to shrink a
  volume.

### Presets

The chart installs a cluster-wide `ClusterInstancePreset` per topology, which the
UI offers when you create an Instance; an Instance created from one carries the
`openeverest.io/cluster-instance-preset` annotation. Both are on the default
version bundle with the UI's default sizing:

| Preset | Topology | Milvus | Dependencies |
|---|---|---|---|
| `milvus-standalone` | `standalone` | 1 CPU, 4Gi | etcd and MinIO: 1 replica, 100m CPU, 256Mi, 10Gi each |
| `milvus-cluster` | `cluster` | proxy, mixCoord and streaming node 1 CPU, 2Gi; data and query node 1 CPU, 4Gi; one replica each | Woodpecker; etcd: 3 replicas, MinIO: 1 replica, each 100m CPU, 256Mi, 10Gi |

Change them under `presets` in the chart values: set `enabled: false` on one to
drop it, or replace the list with your own. Each entry has a `name` (prefixed
with `provider.shortName`) and the Instance `spec` it fills in; the chart sets
`providerRef`. Presets are cluster-scoped, so their spec must not name a
namespaced object such as a Secret or a BackupStorage. Namespaced
`InstancePreset`s are yours to create; the chart ships none.

## Development

Requires Go (see [go.mod](go.mod)), Docker, Helm, kubectl, and a Kubernetes cluster you can
reach. [dev/README.md](dev/README.md) covers the environment end to end: the recommended
local k3d setup, running against a cluster you already have, and every `dev/.env` setting.

```bash
make dev-up             # local cluster + Tilt dev environment (see dev/README.md)
make generate           # RBAC, provider spec, Helm chart sync, OpenEverest stamp
make run                # run the provider locally against the cluster
make test-unit
make test-integration   # chainsaw suites under test/integration/
make dev-down
```

`make help` lists every target. `make verify` fails when generated files are stale or the chart
is not stamped with the OpenEverest the provider is built against — run `make generate` and
commit the result.

The provider contract (`Validate` / `Sync` / `Status` / `Cleanup`), RBAC markers, watches,
code generation, and the backup/restore interfaces are documented once for all providers in
[PROVIDER_DEVELOPMENT.md](https://github.com/openeverest/provider-sdk/blob/main/PROVIDER_DEVELOPMENT.md).

### Layout

| Path | Purpose |
|---|---|
| `cmd/provider/` | Entry point |
| `internal/provider/` | `ProviderInterface` implementation, backup interfaces, RBAC markers |
| `internal/common/` | Component name constants |
| `definition/` | Provider identity, component types, versions, topologies, backup classes |
| `charts/provider-milvus/` | Helm chart (`generated/`, the `Chart.yaml` stamp, `templates/_openeverest_contract.tpl` and `templates/openeverest-compat-check.yaml` are produced by `make generate`) |
| `config/rbac/role.yaml` | Generated `ClusterRole` — do not edit |
| `test/integration/` | Chainsaw suites (see its `README.md`) |
| `test/vars.sh` | Pinned operator and workload versions used by tests |
| `examples/` | Example `Instance` resources |
| `dev/` | Tilt dev environment, `.env` configuration, k3d cluster config |
| `.github/workflows/` | CI: lint, build, unit and integration tests, release |

### Testing

- **Unit tests** — `make test-unit`.
- **Integration tests** — chainsaw suites under `test/integration/`, run with the operator
  scaled to 0. The `core/` suite covers create, authentication, admission, dependency health,
  exposure, scheduling and delete; `scaling/` covers scale-out and autoscaling;
  `presets/` covers the ClusterInstancePresets the chart ships;
  `monitoring/` covers the published metrics endpoints, a destination's binding and the
  removal of the legacy PodMonitor;
  `features/` covers engine configuration, pod customization, deployment groups, probes,
  upgrade and downgrade rejection, external dependencies, Pulsar, a storage
  location and TLS (generated, user and cert-manager certificates).
  See [test/integration/README.md](test/integration/README.md).
- **Live end-to-end tests** — `make test-e2e-live` runs real standalone and cluster instances
  on the current cluster with the real operator: smoke test (pymilvus), backup and restore,
  upgrade with data, rejected downgrade, scaling, autoscaling, and clean deletion.
- **Live TLS tests** — `make test-e2e-tls` serves real instances over TLS: clients over
  gRPC and REST, plain text rejected, root password rotation, backup and restore, the
  user's certificate and its renewal, TLS turned off, and a cluster whose certificate a
  cert-manager issuer signs (when cert-manager is installed).
- **Conformance tests** — part of `make test-unit`. The OpenEverest conformance harness checks
  that every UI field and every `supportedFields` declaration changes what the provider
  applies; the version matrix checks every shipped version bundle validates, deploys a single
  image per instance, and upgrades (never downgrades) to every other bundle.
- **Live version matrix** — `make test-e2e-versions` creates a standalone instance at every
  version bundle the installed Provider offers, writes data, upgrades it to the newest bundle
  of the same build and verifies the data.
- **CI** — `.github/workflows/ci.yaml` runs lint, build, unit tests, generated-file
  verification, Helm lint, and each integration suite on every pull request.
  `.github/workflows/e2e.yaml` runs the live end-to-end tests, the live TLS tests and the
  live version matrix on k3d (about 30 minutes each, in parallel) nightly, on demand, and
  on pull requests labelled `e2e`.

### Releasing

The release is committed before it is tagged. Run `make bump VERSION=X.Y.Z`, which sets
`version` and `appVersion` in `Chart.yaml` and regenerates the files stamped with it, add a
row for the series to the [compatibility table](#compatibility) if it is new, and merge the
result through a pull request. Then tag `vX.Y.Z` on that commit. A pre-release, such as
`X.Y.Z-rc1`, needs its own bump commit. Pushing the tag builds the image and publishes the
chart and the GitHub release; both workflows first run
`go tool provider-sdk verify --release --version X.Y.Z` and stop when the tagged commit is
not stamped with that release or is built against an unreleased OpenEverest.

## Troubleshooting

```bash
kubectl logs -n everest-system deploy/provider-milvus -f
```

| Symptom | Where to look |
|---|---|
| `Instance` stuck in `Creating`, or `Stalled` | `kubectl describe instance <name>` conditions, then the provider logs |
| No `Provider` resource in the cluster | Is the chart installed? Check the provider deployment logs |
| `Instance` ignored entirely | `spec.providerRef.name` must be `milvus` |
| New provider pod running but never `Ready` | It waits until the installed OpenEverest supports this build: the Warning Event in `kubectl describe provider milvus` says why |
| Operator resource created but no pods | Inspect the operator's custom resource status — the failure is upstream |
| A spec change has no effect | The provider held it; the `Ready` condition of the `Instance` gives the reason and the field |
| Restore refused | Restores need Milvus 2.6.12 or newer on the target instance |
| `Ready` is `False` with `a Milvus dependency is not ready` | etcd, object storage or the message stream is unreachable; the message carries the operator's check result |
| `Available` is `False` with `ComponentsNotReady` | A Milvus component or bundled dependency has no ready pod; `kubectl get pods` in the instance namespace |
| `Ready` is `False` with `serving with reduced redundancy` | Clients still connect, but some pods are not ready; the message lists each workload as ready/desired, e.g. `etcd 2/3 ready` |
| Volumes left behind after delete | The bundled etcd, MinIO and Pulsar PVCs are deleted with the instance; a StorageClass with `reclaimPolicy: Retain` keeps the underlying volumes. Pick a `Delete` class with `dependencies.storageClassName` when the cluster default retains |

## Contributing

Issues and pull requests are welcome. See
[PROVIDER_DEVELOPMENT.md](https://github.com/openeverest/provider-sdk/blob/main/PROVIDER_DEVELOPMENT.md)
and the [OpenEverest Code of Conduct](https://github.com/openeverest/openeverest/blob/main/CODE_OF_CONDUCT.md).

## Security

Report vulnerabilities per the
[OpenEverest security policy](https://github.com/openeverest/openeverest/blob/main/SECURITY.md).
Please do not open public issues for security reports.

## License

Apache License 2.0 — see [LICENSE](LICENSE) for details.
