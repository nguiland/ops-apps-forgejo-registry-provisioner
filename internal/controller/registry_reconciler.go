package controller

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	registryv1alpha1 "github.com/nguiland/platform-apps-forgejo-registry-provisioner/api/v1alpha1"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/config"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/forgejo"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type RegistryReconciler struct {
	client.Client
	APIReader client.Reader
	Scheme    *runtime.Scheme
	Config    config.Config
}

var _ reconcile.Reconciler = &RegistryReconciler{}

func (r *RegistryReconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	resource := &registryv1alpha1.ForgejoRegistryCredentials{}
	if err := r.Get(ctx, req.NamespacedName, resource); err != nil {
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}
	if resource.Name != registryResourceName {
		return r.setFailure(ctx, resource, "InvalidConfiguration", "ForgejoRegistryCredentials must be named registry")
	}
	namespace := &corev1.Namespace{}
	if err := r.Get(ctx, types.NamespacedName{Name: resource.Namespace}, namespace); err != nil {
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}
	tenant := strings.TrimSpace(namespace.Labels[r.Config.NamespaceConfig.TenantKey])
	if tenant == "" {
		return r.setFailure(ctx, resource, reasonTenantMissing, "Namespace does not have the configured tenant label")
	}
	if err := validateResourceSpec(resource, r.Config.Registry.Endpoints); err != nil {
		return r.setFailure(ctx, resource, "InvalidConfiguration", err.Error())
	}
	identity, err := newNamespaceIdentity(namespace.Name, tenant)
	if err != nil {
		return r.setFailure(ctx, resource, reasonFailed, err.Error())
	}

	adminSecret := &corev1.Secret{}
	ref := r.Config.Forgejo.AdministratorCredentialsSecret
	if err := r.APIReader.Get(ctx, types.NamespacedName{
		Namespace: ref.Namespace,
		Name:      ref.Name,
	}, adminSecret); err != nil {
		return r.setFailure(ctx, resource, reasonFailed, fmt.Sprintf("Could not read administrator Secret %s/%s: %v", ref.Namespace, ref.Name, err))
	}
	adminUser := strings.TrimSpace(string(adminSecret.Data[usernameKey]))
	adminPassword := string(adminSecret.Data[passwordKey])
	if adminUser == "" || strings.TrimSpace(adminPassword) == "" {
		return r.setFailure(ctx, resource, reasonFailed, "Administrator Secret must contain non-empty username and password keys")
	}

	api := forgejo.New(r.Config.Forgejo.APIURL, adminUser, adminPassword)
	pat, err := r.ensureForgejoIdentity(ctx, api, resource, identity)
	if err != nil {
		return r.setFailure(ctx, resource, reasonFailed, err.Error())
	}
	if err := r.reconcileSecrets(ctx, resource, identity, pat); err != nil {
		return r.setFailure(ctx, resource, reasonSecretFailed, err.Error())
	}
	if err := r.setReady(ctx, resource, identity); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{RequeueAfter: r.Config.Controller.ReconcileInterval.Duration}, nil
}

