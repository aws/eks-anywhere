package controllers_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/utils/ptr"
	bootstrapv1beta2 "sigs.k8s.io/cluster-api/api/bootstrap/kubeadm/v1beta2"
	controlplanev1beta2 "sigs.k8s.io/cluster-api/api/controlplane/kubeadm/v1beta2"
	clusterv1beta2 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/aws/eks-anywhere/controllers"
	"github.com/aws/eks-anywhere/controllers/mocks"
	anywherev1 "github.com/aws/eks-anywhere/pkg/api/v1alpha1"
	tinkerbellv1 "github.com/aws/eks-anywhere/pkg/api/v1alpha1/thirdparty/tinkerbell/capt/v1beta1"
	"github.com/aws/eks-anywhere/pkg/constants"
)

const (
	etcd128 = "v3.5.9-eks-1-28-9"
	etcd129 = "v3.5.10-eks-1-29-0"
	etcd134 = "v3.5.21-eks-1-34-14"
	k8s127  = "v1.27.1-eks-1-27-1"
	k8s128  = "v1.28.3-eks-1-28-9"
	k8s129  = "v1.29.0-eks-1-29-0"
	k8s131  = "v1.31.0-eks-1-31-9"
	k8s133  = "v1.33.0-eks-1-33-0"
	k8s134  = "v1.34.3-eks-1-34-14"
	k8s136  = "v1.36.0-eks-1-36-0"
)

type cpUpgradeObjects struct {
	cluster        *clusterv1beta2.Cluster
	machines       []*clusterv1beta2.Machine
	nodes          []*corev1.Node
	cpUpgrade      *anywherev1.ControlPlaneUpgrade
	nodeUpgrades   []*anywherev1.NodeUpgrade
	kubeadmConfigs []*bootstrapv1beta2.KubeadmConfig
	infraMachines  []*tinkerbellv1.TinkerbellMachine
}

func TestCPUpgradeReconcile(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)
	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}

	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)
	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())

	cpu := &anywherev1.ControlPlaneUpgrade{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.cpUpgrade.Name, Namespace: constants.EksaSystemNamespace}, cpu)
	g.Expect(err).ToNot(HaveOccurred())
}

func TestCPUpgradeReconcileEarly(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)
	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	testObjs.cpUpgrade.Status.Ready = true
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: "my-cp", Namespace: "eksa-system"}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)
	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())

	cpu := &anywherev1.ControlPlaneUpgrade{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.cpUpgrade.Name, Namespace: constants.EksaSystemNamespace}, cpu)
	g.Expect(err).ToNot(HaveOccurred())
}

func TestCPUpgradeReconcileNodeNotUpgraded(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)
	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: false,
		}
	}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)
	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())

	cpu := &anywherev1.ControlPlaneUpgrade{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.cpUpgrade.Name, Namespace: constants.EksaSystemNamespace}, cpu)
	g.Expect(err).ToNot(HaveOccurred())
}

func TestCPUpgradeReconcileNodeUpgradeEnsureStatusUpdated(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)
	testObjs := getObjectsForCPUpgradeTest()

	objs := []runtime.Object{
		testObjs.cluster, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1], testObjs.cpUpgrade,
		testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)
	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())

	cpu := &anywherev1.ControlPlaneUpgrade{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.cpUpgrade.Name, Namespace: constants.EksaSystemNamespace}, cpu)
	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(cpu.Status.RequireUpgrade).To(BeEquivalentTo(2))
	g.Expect(cpu.Status.Upgraded).To(BeEquivalentTo(0))
	g.Expect(cpu.Status.Ready).To(BeFalse())
}

func TestCPUpgradeReconcileNodeUpgraderCreate(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)
	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1], testObjs.cpUpgrade,
		testObjs.nodeUpgrades[0], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)
	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())
	cpu := &anywherev1.ControlPlaneUpgrade{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.cpUpgrade.Name, Namespace: constants.EksaSystemNamespace}, cpu)
	g.Expect(err).ToNot(HaveOccurred())
}

