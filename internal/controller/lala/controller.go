// Package lala implements the controller for the Lala CRD.

package lala

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	lalav1alpha1 "github.com/einfachnuralex/minimal-controller/api/v1alpha1"
)

// LalaReconciler reconciles a Lala object.
type LalaReconciler struct {
	// client.Client is injected by the manager. In unit tests the manager may not set it,
	// so we lazily initialise it when nil.
	client.Client
	Scheme *runtime.Scheme // scheme for the API types
	Name   string          // instance identifier passed from CLI
}

// SetupWithManager registers the controller with the manager.
func (r *LalaReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// Ensure the reconciler has the manager's scheme and client for the test environment.
	if r.Scheme == nil {
		r.Scheme = mgr.GetScheme()
	}
	// Use the manager's client directly; this works both in real deployments and in envtest.
	if r.Client == nil {
		r.Client = mgr.GetClient()
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&lalav1alpha1.Lala{}).
		Named(r.Name).
		Complete(r)
}

// Reconcile contains the business logic.
func (r *LalaReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)
	obj := &lalav1alpha1.Lala{}
	if err := r.Get(ctx, req.NamespacedName, obj); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if obj.Status.InstanceID == "" {
		// Patch only status subresource
		patch := client.MergeFrom(obj.DeepCopy())
		obj.Status.InstanceID = r.Name
		if err := r.Status().Patch(ctx, obj, patch); err != nil {
			log.Error(err, "failed to patch status")
			return ctrl.Result{}, err
		}
		log.Info("status patched", "instanceID", r.Name)
	}
	return ctrl.Result{}, nil
}
