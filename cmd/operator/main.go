package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/einfachnuralex/minimal-controller/api/v1alpha1"
	"github.com/einfachnuralex/minimal-controller/internal/controller/lala"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
)

var (
	scheme = runtime.NewScheme()
	// flags populated by Cobra
	instance    string
	metricsAddr string
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Register core k8s types and our API scheme
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(v1alpha1.AddToScheme(scheme))
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "minimal-controller",
		Short: "A tiny example operator",
		RunE:  runOperator,
	}
	// Flags – same as before but now managed by Cobra
	cmd.PersistentFlags().StringVar(&instance, "instance", "", "Instance ID of operator (required)")
	cmd.PersistentFlags().StringVar(&metricsAddr, "metrics-bind-address", "0", "Metrics bind address")
	_ = cmd.MarkPersistentFlagRequired("instance")
	// expose version flag
	cmd.Version = version
	return cmd
}

// runOperator contains the original operator startup logic.
func runOperator(cmd *cobra.Command, _ []string) error {
	// logger – use same zap flags as before
	zapOpts := zap.Options{}
	//zapOpts.BindFlags(cmd.Flags())
	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&zapOpts)))

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		Metrics:                server.Options{BindAddress: metricsAddr},
		HealthProbeBindAddress: ":8081",
		LeaderElection:         true,
		LeaderElectionID:       "minimal-controller-leader-election",
	})
	if err != nil {
		return fmt.Errorf("cannot create manager: %w", err)
	}

	// Register the Lala controller
	if err := (&lala.LalaReconciler{Client: mgr.GetClient(), Scheme: mgr.GetScheme(), Name: instance}).SetupWithManager(mgr); err != nil {
		return fmt.Errorf("cannot add controller: %w", err)
	}

	// health/readiness probes
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return err
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return err
	}

	return mgr.Start(ctrl.SetupSignalHandler())
}

// Build‑time variables – set via -ldflags.
var (
	version   = "dev"
	gitCommit = "none"
	buildDate = "unknown"
)