func TestCPUpgradeReconcileNodeUpgraderInvalidKCPSpec(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)
	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}

	for _, test := range []struct {
		name    string
		kcpSpec string
		errMsg  string
	}{
		{
			name:    "invalid base64",
			kcpSpec: "not-a-valid-base-64",
			errMsg:  "decoding cpUpgrade.Spec.ControlPlaneSpec",
		},
		{
			name:    "invalid json",
			kcpSpec: "aW52YWxpZC1qc29uCg==",
			errMsg:  "unmarshaling cpUpgrade.Spec.ControlPlaneSpec",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			testObjs.cpUpgrade.Spec.ControlPlaneSpecData = test.kcpSpec
			objs := []runtime.Object{
				testObjs.cluster, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
				testObjs.cpUpgrade, testObjs.nodeUpgrades[0], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
			}
			client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
				WithStatusSubresource(testObjs.cpUpgrade).
				Build()
			kcp := testObjs.cpUpgrade.Spec.ControlPlane
			clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

			r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)
			req := cpUpgradeRequest(testObjs.cpUpgrade)
			_, err := r.Reconcile(ctx, req)
			g.Expect(err).To(HaveOccurred())
			g.Expect(err.Error()).To(ContainSubstring(test.errMsg))
		})
	}
}

func TestCPUpgradeReconcileNodesNotReadyYet(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	testObjs.cpUpgrade.Status = anywherev1.ControlPlaneUpgradeStatus{
		Upgraded:       0,
		RequireUpgrade: 2,
	}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(testObjs.cpUpgrade.Status.Ready).To(BeFalse())
}

func TestCPUpgradeReconcileDelete(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)
	now := metav1.Now()

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	testObjs.cpUpgrade.DeletionTimestamp = &now
	testObjs.cpUpgrade.Finalizers = []string{"my-finalizer"}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)
	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())

	n := &anywherev1.NodeUpgrade{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.nodeUpgrades[0].Name, Namespace: constants.EksaSystemNamespace}, n)
	g.Expect(err).To(MatchError("nodeupgrades.anywhere.eks.amazonaws.com \"machine01-node-upgrader\" not found"))
}

func TestCPUpgradeObjectDoesNotExist(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).To(MatchError("controlplaneupgrades.anywhere.eks.amazonaws.com \"cp-upgrade-request\" not found"))
}

func TestCPUpgradeReconcileUpdateCapiMachineVersion(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	testObjs.nodeUpgrades[0].Status.Completed = true
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())
	machine := &clusterv1beta2.Machine{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.nodeUpgrades[0].Spec.Machine.Name, Namespace: constants.EksaSystemNamespace}, machine)
	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(machine.Spec.Version).To(BeEquivalentTo(k8s128))
}

