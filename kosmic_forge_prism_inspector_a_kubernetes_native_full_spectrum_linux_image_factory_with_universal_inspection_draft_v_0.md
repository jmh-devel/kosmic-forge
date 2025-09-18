# KOSMIC Forge + PRISM Inspector — A Kubernetes‑Native Full‑Spectrum Linux Image Factory with Universal Inspection (Draft v0.1)

**Author:** TacitSoft LLC (Joel Hanger)  
**Co‑author:** GPT‑5 Thinking (systems architecture support)  
**Date:** September 9, 2025  
**License:** Apache‑2.0 (project code); document CC‑BY 4.0  

---

## Abstract
Linux image building is a fragmented landscape: osbuild/composer, KIWI, Debos, diskimage‑builder, Buildroot, Yocto, rpm‑ostree/bootc, Packer, cloud image builders, and many more. Each excels locally; none orchestrates the *whole factory* across distros, formats, and policy gates. We propose **KOSMIC Forge** (Kubernetes‑Orchestrated System Manufacturing for Images & Clouds): a FOSS, Kubernetes‑native “image factory” that composes these tools via a declarative, CRD‑backed spec to produce **any artifact** (QCOW2/RAW/VMDK/OVA/ISO/OCI/bootc/Cloud Images) with reproducibility, SBOMs, signing, and promotion workflows. We pair it with **PRISM Inspector** (Platform Risk & Integrity SBOM Monitor), a universal inspection system that scans *anything reachable by shell*—container images, VM disks, mounted roots, chroots, and live hosts (SSH)—using Syft, Grype, Trivy, osv‑scanner, cve‑bin‑tool, **libguestfs/guestfish**, virt‑inspector, sosreport, and more. Together they deliver a full‑spectrum build + verify pipeline, with a Laravel + Tailwind dashboard for executive‑grade visualizations and drill‑downs. We outline architecture, schemas, plugin contracts, CI/CD integrations, and an MVP plan deliverable in one week.

---

## 0. Nomenclature & Vision
- **KOSMIC Forge** — The *factory*: declarative input → chained builders → artifacts → policy gates → publication.
- **PRISM Inspector** — The *inspection system*: standalone + embeddable post‑build microservice performing SBOM, CVE, policy, drift, and provenance verification across any target. **Includes a diffing agent** to compare any two targets (e.g., `oci:repo/image:{tag1,tag2}` or `vm:a.qcow2 ↔ vm:b.qcow2`), generating component/vulnerability deltas and drift reports suitable for automation and human review.
- **SLC goal** — *Simple, Lovable, Complete*: a deployable demo that builds multi‑format artifacts, signs them, attaches SBOMs, renders inspection results in a web UI, **and emits machine‑readable “inspection bundles”** that include raw scanner outputs (Syft/Grype/Trivy/etc.), a normalized composite JSON for programmatic consumption, and the generated HTML/Markdown reports.

> **Design tenets:** pluralism (all builders), composability (chains), verifiability (SBOM/attestations), portability (K8s anywhere), reproducibility (pinned sources), and universality (inspect everything).

---

## 1. Problem & Motivation
- Image creation spans diverse ecosystems (RHEL/Fedora/Rocky, Debian/Ubuntu, SUSE, Arch/Gentoo, Yocto, embedded, immutable/ostree, cloud marketplaces).
- Teams reinvent pipelines per distro/cloud; security gates (SBOM, CVE, signatures, attestations) are ad hoc; artifacts are siloed by format.
- Post‑build inspection is often limited to containers and does not cover VM disks, live hosts, or chroots. Executive reporting is fragmented.

**Objective:** one spec and control plane to build *and* verify images across the full spectrum—then publish with evidence (SBOM, signatures, provenance), observable via dashboards fit for engineers and C‑level stakeholders.

---

## 2. High‑Level Architecture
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

