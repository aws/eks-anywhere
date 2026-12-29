/*
Copyright 2023.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controllers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	kerrors "k8s.io/apimachinery/pkg/util/errors"
	bootstrapv1beta2 "sigs.k8s.io/cluster-api/api/bootstrap/kubeadm/v1beta2"
	controlplanev1beta2 "sigs.k8s.io/cluster-api/api/controlplane/kubeadm/v1beta2"
	clusterv1beta2 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/controllers/external"
	"sigs.k8s.io/cluster-api/util/annotations"
	"sigs.k8s.io/cluster-api/util/patch"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	anywherev1 "github.com/aws/eks-anywhere/pkg/api/v1alpha1"
	"github.com/aws/eks-anywhere/pkg/constants"
	eksasemver "github.com/aws/eks-anywhere/pkg/semver"
)

// controlPlaneUpgradeFinalizerName is the finalizer added to NodeUpgrade objects to handle deletion.
const (
	controlPlaneUpgradeFinalizerName      = "controlplaneupgrades.anywhere.eks.amazonaws.com/finalizer"
	kubeadmClusterConfigurationAnnotation = "controlplane.cluster.x-k8s.io/kubeadm-cluster-configuration"
	cloneFromNameAnnotationInfraMachine   = "cluster.x-k8s.io/cloned-from-name"
	kubeVipStaticPodPath                  = "/etc/kubernetes/manifests/kube-vip.yaml"
)

// ControlPlaneUpgradeReconciler reconciles a ControlPlaneUpgradeReconciler object.
type ControlPlaneUpgradeReconciler struct {
	client               client.Client
	remoteClientRegistry RemoteClientRegistry
	log                  logr.Logger
}

// NewControlPlaneUpgradeReconciler returns a new instance of ControlPlaneUpgradeReconciler.
func NewControlPlaneUpgradeReconciler(client client.Client, remoteClientRegistry RemoteClientRegistry) *ControlPlaneUpgradeReconciler {
	return &ControlPlaneUpgradeReconciler{
		client:               client,
		remoteClientRegistry: remoteClientRegistry,
		log:                  ctrl.Log.WithName("ControlPlaneUpgradeController"),
	}
}

//+kubebuilder:rbac:groups=anywhere.eks.amazonaws.com,resources=controlplaneupgrades,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=anywhere.eks.amazonaws.com,resources=controlplaneupgrades/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=anywhere.eks.amazonaws.com,resources=controlplaneupgrades/finalizers,verbs=update
//+kubebuilder:rbac:groups=bootstrap.cluster.x-k8s.io,resources=kubeadmconfigs,verbs=get;list;watch;update;patch
//+kubebuilder:rbac:groups=infrastructure.cluster.x-k8s.io,resources=tinkerbellmachines;vspheremachines,verbs=get;list;update;patch
//+kubebuilder:rbac:groups=apiextensions.k8s.io,resources=customresourcedefinitions,verbs=get;list;watch

// Reconcile reconciles a ControlPlaneUpgrade object.
// nolint:gocyclo
func (r *ControlPlaneUpgradeReconciler) Reconcile(ctx context.Context, req ctrl.Request) (result ctrl.Result, reterr error) {
	log := r.log.WithValues("ControlPlaneUpgrade", req.NamespacedName)

	log.Info("Reconciling ControlPlaneUpgrade object")
	cpUpgrade := &anywherev1.ControlPlaneUpgrade{}
	if err := r.client.Get(ctx, req.NamespacedName, cpUpgrade); err != nil {
		if apierrors.IsNotFound(err) {
			return reconcile.Result{}, err
		}
		return ctrl.Result{}, err
	}

	patchHelper, err := patch.NewHelper(cpUpgrade, r.client)
	if err != nil {
		return ctrl.Result{}, err
	}

	defer func() {
		err := r.updateStatus(ctx, log, cpUpgrade)
		if err != nil {
			reterr = kerrors.NewAggregate([]error{reterr, err})
		}

		// Always attempt to patch the object and status after each reconciliation.
		patchOpts := []patch.Option{}

		// We want the observedGeneration to indicate, that the status shown is up-to-date given the desired spec of the same generation.
		// However, if there is an error while updating the status, we may get a partial status update, In this case,
		// a partially updated status is not considered up to date, so we should not update the observedGeneration

		// Patch ObservedGeneration only if the reconciliation completed without error
		if reterr == nil {
			patchOpts = append(patchOpts, patch.WithStatusObservedGeneration{})
		}
		// Always attempt to patch the object and status after each reconciliation.
		if err := patchHelper.Patch(ctx, cpUpgrade, patchOpts...); err != nil {
			reterr = kerrors.NewAggregate([]error{reterr, err})
		}

		// Only requeue if we are not already re-queueing and the Cluster ready condition is false.
		// We do this to be able to update the status continuously until the cluster becomes ready,
		// since there might be changes in state of the world that don't trigger reconciliation requests

		if reterr == nil && !result.Requeue && result.RequeueAfter <= 0 && !cpUpgrade.Status.Ready {
			result = ctrl.Result{RequeueAfter: 10 * time.Second}
		}
	}()

	// Reconcile the NodeUpgrade deletion if the DeletionTimestamp is set.
	if !cpUpgrade.DeletionTimestamp.IsZero() {
		return r.reconcileDelete(ctx, log, cpUpgrade)
	}
	controllerutil.AddFinalizer(cpUpgrade, controlPlaneUpgradeFinalizerName)
	return r.reconcile(ctx, log, cpUpgrade)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ControlPlaneUpgradeReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&anywherev1.ControlPlaneUpgrade{}).
		Complete(r)
}

func (r *ControlPlaneUpgradeReconciler) reconcile(ctx context.Context, log logr.Logger, cpUpgrade *anywherev1.ControlPlaneUpgrade) (ctrl.Result, error) {
	var firstControlPlane bool
	rClient, err := r.remoteClientRegistry.GetClient(ctx, GetNamespacedNameType(cpUpgrade.Spec.ControlPlane.Name, cpUpgrade.Spec.ControlPlane.Namespace))
	if err != nil {
		return ctrl.Result{}, err
	}

	// return early if controlplane upgrade is already complete
	if cpUpgrade.Status.Ready {
		log.Info("All Control Plane nodes are upgraded")
		// check if kube-vip config map exists and clean it up
		if err := cleanupKubeVipCM(ctx, log, rClient); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	if err := namespaceOrCreate(ctx, rClient, log, constants.EksaSystemNamespace); err != nil {
		return ctrl.Result{}, nil
	}
	if err := createKubeVipCMIfNotExist(ctx, rClient, cpUpgrade); err != nil {
		return ctrl.Result{}, err
	}
	log.Info("Upgrading all Control Plane nodes")

	for idx, machineRef := range cpUpgrade.Spec.MachinesRequireUpgrade {
		firstControlPlane = idx == 0
		nodeUpgrade := nodeUpgrader(machineRef, cpUpgrade.Spec.KubernetesVersion, cpUpgrade.Spec.EtcdVersion, firstControlPlane)
		if err := r.client.Get(ctx, GetNamespacedNameType(nodeUpgraderName(machineRef.Name), constants.EksaSystemNamespace), nodeUpgrade); err != nil {
			if apierrors.IsNotFound(err) {
				if err := r.client.Create(ctx, nodeUpgrade); client.IgnoreAlreadyExists(err) != nil {
					return ctrl.Result{}, fmt.Errorf("failed to create node upgrader for machine %s:  %v", machineRef.Name, err)
				}
				return ctrl.Result{}, nil
			}
			return ctrl.Result{}, fmt.Errorf("getting node upgrader for machine %s: %v", machineRef.Name, err)
		}
		if !nodeUpgrade.Status.Completed {
			return ctrl.Result{}, nil
		}
	}
	return ctrl.Result{}, nil
}

func nodeUpgrader(machineRef corev1.ObjectReference, kubernetesVersion, etcdVersion string, firstControlPlane bool) *anywherev1.NodeUpgrade {
	return &anywherev1.NodeUpgrade{
		ObjectMeta: metav1.ObjectMeta{
			Name:      nodeUpgraderName(machineRef.Name),
			Namespace: constants.EksaSystemNamespace,
		},
		Spec: anywherev1.NodeUpgradeSpec{
			Machine: corev1.ObjectReference{
				Kind:      machineRef.Kind,
				Namespace: constants.EksaSystemNamespace,
				Name:      machineRef.Name,
			},
			KubernetesVersion:     kubernetesVersion,
			EtcdVersion:           &etcdVersion,
			FirstNodeToBeUpgraded: firstControlPlane,
		},
	}
}

func (r *ControlPlaneUpgradeReconciler) reconcileDelete(ctx context.Context, log logr.Logger, cpUpgrade *anywherev1.ControlPlaneUpgrade) (ctrl.Result, error) {
	log.Info("Reconcile ControlPlaneUpgrade deletion")

	for _, machineRef := range cpUpgrade.Spec.MachinesRequireUpgrade {
		nodeUpgrade := &anywherev1.NodeUpgrade{}
		if err := r.client.Get(ctx, GetNamespacedNameType(nodeUpgraderName(machineRef.Name), constants.EksaSystemNamespace), nodeUpgrade); err != nil {
			if apierrors.IsNotFound(err) {
				log.Info("Node Upgrader not found, skipping node upgrade deletion")
			} else {
				return ctrl.Result{}, fmt.Errorf("getting node upgrader for machine %s: %v", machineRef.Name, err)
			}
		} else {
			log.Info("Deleting node upgrader", "Machine", machineRef.Name)
			if err := r.client.Delete(ctx, nodeUpgrade); err != nil {
				return ctrl.Result{}, fmt.Errorf("deleting node upgrader: %v", err)
			}
		}
	}

	// Remove the finalizer on ControlPlaneUpgrade objext
	controllerutil.RemoveFinalizer(cpUpgrade, controlPlaneUpgradeFinalizerName)
	return ctrl.Result{}, nil
}

func (r *ControlPlaneUpgradeReconciler) updateStatus(ctx context.Context, log logr.Logger, cpUpgrade *anywherev1.ControlPlaneUpgrade) error {
	// When ControlPlaneUpgrade is fully deleted, we do not need to update the status. Without this check
	// the subsequent patch operations would fail if the status is updated after it is fully deleted.

	if !cpUpgrade.DeletionTimestamp.IsZero() && len(cpUpgrade.GetFinalizers()) == 0 {
		log.Info("ControlPlaneUpgrade is deleted, skipping status update")
		return nil
	}

	log.Info("Updating ControlPlaneUpgrade status")
	nodeUpgrade := &anywherev1.NodeUpgrade{}
	nodesUpgradeCompleted := 0
	nodesUpgradeRequired := len(cpUpgrade.Spec.MachinesRequireUpgrade)
	for _, machineRef := range cpUpgrade.Spec.MachinesRequireUpgrade {
		if err := r.client.Get(ctx, GetNamespacedNameType(nodeUpgraderName(machineRef.Name), constants.EksaSystemNamespace), nodeUpgrade); err != nil {
			if apierrors.IsNotFound(err) {
				continue
			}
			return fmt.Errorf("getting node upgrader for machine %s: %v", machineRef.Name, err)
		}
		if nodeUpgrade.Status.Completed {
			if err := r.updateResources(ctx, log, cpUpgrade, nodeUpgrade); err != nil {
				return err
			}
			nodesUpgradeCompleted++
			nodesUpgradeRequired--
		}
	}
	log.Info("Control Plane Nodes ready", "upgraded", cpUpgrade.Status.Upgraded, "need-upgrade", cpUpgrade.Status.RequireUpgrade)
	cpUpgrade.Status.Upgraded = int64(nodesUpgradeCompleted)
	cpUpgrade.Status.RequireUpgrade = int64(nodesUpgradeRequired)
	cpUpgrade.Status.Ready = nodesUpgradeRequired == 0
	return nil
}

func (r *ControlPlaneUpgradeReconciler) updateResources(ctx context.Context, log logr.Logger, cpUpgrade *anywherev1.ControlPlaneUpgrade, nodeUpgrade *anywherev1.NodeUpgrade) error {
	machine, err := getCapiMachine(ctx, r.client, nodeUpgrade)
	if err != nil {
		return err
	}

	log = log.WithValues("Machine", machine.Name)
	machinePatchHelper, err := patch.NewHelper(machine, r.client)
	if err != nil {
		return err
	}

	log.Info("Updating K8s version and kubeadmClusterConfiguration annotation in machine")
	kcpSpec, err := decodeAndUnmarshalKcpSpecData(cpUpgrade.Spec.ControlPlaneSpecData)
	if err != nil {
		return err
	}

	// Update the machine kubeadmClusterConfiguration annotation
	kcc, err := json.Marshal(kcpSpec.KubeadmConfigSpec.ClusterConfiguration)
	if err != nil {
		return fmt.Errorf("marshaling KCP cluster configuration: %v", err)
	}

	// Update the machine k8s version and update the KubeadmClusterConfiguration annotation
	machine.Spec.Version = nodeUpgrade.Spec.KubernetesVersion
	annotations.AddAnnotations(machine, map[string]string{kubeadmClusterConfigurationAnnotation: string(kcc)})

	if err := machinePatchHelper.Patch(ctx, machine); err != nil {
		return fmt.Errorf("updating spec for machine %s: %v", machine.Name, err)
	}

	if err := r.updateKubeadmConfig(ctx, log, kcpSpec, machine); err != nil {
		return fmt.Errorf("updating kubeadm config: %v", err)
	}

	if err := r.updateInfraMachine(ctx, log, kcpSpec, machine); err != nil {
		return fmt.Errorf("updating infra machine: %v", err)
	}

	return nil
}

func (r *ControlPlaneUpgradeReconciler) updateKubeadmConfig(ctx context.Context, log logr.Logger, kcpSpec *controlplanev1beta2.KubeadmControlPlaneSpec, machine *clusterv1beta2.Machine) error {
	bootstrapRef := machine.Spec.Bootstrap.ConfigRef
	if bootstrapRef.Name == "" {
		return fmt.Errorf("bootstrap config for machine %s is not set", machine.Name)
	}

	kc := &bootstrapv1beta2.KubeadmConfig{}
	if err := r.client.Get(ctx, types.NamespacedName{Name: bootstrapRef.Name, Namespace: machine.Namespace}, kc); err != nil {
		return fmt.Errorf("retrieving bootstrap config for machine %s: %v", machine.Name, err)
	}

	patchHelper, err := patch.NewHelper(kc, r.client)
	if err != nil {
		return fmt.Errorf("initializing patch helper for KubeadmConfig %s: %v", kc.Name, err)
	}
	kcSpec := kcpSpec.KubeadmConfigSpec.DeepCopy()
	isJoin, err := r.isJoiningControlPlane(ctx, machine, kc, &kcSpec.InitConfiguration)
	if err != nil {
		return err
	}
	if isJoin {
		kcSpec.InitConfiguration = bootstrapv1beta2.InitConfiguration{}
		if kcSpec.JoinConfiguration.ControlPlane == nil {
			kcSpec.JoinConfiguration.ControlPlane = &bootstrapv1beta2.JoinControlPlane{}
		}
	} else {
		kcSpec.JoinConfiguration = bootstrapv1beta2.JoinConfiguration{}
	}

	kc.Spec = *kcSpec

	// Apply CAPI's runtime-computed default FeatureGates for the target Kubernetes version.
	// CAPI's KCP controller adds ControlPlaneKubeletLocalMode for K8s 1.31-1.35 via
	// DefaultFeatureGates() during KubeadmConfig creation, but this gate is not stored in the
	// KCP spec. Since CAPI v1.12+ compares the full KubeadmConfig (including ClusterConfiguration),
	// the gate must be present to avoid the UpToDate condition remaining False.
	applyCAPIDefaultFeatureGates(kc, kcpSpec.Version)

	log.Info("Patching KubeadmConfig", "KubeadmConfig", kc.Name)
	if err := patchHelper.Patch(ctx, kc); err != nil {
		return fmt.Errorf("patching KubeadmConfig %s for Machine %s: %v", kc.Name, machine.Name, err)
	}

	return nil
}

func (r *ControlPlaneUpgradeReconciler) isJoiningControlPlane(ctx context.Context, machine *clusterv1beta2.Machine, kc *bootstrapv1beta2.KubeadmConfig, desiredInit *bootstrapv1beta2.InitConfiguration) (bool, error) {
	hasInit, hasJoin := kubeadmBootstrapSections(&kc.Spec)
	if hasInit != hasJoin {
		return hasJoin, nil
	}

	// A previous in-place upgrade could copy both sections or clear both. The
	// bootstrap data actually supplied to the Machine still records its role.
	secretName := kc.Status.DataSecretName
	if ref := machine.Spec.Bootstrap.DataSecretName; ref != nil && *ref != "" {
		secretName = *ref
	}
	if secretName == "" {
		// An empty init configuration already has KCP's canonical init shape.
		if !hasInit && !hasJoin && !desiredInit.IsDefined() {
			return false, nil
		}
		return false, fmt.Errorf("cannot determine bootstrap role of Machine %s: bootstrap data secret is not set", machine.Name)
	}
	return r.bootstrapSecretHasJoinConfig(ctx, machine, secretName)
}

func kubeadmBootstrapSections(spec *bootstrapv1beta2.KubeadmConfigSpec) (hasInit, hasJoin bool) {
	// Older join configs can lack controlPlane. Conversion can populate timeouts
	// in either section, so use the kubelet arguments set by EKS-A's templates.
	init := spec.InitConfiguration
	join := spec.JoinConfiguration
	hasInit = len(init.NodeRegistration.KubeletExtraArgs) > 0
	hasJoin = join.ControlPlane != nil || len(join.NodeRegistration.KubeletExtraArgs) > 0
	if !hasInit && !hasJoin {
		init.Timeouts.ControlPlaneComponentHealthCheckSeconds = nil
		join.Timeouts.ControlPlaneComponentHealthCheckSeconds = nil
		hasInit, hasJoin = init.IsDefined(), join.IsDefined()
	}
	return hasInit, hasJoin
}

func (r *ControlPlaneUpgradeReconciler) bootstrapSecretHasJoinConfig(ctx context.Context, machine *clusterv1beta2.Machine, secretName string) (bool, error) {
	secret := &corev1.Secret{}
	key := client.ObjectKey{Namespace: machine.Namespace, Name: secretName}
	if err := r.client.Get(ctx, key, secret); err != nil {
		return false, fmt.Errorf("retrieving bootstrap data secret %s for Machine %s: %w", key, machine.Name, err)
	}
	if format := bootstrapv1beta2.Format(secret.Data["format"]); format != "" && format != bootstrapv1beta2.CloudConfig {
		return false, fmt.Errorf("cannot determine bootstrap role of Machine %s from secret %s: expected cloud-config bootstrap data", machine.Name, key)
	}
	var cloudInit struct {
		WriteFiles []struct {
			Path string `yaml:"path"`
		} `yaml:"write_files"`
	}
	// Only decode cloud-init file paths. Parser errors can contain secret data.
	if err := yaml.Unmarshal(secret.Data["value"], &cloudInit); err != nil {
		return false, fmt.Errorf("cannot read cloud-init file paths in bootstrap data secret %s for Machine %s", key, machine.Name)
	}
	var wroteInit, wroteJoin bool
	for _, file := range cloudInit.WriteFiles {
		switch file.Path {
		case "/run/kubeadm/kubeadm.yaml":
			wroteInit = true
		case "/run/kubeadm/kubeadm-join-config.yaml":
			wroteJoin = true
		}
	}
	if wroteInit == wroteJoin {
		return false, fmt.Errorf("bootstrap data secret %s does not identify a single kubeadm role for Machine %s: expected an init or join kubeadm file in write_files", key, machine.Name)
	}
	return wroteJoin, nil
}

// applyCAPIDefaultFeatureGates applies the same default FeatureGates that CAPI's KCP controller
// adds at runtime via DefaultFeatureGates().
// FeatureGates already present in the KubeadmConfig (from the KCP spec) take precedence.
func applyCAPIDefaultFeatureGates(kc *bootstrapv1beta2.KubeadmConfig, kubernetesVersion string) {
	v, err := eksasemver.New(kubernetesVersion)
	if err != nil {
		return
	}
	if v.Minor < 31 || v.Minor >= 36 {
		return
	}
	if kc.Spec.ClusterConfiguration.FeatureGates == nil {
		kc.Spec.ClusterConfiguration.FeatureGates = make(map[string]bool)
	}
	if _, exists := kc.Spec.ClusterConfiguration.FeatureGates["ControlPlaneKubeletLocalMode"]; !exists {
		kc.Spec.ClusterConfiguration.FeatureGates["ControlPlaneKubeletLocalMode"] = true
	}
}

func (r *ControlPlaneUpgradeReconciler) updateInfraMachine(ctx context.Context, log logr.Logger, kcpSpec *controlplanev1beta2.KubeadmControlPlaneSpec, machine *clusterv1beta2.Machine) error {
	infraMachineObj, err := external.GetObjectFromContractVersionedRef(ctx, r.client, machine.Spec.InfrastructureRef, machine.Namespace)
	if err != nil {
		return fmt.Errorf("retrieving infra machine %s for machine %s: %v", machine.Spec.InfrastructureRef.Name, machine.Name, err)
	}
	patchHelper, err := patch.NewHelper(infraMachineObj, r.client)
	if err != nil {
		return err
	}
	log.Info("Updating infra machine template annotation in infra machine", "InfrastructureRef.Name", kcpSpec.MachineTemplate.Spec.InfrastructureRef.Name)
	// Update the cloned-from-name annotation to match the updated infra machine template name in KubeadmControlPlane
	annotations := infraMachineObj.GetAnnotations()
	if annotations == nil {
		annotations = make(map[string]string)
	}
	annotations[cloneFromNameAnnotationInfraMachine] = kcpSpec.MachineTemplate.Spec.InfrastructureRef.Name
	infraMachineObj.SetAnnotations(annotations)

	if err := patchHelper.Patch(ctx, infraMachineObj); err != nil {
		return fmt.Errorf("updating spec for infra machine %s: %v", infraMachineObj.GetName(), err)
	}
	return nil
}

func decodeAndUnmarshalKcpSpecData(kcpSpecData string) (*controlplanev1beta2.KubeadmControlPlaneSpec, error) {
	kcpSpec := &controlplanev1beta2.KubeadmControlPlaneSpec{}
	decodedKcpSpec, err := base64.StdEncoding.DecodeString(kcpSpecData)
	if err != nil {
		return nil, fmt.Errorf("decoding cpUpgrade.Spec.ControlPlaneSpec: %v", err)
	}
	if err := json.Unmarshal(decodedKcpSpec, kcpSpec); err != nil {
		return nil, fmt.Errorf("unmarshaling cpUpgrade.Spec.ControlPlaneSpec: %v", err)
	}
	return kcpSpec, nil
}

func getCapiMachine(ctx context.Context, client client.Client, nodeUpgrade *anywherev1.NodeUpgrade) (*clusterv1beta2.Machine, error) {
	machine := &clusterv1beta2.Machine{}
	if err := client.Get(ctx, GetNamespacedNameType(nodeUpgrade.Spec.Machine.Name, nodeUpgrade.Spec.Machine.Namespace), machine); err != nil {
		return nil, fmt.Errorf("getting machine %s: %v", nodeUpgrade.Spec.Machine.Name, err)
	}
	return machine, nil
}

func cleanupKubeVipCM(ctx context.Context, log logr.Logger, remoteClient client.Client) error {
	cm := &corev1.ConfigMap{}
	if err := remoteClient.Get(ctx, GetNamespacedNameType(constants.KubeVipConfigMapName, constants.EksaSystemNamespace), cm); err != nil {
		if apierrors.IsNotFound(err) {
			log.Info("config map %s not found, skipping deletion", "ConfigMap", constants.KubeVipConfigMapName, "Namespace", constants.EksaSystemNamespace)
		} else {
			return fmt.Errorf("getting %s config map: %v", constants.KubeVipConfigMapName, err)
		}
	} else {
		log.Info("Deleting kube-vip config map", "ConfigMap", constants.KubeVipConfigMapName, "Namespace", constants.EksaSystemNamespace)
		if err := remoteClient.Delete(ctx, cm); err != nil {
			return fmt.Errorf("deleting %s config map: %v", constants.KubeVipConfigMapName, err)
		}
	}
	return nil
}

func createKubeVipCMIfNotExist(ctx context.Context, remoteClient client.Client, cpUpgrade *anywherev1.ControlPlaneUpgrade) error {
	kubeVipCM := &corev1.ConfigMap{}
	if err := remoteClient.Get(ctx, GetNamespacedNameType(constants.KubeVipConfigMapName, constants.EksaSystemNamespace), kubeVipCM); err != nil {
		if apierrors.IsNotFound(err) {
			kubeVipCM, err = kubeVipConfigMap(cpUpgrade)
			if err != nil {
				return err
			}
			if err := remoteClient.Create(ctx, kubeVipCM); err != nil {
				return fmt.Errorf("failed to create %s config map: %v", constants.KubeVipConfigMapName, err)
			}
		} else {
			return fmt.Errorf("getting %s configmap: %v", constants.KubeVipConfigMapName, err)
		}
	}
	return nil
}

func kubeVipConfigMap(cpUpgrade *anywherev1.ControlPlaneUpgrade) (*corev1.ConfigMap, error) {
	kcpSpec, err := decodeAndUnmarshalKcpSpecData(cpUpgrade.Spec.ControlPlaneSpecData)
	if err != nil {
		return nil, err
	}
	var kubeVipConfig string
	for _, file := range kcpSpec.KubeadmConfigSpec.Files {
		if file.Path == kubeVipStaticPodPath {
			kubeVipConfig = file.Content
			break
		}
	}

	if kubeVipConfig == "" {
		return nil, errors.New("fetching kube-vip manifest from KubeadmConfigSpec")
	}

	return &corev1.ConfigMap{
		TypeMeta: metav1.TypeMeta{
			Kind:       "ConfigMap",
			APIVersion: "v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      constants.KubeVipConfigMapName,
			Namespace: constants.EksaSystemNamespace,
		},
		Data: map[string]string{constants.KubeVipManifestName: kubeVipConfig},
	}, nil
}
