# KOSMIC Forge — draft_v_1.md

Tagline: Kubernetes-native, full-spectrum Linux image factory with policy-gated promotion and first-class supply-chain provenance. Scanning and compliance are delegated to PRISM Inspector via digest contracts.

---

## 0) Purpose & Scope

KOSMIC Forge builds OS/application images across formats (OCI, bootc, RAW, QCOW2, VMDK/OVA, cloud images), attaches provenance, and promotes artifacts through environments driven by policy. It integrates with PRISM Inspector (separate repo) by image digest, consuming only verdicts and pointers to referrers/attestations.

Non-goals: Implementing vuln/SBOM scanners, long-term artifact archival beyond registries/buckets, UI for scan triage (that’s PRISM).

---

## 1) SLOs / SLIs (v1)

• Build throughput SLO: p95 end-to-end build ≤ 15 min for OCI/bootc; ≤ 30 min for VM images.  
  SLIs: build_duration_seconds histogram per format; queue_wait_seconds.

• Promotion decision latency SLO: p95 ≤ 60s after PRISM verdict is available.  
  SLIs: time from ScanCompleted event to PromotionApplied.

• Controller availability SLO: uptime ≥ 99.9% monthly.  
  SLIs: readiness success ratio; reconcile error rate; API 5xx rate.

• CVE budget SLO at gate: Critical = 0; High = 0 unless waiver exists; time-bounded waivers.

---

## 2) Architecture Overview

Planes and components:
• Control Plane: KOSMIC Controller (Go), CRDs (SystemImage, BuilderPlugin, PromotionPolicy, ScannerRef), admission webhooks.
• Execution Plane: Build workers (Tekton/Argo/KOSMIC Runner), format adapters (debos, osbuild, virt-customize, bootc, packer-aws).
• Supply Chain Plane: SBOM and provenance, cosign signing/attestation, OCI push, policy gates.  
• Integration Plane: PRISM Inspector API (OpenAPI), CloudEvents bus (NATS/Kafka) for async scans/verdicts.
• Observation Plane: metrics, logs, OTel traces; dashboards; SLO alerts.

Mermaid:
~~~mermaid
flowchart LR
  G[Git/Trigger] --> C[Controller]
  C --> W[Build Adapter(s)]
  W --> R[(Registry)]
  R -->|digest| P[PRISM]
  P -->|attest+referrers| R
  P -->|ScanCompleted| C
  C -->|policy gate| T[Promotion (retag / index)]
~~~

2.1 High‑Level Architecture
```
+---------------------------+          +--------------------------+
|     Developer / CI/CD     |  apply   |   KOSMIC Controller      |
|  (GHA/Jenkins/Tekton)     +--------->+  (Go Operator on K8s)    |
+---------------------------+          | - CRDs compile chains    |
                                       | - Schedules Pipelines    |
                                       +-----------+--------------+
                                                   |
                                         Tekton/Argo Pipelines
                                                   |
            +-------------------+------------------+-------------------+
            |                   |                  |                   |
       +----v----+         +----v----+        +----v----+         +----v----+
       | Builder |         | Builder |        | Builder |         |  Scans   |
       |  A      |  ...    |  B      |  ...   |  C      |  ...    |  (PRISM) |
       +----+----+         +----+----+        +----+----+         +----+----+
            |                    |                 |                    |
            +--------- artifacts (QCOW2/ISO/OCI/AMI/VMDK/...) ----------+
                                     |
                        +------------v-------------+
                        |  Publication & Promotion |
                        |  (OCI, S3, Cloud Regis.) |
                        +------------+-------------+
                                     |
                           +---------v---------+
                           |   Dashboard UI    |
                           | (Laravel/Tailwind)|
                           +-------------------+
```

2.1.1
```
            +--------- artifacts (QCOW2/ISO/OCI/AMI/VMDK/...) ----------+
                                     |
                        +------------v-------------+
                        |      Tests (Boot/CIS)    |
                        +------------+-------------+
                                     |
                        +------------v-------------+
                        | Publication & Promotion  |
                        | (OCI, S3, Cloud Regis.)  |
                        |  + cosign sign/attest    |
                        +------------+-------------+
```

