package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// SystemImageSpec defines the desired state of SystemImage
type SystemImageSpec struct {
	// Distribution specification
	Distro DistroSpec `json:"distro"`

	// Source repositories and mirrors
	Sources SourcesSpec `json:"sources,omitempty"`

	// Build chain specification
	Chain []ChainStep `json:"chain"`

	// Desired output artifacts
	Artifacts []ArtifactSpec `json:"artifacts"`

	// KVM requirement policy
	KVMPolicy string `json:"kvmPolicy,omitempty"`

	// Test specifications to run
	Tests []string `json:"tests,omitempty"`

	// Policy gates for promotion
	PolicyGates PolicyGatesSpec `json:"policyGates,omitempty"`

	// Publication targets
	Publish PublishSpec `json:"publish,omitempty"`
}

// DistroSpec defines distribution configuration
type DistroSpec struct {
	Family  string   `json:"family"`
	Release string   `json:"release"`
	Arch    []string `json:"arch"`
}

// SourcesSpec defines source repositories
type SourcesSpec struct {
	Repos   []string    `json:"repos,omitempty"`
	Mirrors MirrorsSpec `json:"mirrors,omitempty"`
}

// MirrorsSpec defines mirror configuration
type MirrorsSpec struct {
	Mode       string   `json:"mode,omitempty"`
	Snapshot   string   `json:"snapshot,omitempty"`
	CustomUrls []string `json:"customUrls,omitempty"`
}

// ChainStep defines a build step
type ChainStep struct {
	Uses      string                `json:"uses"`
	With      *runtime.RawExtension `json:"with,omitempty"`
	Env       map[string]string     `json:"env,omitempty"`
	Resources ResourcesSpec         `json:"resources,omitempty"`
}

// ResourcesSpec defines resource requirements
type ResourcesSpec struct {
	CPU     string `json:"cpu,omitempty"`
	Memory  string `json:"memory,omitempty"`
	Storage string `json:"storage,omitempty"`
}

// ArtifactSpec defines desired artifact output
type ArtifactSpec struct {
	Format      string `json:"format"`
	Compression string `json:"compression,omitempty"`
	Size        string `json:"size,omitempty"`
}

// PolicyGatesSpec defines policy gates
type PolicyGatesSpec struct {
	RequireSBOM      bool     `json:"requireSBOM,omitempty"`
	RequireSigning   bool     `json:"requireSigning,omitempty"`
	MaxCriticalCVEs  int      `json:"maxCriticalCVEs,omitempty"`
	MaxHighCVEs      int      `json:"maxHighCVEs,omitempty"`
	LicenseAllowlist []string `json:"licenseAllowlist,omitempty"`
	CustomPolicies   []string `json:"customPolicies,omitempty"`
}

// PublishSpec defines publication targets
type PublishSpec struct {
	OCI           *OCISpec           `json:"oci,omitempty"`
	S3            *S3Spec            `json:"s3,omitempty"`
	CloudCatalogs []CloudCatalogSpec `json:"cloudCatalogs,omitempty"`
}

// OCISpec defines OCI registry publication
type OCISpec struct {
	Registry   string   `json:"registry"`
	Repository string   `json:"repository,omitempty"`
	Tags       []string `json:"tags,omitempty"`
}

// S3Spec defines S3 storage publication
type S3Spec struct {
	Bucket   string `json:"bucket"`
	Prefix   string `json:"prefix,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`
}

// CloudCatalogSpec defines cloud catalog publication
type CloudCatalogSpec struct {
	Provider string   `json:"provider"`
	Regions  []string `json:"regions,omitempty"`
	Public   bool     `json:"public,omitempty"`
}

// SystemImageStatus defines the observed state of SystemImage
type SystemImageStatus struct {
	Phase       string             `json:"phase,omitempty"`
	Conditions  []metav1.Condition `json:"conditions,omitempty"`
	BuildRun    *BuildRunSpec      `json:"buildRun,omitempty"`
	Artifacts   []ArtifactStatus   `json:"artifacts,omitempty"`
	ScanResults *ScanResultsStatus `json:"scanResults,omitempty"`
}

// BuildRunSpec defines build execution details
type BuildRunSpec struct {
	Name           string       `json:"name,omitempty"`
	Namespace      string       `json:"namespace,omitempty"`
	StartTime      *metav1.Time `json:"startTime,omitempty"`
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`
}

// ArtifactStatus defines produced artifact status
type ArtifactStatus struct {
	Format       string       `json:"format"`
	URL          string       `json:"url"`
	Size         int64        `json:"size,omitempty"`
	Checksum     ChecksumSpec `json:"checksum,omitempty"`
	SBOMRef      string       `json:"sbomRef,omitempty"`
	SignatureRef string       `json:"signatureRef,omitempty"`
}

// ChecksumSpec defines artifact checksum
type ChecksumSpec struct {
	Algorithm string `json:"algorithm"`
	Value     string `json:"value"`
}

// ScanResultsStatus defines PRISM scan results
type ScanResultsStatus struct {
	ScanID    string               `json:"scanId,omitempty"`
	Status    string               `json:"status,omitempty"`
	Summary   VulnerabilitySummary `json:"summary,omitempty"`
	ReportURL string               `json:"reportUrl,omitempty"`
}

// VulnerabilitySummary defines vulnerability counts
type VulnerabilitySummary struct {
	Critical int `json:"critical,omitempty"`
	High     int `json:"high,omitempty"`
	Medium   int `json:"medium,omitempty"`
	Low      int `json:"low,omitempty"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// SystemImage is the Schema for the systemimages API
type SystemImage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SystemImageSpec   `json:"spec,omitempty"`
	Status SystemImageStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// SystemImageList contains a list of SystemImage
type SystemImageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SystemImage `json:"items"`
}