func TestCPUpgradeReconcileUpdateKubeadmConfigRole(t *testing.T) {
	registration := bootstrapv1beta2.NodeRegistrationOptions{
		KubeletExtraArgs: []bootstrapv1beta2.Arg{{Name: "provider-id", Value: ptr.To("old-id")}},
	}
	oldInit := bootstrapv1beta2.InitConfiguration{NodeRegistration: registration}
	markedJoin := bootstrapv1beta2.JoinConfiguration{ControlPlane: &bootstrapv1beta2.JoinControlPlane{}}
	legacyJoin := bootstrapv1beta2.JoinConfiguration{NodeRegistration: registration}
	convertedJoin := bootstrapv1beta2.JoinConfiguration{Timeouts: bootstrapv1beta2.Timeouts{ControlPlaneComponentHealthCheckSeconds: ptr.To(int32(240))}}
	endpoint := &bootstrapv1beta2.JoinControlPlane{LocalAPIEndpoint: bootstrapv1beta2.APIEndpoint{BindPort: 7443}}
	const initData = "#cloud-config\nwrite_files:\n- path: /run/kubeadm/kubeadm.yaml\n  content: /run/kubeadm/kubeadm-join-config.yaml\n"
	const joinData = "#cloud-config\nwrite_files:\n- path: /run/kubeadm/kubeadm-join-config.yaml\n"

	for _, tc := range []struct {
		name          string
		oldInit       bootstrapv1beta2.InitConfiguration
		oldJoin       bootstrapv1beta2.JoinConfiguration
		targetCP      *bootstrapv1beta2.JoinControlPlane
		bootstrapData string
		dataFormat    string
		emptyTarget   bool
		wantJoin      bool
		wantError     string
	}{
		{name: "init with conversion timeout in join", oldInit: oldInit, oldJoin: convertedJoin},
		{name: "join with only a marker", oldJoin: markedJoin, wantJoin: true},
		{name: "legacy join with conversion timeout in init", oldInit: bootstrapv1beta2.InitConfiguration{Timeouts: convertedJoin.Timeouts}, oldJoin: legacyJoin, wantJoin: true},
		{name: "join with configured target endpoint", oldJoin: markedJoin, targetCP: endpoint, wantJoin: true},
		{name: "init with both sections populated", oldInit: oldInit, oldJoin: legacyJoin, bootstrapData: initData, dataFormat: "cloud-config"},
		{name: "join with both sections populated", oldInit: oldInit, oldJoin: legacyJoin, bootstrapData: joinData, wantJoin: true},
		{name: "init with both sections empty", bootstrapData: initData},
		{name: "join with both sections empty", bootstrapData: joinData, wantJoin: true},
		{name: "init with node name and no secret ref, then empty target", oldInit: bootstrapv1beta2.InitConfiguration{NodeRegistration: bootstrapv1beta2.NodeRegistrationOptions{Name: "init-node"}}, emptyTarget: true},
		{name: "no historical role evidence", oldInit: oldInit, oldJoin: legacyJoin, bootstrapData: "write_files: []", wantError: "does not identify a single kubeadm role"},
		{name: "unrecognized data format", oldInit: oldInit, oldJoin: legacyJoin, bootstrapData: initData, dataFormat: "ignition", wantError: "expected cloud-config bootstrap data"},
		{name: "ambiguous config without a bootstrap secret reference", oldInit: oldInit, oldJoin: legacyJoin, wantError: "bootstrap data secret is not set"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			ctx := context.Background()
			objs := getObjectsForCPUpgradeTest()
			cp := objs.cpUpgrade
			cp.Spec.MachinesRequireUpgrade = cp.Spec.MachinesRequireUpgrade[:1]
			kc, machine, nodeUpgrade := objs.kubeadmConfigs[0], objs.machines[0], objs.nodeUpgrades[0]
			kc.Spec.InitConfiguration, kc.Spec.JoinConfiguration = tc.oldInit, tc.oldJoin
			if tc.bootstrapData != "" {
				machine.Spec.Bootstrap.DataSecretName = ptr.To(kc.Name)
			}
			nodeUpgrade.Name = machine.Name + "-node-upgrader"
			nodeUpgrade.Status.Completed = true
			target := generateKcpSpec()
			if tc.emptyTarget {
				target.KubeadmConfigSpec.InitConfiguration = bootstrapv1beta2.InitConfiguration{}
				target.KubeadmConfigSpec.JoinConfiguration = bootstrapv1beta2.JoinConfiguration{}
			} else {
				target.KubeadmConfigSpec.InitConfiguration.NodeRegistration.Name = "target-init"
				target.KubeadmConfigSpec.JoinConfiguration.NodeRegistration.Name = "target-join"
			}
			target.KubeadmConfigSpec.JoinConfiguration.ControlPlane = tc.targetCP
			data, err := json.Marshal(target)
			g.Expect(err).NotTo(HaveOccurred())
			cp.Spec.ControlPlaneSpecData = base64.StdEncoding.EncodeToString(data)
			c := fake.NewClientBuilder().WithObjects(objs.cluster, cp, machine, objs.nodes[0], nodeUpgrade, kc,
				objs.infraMachines[0], tinkerbellMachineCRD(), generateKubeVipConfigMap()).WithStatusSubresource(cp).Build()
			registry := mocks.NewMockRemoteClientRegistry(gomock.NewController(t))
			kcp := cp.Spec.ControlPlane
			registry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(c, nil).AnyTimes()
			r := controllers.NewControlPlaneUpgradeReconciler(c, registry)

			req := cpUpgradeRequest(cp)
			key := types.NamespacedName{Name: kc.Name, Namespace: kc.Namespace}
			if tc.bootstrapData != "" {
				_, err := r.Reconcile(ctx, req)
				g.Expect(err).To(MatchError(ContainSubstring("retrieving bootstrap data secret")))
				got := &bootstrapv1beta2.KubeadmConfig{}
				g.Expect(c.Get(ctx, key, got)).To(Succeed())
				g.Expect(got.Spec).To(Equal(kc.Spec))
				g.Expect(c.Create(ctx, &corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: kc.Name, Namespace: kc.Namespace},
					Data:       map[string][]byte{"value": []byte(tc.bootstrapData), "format": []byte(tc.dataFormat)},
				})).To(Succeed())
			}
			if tc.wantError != "" {
				_, err := r.Reconcile(ctx, req)
				g.Expect(err).To(MatchError(ContainSubstring(tc.wantError)))
				got := &bootstrapv1beta2.KubeadmConfig{}
				g.Expect(c.Get(ctx, key, got)).To(Succeed())
				g.Expect(got.Spec).To(Equal(kc.Spec))
				return
			}
			want := target.KubeadmConfigSpec.DeepCopy()
			if tc.wantJoin {
				want.InitConfiguration = bootstrapv1beta2.InitConfiguration{}
				if tc.targetCP == nil {
					want.JoinConfiguration.ControlPlane = &bootstrapv1beta2.JoinControlPlane{}
				}
			} else {
				want.JoinConfiguration = bootstrapv1beta2.JoinConfiguration{}
			}
			for range 2 {
				_, err := r.Reconcile(ctx, req)
				g.Expect(err).NotTo(HaveOccurred())
				got := &bootstrapv1beta2.KubeadmConfig{}
				g.Expect(c.Get(ctx, key, got)).To(Succeed())
				g.Expect(got.Spec).To(Equal(*want))
			}
		})
	}
}