2.2 Execution Modes, Scheduling & Caching

• Controller compiles chains into Jobs/Tekton DAGs, injecting secrets and setting nodeAffinity/tolerations (e.g., `node.kubernetes.io/kvm=true`) when KVM is required.
• Optional KubeVirt pool: for boot-smoke tests or VM-heavy builders, schedule onto nodes labeled `workload.kubevirt.io/allowed=true`.

• Workers
  – KVM path: privileged pods with `/dev/kvm` (nested virt where supported) for installers that need hardware accel (anaconda/livemedia-creator, ostree assembly, some KIWI targets).
  – No-KVM path: container-only tools (osbuild, Debos, Buildah/BuildKit) with TCG fallback where supported.

• Shared caches (PVC/RWX): dnf/apt caches, BuildKit/Buildah cache volumes, Yocto sstate, ccache/sccache.
   – Document StorageClass for RWX (e.g., NFS/Rook-Ceph) and max cache size/TTL policies.

• Reproducibility knobs: pinned/snapshotted mirrors, lockfiles, image digests (not tags), content-hash inputs, normalized env (TZ=UTC, LANG=C, umask), `SOURCE_DATE_EPOCH`; opt-in hermetic builds via BuildStream/Bazel-style isolation.

**Security & Tenancy**
• Secrets: mounted as tmpfs with least-privilege ServiceAccounts; redact in logs; support SOPS/Vault.
• NetworkPolicy: isolate build pods and scanners from lateral movement; only egress to mirrors/registries.
• Pod Security (baseline/restricted): disallow extra caps; KVM pods run only on tainted nodes.
• Multi-tenant: namespace-scoped CRDs + RBAC; per-tenant caches (optional) to avoid cross-pollination.

2.3 Interfaces & Buses
• CRDs: SystemImage, BuilderPlugin, PromotionPolicy, ScannerRef (K8s API).
• Eventing: CloudEvents over NATS/Kafka (`build.completed.v1`, `test.completed.v1`, `scan.completed.v1`, `promotion.applied.v1`).
• PRISM Inspector API: OpenAPI endpoint for on-demand scans or policy queries.
• Webhooks: optional outbound webhooks for external CI/CD or ticketing.

2.4 Bootstrapping & Cross-Compilation
• Stage-1/Stage-2: support “seed” builds with minimal trusted toolchains, then rebuild toolchains/images from source for trust-bootstrapping.
• Cross toolchains: manage triples (e.g., aarch64-linux-gnu) and SDK exports; cache sysroot/toolchain images per triple.
• Rebuild proofs: optional “rebuild from source” gate that re-executes the pipeline from stage-1 inputs and compares digests.

2.5 Onboarding & Sustainability
• Quickstart: “kind up”, apply CRDs, run sample SystemImage; 10-minute success path.
• Contrib: CONTRIBUTING.md, governance (maintainers, release cadence), mentorship issues, Code of Conduct.
• Docs: architecture deep-dive, adapter author guide, policy examples; automate doc tests in CI.

---

## 3) CRDs (v1alpha1 with path to v1beta1)

3.1 SystemImage
~~~yaml
apiVersion: forge.kosmic.dev/v1alpha1
kind: SystemImage
metadata:
  name: webapp-ubuntu
