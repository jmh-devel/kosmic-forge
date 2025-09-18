package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// SystemImageSpec defines the desired state of SystemImage
type SystemImageSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	Distro      DistroSpec      `json:"distro,omitempty"`
	Sources     SourceSpec      `json:"sources,omitempty"`
	Chain       []ChainStep     `json:"chain,omitempty"`
	Artifacts   []ArtifactSpec  `json:"artifacts,omitempty"`
	KvmPolicy   string          `json:"kvmPolicy,omitempty"`
	Tests       []string        `json:"tests,omitempty"`
	PolicyGates PolicyGatesSpec `json:"policyGates,omitempty"`
	Publish     PublishSpec     `json:"publish,omitempty"`
}

type DistroSpec struct {
	Family  string   `json:"family,omitempty"`
	Release string   `json:"release,omitempty"`
	Arch    []string `json:"arch,omitempty"`
}

type SourceSpec struct {
	Repos   []string   `json:"repos,omitempty"`
	Mirrors MirrorSpec `json:"mirrors,omitempty"`
}

type MirrorSpec struct {
	Mode     string `json:"mode,omitempty"`
	Snapshot string `json:"snapshot,omitempty"`
}

type ChainStep struct {
	Uses string                 `json:"uses,omitempty"`
	With map[string]interface{} `json:"with,omitempty"`
}

type ArtifactSpec struct {
	Format string `json:"format,omitempty"`
}

type PolicyGatesSpec struct {
	RequireSBOM     bool `json:"requireSBOM,omitempty"`
	MaxCriticalCVEs int  `json:"maxCriticalCVEs,omitempty"`
}

type PublishSpec struct {
	OCI OCISpec `json:"oci,omitempty"`
	S3  S3Spec  `json:"s3,omitempty"`
}

type OCISpec struct {
	Registry string `json:"registry,omitempty"`
}

type S3Spec struct {
	Bucket string `json:"bucket,omitempty"`
}

// SystemImageStatus defines the observed state of SystemImage
type SystemImageStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	Phase     string           `json:"phase,omitempty"`
	Artifacts []ArtifactStatus `json:"artifacts,omitempty"`
}

type ArtifactStatus struct {
	Format string `json:"format,omitempty"`
	URL    string `json:"url,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// SystemImage is the Schema for the systemimages API
type SystemImage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SystemImageSpec   `json:"spec,omitempty"`
	Status SystemImageStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// SystemImageList contains a list of SystemImage
type SystemImageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SystemImage `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SystemImage{}, &SystemImageList{})
}