func TestCPUpgradeReconcileUpdateKubeadmConfigAddsFeatureGateForK8s131(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}

	// Use K8s 1.31 as target version (ControlPlaneKubeletLocalMode should be added)
	kcpSpec := generateKcpSpec()
	kcpSpec.Version = k8s131
	kcpSpecJSON, _ := json.Marshal(kcpSpec)
	testObjs.cpUpgrade.Spec.ControlPlaneSpecData = base64.StdEncoding.EncodeToString(kcpSpecJSON)
	testObjs.cpUpgrade.Spec.KubernetesVersion = k8s131

	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())

	// Verify that ControlPlaneKubeletLocalMode is added for K8s 1.31
	for i := range testObjs.kubeadmConfigs {
		kc := testObjs.kubeadmConfigs[i]
		kcNew := &bootstrapv1beta2.KubeadmConfig{}
		err = client.Get(ctx, types.NamespacedName{Name: kc.Name, Namespace: kc.Namespace}, kcNew)
		g.Expect(err).ToNot(HaveOccurred())
		g.Expect(kcNew.Spec.ClusterConfiguration.FeatureGates).ToNot(BeNil(),
			"FeatureGates should be set for K8s 1.31")
		g.Expect(kcNew.Spec.ClusterConfiguration.FeatureGates["ControlPlaneKubeletLocalMode"]).To(BeTrue(),
			"ControlPlaneKubeletLocalMode should be added for K8s 1.31")
	}
}

func TestCPUpgradeReconcileUpdateKubeadmConfigDoesNotAddFeatureGateForK8s130(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}

	// Use K8s 1.29 as target version (ControlPlaneKubeletLocalMode should NOT be added)
	// KCP spec has no FeatureGates
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())

	// Verify that FeatureGates are nil for K8s < 1.31
	for i := range testObjs.kubeadmConfigs {
		kc := testObjs.kubeadmConfigs[i]
		kcNew := &bootstrapv1beta2.KubeadmConfig{}
		err = client.Get(ctx, types.NamespacedName{Name: kc.Name, Namespace: kc.Namespace}, kcNew)
		g.Expect(err).ToNot(HaveOccurred())
		g.Expect(kcNew.Spec.ClusterConfiguration.FeatureGates).To(BeNil(),
			"FeatureGates should be nil for K8s < 1.31 when KCP spec has no FeatureGates")
	}
}

