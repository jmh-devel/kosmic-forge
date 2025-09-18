package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BuilderPluginSpec defines the desired state of BuilderPlugin
type BuilderPluginSpec struct {
	DisplayName  string                 `json:"displayName"`
	Description  string                 `json:"description,omitempty"`
	Version      string                 `json:"version,omitempty"`
	Image        string                 `json:"image"`
	Entrypoint   []string               `json:"entrypoint,omitempty"`
	Capabilities BuilderCapabilities    `json:"capabilities"`
	Parameters   map[string]interface{} `json:"parameters,omitempty"`
	Resources    ResourceRequirements   `json:"resources,omitempty"`
	HealthCheck  *HealthCheckSpec       `json:"healthCheck,omitempty"`
	Caching      *CachingSpec           `json:"caching,omitempty"`
}

// BuilderCapabilities defines builder capabilities
type BuilderCapabilities struct {
	Formats            []string `json:"formats,omitempty"`
	DistroFamilies     []string `json:"distroFamilies,omitempty"`
	Architectures      []string `json:"architectures,omitempty"`
	RequiresKVM        bool     `json:"requiresKVM,omitempty"`
	RequiresPrivileged bool     `json:"requiresPrivileged,omitempty"`
	RequiresNetworking bool     `json:"requiresNetworking,omitempty"`
}

// ResourceRequirements defines resource requests and limits
type ResourceRequirements struct {
	Requests ResourceList `json:"requests,omitempty"`
	Limits   ResourceList `json:"limits,omitempty"`
}

// ResourceList defines resource quantities
type ResourceList struct {
	CPU     string `json:"cpu,omitempty"`
	Memory  string `json:"memory,omitempty"`
	Storage string `json:"storage,omitempty"`
}

// HealthCheckSpec defines health check configuration
type HealthCheckSpec struct {
	Command          []string `json:"command,omitempty"`
	IntervalSeconds  int32    `json:"intervalSeconds,omitempty"`
	TimeoutSeconds   int32    `json:"timeoutSeconds,omitempty"`
	FailureThreshold int32    `json:"failureThreshold,omitempty"`
}

// CachingSpec defines caching configuration
type CachingSpec struct {
	Enabled  bool   `json:"enabled,omitempty"`
	CacheKey string `json:"cacheKey,omitempty"`
	TTL      string `json:"ttl,omitempty"`
}

// BuilderPluginStatus defines the observed state of BuilderPlugin
type BuilderPluginStatus struct {
	Phase      string             `json:"phase,omitempty"`
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	UsageCount int32              `json:"usageCount,omitempty"`
	LastUsed   *metav1.Time       `json:"lastUsed,omitempty"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// BuilderPlugin is the Schema for the builderplugins API
type BuilderPlugin struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BuilderPluginSpec   `json:"spec,omitempty"`
	Status BuilderPluginStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// BuilderPluginList contains a list of BuilderPlugin
type BuilderPluginList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BuilderPlugin `json:"items"`
}