spec:
  source:
    git: { repo: https://git.example/acme/webapp, ref: main, path: images/webapp }
  format: [oci, bootc, qcow2]
  builder:
    pluginRef: debos-ubuntu-22
    params: { variant: minimal, kernel: generic }
  outputs:
    registry: ghcr.io/acme/webapp
    tags: [ "sha-{{ .GitSHA }}", "build-{{ .BuildID }}" ]
  provenance:
    sign: true
    sbom: [spdx-json]
  scan:
    mode: async
    scannerRef: default-prism
    policyId: baseline-restricted
    timeoutSeconds: 1800
  promotion:
    policyRef: prod-gate
status:
  observedDigest: sha256:deadbeef...
  conditions:
  - type: BuildReady
    status: "False"
    reason: Building

distro: { family: rocky|debian|ubuntu|..., release: "X.Y", arch: [amd64, arm64] }
sources:
  repos: [baseos, appstream, epel]        # distro-appropriate repos
  mirrors: { mode: pinned, snapshot: 2025-09-01 }  # snapshot for reproducibility
chain:
  - uses: osbuild.composer
    with: { blueprint: blueprints/minimal.toml }
  - uses: virt.customize
    with: { scripts: [hardening.sh], sshd: disabled }
  - uses: packer.aws
    with: { template: packer/aws.json, regions: [us-west-2] }
  - uses: bootc.package
artifacts:
  - { format: qcow2 }
  - { format: iso }
  - { format: ami }
  - { format: oci }
kvmPolicy: auto  # require|avoid|auto
tests: [boot-smoke, cis-scan]
publish:
  oci: { registry: ghcr.io/acme }
  s3:  { bucket: kosmic-artifacts }

toolchain:
  triple: aarch64-linux-gnu
  sdkRef: kosmic://toolchains/gcc-14-aarch64
  bootstrap: { stage: 2, seedImage: ghcr.io/acme/seeds/gcc-14:sha256-... }

~~~

3.2 BuilderPlugin
• Declares adapter container image, required params, capability matrix (oci, vm, bootc), resource class (e.g., kvm-node), default timeouts, and security posture.

3.2.1 BuilderPlugin (example)
```yaml
apiVersion: forge.kosmic.dev/v1alpha1
kind: BuilderPlugin
metadata: { name: osbuild-composer }
spec:
  image: ghcr.io/kosmic/plugins/osbuild-composer:stable
  capabilities: { oci: false, vm: true, bootc: false }
  needs:
    kvm: true
    privileged: true
  paramsSchema:  # JSONSchema subset
    type: object
    properties:
      blueprint: { type: string }
  outputs:
    - name: qcow2
      mediaType: application/x-qcow2
  cacheHints:
    keys: [ "dnf:baseos", "dnf:appstream" ]
  timeouts: { defaultSeconds: 7200 }

### 3.4.1 ScannerRef (example)
apiVersion: forge.kosmic.dev/v1alpha1
kind: ScannerRef
metadata: { name: default-prism }
spec:
  endpoint: https://prism.example/api
  auth:
    mode: keyless   # keyless|token
    tokenSecretRef: { name: prism-token, key: token }
  defaultPolicyBundle: baseline-restricted
  timeoutSeconds: 1800
```

3.2.2 Patch Coordination (new CRD)
```yaml
apiVersion: forge.kosmic.dev/v1alpha1
kind: PatchQueue
metadata: { name: webapp-patches }
spec:
  upstreamRef: https://git.example/acme/webapp
  series:
    - id: PQ-00123
      title: "HARDEN: disable root SSH"
      appliesTo: [ "debos-ubuntu-22", "osbuild-rocky-9" ]
      links: [ "https://bugs.example/T-4567" ]
      status: { state: Applied, lastVerified: "2025-09-20" }
```

3.3 PromotionPolicy
• Declarative gates (PRISM verdict must pass; CVE thresholds and allowlist with expiry), tag/index actions, channel mapping, rollback policy.

3.4 ScannerRef
• PRISM endpoint URL, auth mode (keyless or token), default policy bundle set, timeouts.

3.5 Builder Catalog (initial set)

We ship first-class KOSMIC adapters for:

| Tool | Scope & Sweet Spot | Typical Outputs | KVM? | Why Include |
|------|-------------------|-----------------|------|-------------|
| **Image Builder / osbuild-composer** | RHEL/Fedora family; "blueprints" → images (also hosted service) | `qcow2`, `vmdk`, `vhd`, `ami`, installers/ISO | No | First-class for RHEL/Fedora/Rocky/Alma; easy cloud uploads |
| **Lorax / livemedia-creator** | Anaconda/kickstart based live/installer ISOs & disks | Live ISO, bootable disk/tar | Usually Yes (virt path) | Classic, flexible for installers/live media |
| **KIWI NG** | openSUSE/SLE but distro-agnostic; appliance images | ISO/live, `qcow2`, `vmdk`, `vhd`, cloud types (EC2/GCE/Azure) | No | Rich image types + profiles for multi-format builds |
| **debos** | Debian/Ubuntu images via YAML actions | raw/qcow2/SD images | No | Straightforward Debian family builder |
| **mkosi** | Distro-agnostic (dnf/apt/pacman/zypper); reproducible | raw/qcow2/oci/rootfs | No | Clean, reproducible images; great for testing/CI |
| **diskimage-builder (OpenStack)** | Element framework; multi-distro | `qcow2`, `raw`, `vhd`, `docker`, `tar` | No | Composable "elements" + cloud formats (OpenStack, etc.) |
| **ubuntu-image / livecd-rootfs** | Ubuntu Core (snap) + classic preinstalled images | snap-based images, classic live/preinstall | No | Canonical-blessed way to produce Ubuntu images |
| **rpm-ostree / coreos-assembler / bootc** | Immutable OS; bootable containers/OSTree | OSTree commits, bootable OCI | Often Yes for COSA | Modern "bootable container"/edge flows |
| **libguestfs (virt-builder/customize/sysprep)** | Post-build customization/cleanup | n/a (edits existing) | No | Powerful post-processing layer for any disk |
| **qemu-img** | Format conversion | qcow2↔vmdk↔vhd(x)↔raw… | No | Essential cross-cloud/virt format swaps |
| **HashiCorp Packer** | Multi-cloud image pipelines (builders/plugins) | AMI, VMDK, VHD, GCE, etc. | N/A | Uniform config for many targets |
| **Cloud builders** | Managed services | AWS EC2 Image Builder (AMI/container), Azure VM Image Builder (VHD/SIG), GCP Daisy workflows | Managed | Offload build infra; integrate via API |

> Bonus ecosystems to consider next: **OpenWrt ImageBuilder**, **Buildroot**, **Yocto/BitBake** (embedded), **ArchISO**, **Alpine mkimage**, **Gentoo catalyst**—all fit behind the same adapter pattern. (We can stage them after the top batch above.)

Each adapter declares Inputs, Capabilities (formats, needs-KVM), Env (privileged? QEMU?), Outputs (artifacts+metadata), Health checks, Cache keys.

Versioning path:
• Start v1alpha1 with conversion webhook and defaulting.
• Add new fields compatibly; mark deprecated fields; publish migration guide.
• Move to v1beta1 once fields stabilize; zero-downtime: dual-writer status, leader-elected rollout.

---

## 4) Core Workflows

4.1 Build workflow (sync)
1) Controller reconciles SystemImage and schedules a Job or Tekton TaskRun.  
2) Adapter builds, pushes image; controller fetches the immutable digest and records it.  
3) Controller emits BuildCompleted event with digest.

