# Contributing to KOSMIC Forge

We welcome contributions to KOSMIC Forge! This document provides guidelines for contributing to the project.

## Development Setup

### Prerequisites

- Go 1.21+
- Docker/Podman
- Kubernetes cluster (kind/minikube for local development)
- PHP 8.2+ and Composer (for dashboard development)
- Node.js 18+ and npm (for dashboard frontend)

### Local Development

1. **Clone the repository:**
   ```bash
   git clone https://github.com/jmh-devel/kosmic-forge.git
   cd kosmic-forge
   ```

2. **Set up Go dependencies:**
   ```bash
   go mod tidy
   ```

3. **Set up local Kubernetes cluster:**
   ```bash
   # Using kind
   kind create cluster --config hack/kind-config.yaml
   
   # Or using minikube
   minikube start --driver=docker --cpus=4 --memory=8g
   ```

4. **Install Tekton Pipelines:**
   ```bash
   kubectl apply -f https://storage.googleapis.com/tekton-releases/pipeline/latest/release.yaml
   ```

5. **Deploy KOSMIC:**
   ```bash
   make deploy-dev
   ```

## Project Structure

```
├── cmd/                    # Main applications
│   ├── kosmic-controller/  # Kubernetes operator
│   └── prism/             # PRISM inspector CLI
├── pkg/                   # Shared libraries
│   ├── apis/             # CRD definitions
│   ├── controllers/      # Operator controllers
│   ├── adapters/         # Builder adapter interfaces
│   └── prism/           # PRISM core libraries
├── adapters/             # Builder implementations
│   ├── osbuild/         # OSBuild composer adapter
│   ├── debos/           # Debos adapter
│   ├── packer/          # Packer adapter
│   ├── bootc/           # Bootable container adapter
│   └── virt-customize/  # Libguestfs virt-customize
├── prism/                # PRISM Inspector components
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

## Contributing Guidelines

### Code Style

- **Go:** Follow standard Go formatting (`gofmt`) and conventions
- **PHP:** Follow PSR-12 coding standard
- **JavaScript/Vue:** Use Prettier for formatting
- **YAML:** 2-space indentation, no tabs

### Pull Request Process

1. **Fork the repository** and create a feature branch from `main`
2. **Make your changes** following the code style guidelines
3. **Add tests** for new functionality
4. **Update documentation** if necessary
5. **Run the test suite:** `make test`
6. **Submit a pull request** with a clear description of changes

### Commit Message Format

Use conventional commits format:

```
type(scope): description

[optional body]

[optional footer]
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`

Examples:
- `feat(adapter): add support for KIWI NG builder`
- `fix(prism): resolve libguestfs mounting issue`
- `docs(readme): update installation instructions`

### Testing

- **Unit tests:** `go test ./...` for Go code
- **Integration tests:** `make test-integration`
- **Dashboard tests:** `cd dashboard && php artisan test`
- **Linting:** `make lint`

### Adding Builder Adapters

1. **Create adapter directory:** `adapters/my-builder/`
2. **Implement Dockerfile** with entrypoint script
3. **Add adapter configuration** in `examples/`
4. **Create BuilderPlugin** resource
5. **Update documentation**

See `adapters/osbuild/` for a complete example.

### Adding PRISM Scanners

1. **Create scanner implementation** in `prism/scanners/`
2. **Implement Scanner interface**
3. **Add tests** and documentation
4. **Update CLI commands** if needed

## Code Review Guidelines

### For Reviewers

- Check code quality and adherence to style guidelines
- Verify tests are included and passing
- Ensure documentation is updated
- Test functionality locally when possible
- Provide constructive feedback

### For Contributors

- Address all review comments
- Keep changes focused and atomic
- Write clear commit messages
- Be responsive to feedback

## Release Process

Releases are automated via GitHub Actions:

1. **Create and push a tag:** `git tag v0.2.0 && git push origin v0.2.0`
2. **GitHub Actions** will build and publish:
   - Container images to GHCR
   - Release binaries for multiple platforms
   - Generate release notes
3. **Update documentation** and examples as needed

## Security Policy

- Report security issues privately to security@tacitness.com
- Do not open public issues for security vulnerabilities
- We will respond within 48 hours
- Fixed vulnerabilities will be disclosed after patches are available

## Community

- **GitHub Issues:** Bug reports and feature requests
- **GitHub Discussions:** Questions and community discussion
- **Slack:** Join #kosmic-forge on kubernetes.slack.com (coming soon)

## Adapter Plugin Contract

Builder adapters must implement:

### Dockerfile Requirements
- Base image with required tools
- Entrypoint script at `/usr/local/bin/entrypoint.sh`
- JSON configuration via stdin
- Outputs to `/workspace/outputs/`

### Input Format
```json
{
  "distro": "rocky-9.4",
  "arch": "amd64",
  "format": "qcow2",
  "blueprint": "minimal.toml",
  "custom": {
    "adapter-specific": "config"
  }
}
```

### Output Format
```json
{
  "artifacts": [
    {
      "type": "qcow2",
      "path": "image.qcow2",
      "size": 2147483648,
      "checksum": {
        "algorithm": "sha256",
        "value": "abc123..."
      },
      "metadata": {
        "distro": "rocky-9.4",
        "arch": "amd64"
      }
    }
  ],
  "success": true,
  "logs": ["Build started...", "Build completed"]
}
```

### Health Check
Implement `--health-check` flag that exits 0 if healthy.

## License

By contributing to KOSMIC Forge, you agree that your contributions will be licensed under the Apache License 2.0.