**Planes:**
- **Control plane (K8s):** CRDs + controller (Go) → compiles a "chain" into Tekton/Argo DAG; manages node‑affinity for KVM vs non‑KVM tasks; secrets via Vault/SOPS.
- **Data plane:** build workers (privileged pods with `/dev/kvm`, or KubeVirt VMs) + non‑privileged pods for container‑only tools; shared caches (dnf/apt/BuildKit/sstate).
- **Verification plane:** PRISM Inspector runs post‑build (and on demand) to produce SBOMs, CVEs, policy reports, diffs, and provenance attestations.
- **Publication plane:** artifacts→ OCI (images & bootc), object storage (ISOs, QCOW2, OVAs), cloud catalogs (AMI/Azure/GCE), with signatures and SBOM references.
- **Observation plane:** dashboard renders summaries, diffs, trends, and drill‑downs; exposes APIs for automation.

---

## 3. Builder Catalog (pluggable adapters)
**General VM/ISO/rootfs:** osbuild/composer; KIWI NG; Debos; diskimage‑builder (OpenStack); mkosi (systemd); FAI/FAI.me; ArchISO; Gentoo catalyst; Ubuntu livecd‑rootfs/ubuntu‑image; OpenWrt ImageBuilder; Buildroot (embedded); Yocto/bitbake (sstate accel).  
**Immutable/ostree & bootable containers:** rpm‑ostree; coreos‑assembler; **bootc** (RHEL image mode/Fedora bootc).  
**Cloud & virt:** Packer (AWS/Azure/GCP/VMware/Proxmox/QEMU); AWS EC2 Image Builder; Azure Image Builder; GCE import/export (Daisy workflows); libguestfs virt‑customize/virt‑sysprep for post‑processing.  
**Post‑processors:** qemu‑img convert; cloud‑init injection; dracut/initramfs tweaks; GRUB/syslinux config; secure boot enrollment.

Each adapter declares: **Inputs** (distro lineage, repos, kickstarts), **Capabilities** (formats, needs‑KVM?), **Env** (privileged? QEMU?), **Outputs** (artifacts + metadata), **Health checks**, **Cache keys**.

---

## 4. Declarative Spec (CRDs)
### 4.1 `SystemImage` (spec excerpt)
```yaml
apiVersion: kosmic.dev/v1alpha1
kind: SystemImage
metadata:
  name: rl9-universal
spec:
  distro: { family: rocky, release: "9.4", arch: [amd64, arm64] }
  sources:
    repos: [baseos, appstream, epel]
    mirrors: { mode: pinned, snapshot: 2025-09-01 }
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
  policyGates: { requireSBOM: true, maxCriticalCVEs: 0 }
  publish:
    oci: { registry: ghcr.io/tacitness }
    s3:  { bucket: kosmic-artifacts }
```

### 4.2 `BuilderPlugin`
Declares container image, entrypoints, parameters schema, required capabilities (KVM, privileges), and expected outputs (artifacts, logs, metadata).

### 4.3 `PromotionPolicy`
Channel gates (dev→test→prod) with rules: signatures required, SBOM present, CVE budget, must pass boot smoke, CIS thresholds, etc.

---

## 5. Orchestration & Execution
- **Controller (Go):** resolves chain → builds Tekton/Argo DAG; injects secrets; sets nodeAffinity/tolerations (e.g., `node.kubernetes.io/kvm=true`).
- **Workers:**
  - **KVM path:** privileged pods with `/dev/kvm` and nested virt for installers requiring virt (anaconda/livemedia‑creator, ostree assembly, KIWI certain targets).
  - **No‑KVM path:** container‑only tools (osbuild, Debos, Buildah/BuildKit) with TCG fallback where supported (slower but portable).
- **Caching:** shared dnf/apt caches (PVC); BuildKit/Buildah cache volumes; Yocto sstate/cache PV; ccache/sccache for toolchains.
- **Reproducibility:** pinned repo snapshots; lockfiles; source hashes; `SOURCE_DATE_EPOCH`; hermetic options via BuildStream/Bazel when needed.

