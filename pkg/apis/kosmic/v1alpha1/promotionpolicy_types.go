package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// PromotionPolicySpec defines the desired state of PromotionPolicy
type PromotionPolicySpec struct {
	DisplayName     string              `json:"displayName"`
	Description     string              `json:"description,omitempty"`
	Channels        []PromotionChannel  `json:"channels"`
	Notifications   NotificationSpec    `json:"notifications,omitempty"`
	RetentionPolicy RetentionPolicySpec `json:"retentionPolicy,omitempty"`
}

// PromotionChannel defines a promotion channel
type PromotionChannel struct {
	Name        string       `json:"name"`
	DisplayName string       `json:"displayName,omitempty"`
	Order       int32        `json:"order"`
	AutoPromote bool         `json:"autoPromote,omitempty"`
	Gates       ChannelGates `json:"gates,omitempty"`
}

// ChannelGates defines promotion gates
type ChannelGates struct {
	RequireSBOM        bool              `json:"requireSBOM,omitempty"`
	RequireSigning     bool              `json:"requireSigning,omitempty"`
	RequireAttestation bool              `json:"requireAttestation,omitempty"`
	MaxCriticalCVEs    int32             `json:"maxCriticalCVEs,omitempty"`
	MaxHighCVEs        int32             `json:"maxHighCVEs,omitempty"`
	MaxMediumCVEs      int32             `json:"maxMediumCVEs,omitempty"`
	LicensePolicy      LicensePolicySpec `json:"licensePolicy,omitempty"`
	TestSuites         []string          `json:"testSuites,omitempty"`
	CustomPolicies     []CustomPolicy    `json:"customPolicies,omitempty"`
	Approvals          []ApprovalSpec    `json:"approvals,omitempty"`
}

// LicensePolicySpec defines license policy
type LicensePolicySpec struct {
	Mode            string   `json:"mode,omitempty"`
	AllowedLicenses []string `json:"allowedLicenses,omitempty"`
	BlockedLicenses []string `json:"blockedLicenses,omitempty"`
}

// CustomPolicy defines a custom policy rule
type CustomPolicy struct {
	Name     string `json:"name"`
	Policy   string `json:"policy"`
	Severity string `json:"severity,omitempty"`
}

// ApprovalSpec defines manual approval requirement
type ApprovalSpec struct {
	Name      string   `json:"name"`
	Approvers []string `json:"approvers"`
	Required  bool     `json:"required,omitempty"`
}

// NotificationSpec defines notification configuration
type NotificationSpec struct {
	Slack SlackNotificationSpec `json:"slack,omitempty"`
	Email EmailNotificationSpec `json:"email,omitempty"`
}

// SlackNotificationSpec defines Slack notifications
type SlackNotificationSpec struct {
	Enabled bool     `json:"enabled,omitempty"`
	Webhook string   `json:"webhook,omitempty"`
	Channel string   `json:"channel,omitempty"`
	Events  []string `json:"events,omitempty"`
}

// EmailNotificationSpec defines email notifications
type EmailNotificationSpec struct {
	Enabled    bool     `json:"enabled,omitempty"`
	Recipients []string `json:"recipients,omitempty"`
	Events     []string `json:"events,omitempty"`
}

// RetentionPolicySpec defines retention policies by channel
type RetentionPolicySpec struct {
	Dev  RetentionSettings `json:"dev,omitempty"`
	Test RetentionSettings `json:"test,omitempty"`
	Prod RetentionSettings `json:"prod,omitempty"`
}

// RetentionSettings defines retention settings
type RetentionSettings struct {
	MaxAge   string `json:"maxAge,omitempty"`
	MaxCount int32  `json:"maxCount,omitempty"`
}

// PromotionPolicyStatus defines the observed state of PromotionPolicy
type PromotionPolicyStatus struct {
	Conditions     []metav1.Condition `json:"conditions,omitempty"`
	ActiveChannels []string           `json:"activeChannels,omitempty"`
	LastPromotion  *PromotionInfo     `json:"lastPromotion,omitempty"`
}

// PromotionInfo defines information about a promotion
type PromotionInfo struct {
	SystemImage string       `json:"systemImage"`
	Channel     string       `json:"channel"`
	Timestamp   *metav1.Time `json:"timestamp"`
	Status      string       `json:"status"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// PromotionPolicy is the Schema for the promotionpolicies API
type PromotionPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PromotionPolicySpec   `json:"spec,omitempty"`
	Status PromotionPolicyStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// PromotionPolicyList contains a list of PromotionPolicy
type PromotionPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PromotionPolicy `json:"items"`
}