4.2 Scan and gate (async recommended)
1) PRISM subscribes to BuildCompleted, scans by digest, attaches SBOM/vuln JSON and cosign attestation as OCI referrers.  
2) PRISM emits ScanCompleted with digest and verdict.  
3) Controller updates status conditions (ScanReady=True, Verdict=pass|warn|fail).  
4) If PromotionPolicy satisfied → retag, update OCI index, or emit release.

4.3 Post-build tests
• Boot-smoke test (KVM or KubeVirt) validates kernel/bootloader and cloud-init.  
• Optional CIS/STIG checks run as a gated step before promotion.

4.4 CloudEvents (event schema)
`build.completed.v1`
{
  "specversion":"1.0",
  "type":"forge.build.completed.v1",
  "source":"forge/controller",
  "id":"<uuid>",
  "time":"<rfc3339>",
  "datacontenttype":"application/json",
  "data":{"systemImage":"<ns/name>","digest":"sha256:...","artifacts":["oci","qcow2"]}
}

`scan.completed.v1`
{
  "type":"prism.scan.completed.v1",
  "data":{"digest":"sha256:...","verdict":"pass|warn|fail","referrers":["sbom","attestation"]}
}

`promotion.applied.v1`
{
  "type":"forge.promotion.applied.v1",
  "data":{"digest":"sha256:...","actions":["Retag","OCIIndexUpdate"],"channel":"prod"}
}