---

## 6. Artifact Handling & Publication
- **Registry:** OCI for containers and **bootc** images (use OCI referrers for SBOM/signatures).
- **Object store:** S3/MinIO for QCOW2/RAW/ISO/OVA + checksum/attestations; index manifests link related artifacts.
- **Cloud catalogs:** via Packer or native services (AMI/Azure/GCE). Optional marketplace publishing adapters.
- **Inspection bundles:** versioned, machine‑readable tar/zip (or OCI artifact) containing **raw tool outputs**, **normalized composite report (JSON)**, **HTML/MD summaries**, **signatures/attestations**, and **provenance**; published alongside artifacts and referenced in promotion metadata.
---

## 7. Security, SBOM, Provenance
- **SBOMs:** Syft (CycloneDX/SPDX) per artifact and per layer (when applicable). Attach via referrers or store alongside blobs.
- **Vuln scanning:** Trivy + Grype (union view), optional osv‑scanner/cve‑bin‑tool. Policy gates enforce CVE budgets and block promotion.
- **Signing:** Cosign for container + blob signatures; in‑toto/SLSA attestations capture chain‑of‑custody (builder, inputs, checksums, environment digest).
- **Hardening:** CIS/STIG checks as tests; SSH off by default; FIPS mode optional; disk encryption flags for cloud images.

---

## 8. PRISM Inspector — Universal Inspection (standalone + embeddable)
### 8.1 Scope & Targets
- **Containers/OCI:** images by name, digests, or tarballs.
- **VM images:** QCOW2/RAW/VMDK/VDI/VDMK/OVA via **libguestfs/guestfish**, **virt‑inspector**, **virt‑filesystems**, **virt‑cat**, **virt‑df**, **virt‑sysprep** (read‑only by default). Support `qemu-nbd + kpartx` mounting as fallback.
- **Mounted roots / chroot:** inspect mounted dirs; optional *safe* chroot using `systemd-nspawn`/bubblewrap; never execute untrusted init.
- **Live hosts:** SSH to target; run lightweight collectors (Syft binary) and/or package queries; optional `sosreport` capture on RHEL‑like systems.

### 8.2 Pipeline (per target)
1) **Acquire FS view** → (pull image / mount disk / SSH collect).  
2) **SBOM** → Syft (CycloneDX/SPDX).  
3) **Vulns** → Grype + Trivy (+ osv/cve‑bin‑tool) mapped onto SBOM components.  
4) **Metadata** → OS release, kernel, bootloader, initramfs modules, enabled services.  
5) **Policy checks** → CIS/STIG snippets, secret scans, license compliance flags.  
6) **Outputs** → JSON “unified report,” Markdown summary, HTML bundle for UI.  
7) **Diff (optional)** → when given two targets (e.g., `oci:image:{tag1,tag2}`), compute component add/remove/update/downgrade, **CVE introduced/fixed**, policy drift; emit `diff.json` and diff‑focused Markdown/HTML.

### 8.3 GuestFS integration patterns
- **guestfish (read‑only):** `guestfish --ro -a image.qcow2 -i` → auto‑inspect partitions; `ls /etc`; `cat /etc/os-release`; `download` critical files for analysis.
- **virt-inspector:** auto‑detect distro, mountpoints, bootloader; parse into target metadata.
- **virt-customize/virt-sysprep:** only for *post‑processing* in build chains (KOSMIC), not in read‑only inspection.
- **qemu-nbd path:** `qemu-nbd --connect=/dev/nbd0 image.qcow2; partprobe; mount -o ro`… then Syft on the mount.

### 8.4 Remote/air‑gapped
- **SSH agent:** transfers Syft binary, executes SBOM collection locally, fetches results; alternately run package queries and synthesize SBOM.
- **Air‑gap:** allow offline DB snapshots for Grype/Trivy; bundle rule updates as OCI artifacts mirrored on‑prem.