func (r *RegistryReconciler) ensureForgejoIdentity(ctx context.Context, api *forgejo.Client, resource *registryv1alpha1.ForgejoRegistryCredentials, identity namespaceIdentity) (string, error) {
	sharedOrganization := r.Config.Registry.SharedOrganization
	if err := api.EnsurePrivateSharedOrganization(ctx, sharedOrganization); err != nil {
		return "", err
	}
	usesSharedOrganization := strings.EqualFold(identity.Organization, sharedOrganization)
	if !usesSharedOrganization {
		if err := api.EnsurePrivateOrganization(ctx, identity.Organization, resource.Namespace); err != nil {
			return "", err
		}
	}
	if err := api.EnsureUser(ctx, identity.Account, identity.Account+forgejoEmailSuffix, resource.Namespace); err != nil {
		return "", err
	}
	if err := api.VerifyNotOrganizationOwner(ctx, identity.Organization, identity.Account); err != nil {
		return "", err
	}
	publisherID, err := api.EnsurePublisherTeam(ctx, identity.Organization, r.Config.Registry.PublisherTeam, resource.Namespace)
	if err != nil {
		return "", err
	}
	if err := api.EnsureTeamMembership(ctx, publisherID, identity.Account); err != nil {
		return "", err
	}

	if !usesSharedOrganization {
		if err := api.VerifyNotOrganizationOwner(ctx, sharedOrganization, identity.Account); err != nil {
			return "", err
		}
	}
	sharedReaderID, err := api.EnsureSharedReaderTeam(ctx, sharedOrganization, r.Config.Registry.SharedReaderTeam)
	if err != nil {
		return "", err
	}
	if !usesSharedOrganization {
		if err := api.EnsureTeamMembership(ctx, sharedReaderID, identity.Account); err != nil {
			return "", err
		}
	}

	return r.ensurePersonalAccessToken(ctx, api, resource, identity)
}

func (r *RegistryReconciler) ensurePersonalAccessToken(ctx context.Context, admin *forgejo.Client, resource *registryv1alpha1.ForgejoRegistryCredentials, identity namespaceIdentity) (string, error) {
	secretName := resource.Spec.CredentialsSecret.Name
	if secretName == "" {
		secretName = canonicalSecretName
	}
	current := &corev1.Secret{}
	err := r.APIReader.Get(ctx, types.NamespacedName{
		Namespace: resource.Namespace,
		Name:      secretName,
	}, current)
	if err == nil {
		if metav1.IsControlledBy(current, resource) {
			if len(current.Data[passwordKey]) > 0 && string(current.Data[usernameKey]) == identity.Account {
				return string(current.Data[passwordKey]), nil
			}
		} else if !isAdoptableBootstrapSecret(current, resource.Namespace) {
			return "", fmt.Errorf("Canonical credentials Secret %s/%s already exists and is not owned by this resource", resource.Namespace, secretName)
		}
	}
	if err != nil && !apierrors.IsNotFound(err) {
		return "", fmt.Errorf("Could not read canonical credentials Secret: %w", err)
	}

	pat, err := admin.CreatePersonalAccessToken(ctx, identity.Account, packageRegistryTokenName)
	if err != nil {
		return "", err
	}
	return pat, nil
}

func (r *RegistryReconciler) createOrUpdateSecret(ctx context.Context, owner *registryv1alpha1.ForgejoRegistryCredentials, desired *corev1.Secret) error {
	current := &corev1.Secret{}
	key := types.NamespacedName{
		Namespace: desired.Namespace,
		Name:      desired.Name,
	}
	err := r.APIReader.Get(ctx, key, current)
	if apierrors.IsNotFound(err) {
		if owner != nil {
			if err := controllerutil.SetControllerReference(
				owner,
				desired,
				r.Scheme,
				controllerutil.WithBlockOwnerDeletion(false),
			); err != nil {
				return err
			}
		}
		return r.Create(ctx, desired)
	}
	if err != nil {
		return err
	}
	return r.updateExistingSecret(ctx, owner, current, desired)
}

func (r *RegistryReconciler) updateExistingSecret(
	ctx context.Context,
	owner *registryv1alpha1.ForgejoRegistryCredentials,
	current *corev1.Secret,
	desired *corev1.Secret,
) error {
	controlled := owner != nil && metav1.IsControlledBy(current, owner)
	if owner != nil && !controlled && !isAdoptableBootstrapSecret(current, owner.Namespace) {
		return fmt.Errorf("Secret %s/%s already exists and is not owned by this resource", desired.Namespace, desired.Name)
	}
	labels := mergeLabels(current.Labels, desired.Labels)
	annotations := withoutBootstrapAnnotation(current.Annotations)
	if (owner == nil || controlled) &&
		current.Type == desired.Type &&
		reflect.DeepEqual(current.Data, desired.Data) &&
		reflect.DeepEqual(current.Labels, labels) &&
		reflect.DeepEqual(current.Annotations, annotations) {
		return nil
	}
	current.Type = desired.Type
	current.Data = desired.Data
	current.Labels = labels
	current.Annotations = annotations
	if owner != nil {
		if err := controllerutil.SetControllerReference(
			owner,
			current,
			r.Scheme,
			controllerutil.WithBlockOwnerDeletion(false),
		); err != nil {
			return err
		}
	}
	return r.Update(ctx, current)
}