4.5 Repro Verify
• Runner replays the build with pinned inputs; if artifact digests differ, mark ReproVerify=fail and block promotion.

`repro.verify.completed.v1`
{ "type":"forge.repro.verify.completed.v1", "data":{"digest":"sha256:...","result":"pass|fail"} }

---

## 5) Builders & Adapters (v1 scope)

We ship first-class KOSMIC adapters for:

- **Image Builder (osbuild-composer)** → qcow2/AMI/VMDK/VHD/installer ISO
- **Lorax / livemedia-creator** → live/installer ISOs + disk images
- **KIWI NG** → multi-format (qcow2/vmdk/vhd) + EC2/GCE/Azure profiles
- **debos** and **mkosi** → Debian/Ubuntu and general reproducible images
- **diskimage-builder** → OpenStack/cloud-ready images
- **Packer** → multi-cloud parity from one template
- **Cloud services**: **AWS EC2 Image Builder**, **Azure VM Image Builder**, **GCP Daisy** (optional managed backends)

Each adapter implements a common interface:

```yaml
kind: BuilderPlugin
spec:
  inputs:            # sources: kickstart, blueprint, kiwi XML, YAML, etc.
  outputs:           # desired artifacts (iso, qcow2, vmdk, vhd(x), ami, gci, oci, ostree)
  requiresKVM: bool  # scheduling hint for runners
  containerImage:    # adapter runtime
  cacheMounts:       # dnf/apt, build caches
  env:               # mirrors, SOURCE_DATE_EPOCH, etc.
```

---

## 6) Formats & Cloud Targets

- **Base**: `raw`, `qcow2`, `vmdk`, `vhd/vhdx`, `iso`, `tar/rootfs`, **OSTree**, **bootc OCI**
- **Cloud**: AWS AMI, Azure VHD/SIG, GCP image; **importers** run as KOSMIC Tasks post-build.
- **Converters**: standardize on `qemu-img` for cross-format conversion.

**"Any cloud" artifact mapping (KOSMIC should standardize this):**
- **AWS**: AMI or `raw`→AMI import; support Image Builder & Packer uploads
- **Azure**: fixed-size VHD or Azure Image Builder; publish to **Shared Image Gallery**
- **GCP**: `raw`/`vmdk`→**Daisy** workflows/import; output "GCE image"
- **VMware/VirtualBox/Hyper-V**: convert with **qemu-img** to `vmdk`/`vdi`/`vhdx`

---

## 7) Provisioning Data

- **cloud-init** (AWS/Azure/OpenStack/GCP), **Ignition** (FCOS/RHEL for Edge), and guest tools are injected as optional steps; adapters expose toggles.

---

## 8) Reproducibility & Caching

- Pin repos/mirrors, lockfiles, `SOURCE_DATE_EPOCH`.
- Shared PVC caches for dnf/apt, BuildKit/Buildah, sstate/ccache.

---

## 9) Policy & Supply Chain (PRISM)

- Every artifact gets SBOM + provenance; `cosign` attestations attached to OCI where applicable; PRISM Inspector runs post-publish (disk & package scans), gates promotions.

---

## 10) Execution Hints

- **KVM-required**: livemedia-creator, coreos-assembler (often faster/needed).
- **Container-only**: osbuild-composer, debos, mkosi, diskimage-builder, qemu-img.

---

## 11) v1 Acceptance (MVP matrix)

- Distro→Artifact pairs (build + import + PRISM scan):
  - Fedora/RHEL/Rocky → qcow2, AMI, Installer ISO
  - Ubuntu (classic) → qcow2, Azure VHD
  - openSUSE/SLE → qcow2 + Azure/GCE profile via KIWI
