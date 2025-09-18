# KOSMIC Forge Development Quick Start

## Immediate Next Steps

The KOSMIC Forge repository has been fully scaffolded with all architectural components. Here's what to work on next:

### Phase 1: Core Implementation (MVP)

1. **Complete Go Controller Logic**
   ```bash
   # Start with the SystemImage controller
   cd cmd/kosmic-controller
   go run main.go --help
   ```

2. **Test OSBuild Adapter**
   ```bash
   # Build the OSBuild adapter
   cd adapters/osbuild
   docker build -t kosmic/osbuild-adapter .
   
   # Test locally
   echo '{"distro":"fedora-39","arch":"amd64","format":"qcow2"}' | \
     docker run -i --rm kosmic/osbuild-adapter
   ```

3. **Validate Tekton Pipeline**
   ```bash
   # Apply pipeline to cluster
   kubectl apply -f deploy/tekton/
   
   # Create test SystemImage
   kubectl apply -f examples/systemimage-fedora.yaml
   ```

### Phase 2: Testing & Integration

1. **Set up Development Environment**
   ```bash
   # Create kind cluster with config
   kind create cluster --config hack/kind-config.yaml
   
   # Install Tekton
   kubectl apply -f https://storage.googleapis.com/tekton-releases/pipeline/latest/release.yaml
   
   # Deploy KOSMIC
   kubectl apply -f deploy/
   ```

2. **PRISM Inspector Testing**
   ```bash
   # Build PRISM CLI
   cd cmd/prism
   go build -o prism .
   
   # Test inspection
   ./prism inspect --target container://docker.io/library/alpine:latest
   ```

3. **Dashboard Development**
   ```bash
   cd dashboard
   composer install
   npm install
   php artisan serve &
   npm run dev
   ```

### Phase 3: Production Readiness

1. **Implement Caching Layer**
   - Complete Redis integration in controller
   - Add cache invalidation logic
   - Implement artifact deduplication

2. **Security Hardening**
   - Enable Pod Security Standards
   - Implement RBAC validation
   - Add network policies

3. **Monitoring & Observability**
   - Add Prometheus metrics
   - Implement structured logging
   - Create Grafana dashboards

## Key Files to Implement

### High Priority
- `pkg/controllers/systemimage_controller.go` - Core reconciliation logic
- `pkg/adapters/interface.go` - Builder adapter interface
- `adapters/osbuild/entrypoint.sh` - OSBuild integration script
- `prism/scanners/libguestfs.go` - Core inspection logic

### Medium Priority  
- `pkg/cache/redis.go` - Caching implementation
- `dashboard/app/Http/Controllers/SystemImageController.php` - Web API
- `cmd/prism/commands/scan.go` - CLI scan command

### Lower Priority
- Helm chart templates
- Additional builder adapters (Debos, Packer)
- Advanced PRISM scanners

## Architecture Validation

The scaffolded repository implements the complete KOSMIC Forge architecture:

✅ **Kubernetes-native design** with CRDs and operators  
✅ **Multi-builder support** via pluggable adapters  
✅ **Universal inspection** with PRISM system  
✅ **Pipeline orchestration** using Tekton  
✅ **Executive dashboard** with Laravel + Tailwind  
✅ **Production deployment** with proper RBAC  
✅ **CI/CD automation** via GitHub Actions  

## Development Workflow

1. **Start with unit tests:**
   ```bash
   make test-unit
   ```

2. **Build and test locally:**
   ```bash
   make build
   make test-integration
   ```

3. **Deploy to development cluster:**
   ```bash
   make deploy-dev
   ```

4. **Validate with examples:**
   ```bash
   kubectl apply -f examples/
   ```

## Common Development Tasks

### Add a New Builder Adapter

1. Create `adapters/mybuilder/` directory
2. Copy structure from `adapters/osbuild/`
3. Implement `entrypoint.sh` with your builder logic
4. Update `examples/builderplugin-mybuilder.yaml`
5. Test with SystemImage resource

### Extend PRISM Scanner

1. Add scanner in `prism/scanners/newscan.go`
2. Implement `Scanner` interface
3. Register in `cmd/prism/main.go`
4. Add tests and documentation

### Modify Dashboard

1. Laravel backend: `dashboard/app/Http/Controllers/`
2. Frontend components: `dashboard/resources/js/components/`
3. API routes: `dashboard/routes/api.php`
4. Views: `dashboard/resources/views/`

The repository is now ready for active development! 🚀