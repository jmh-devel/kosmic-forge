package adapterspackage adapters


import (
	"context"
)

// BuildContext contains information needed for building
type BuildContext struct {
	// WorkspaceDir is the directory where build artifacts should be placed
	WorkspaceDir string
	
	// Spec contains the adapter-specific configuration
	Spec map[string]interface{}
	
	// Environment variables for the build
	Env map[string]string
	
	// ResourceRequirements specifies compute resources
	Resources ResourceRequirements
	
	// Target architecture and platform
	Architecture string
	Platform     string
	
	// Source configuration
	Sources SourceConfig
}

// BuildResult contains the results of a build operation
type BuildResult struct {
	// Artifacts is a list of produced artifacts
	Artifacts []Artifact
	
	// Metadata contains build metadata
	Metadata map[string]string
	
	// Logs contains build logs
	Logs []string
	
	// Success indicates if the build was successful
	Success bool
	
	// Error contains error information if the build failed
	Error error
}

// Artifact represents a build artifact
type Artifact struct {
	// Type of artifact (qcow2, iso, oci, etc.)
	Type string
	
	// Path to the artifact file
	Path string
	
	// Size in bytes
	Size int64
	
	// Checksum of the artifact
	Checksum ChecksumInfo
	
	// Metadata specific to this artifact
	Metadata map[string]string
}

// ChecksumInfo contains checksum information
type ChecksumInfo struct {
	Algorithm string
	Value     string
}

// ResourceRequirements defines compute resource requirements
type ResourceRequirements struct {
	CPU     string
	Memory  string
	Storage string
}

// SourceConfig defines source configuration
type SourceConfig struct {
	Repos     []string
	Mirrors   []string
	Snapshot  string
	Packages  []string
}

// BuilderAdapter defines the interface that all builder adapters must implement
type BuilderAdapter interface {
	// Name returns the name of this adapter
	Name() string
	
	// Version returns the version of this adapter
	Version() string
	
	// Capabilities returns what this adapter can do
	Capabilities() AdapterCapabilities
	
	// ValidateSpec validates the adapter-specific configuration
	ValidateSpec(spec map[string]interface{}) error
	
	// Build performs the actual build operation
	Build(ctx context.Context, buildCtx BuildContext) (*BuildResult, error)
	
	// HealthCheck performs a health check on the adapter
	HealthCheck(ctx context.Context) error
}

// AdapterCapabilities defines what an adapter is capable of
type AdapterCapabilities struct {
	// SupportedFormats lists the output formats this adapter can produce
	SupportedFormats []string
	
	// SupportedDistros lists the distributions this adapter can build
	SupportedDistros []string
	
	// SupportedArchitectures lists the architectures this adapter supports
	SupportedArchitectures []string
	
	// RequiresKVM indicates if this adapter requires KVM
	RequiresKVM bool
	
	// RequiresPrivileged indicates if this adapter requires privileged mode
	RequiresPrivileged bool
	
	// RequiresNetworking indicates if this adapter requires network access
	RequiresNetworking bool
	
	// CachingSupported indicates if this adapter supports caching
	CachingSupported bool
}