- Conversions proven: qcow2↔vmdk↔vhdx; ISO mastering validated.
- Promotion: staging→prod registries with signatures.

**Immediate "adapter backlog" (prioritized):**
1. **osbuild-composer** (RHEL/Fedora family)
2. **Lorax/livemedia-creator** for installer/live ISO
3. **KIWI NG** multi-format/cloud profiles
4. **debos** & **mkosi** for Debian/Ubuntu/general
5. **diskimage-builder** (OpenStack)
6. **Packer** (multi-cloud)
7. **Cloud service backends**: AWS/Azure/GCP integrations
8. **libguestfs/qemu-img** post-processing core


---

## 12) Supply Chain & Provenance (hardened)

• Controller/Runner images: multi-stage, distroless or UBI-minimal, non-root user, read-only root FS, drop caps, seccomp; base images pinned by digest.  
• SBOM: generated during build (syft) and included in provenance attestation.  
• Signing: cosign keyless (Fulcio/Rekor) or KMS; attest SLSA-style provenance (builder, params, source digest).  
• Policy: Conftest or Kyverno bundles unit-tested in CI; admission policies verify cosign and require non-root pods.

5.2 Language-Ecosystem Policy (PyPI/npm/crates/go)
• Lockfile enforcement: pip-compile/constraints.txt, npm/pnpm/yarn lock, Cargo.lock, go.sum required; reject mutable tags.
• Private proxies: devpi/Artifactory/npm-registry/cargo sparse index; pin to internal mirrors by digest.
• Vendoring: optional vendored deps (e.g., `pip --require-hashes`, `cargo vendor`, `go mod vendor`) for hermetic builds.
• Signature/metadata checks: enforce Sigstore/npm provenance where available; record digest+integrity fields in provenance.

5.3 License Auditing & Policy Mapping
• SPDX SBOM includes license expressions per package/file; emit a separate NOTICE bundle (.tar.zst) and license summary.
• Policy gates: deny incompatible licenses by allowlist; require NOTICE artifacts on promotion.
• Regulatory mapping: include CRA/EO 14028 readiness checklist in provenance metadata (fields: sbom_format=SPDX, attestations, build_repro=true).

---

## 13) Security Model

• ServiceAccounts per component; least-priv RBAC; namespace isolation per tenant when multi-tenant.  
• NetworkPolicies restrict egress to registry and PRISM endpoint; deny all else by default.  
• Secrets via ExternalSecrets (Vault/KMS); never commit or bake secrets.  
• Pod Security: PSA restricted; image policy to require signatures and disallow latest tags.  
• Supply-chain enforcement: verify images and referrers on admission and in promotion path.
• Reproducibility: enforce pinned repo snapshots and lockfiles; record input checksums and `SOURCE_DATE_EPOCH` in provenance.

5.1 Artifact Handling & Publication
• Registry: OCI (incl. bootc) with referrers for SBOMs/signatures.  
• Object store: S3/MinIO for QCOW2/RAW/ISO/OVA with checksums + attestations; maintain an index manifest that links all related artifacts per build.  
• Cloud catalogs: publish via Packer or native services (AMI/Azure/GCE).  
• ExternalInspectionBundleRef: optional pointer to a PRISM “inspection bundle” (OCI artifact or `.tar.zst`) colocated with artifacts for consumers to ingest.

---

## 14) Observability

• Metrics: controller-runtime plus custom metrics: build_duration_seconds, promotion_latency_seconds, queue_depth, scans_waiting_total.  
• Traces: OpenTelemetry around reconcile loops and adapter steps.  
• Logs: structured JSON with correlation IDs; link events across planes by digest.  
• Dashboards: SRE overview with SLO burn; per-format build timing; gate failure reasons.  
• Alerts: SLO burn, build queue saturation, Scan timeout, Promotion failures.

---

## 15) Environments, IaC, and Helm

