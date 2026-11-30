// +kubebuilder:rbac:groups=registry.nguiland.org,resources=forgejoregistrycredentials,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=registry.nguiland.org,resources=forgejoregistrycredentials/status,verbs=get;update;patch
// +kubebuilder:rbac:groups="",resources=namespaces,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=coordination.k8s.io,resources=leases,verbs=get;list;watch;create;update;patch;delete

package controller