func TestCPUpgradeReconcileUpdateKubeadmConfigDoesNotAddFeatureGateForK8s136(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}

	// Use K8s 1.36 as target version (ControlPlaneKubeletLocalMode GA'd, should NOT be added)
	kcpSpec := generateKcpSpec()
	kcpSpec.Version = k8s136
	kcpSpecJSON, _ := json.Marshal(kcpSpec)
	testObjs.cpUpgrade.Spec.ControlPlaneSpecData = base64.StdEncoding.EncodeToString(kcpSpecJSON)
	testObjs.cpUpgrade.Spec.KubernetesVersion = k8s136

	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())

	// Verify that ControlPlaneKubeletLocalMode is NOT added for K8s >= 1.36
	for i := range testObjs.kubeadmConfigs {
		kc := testObjs.kubeadmConfigs[i]
		kcNew := &bootstrapv1beta2.KubeadmConfig{}
		err = client.Get(ctx, types.NamespacedName{Name: kc.Name, Namespace: kc.Namespace}, kcNew)
		g.Expect(err).ToNot(HaveOccurred())
		g.Expect(kcNew.Spec.ClusterConfiguration.FeatureGates).To(BeNil(),
			"ControlPlaneKubeletLocalMode should NOT be added for K8s >= 1.36")
	}
}

func TestCPUpgradeReconcileUpdateKubeadmConfigDoesNotPreserveEtcdLearnerMode(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	// Simulate upgrading from K8s 1.32→1.33: existing KubeadmConfig has EtcdLearnerMode: false
	// (set by template for 1.32), but KCP spec for 1.33 does not have it.
	// EtcdLearnerMode should NOT be preserved.
	for _, kc := range testObjs.kubeadmConfigs {
		kc.Spec.ClusterConfiguration.FeatureGates = map[string]bool{
			"ControlPlaneKubeletLocalMode": true,
			"EtcdLearnerMode":              false,
		}
	}

	// Target version is K8s 1.33 (ControlPlaneKubeletLocalMode should be added, EtcdLearnerMode should be removed)
	kcpSpec := generateKcpSpec()
	kcpSpec.Version = k8s133
	// KCP spec for 1.33 has NO EtcdLearnerMode (template condition no longer applies)
	kcpSpecJSON, _ := json.Marshal(kcpSpec)
	testObjs.cpUpgrade.Spec.ControlPlaneSpecData = base64.StdEncoding.EncodeToString(kcpSpecJSON)
	testObjs.cpUpgrade.Spec.KubernetesVersion = k8s133

	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())

	for i := range testObjs.kubeadmConfigs {
		kc := testObjs.kubeadmConfigs[i]
		kcNew := &bootstrapv1beta2.KubeadmConfig{}
		err = client.Get(ctx, types.NamespacedName{Name: kc.Name, Namespace: kc.Namespace}, kcNew)
		g.Expect(err).ToNot(HaveOccurred())
		g.Expect(kcNew.Spec.ClusterConfiguration.FeatureGates).ToNot(BeNil())

		// ControlPlaneKubeletLocalMode should be added for K8s 1.33
		g.Expect(kcNew.Spec.ClusterConfiguration.FeatureGates["ControlPlaneKubeletLocalMode"]).To(BeTrue(),
			"ControlPlaneKubeletLocalMode should be added for K8s 1.33")

		// EtcdLearnerMode should NOT be preserved from old config
		_, hasEtcdLearnerMode := kcNew.Spec.ClusterConfiguration.FeatureGates["EtcdLearnerMode"]
		g.Expect(hasEtcdLearnerMode).To(BeFalse(),
			"EtcdLearnerMode should NOT be preserved when upgrading to K8s 1.33")
	}
}

func TestCPUpgradeReconcileUpdateKubeadmConfigRefNil(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	for i := range testObjs.machines {
		testObjs.machines[i].Spec.Bootstrap.ConfigRef = clusterv1beta2.ContractVersionedObjectReference{}
	}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	testObjs.nodeUpgrades[0].Status.Completed = true
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).To(HaveOccurred())
	g.Expect(err.Error()).To(MatchRegexp("updating kubeadm config: bootstrap config for machine machine01 is not set"))
}

