# KOSMIC Forge 🚀

[![Build Status](https://github.com/jmh-devel/kosmic-forge/workflows/Build/badge.svg)](https://github.com/jmh-devel/kosmic-forge/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/jmh-devel/kosmic-forge)](https://goreportcard.com/report/github.com/jmh-devel/kosmic-forge)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

A Kubernetes-native full-spectrum Linux image factory that enables declarative, repeatable, and auditable system image creation across multiple Linux distributions, architectures, and output formats.

## ✨ Features

- **🎯 Declarative Image Definitions**: Define system images using Kubernetes CRDs
- **🌍 Multi-Distribution Support**: Build images for Fedora, CentOS Stream, Rocky Linux, AlmaLinux, Ubuntu, Debian
- **📦 Multiple Output Formats**: Generate QCOW2, RAW, VMDK, OVA, ISO, OCI containers, and bootable containers
- **🔌 Pluggable Builders**: Support for OSBuild, Debos, Packer, bootc, and custom adapters
- **🔍 Universal Inspection**: PRISM system for comprehensive image analysis and SBOM generation
- **⚡ Pipeline Orchestration**: Tekton-based build pipelines with caching and artifact promotion
- **📊 Executive Dashboard**: Modern web interface for build monitoring and compliance reporting
- **🏗️ Multi-Architecture**: Native support for amd64, arm64, and other architectures
- **🔒 Security-First**: Built-in vulnerability scanning and compliance validation

## 🚀 Quick Start

### 1. Install KOSMIC Forge

```bash
# Install via Helm (recommended)
helm repo add kosmic-forge https://jmh-devel.github.io/kosmic-forge
helm install kosmic-forge kosmic-forge/kosmic-forge

# Or install manually
kubectl apply -f https://github.com/jmh-devel/kosmic-forge/releases/latest/download/install.yaml
```

### 2. Create Your First Image

```bash
kubectl apply -f - <<EOF
apiVersion: kosmic.tacitness.com/v1
kind: SystemImage
metadata:
  name: my-fedora-image
spec:
  source:
    distribution: "fedora-39"
    architecture: "amd64"
  builder:
    type: "osbuild"
  blueprint:
    packages:
      - "curl"
      - "wget"  
      - "git"
  outputs:
    - format: "qcow2"
      compression: "xz"
EOF
```

### 3. Monitor the Build

```bash
# Watch build progress
kubectl get systemimage my-fedora-image -w

# Check detailed status  
kubectl describe systemimage my-fedora-image

# View build logs
kubectl logs -l app=kosmic-controller -f
```

## 📚 Usage Examples

See [examples/](examples/) directory for complete sample configurations and [DEVELOPMENT.md](DEVELOPMENT.md) for development setup instructions.

       |  A      |  ...    |  B      |  ...   |  C      |  ...    |  (PRISM) |

       +----+----+         +----+----+        +----+----+         +----+----+2. Deploy controller:

            |                    |                 |                    |   ```bash

            +--------- artifacts (QCOW2/ISO/OCI/AMI/VMDK/...) ----------+   helm install kosmic helm/

                                     |   ```

                        +------------v-------------+

                        |  Publication & Promotion |3. Create a SystemImage:

                        |  (OCI, S3, Cloud Regis.) |   ```bash

                        +------------+-------------+   kubectl apply -f examples/rl9-universal.yaml

                                     |   ```

                           +---------v---------+

                           |   Dashboard UI    |4. Run PRISM scan:

                           | (Laravel/Tailwind)|   ```bash

                           +-------------------+   docker run kosmic/prism scan vm:image.qcow2

```   ```



## Quick Start## Development



### Prerequisites- Controller: `cd controller && go build`

- PRISM: `cd prism && go build`

- Kubernetes cluster with KVM support (for VM builders)- Dashboard: `cd dashboard && composer install && php artisan serve`

- Tekton Pipelines installed

- Container registry access (OCI artifacts)## License

- Object storage (S3-compatible) for large artifacts

Apache-2.0
### Installation

```bash
# Install CRDs and controller
kubectl apply -f deploy/crds/
kubectl apply -f deploy/controller/

# Install Tekton tasks and pipelines
kubectl apply -f deploy/tekton/

# Deploy dashboard (optional)
helm install kosmic-dashboard ./deploy/charts/dashboard/
```

### Basic Usage

```yaml
apiVersion: kosmic.dev/v1alpha1
kind: SystemImage
metadata:
  name: rocky9-universal
spec:
  distro:
    family: rocky
    release: "9.4"
    arch: [amd64, arm64]
  chain:
    - uses: osbuild.composer
      with:
        blueprint: blueprints/minimal.toml
    - uses: virt.customize
      with:
        scripts: [hardening.sh]
    - uses: packer.aws
      with:
        template: packer/aws.json
  artifacts:
    - format: qcow2
    - format: iso
    - format: ami
    - format: oci
  policyGates:
    requireSBOM: true
    maxCriticalCVEs: 0
```

## Components

### KOSMIC Forge (Controller)

The factory that orchestrates build chains:

- **Controller**: Kubernetes operator managing SystemImage CRDs
- **Adapters**: Pluggable builders (osbuild, KIWI, Debos, Packer, etc.)
- **Pipeline**: Tekton/Argo orchestration with caching and KVM support

### PRISM Inspector

Universal inspection system that scans anything:

- **Container images**: OCI registries, tarballs
- **VM images**: QCOW2/RAW/VMDK via libguestfs/guestfish
- **Mounted filesystems**: chroots, bind mounts
- **Live hosts**: SSH-based collection
- **Diffing**: Compare any two targets for delta analysis

### Dashboard

Laravel + Tailwind UI providing:

- Executive vulnerability dashboards
- SBOM viewers and component drill-downs
- Build pipeline status and artifact management
- Policy gate status and promotion workflows

## Repository Structure

```
├── cmd/                    # Main applications
│   ├── kosmic-controller/  # Kubernetes operator
│   └── prism/             # PRISM inspector CLI
├── pkg/                   # Shared libraries
│   ├── apis/             # CRD definitions
│   ├── controllers/      # Operator controllers
│   ├── adapters/         # Builder adapters
│   └── prism/           # PRISM core libraries
├── adapters/             # Builder implementations
│   ├── osbuild/
│   ├── debos/
│   ├── packer/
│   └── bootc/
├── prism/                # PRISM Inspector
│   ├── scanners/        # Scanner implementations
│   ├── collectors/      # Data collectors
│   └── reporters/       # Report generators
├── dashboard/            # Laravel web UI
├── deploy/              # Kubernetes manifests
│   ├── crds/           # Custom Resource Definitions
│   ├── controller/     # Operator deployment
│   ├── tekton/         # Pipeline tasks
│   └── charts/         # Helm charts
├── examples/            # Sample configurations
└── docs/               # Documentation
```

## Development

### Prerequisites

- Go 1.21+
- Docker/Podman
- Kubernetes cluster (kind/minikube for local dev)
- PHP 8.2+ and Composer (for dashboard)

### Building

```bash
# Build controller
make build-controller

# Build PRISM inspector
make build-prism

# Build all adapters
make build-adapters

# Run tests
make test

# Deploy to local cluster
make deploy-dev
```

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

### Plugin Development

- **Builder Adapters**: See [docs/builder-plugin-contract.md](docs/builder-plugin-contract.md)
- **PRISM Modules**: See [docs/prism-plugin-contract.md](docs/prism-plugin-contract.md)

## License

- Code: Apache License 2.0
- Documentation: CC-BY 4.0

## Roadmap

- [x] Week 1: MVP with core adapters and basic PRISM
- [ ] Week 2-6: Extended builder support, advanced policies, SSO
- [ ] Future: Marketplace, conformance testing, air-gap support

## Support

- GitHub Issues for bug reports and feature requests
- Discussions for questions and community interaction
- Documentation at [docs/](docs/)