### 8.5 Safety
- Default **read‑only** for images; no untrusted code execution. Chroot only in contained namespaces. Clear provenance on any mutation (when used in build chains).

### 8.6 Diffing agent (versions & targets)
- **Inputs:** any two resolvable targets (`oci:`, `vm:`, `fs:`, `ssh:`). Shorthand: `oci:repo/img:{tag1,tag2}`.
- **Method:** generate SBOMs for both → align by PURL/name+version → classify **added/removed/updated/downgraded**; overlay Grype/Trivy results to mark **introduced** vs **fixed** CVEs; compute policy drift deltas.
- **Outputs:** `diff.json` (machine‑readable), `diff.md`/`diff.html` (human‑readable), with anchors back to component IDs and CVEs.
- **Use cases:** PR checks (what changed?), release notes (security deltas), compliance attestation (prove fixed CVEs), golden image drift.

---

## 9. PRISM Interfaces & Storage
### 9.1 CLI (examples)
```bash
prism scan oci:ghcr.io/acme/app:1.4 --out results/app-1.4.json
prism scan vm:images/bullseye.qcow2 --guestfs --report html
prism scan ssh:root@10.0.0.12 --collect sosreport --out host12.json
prism diff results/app-1.3.json results/app-1.4.json --report md
```

### 9.2 REST API (OpenAPI excerpt)
```
POST /v1/scans { target, mode, options }  -> { scanId }
GET  /v1/scans/{id} -> { status, summary, artifacts }
GET  /v1/reports/{id} -> HTML/JSON
```

### 9.3 Data model (relational core)
- **scans(id, target, type, ts, digest, labels)**
- **sboms(scan_id, format, doc)**
- **components(id, scan_id, purl, name, version, license, layer)**
- **vulnerabilities(id, scan_id, cve, severity, pkg, fixed_in, source)**
- **policies(scan_id, rule, status, details)**
- **files(meta snapshots for provenance/evidence)**

Indexes on `(purl, version)` and `(cve)` for cross‑scan queries.

### 9.4 Bundle format (machine‑readable)
**Purpose:** single artifact for automation: raw + normalized data and reports.
- **Layout:**
  - `/raw/` — tool outputs (e.g., `syft.cdx.json`, `grype.json`, `trivy.json`).
  - `/normalized/` — `unified.json` (merged model), optional `provenance.json` (in‑toto/SLSA).
  - `/reports/` — `summary.md`, `report.html`, `diff.json` (if applicable).
  - `/meta/` — `checksums.txt`, `signatures/` (cosign), `manifest.json` (index of files and target digests).
- **Packaging:** `.tar.zst` or OCI artifact with mediaType `application/vnd.kosmic.prism.bundle+tar`.
- **Reference:** link from PromotionPolicy status and artifact index for consumers to ingest directly.


---

## 10. Dashboard (Laravel + Tailwind)
- **Org/Project → Asset → Scan** hierarchy; tags for lineage (distro, team, environment).
- **Executive cards:** vuln severity donut, top 5 risky components, license flags, trend sparkline.
- **Drill‑downs:** component tables (PURL, version, license, CVEs); CVE pages with fix guidance; dependency tree; SBOM viewer (CycloneDX graph).
- **Diffs:** “since last build,” “between two images,” component churn, vuln delta.
- **Export:** SBOM (CycloneDX/SPDX), CSV of vulns, PDF executive summary.
- **Auth:** Laravel Breeze/SSO‑ready; roles: Viewer, Engineer, Admin.

---

## 11. CI/CD & Pipeline Integration
- **GitHub Actions:** job calls `kosmic apply` → watches CR status; on success triggers `prism scan` against produced artifacts; uploads reports, gates on CVE budget.
- **Jenkins/CircleCI:** containerized steps; artifacts archived; PR status checks.
- **Tekton/Argo:** native tasks; `PRISM` as a finalizer task in pipeline DAG with fan‑out across produced formats.
- **Policy gates:** Conftest/OPA rules consuming PRISM JSON; block promotion on violations.