func TestCPUpgradeReconcileUpdateKubeadmConfigNotFound(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	testObjs.nodeUpgrades[0].Status.Completed = true
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).To(HaveOccurred())
	g.Expect(err.Error()).To(MatchRegexp("updating kubeadm config: retrieving bootstrap config for machine machine01: kubeadmconfigs.bootstrap.cluster.x-k8s.io \"kubeadm-config-\\w{10}\" not found"))
}

func TestCPUpgradeReconcileUpdateInfraMachineAnnotationSuccess(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	testObjs.nodeUpgrades[0].Status.Completed = true
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())
	infraMachine1 := &tinkerbellv1.TinkerbellMachine{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.infraMachines[0].Name, Namespace: constants.EksaSystemNamespace}, infraMachine1)
	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(infraMachine1.Annotations["cluster.x-k8s.io/cloned-from-name"]).To(BeEquivalentTo("new-ref"))
	infraMachine2 := &tinkerbellv1.TinkerbellMachine{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.infraMachines[1].Name, Namespace: constants.EksaSystemNamespace}, infraMachine2)
	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(infraMachine2.Annotations["cluster.x-k8s.io/cloned-from-name"]).To(BeEquivalentTo("new-ref"))
}

func TestCPUpgradeReconcileUpdateInfraMachineAnnotationNilSuccess(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	testObjs.infraMachines[0].Annotations = nil
	testObjs.infraMachines[1].Annotations = nil
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1], testObjs.infraMachines[0], testObjs.infraMachines[1],
	}
	testObjs.nodeUpgrades[0].Status.Completed = true
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).ToNot(HaveOccurred())
	infraMachine1 := &tinkerbellv1.TinkerbellMachine{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.infraMachines[0].Name, Namespace: constants.EksaSystemNamespace}, infraMachine1)
	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(infraMachine1.Annotations["cluster.x-k8s.io/cloned-from-name"]).To(BeEquivalentTo("new-ref"))
	infraMachine2 := &tinkerbellv1.TinkerbellMachine{}
	err = client.Get(ctx, types.NamespacedName{Name: testObjs.infraMachines[1].Name, Namespace: constants.EksaSystemNamespace}, infraMachine2)
	g.Expect(err).ToNot(HaveOccurred())
	g.Expect(infraMachine2.Annotations["cluster.x-k8s.io/cloned-from-name"]).To(BeEquivalentTo("new-ref"))
}

func TestCPUpgradeReconcileUpdateInfraMachineAnnotationErrror(t *testing.T) {
	g := NewWithT(t)
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	clientRegistry := mocks.NewMockRemoteClientRegistry(ctrl)

	testObjs := getObjectsForCPUpgradeTest()
	for i := range testObjs.nodeUpgrades {
		testObjs.nodeUpgrades[i].Name = fmt.Sprintf("%s-node-upgrader", testObjs.machines[i].Name)
		testObjs.nodeUpgrades[i].Status = anywherev1.NodeUpgradeStatus{
			Completed: true,
		}
	}
	objs := []runtime.Object{
		testObjs.cluster, testObjs.cpUpgrade, testObjs.machines[0], testObjs.machines[1], testObjs.nodes[0], testObjs.nodes[1],
		testObjs.nodeUpgrades[0], testObjs.nodeUpgrades[1], testObjs.kubeadmConfigs[0], testObjs.kubeadmConfigs[1],
	}
	testObjs.nodeUpgrades[0].Status.Completed = true
	client := fake.NewClientBuilder().WithRuntimeObjects(objs...).WithObjects(tinkerbellMachineCRD()).
		WithStatusSubresource(testObjs.cpUpgrade).
		Build()
	kcp := testObjs.cpUpgrade.Spec.ControlPlane
	clientRegistry.EXPECT().GetClient(ctx, types.NamespacedName{Name: kcp.Name, Namespace: kcp.Namespace}).Return(client, nil)

	r := controllers.NewControlPlaneUpgradeReconciler(client, clientRegistry)

	req := cpUpgradeRequest(testObjs.cpUpgrade)
	_, err := r.Reconcile(ctx, req)
	g.Expect(err).To(HaveOccurred())
	g.Expect(err.Error()).To(ContainSubstring("updating infra machine: retrieving infra machine machine01 for machine machine01"))
}

