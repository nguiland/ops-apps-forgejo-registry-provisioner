package controller

import (
	"context"
	"fmt"

	registryv1alpha1 "github.com/nguiland/platform-apps-forgejo-registry-provisioner/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type NamespaceReconciler struct {
	client.Client
	Scheme    *runtime.Scheme
	TenantKey string
}

var _ reconcile.Reconciler = &NamespaceReconciler{}

func (r *NamespaceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	namespace := &corev1.Namespace{}
	if err := r.Get(ctx, req.NamespacedName, namespace); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if namespace.Labels[r.TenantKey] == "" {
		return ctrl.Result{}, nil
	}
	dockerEnabled, err := namespaceOutputEnabled(namespace, dockerOutputAnnotation)
	if err != nil {
		return ctrl.Result{}, err
	}
	mavenEnabled, err := namespaceOutputEnabled(namespace, mavenOutputAnnotation)
	if err != nil {
		return ctrl.Result{}, err
	}
	npmEnabled, err := namespaceOutputEnabled(namespace, npmOutputAnnotation)
	if err != nil {
		return ctrl.Result{}, err
	}

	resource := &registryv1alpha1.ForgejoRegistryCredentials{
		ObjectMeta: metav1.ObjectMeta{
			Name:      registryResourceName,
			Namespace: namespace.Name,
		},
	}
	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, resource, func() error {
		if resource.Spec.CredentialsSecret.Name == "" {
			resource.Spec.CredentialsSecret.Name = canonicalSecretName
		}
		resource.Spec.Outputs.Docker.Enabled = dockerEnabled
		resource.Spec.Outputs.Maven.Enabled = mavenEnabled
		resource.Spec.Outputs.NPM.Enabled = npmEnabled
		if err := controllerutil.SetControllerReference(
			namespace,
			resource,
			r.Scheme,
			controllerutil.WithBlockOwnerDeletion(false),
		); err != nil {
			return fmt.Errorf("Could not set namespace owner reference: %w", err)
		}
		return nil
	})
	if apierrors.IsAlreadyExists(err) {
		return ctrl.Result{}, nil
	}
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("Could not ensure registry resource for namespace %q: %w", namespace.Name, err)
	}
	return ctrl.Result{}, nil
}

func namespaceOutputEnabled(namespace *corev1.Namespace, annotation string) (*bool, error) {
	value, exists := namespace.Annotations[annotation]
	if !exists {
		return nil, nil
	}

	var enabled bool
	switch value {
	case "true":
		enabled = true
	case "false":
		enabled = false
	default:
		return nil, fmt.Errorf("Namespace annotation %q must be \"true\" or \"false\", got %q", annotation, value)
	}

	return &enabled, nil
}

func (r *NamespaceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Namespace{}).
		Complete(r)
}