---

## 12. Deployment Topologies
- **Self‑hosted:** k3s + node pool with `/dev/kvm` (tainted) + general nodes; MinIO/Harbor local; Vault for secrets.
- **Hybrid:** on‑prem builds; publish to cloud registries and S3; use cloud image builders from pipeline when desired.
- **Managed:** EKS/GKE/AKS with a KVM‑enabled pool or KubeVirt; cache volumes via RWX storage.

---

## 13. MVP (1‑Week) & Roadmap (6 Weeks)
### 13.1 MVP (Week 1)
- CRDs (`SystemImage`, `BuilderPlugin`, `PromotionPolicy`) + controller skeleton (Go).
- Adapters: osbuild.composer, Debos, virt.customize, packer‑aws, bootc.package.
- Tekton pipeline templates with KVM tolerations and caches.
- PRISM core (CLI + container): Syft, Grype, Trivy; **libguestfs/guestfish** read‑only path; SSH collector; unified JSON.
- OCI + S3 publication; Cosign signing; attach SBOMs via referrers.
- Laravel UI: asset list, scan detail, severity donut, SBOM viewer; token‑based API to fetch PRISM reports.

### 13.2 Weeks 2–6
- More adapters (KIWI, diskimage‑builder, mkosi, FAI, ArchISO, Yocto/bitbake, Buildroot, Azure/GCE publishers).
- Advanced tests (CIS checks), license compliance, policy pack.
- Provenance: in‑toto/SLSA attestations end‑to‑end.
- Diff engine & trends; PDF exports; SSO/OIDC; multi‑tenant.
- Conformance kit for plugin authors; marketplace of adapters.

---

## 14. Plugin Contracts (Builder & Inspector)
### 14.1 BuilderPlugin (container image)
- **Inputs:** JSON spec via stdin or file; env for secrets; workspace volume for outputs.
- **Outputs:** artifact files; `metadata.json` (checksums, sizes, distro facts); `logs/`.
- **Health:** exit codes + heartbeat file; supports `--dry‑run`.

### 14.2 PRISM Module
- **Inputs:** `target://` URI (oci:, vm:, fs:, ssh:); options; offline DB toggle.
- **Outputs:** `report.json`, `sbom.cdx.json|spdx.json`, `summary.md`, optional `report.html`.
- **Licensing:** module can declare key requirements; PRISM loads keys from secrets store.

---

## 15. Security & Safety
- Least privilege; read‑only mounts by default; ephemeral namespaces for chroot (bwrap/nsenter).
- Secrets in Vault/SOPS; no plaintext keys in logs.
- Supply‑chain hardening for the factory itself; image pinning and SBOMs for KOSMIC/PRISM components.

---

## 16. Risks & Mitigations
- **Kernel/KVM variance:** provide TCG fallback; document performance profile.
- **Distro repo drift:** snapshot mirrors; checksum pinning; fail closed.
- **Tool disagreement:** union vuln view with source tagging; enable suppression policies with audit trail.
- **Scale/storage costs:** artifact TTLs; dedupe; delta storage where possible (zstd; OCI layer reuse for bootc).

---

## 17. Community, Governance, Licensing
- **Repos:** `github.com/tacitness/kosmic` (controller/adapters), `github.com/tacitness/prism` (inspector), `github.com/tacitness/kosmic-examples`, `.../dashboard` (Laravel).
- **License:** Apache‑2.0 (code), docs CC‑BY 4.0.
- **Governance:** RFCs for adapters, plugin conformance tests, CODEOWNERS by domain.
- **Backlog labels:** good‑first‑issue, help‑wanted, adapter‑request.

---