func getObjectsForCPUpgradeTest() cpUpgradeObjects {
	cluster := generateCluster()
	node1 := generateNode()
	node2 := node1.DeepCopy()
	node2.ObjectMeta.Name = "node02"
	kubeadmConfig1 := generateKubeadmConfig()
	kubeadmConfig2 := generateKubeadmConfig()
	kubeadmConfig1.Spec.InitConfiguration.NodeRegistration.KubeletExtraArgs = []bootstrapv1beta2.Arg{{Name: "provider-id", Value: ptr.To("old-id")}}
	kubeadmConfig2.Spec.JoinConfiguration.ControlPlane = &bootstrapv1beta2.JoinControlPlane{}
	machine1 := generateMachine(cluster, node1, kubeadmConfig1)
	machine2 := generateMachine(cluster, node2, kubeadmConfig2)
	machine2.ObjectMeta.Name = "machine02"
	infraMachine1 := generateAndSetInfraMachine(machine1)
	infraMachine2 := generateAndSetInfraMachine(machine2)
	nodeUpgrade1 := generateNodeUpgrade(machine1)
	nodeUpgrade2 := generateNodeUpgrade(machine2)
	nodeUpgrade2.ObjectMeta.Name = "node-upgrade-request-2"
	machines := []*clusterv1beta2.Machine{machine1, machine2}
	return cpUpgradeObjects{
		cluster:        cluster,
		machines:       []*clusterv1beta2.Machine{machine1, machine2},
		nodes:          []*corev1.Node{node1, node2},
		cpUpgrade:      generateCPUpgrade(machines),
		nodeUpgrades:   []*anywherev1.NodeUpgrade{nodeUpgrade1, nodeUpgrade2},
		kubeadmConfigs: []*bootstrapv1beta2.KubeadmConfig{kubeadmConfig1, kubeadmConfig2},
		infraMachines:  []*tinkerbellv1.TinkerbellMachine{infraMachine1, infraMachine2},
	}
}

func cpUpgradeRequest(cpUpgrade *anywherev1.ControlPlaneUpgrade) reconcile.Request {
	return reconcile.Request{
		NamespacedName: types.NamespacedName{
			Name:      cpUpgrade.Name,
			Namespace: cpUpgrade.Namespace,
		},
	}
}

func generateCPUpgrade(machine []*clusterv1beta2.Machine) *anywherev1.ControlPlaneUpgrade {
	kcpSpec, _ := json.Marshal(generateKcpSpec())
	return &anywherev1.ControlPlaneUpgrade{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "cp-upgrade-request",
			Namespace: constants.EksaSystemNamespace,
		},
		Spec: anywherev1.ControlPlaneUpgradeSpec{
			ControlPlane: corev1.ObjectReference{
				Name:      "my-cp",
				Namespace: constants.EksaSystemNamespace,
				Kind:      "KubeadmControlPlane",
			},
			MachinesRequireUpgrade: []corev1.ObjectReference{
				{
					Kind:      "Machine",
					Name:      machine[0].Name,
					Namespace: machine[0].Namespace,
				},
				{
					Kind:      "Machine",
					Name:      machine[1].Name,
					Namespace: machine[1].Namespace,
				},
			},
			KubernetesVersion:    k8s129,
			EtcdVersion:          etcd129,
			ControlPlaneSpecData: base64.StdEncoding.EncodeToString(kcpSpec),
		},
	}
}