• Terraform: registry repo, cache buckets, NATS/Kafka topics, DNS, certs; remote state; workspaces per env.  
• Helm chart with values.schema.json; secure defaults (requests/limits, liveness/readiness/startup probes, PSA restricted, PDB, HPA, NetworkPolicy, PodAntiAffinity).  
• Kustomize overlays optional for operator deployments.

Chart skeleton:
~~~text
deploy/charts/kosmic-forge/
  Chart.yaml
  values.yaml
  values.schema.json
  templates/*.yaml
~~~

---

## 16) CI/CD (GitHub Actions example)

Stages: lint → test → generate → build → sbom → scan → sign/attest → helm-package → e2e(kind) → release.

• Go QA: go vet, staticcheck, gofumpt, unit+integration with race and coverage gates.  
• Image QA: Trivy/Grype block on Critical; SBOM via syft.  
• Signing: cosign sign controller and runner; provenance attestation.  
• E2E: kind cluster; apply CRDs; reconcile sample SystemImage; use a PRISM stub to return pass; assert PromotionPolicy effects.  
• Release: SemVer tags; publish Helm chart and images; push provenance.

---

## 17) DR, Backup, and Rollback

• CRDs and state are declarative; rebuildable.  
• Back up controller config (Helm values) and Terraform state; PRISM stores scan indexes separately.  
• Promotion rollbacks: maintain OCI index history; atomic retag revert.  
• Controller rollback: canary strategy; PDB with maxUnavailable=0; health gates.

10.1 Edge/Air-Gap Resilience
• Mirror seeding: pre-sync distro repos and language registries; use snapshot dates; serve via in-cluster cache.
• Deterministic offline builds: run with `--offline` gate; fail if any external fetch occurs.
• Degraded-network mode: queued builds run using last green snapshot; promote only after post-reconnect verification.

---

## 18) Multi-Tenancy

• Namespaced SystemImage; per-tenant BuilderPlugin overlays; per-tenant ScannerRef; resource quotas.  
• Per-repo service accounts for registry push and referrers; audit annotations with tenant ID.

---

## 19) Roadmap (two iterations)

• v1beta1 CRDs; build matrix fan-out; delta export for VM images; adapter SDK v2 with conformance tests.  
• Golden path blueprints for Ubuntu, Rocky, bootc, plus example PromotionPolicy packs.
• Adapter conformance kit (contract tests, golden fixtures) and community adapter marketplace (discovery + quality badges).

---

## 20) Deployment Topologies
• Self-hosted: k3s + KVM node pool (tainted) + general nodes; MinIO/Harbor; Vault/SOPS.
• Hybrid: on-prem builds → publish to cloud registries/S3; optionally call cloud image builders.
• Managed: EKS/GKE/AKS with KVM pool or KubeVirt; RWX volumes for caches.

---

## 21) Appendix: Sample PromotionPolicy
~~~yaml
apiVersion: forge.kosmic.dev/v1alpha1
kind: PromotionPolicy
metadata:
  name: prod-gate
spec:
  require:
    prismVerdict: pass
    cves:
      critical: 0
      high: 0
      allowlist:
        - id: CVE-2023-XXXX
          expires: "2025-12-31"
  actions:
    - type: Retag
      params:
        to:
          - ghcr.io/acme/webapp:stable
    - type: OCIIndexUpdate
      params:
        indexRef: ghcr.io/acme/webapp:index
  rollback:
    strategy: PreviousIndexEntry
~~~

21.1 Appendix: Tekton Pipeline Skeleton (conceptual)
```yaml
apiVersion: tekton.dev/v1
kind: Pipeline
metadata: { name: kosmic-run }
spec:
  params: [{ name: systemImageRef, type: string }]
  tasks:
    - name: osbuild
      taskRef: { name: osbuild-task }
    - name: virt-customize
      runAfter: [osbuild]
      taskRef: { name: virt-customize-task }
    - name: packer-aws
      runAfter: [virt-customize]
      taskRef: { name: packer-aws-task }
    - name: prism-scan
      runAfter: [packer-aws]
      taskRef: { name: prism-task }
```
