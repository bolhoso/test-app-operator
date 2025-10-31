package controller

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	lucasAppV1 "applications.bolhoso.github.io/api/v1"
	lucasAppKubeUtils "applications.bolhoso.github.io/kube"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

// Register LucasApp and only the Kubernetes types we need
func init() {
	// Register only specific Kubernetes types
	utilruntime.Must(appsv1.AddToScheme(scheme))
	utilruntime.Must(corev1.AddToScheme(scheme))
	
	// Register custom types
	utilruntime.Must(lucasAppV1.AddToScheme(scheme))
}

// Reconciler struct to handle the reconciliation logic
type Reconciler struct {
	client.Client
	scheme     *runtime.Scheme
	kubeClient *kubernetes.Clientset
}

func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx).WithValues("application", req.NamespacedName) // Create contextual logger
	log.Info("reconciling application")

	// Fetch the Application resource by name and namespace
	var application lucasAppV1.LucasApp
	if err := r.Client.Get(ctx, req.NamespacedName, &application); err != nil {
		// If resource is not found, attempt to clean up associated resources
		if k8serrors.IsNotFound(err) {
			err = lucasAppKubeUtils.DeleteApplication(ctx, req, r.kubeClient)
			if err != nil {
				return ctrl.Result{}, fmt.Errorf("couldn't delete resources: %s", err)
			}
			return ctrl.Result{}, nil
		}
	}

	// Create or update the Kubernetes deployment for the Application resource
	if err := lucasAppKubeUtils.ApplyApplication(ctx, req, application, r.kubeClient, r.scheme); err != nil {
		return ctrl.Result{}, fmt.Errorf("couldn't create or update deployment: %s", err)
	}

	return ctrl.Result{}, nil // Reconcile completed successfully
}

// RunController initializes and starts the Kubernetes controller
func RunController() {
	var (
		config *rest.Config
		err    error
	)

	// Determine the kubeconfig file path (used for local development)
	kubeconfigFilePath := filepath.Join(homedir.HomeDir(), ".kube", "config")
	if _, err := os.Stat(kubeconfigFilePath); errors.Is(err, os.ErrNotExist) {
		// If kubeconfig does not exist, try to use in-cluster configuration
		config, err = rest.InClusterConfig()
		if err != nil {
			panic(err.Error()) // Exit if no valid configuration is found
		}
	} else {
		// Load configuration from kubeconfig file
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfigFilePath)
		if err != nil {
			panic(err.Error())
		}
	}

	// Create a Kubernetes clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err.Error())
	}

	// Set up the logger for the controller
	ctrl.SetLogger(zap.New())

	// Create a new manager for the controller
	mgr, err := ctrl.NewManager(config, ctrl.Options{
		Scheme: scheme,
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	// Create and register the reconciler with the manager
	err = ctrl.NewControllerManagedBy(mgr).
		For(&lucasAppV1.LucasApp{}). // Specify the resource type the controller manages
		Owns(&appsv1.Deployment{}).  // Watch deployments owned by LucasApp
		Owns(&corev1.Service{}).     // Watch services owned by LucasApp
		Complete(&Reconciler{
			Client:     mgr.GetClient(), // Use manager's client
			scheme:     mgr.GetScheme(), // Use manager's scheme
			kubeClient: clientset,       // Use clientset for direct API calls
		})

	if err != nil {
		setupLog.Error(err, "unable to create controller")
		os.Exit(1)
	}

	// Start the manager and handle graceful shutdown
	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "error running manager")
		os.Exit(1)
	}
}
