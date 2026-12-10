package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DashboardAppSpec defines the desired state of DashboardApp
type DashboardAppSpec struct {
	// Name is the display name of the application
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// URL is the application URL
	// +kubebuilder:validation:Required
	URL string `json:"url"`

	// Category groups the app in the dashboard (free-form string, e.g. media, ai, automation, storage)
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Category string `json:"category"`

	// Icon is the raw SVG string for the app icon. It is rendered by the
	// dashboard as an inert image, so these limits are defence in depth, best effort: a size
	// cap, and no script element, event-handler attribute or javascript: URL (an
	// encoded javascript: or an srcdoc passes; the inert render is the real control).
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MaxLength=16384
	// +kubebuilder:validation:XValidation:rule="!self.matches('(?i)(<script|[^a-z0-9_:.-]on[a-z]+\\\\s*=|javascript:)')",message="icon must not contain a script element, an on*= event attribute or a javascript: URL"
	Icon string `json:"icon"`

	// Groups defines which LDAP/OIDC groups can see this app (OR logic)
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	Groups []string `json:"groups"`

	// Priority controls sort order within a category (lower = first)
	// +kubebuilder:default=100
	// +optional
	Priority int `json:"priority,omitempty"`
}

// DashboardAppStatus defines the observed state of DashboardApp
type DashboardAppStatus struct {
	// Ready indicates if the app has been synced to the ConfigMap
	Ready bool `json:"ready,omitempty"`

	// LastSyncedAt is the timestamp of the last successful sync
	LastSyncedAt *metav1.Time `json:"lastSyncedAt,omitempty"`

	// ObservedGeneration is the generation of the DashboardApp spec that was
	// last reconciled. If it matches metadata.generation, the spec has been
	// fully processed and the controller can skip redundant work.
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Conditions represent the current state of the DashboardApp
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=dapp
// +kubebuilder:printcolumn:name="Name",type=string,JSONPath=`.spec.name`
// +kubebuilder:printcolumn:name="Category",type=string,JSONPath=`.spec.category`
// +kubebuilder:printcolumn:name="Ready",type=boolean,JSONPath=`.status.ready`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// DashboardApp is the Schema for the dashboardapps API
type DashboardApp struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   DashboardAppSpec   `json:"spec,omitempty"`
	Status DashboardAppStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// DashboardAppList contains a list of DashboardApp
type DashboardAppList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []DashboardApp `json:"items"`
}

func init() {
	SchemeBuilder.Register(&DashboardApp{}, &DashboardAppList{})
}
