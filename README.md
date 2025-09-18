# Kosmic Forge + PRISM Inspector
@10 minute scaffold w/Grok Code Fast 1 (Preview);
 - notes it build out prism as well which should be separate repo: jmh-devel/prism-inspector

A Kubernetes-native full-spectrum Linux image factory with universal inspection.

## Overview

Kosmic Forge is a declarative, CRD-backed system for building Linux images across multiple formats and distributions. PRISM Inspector provides universal inspection for SBOM, vulnerabilities, and policy compliance.

## Architecture

- **Controller**: Go-based Kubernetes operator managing SystemImage CRDs
- **Adapters**: Pluggable builders (osbuild, Debos, Packer, etc.)
- **PRISM**: CLI and container for inspection using Syft, Grype, Trivy, libguestfs
- **Dashboard**: Laravel-based UI for monitoring and reports
- **Tekton**: Pipelines for orchestration
- **Helm**: Deployment charts

## Quick Start

1. Install CRDs:
   ```bash
   kubectl apply -f crds/
   ```

2. Deploy controller:
   ```bash
   helm install kosmic helm/
   ```

3. Create a SystemImage:
   ```bash
   kubectl apply -f examples/rl9-universal.yaml
   ```

4. Run PRISM scan:
   ```bash
   docker run kosmic/prism scan vm:image.qcow2
   ```

## Development

- Controller: `cd controller && go build`
- PRISM: `cd prism && go build`
- Dashboard: `cd dashboard && composer install && php artisan serve`

## License

Apache-2.0