func isAdoptableBootstrapSecret(secret *corev1.Secret, namespace string) bool {
	if secret == nil || metav1.GetControllerOf(secret) != nil {
		return false
	}
	return secret.Annotations[bootstrapNamespaceAnnotation] == namespace
}

func withoutBootstrapAnnotation(current map[string]string) map[string]string {
	if _, exists := current[bootstrapNamespaceAnnotation]; !exists {
		return current
	}
	annotations := make(map[string]string, len(current)-1)
	for k, v := range current {
		if k != bootstrapNamespaceAnnotation {
			annotations[k] = v
		}
	}
	if len(annotations) == 0 {
		return nil
	}
	return annotations
}

func mergeLabels(current map[string]string, desired map[string]string) map[string]string {
	merged := make(map[string]string, len(current)+len(desired))
	for k, v := range current {
		merged[k] = v
	}
	for k, v := range desired {
		merged[k] = v
	}
	return merged
}

func (r *RegistryReconciler) setReady(ctx context.Context, resource *registryv1alpha1.ForgejoRegistryCredentials, identity namespaceIdentity) error {
	previousStatus := resource.Status
	previousStatus.Conditions = append([]metav1.Condition(nil), resource.Status.Conditions...)
	resource.Status.ObservedGeneration = resource.Generation
	resource.Status.TenantName = identity.Tenant
	resource.Status.OrganizationName = identity.Organization
	resource.Status.AccountName = identity.Account
	resource.Status.PublisherTeamName = r.Config.Registry.PublisherTeam
	meta.SetStatusCondition(&resource.Status.Conditions, metav1.Condition{
		Type:               readyCondition,
		Status:             metav1.ConditionTrue,
		Reason:             reasonSucceeded,
		Message:            "Forgejo package registry credentials are ready.",
		ObservedGeneration: resource.Generation,
	})
	if reflect.DeepEqual(previousStatus, resource.Status) {
		return nil
	}
	return r.Status().Update(ctx, resource)
}

func (r *RegistryReconciler) setFailure(ctx context.Context, resource *registryv1alpha1.ForgejoRegistryCredentials, reason, message string) (reconcile.Result, error) {
	previousStatus := resource.Status
	previousStatus.Conditions = append([]metav1.Condition(nil), resource.Status.Conditions...)
	resource.Status.ObservedGeneration = resource.Generation
	meta.SetStatusCondition(&resource.Status.Conditions, metav1.Condition{
		Type:               readyCondition,
		Status:             metav1.ConditionFalse,
		Reason:             reason,
		Message:            message,
		ObservedGeneration: resource.Generation,
	})
	if reflect.DeepEqual(previousStatus, resource.Status) {
		return reconcile.Result{RequeueAfter: r.Config.Controller.RetryInterval.Duration}, nil
	}
	if err := r.Status().Update(ctx, resource); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{RequeueAfter: r.Config.Controller.RetryInterval.Duration}, nil
}

func (r *RegistryReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&registryv1alpha1.ForgejoRegistryCredentials{}).
		Owns(&corev1.Secret{}).
		Watches(&corev1.Namespace{}, handler.EnqueueRequestsFromMapFunc(func(_ context.Context, obj client.Object) []reconcile.Request {
			return []reconcile.Request{{
				NamespacedName: types.NamespacedName{
					Namespace: obj.GetName(),
					Name:      registryResourceName,
				},
			}}
		})).
		Complete(r)
}