## 18. LPC Microconference Materials
### 18.1 Abstract (~200 words)
*Linux has a rich pluralism of build systems—osbuild, KIWI, Debos, diskimage‑builder, Buildroot/Yocto, rpm‑ostree/bootc, Packer, and cloud builders. Each solves a slice; none offers a unified, policy‑driven factory that converts one declarative spec into reproducible artifacts across ISOs, VM images, OCI/bootc, and cloud catalogs. We present **KOSMIC Forge**, a FOSS, Kubernetes‑native orchestration layer that composes these tools as pluggable steps with optional KVM acceleration, SBOM/signing/attestations, and CI/CD integration (GHA, Jenkins, Tekton/Argo). We pair it with **PRISM Inspector**, a universal inspection system that scans containers, VM images, mounted roots, chroots, and live hosts (SSH) using Syft, Grype, Trivy, osv‑scanner, cve‑bin‑tool, **libguestfs/guestfish**, virt‑inspector, and sosreport. We will demo two cross‑distro pipelines (Debian via Debos + diskimage‑builder; Rocky via osbuild‑composer + Packer) producing qcow2/ISO/AMI/OCI artifacts, signed with Cosign and enriched with CycloneDX SBOMs visible in a Laravel dashboard. Discussion: a simple adapter contract, hermeticity vs. performance, snapshotting repos for reproducibility, standardizing provenance for non‑OCI artifacts, and aligning inspection semantics across tools. We invite maintainers across distros/builders to converge on an adapter spec and promotion policy schema that bridges today’s silos while meeting modern compliance.*

### 18.2 Slide Outline (10–15 minutes)
1) The fragmentation problem → vision  
2) KOSMIC overview (CRDs, chains, KVM/no‑KVM)  
3) Builder catalog & adapter contract  
4) Security gates: SBOM, CVE, signing, provenance  
5) PRISM Inspector deep dive (guestfish, SSH, chroot safety)  
6) Demo plan (two pipelines, multi‑format outputs, dashboard)  
7) Roadmap & community ask

---

## 19. Appendix
### 19.1 Tekton Skeleton (conceptual)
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

### 19.2 PRISM Unified Report (JSON excerpt)
```json
{
  "target": "vm:images/rl9.qcow2",
  "os": { "name": "Rocky Linux", "version": "9.4", "kernel": "5.14.0-..." },
  "sbom": { "format": "cyclonedx-json", "components": 812 },
  "vulnerabilities": {
    "critical": 0, "high": 5, "medium": 18, "low": 42,
    "items": [{ "cve": "CVE-2025-xxxx", "pkg": "openssl", "version": "1.1.1u", "fixedIn": "1.1.1v" }]
  },
  "policies": [{ "rule": "cis-ssh-disabled", "status": "pass" }],
  "artifacts": ["reports/rl9.html", "sbom/rl9.cdx.json"],
  "evidence": [{ "path": "/etc/os-release", "sha256": "..." }]
}
```

### 19.3 Safety pattern (GuestFS)
- Always `--ro`; for multi‑FS images, iterate partitions from `virt-filesystems`.
- Extract only files needed for analysis; never execute guest binaries.
- For chroot checks, use `systemd-nspawn -D <root> --as-pid2` with filtered capabilities.

---

## 20. Naming & Branding
- **KOSMIC Forge** (factory). Alternatives: **ANVIL‑K8s**, **SMELT**.
- **PRISM Inspector** (inspection). Alternatives: **SPECTRA** (Supply‑chain & Provenance Extensible Compliance, Threat & Risk Analyzer), **INSIGHT**.

---

## 21. Call to Action
Proceed to scaffold repos, generate Helm charts and Tekton tasks, implement 5 core adapters, wire PRISM (Syft/Grype/Trivy + **libguestfs/guestfish** path), and ship the SLC demo with a two‑pipeline showcase and dashboard. Submit abstract to LPC Build Systems MC by Oct 3, 2025.

