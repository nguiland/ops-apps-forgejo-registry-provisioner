package main

import (
	"fmt"
	"os"

	registryv1alpha1 "github.com/nguiland/platform-apps-forgejo-registry-provisioner/api/v1alpha1"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/config"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/controller"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/selection"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := config.Parse(args)
	if err != nil {
		return fmt.Errorf("Could not parse configuration: %w", err)
	}

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&cfg.Zap)))
	klog.SetLogger(log.Log.WithName("klog"))

	scheme, err := registerTypes()
	if err != nil {
		return fmt.Errorf("Could not register API types with the runtime scheme: %w", err)
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                  scheme,
		Metrics:                 metricsserver.Options{BindAddress: cfg.MetricsBindAddress},
		HealthProbeBindAddress:  cfg.HealthProbeBindAddress,
		LeaderElection:          cfg.LeaderElection,
		LeaderElectionID:        "leader.registry.nguiland.org",
		LeaderElectionNamespace: cfg.Namespace,
		Cache:                   configureCache(),
	})
	if err != nil {
		return fmt.Errorf("Could not create controller manager: %w", err)
	}

	mgrClient := mgr.GetClient()

	namespaceReconciler := &controller.NamespaceReconciler{
		Client:    mgrClient,
		Scheme:    scheme,
		TenantKey: cfg.NamespaceConfig.TenantKey,
	}

	if err := namespaceReconciler.SetupWithManager(mgr); err != nil {
		return fmt.Errorf("Could not set up namespace reconciler: %w", err)
	}

	registryReconciler := &controller.RegistryReconciler{
		Client:    mgrClient,
		APIReader: mgr.GetAPIReader(),
		Scheme:    scheme,
		Config:    cfg,
	}

	if err := registryReconciler.SetupWithManager(mgr); err != nil {
		return fmt.Errorf("Could not set up registry reconciler: %w", err)
	}

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return err
	}

	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return err
	}

	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		return fmt.Errorf("Could not start manager: %w", err)
	}

	return nil
}

func registerTypes() (*runtime.Scheme, error) {
	scheme := runtime.NewScheme()

	if err := corev1.AddToScheme(scheme); err != nil {
		return nil, fmt.Errorf("Could not register core Kubernetes API types: %w", err)
	}

	if err := registryv1alpha1.AddToScheme(scheme); err != nil {
		return nil, fmt.Errorf("Could not register registry API types: %w", err)
	}

	return scheme, nil
}

func configureCache() cache.Options {
	requirement, _ := labels.NewRequirement(controller.ManagedOutputLabel, selection.Exists, nil)
	return cache.Options{
		ByObject: map[client.Object]cache.ByObject{
			&corev1.Secret{}: {Label: labels.NewSelector().Add(*requirement)},
		},
	}
}