func generateKcpSpec() *controlplanev1beta2.KubeadmControlPlaneSpec {
	kcs := generateKubeadmConfig().Spec
	kcs.ClusterConfiguration.Etcd.Local.ImageTag = etcd129
	registration := bootstrapv1beta2.NodeRegistrationOptions{KubeletExtraArgs: []bootstrapv1beta2.Arg{{Name: "provider-id", Value: ptr.To("new-id")}}}
	kcs.InitConfiguration.NodeRegistration = registration
	kcs.JoinConfiguration.NodeRegistration = registration
	return &controlplanev1beta2.KubeadmControlPlaneSpec{
		KubeadmConfigSpec: kcs,
		Version:           k8s129,
		Rollout: controlplanev1beta2.KubeadmControlPlaneRolloutSpec{
			Strategy: controlplanev1beta2.KubeadmControlPlaneRolloutStrategy{
				Type: controlplanev1beta2.InPlaceUpgradeStrategyType,
			},
		},
		Replicas: ptr.To(int32(3)),
		MachineTemplate: controlplanev1beta2.KubeadmControlPlaneMachineTemplate{
			Spec: controlplanev1beta2.KubeadmControlPlaneMachineTemplateSpec{
				InfrastructureRef: clusterv1beta2.ContractVersionedObjectReference{
					Name: "new-ref",
				},
			},
		},
	}
}

func generateKubeadmConfig() *bootstrapv1beta2.KubeadmConfig {
	return &bootstrapv1beta2.KubeadmConfig{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s%s", "kubeadm-config-", rand.String(10)),
			Namespace: constants.EksaSystemNamespace,
		},
		Spec: bootstrapv1beta2.KubeadmConfigSpec{
			ClusterConfiguration: bootstrapv1beta2.ClusterConfiguration{
				Etcd: bootstrapv1beta2.Etcd{
					Local: bootstrapv1beta2.LocalEtcd{
						ImageTag: etcd128,
					},
				},
			},
			InitConfiguration: bootstrapv1beta2.InitConfiguration{},
			Files: []bootstrapv1beta2.File{
				{
					Path:    "/etc/kubernetes/manifests/kube-vip.yaml",
					Content: kubeVipSpec(),
				},
			},
		},
	}
}

// tinkerbellMachineCRD creates a mock CRD object for TinkerbellMachine that provides
// contract version metadata needed by external.GetObjectFromContractVersionedRef.
func tinkerbellMachineCRD() *unstructured.Unstructured {
	u := &unstructured.Unstructured{}
	u.SetName("tinkerbellmachines.infrastructure.cluster.x-k8s.io")
	u.SetGroupVersionKind(apiextensionsv1.SchemeGroupVersion.WithKind("CustomResourceDefinition"))
	u.SetLabels(map[string]string{
		"cluster.x-k8s.io/v1beta2": "v1beta1",
	})
	return u
}

func generateAndSetInfraMachine(machine *clusterv1beta2.Machine) *tinkerbellv1.TinkerbellMachine {
	machine.Spec.InfrastructureRef = clusterv1beta2.ContractVersionedObjectReference{
		APIGroup: tinkerbellv1.GroupVersion.Group,
		Kind:     "TinkerbellMachine",
		Name:     machine.Name,
	}
	return &tinkerbellv1.TinkerbellMachine{
		ObjectMeta: metav1.ObjectMeta{
			Name:      machine.Name,
			Namespace: machine.Namespace,
			Annotations: map[string]string{
				"cluster.x-k8s.io/cloned-from-name": "old-ref",
			},
		},
	}
}

func generateKubeVipConfigMap() *corev1.ConfigMap {
	return &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      constants.KubeVipConfigMapName,
			Namespace: constants.EksaSystemNamespace,
		},

		Data: map[string]string{constants.KubeVipManifestName: kubeVipSpec()},
	}
}

func kubeVipSpec() string {
	return ` |
	apiVersion: v1
	kind: Pod
	metadata:
	  name: kube-vip
	  namespace: kube-system
	spec:
	  containers:
	  - args:
		- manager
		env:
		- name: vip_arp
		  value: "true"
		- name: port
		  value: "6443"
		image: public.ecr.aws/l0g8r8j6/kube-vip/kube-vip:v0.6.4-eks-a-v0.19.0-dev-build.128
		imagePullPolicy: IfNotPresent
		name: kube-vip
		resources: {}
		securityContext:
		  capabilities:
			add:
			- NET_ADMIN
			- NET_RAW
		volumeMounts:
		- mountPath: /etc/kubernetes/admin.conf
		  name: kubeconfig
	  hostNetwork: true
	  volumes:
	  - hostPath:
		  path: /etc/kubernetes/admin.conf
		name: kubeconfig`
}
