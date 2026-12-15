package tinkerbell

import (
	"bytes"
	"context"
	"errors"
	"net"
	"testing"
	"time"

	tinkv1alpha1 "github.com/tinkerbell/tink/api/v1alpha1"
	"go.uber.org/mock/gomock"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/aws/eks-anywhere/pkg/api/v1alpha1"
	"github.com/aws/eks-anywhere/pkg/constants"
	filewritermocks "github.com/aws/eks-anywhere/pkg/filewriter/mocks"
	networkmocks "github.com/aws/eks-anywhere/pkg/networkutils/mocks"
	"github.com/aws/eks-anywhere/pkg/providers/tinkerbell/hardware"
	"github.com/aws/eks-anywhere/pkg/providers/tinkerbell/mocks"
	stackmocks "github.com/aws/eks-anywhere/pkg/providers/tinkerbell/stack/mocks"
	"github.com/aws/eks-anywhere/pkg/types"
)

// otherClusterHardware returns unprovisioned Hardware that exists in the management cluster but is
// not in the hardware CSV, for example Hardware registered for another workload cluster.
func otherClusterHardware() []tinkv1alpha1.Hardware {
	return []tinkv1alpha1.Hardware{
		{
			TypeMeta: metav1.TypeMeta{Kind: "Hardware", APIVersion: "tinkerbell.org/v1alpha1"},
			ObjectMeta: metav1.ObjectMeta{
				Name:            "other-cluster-hw",
				Namespace:       constants.EksaSystemNamespace,
				ResourceVersion: "12345",
			},
			Spec: tinkv1alpha1.HardwareSpec{
				Metadata: &tinkv1alpha1.HardwareMetadata{
					Instance: &tinkv1alpha1.MetadataInstance{ID: "aa:bb:cc:dd:ee:ff"},
				},
			},
		},
	}
}

func TestSetupAndValidateCreateWorkloadClusterDoesNotApplyManagementClusterHardware(t *testing.T) {
	clusterSpecManifest := "cluster_tinkerbell_stacked_etcd.yaml"
	mockCtrl := gomock.NewController(t)
	docker := stackmocks.NewMockDocker(mockCtrl)
	helm := stackmocks.NewMockHelm(mockCtrl)
	kubectl := mocks.NewMockProviderKubectlClient(mockCtrl)
	stackInstaller := stackmocks.NewMockStackInstaller(mockCtrl)
	writer := filewritermocks.NewMockFileWriter(mockCtrl)
	forceCleanup := false

	clusterSpec := givenClusterSpec(t, clusterSpecManifest)
	datacenterConfig := givenDatacenterConfig(t, clusterSpecManifest)
	machineConfigs := givenMachineConfigs(t, clusterSpecManifest)
	ctx := context.Background()
	provider := newProvider(datacenterConfig, machineConfigs, clusterSpec.Cluster, writer, docker, helm, kubectl, forceCleanup)
	provider.stackInstaller = stackInstaller
	netClient := networkmocks.NewMockNetClient(mockCtrl)
	provider.netClient = netClient

	for _, address := range []string{
		"0.0.0.0:80", "0.0.0.0:42113", "0.0.0.0:7172",
		net.JoinHostPort(clusterSpec.Cluster.Spec.ControlPlaneConfiguration.Endpoint.Host, "80"),
	} {
		netClient.EXPECT().DialTimeout("tcp", address, 500*time.Millisecond).
			Return(nil, errors.New("network unavailable"))
	}

	stackInstaller.EXPECT().CleanupLocalBoots(ctx, forceCleanup)

	clusterSpec.Cluster.SetManagedBy("management-cluster")
	clusterSpec.ManagementCluster = &types.Cluster{
		Name:           "management-cluster",
		KubeconfigFile: "kc.kubeconfig",
	}

	for _, config := range machineConfigs {
		kubectl.EXPECT().SearchTinkerbellMachineConfig(ctx, config.Name, clusterSpec.ManagementCluster.KubeconfigFile, config.Namespace).Return([]*v1alpha1.TinkerbellMachineConfig{}, nil)
	}
	kubectl.EXPECT().SearchTinkerbellDatacenterConfig(ctx, datacenterConfig.Name, clusterSpec.ManagementCluster.KubeconfigFile, clusterSpec.Cluster.Namespace).Return([]*v1alpha1.TinkerbellDatacenterConfig{}, nil)
	kubectl.EXPECT().GetUnprovisionedTinkerbellHardware(ctx, clusterSpec.ManagementCluster.KubeconfigFile, constants.EksaSystemNamespace).Return(otherClusterHardware(), nil)
	kubectl.EXPECT().GetProvisionedTinkerbellHardware(ctx, clusterSpec.ManagementCluster.KubeconfigFile, constants.EksaSystemNamespace).Return([]tinkv1alpha1.Hardware{}, nil)
	kubectl.EXPECT().GetEksaCluster(ctx, clusterSpec.ManagementCluster, clusterSpec.ManagementCluster.Name).Return(clusterSpec.Cluster, nil)
	kubectl.EXPECT().GetEksaTinkerbellDatacenterConfig(ctx, datacenterConfig.Name, clusterSpec.ManagementCluster.KubeconfigFile, clusterSpec.Cluster.Namespace).Return(datacenterConfig, nil)

	var applied []byte
	kubectl.EXPECT().ApplyKubeSpecFromBytesForce(ctx, clusterSpec.ManagementCluster, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ *types.Cluster, data []byte) error {
			applied = data
			return nil
		})
	kubectl.EXPECT().WaitForRufioMachines(ctx, clusterSpec.ManagementCluster, defaultBMCTimeout, "Contactable", constants.EksaSystemNamespace)

	if err := provider.SetupAndValidateCreateCluster(ctx, clusterSpec); err != nil {
		t.Fatalf("unexpected failure %v", err)
	}

	if bytes.Contains(applied, []byte("other-cluster-hw")) {
		t.Errorf("Hardware read from the management cluster was applied back:\n%s", applied)
	}
	if !bytes.Contains(applied, []byte("name: worker1")) {
		t.Errorf("Hardware from the hardware CSV was not applied:\n%s", applied)
	}
}

func TestProviderSetupAndValidateUpgradeWorkloadClusterDoesNotApplyManagementClusterHardware(t *testing.T) {
	clusterSpecManifest := "cluster_tinkerbell_proxy.yaml"
	mockCtrl := gomock.NewController(t)
	clusterSpec := givenClusterSpec(t, clusterSpecManifest)
	datacenterConfig := givenDatacenterConfig(t, clusterSpecManifest)
	machineConfigs := givenMachineConfigs(t, clusterSpecManifest)
	docker := stackmocks.NewMockDocker(mockCtrl)
	helm := stackmocks.NewMockHelm(mockCtrl)
	kubectl := mocks.NewMockProviderKubectlClient(mockCtrl)
	stackInstaller := stackmocks.NewMockStackInstaller(mockCtrl)
	writer := filewritermocks.NewMockFileWriter(mockCtrl)
	ctx := context.Background()
	provider := newTinkerbellProvider(datacenterConfig, machineConfigs, clusterSpec.Cluster, writer, docker, helm, kubectl)
	provider.stackInstaller = stackInstaller

	clusterSpec.ManagementCluster = &types.Cluster{Name: "test", KubeconfigFile: "kubeconfig-file"}
	clusterSpec.Cluster.Spec.ManagementCluster = v1alpha1.ManagementCluster{Name: "test-mgmt"}

	kubectl.EXPECT().GetUnprovisionedTinkerbellHardware(ctx, clusterSpec.ManagementCluster.KubeconfigFile, constants.EksaSystemNamespace).Return(otherClusterHardware(), nil)
	kubectl.EXPECT().GetProvisionedTinkerbellHardware(ctx, clusterSpec.ManagementCluster.KubeconfigFile, constants.EksaSystemNamespace).Return([]tinkv1alpha1.Hardware{}, nil)
	kubectl.EXPECT().GetEksaCluster(ctx, clusterSpec.ManagementCluster, clusterSpec.Cluster.Spec.ManagementCluster.Name).Return(clusterSpec.Cluster, nil)
	stackInstaller.EXPECT().AddNoProxyIP(clusterSpec.Cluster.Spec.ControlPlaneConfiguration.Endpoint.Host).Return()
	kubectl.EXPECT().WaitForRufioMachines(ctx, clusterSpec.ManagementCluster, defaultBMCTimeout, "Contactable", gomock.Any()).Return(nil)

	var applied []byte
	kubectl.EXPECT().ApplyKubeSpecFromBytesForce(gomock.Any(), clusterSpec.ManagementCluster, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ *types.Cluster, data []byte) error {
			applied = data
			return nil
		})

	if err := provider.SetupAndValidateUpgradeCluster(ctx, clusterSpec.ManagementCluster, clusterSpec, clusterSpec); err != nil {
		t.Fatalf("Received unexpected error: %v", err)
	}

	if bytes.Contains(applied, []byte("other-cluster-hw")) {
		t.Errorf("Hardware read from the management cluster was applied back:\n%s", applied)
	}
	if !bytes.Contains(applied, []byte("name: worker1")) {
		t.Errorf("Hardware from the hardware CSV was not applied:\n%s", applied)
	}
}

func TestApplyHardwareSkipsApplyWhenOnlyManagementClusterHardware(t *testing.T) {
	clusterSpecManifest := "cluster_tinkerbell_stacked_etcd.yaml"
	mockCtrl := gomock.NewController(t)
	clusterSpec := givenClusterSpec(t, clusterSpecManifest)
	datacenterConfig := givenDatacenterConfig(t, clusterSpecManifest)
	machineConfigs := givenMachineConfigs(t, clusterSpecManifest)
	docker := stackmocks.NewMockDocker(mockCtrl)
	helm := stackmocks.NewMockHelm(mockCtrl)
	// No calls are expected on kubectl: there is nothing to apply.
	kubectl := mocks.NewMockProviderKubectlClient(mockCtrl)
	writer := filewritermocks.NewMockFileWriter(mockCtrl)
	ctx := context.Background()
	clusterSpec.Cluster.SetManagedBy("management-cluster")
	provider := newTinkerbellProvider(datacenterConfig, machineConfigs, clusterSpec.Cluster, writer, docker, helm, kubectl)
	provider.catalogue = hardware.NewCatalogue(hardware.WithHardwareIDIndex())

	hw := otherClusterHardware()
	for i := range hw {
		if err := provider.catalogue.InsertHardware(&hw[i]); err != nil {
			t.Fatal(err)
		}
	}

	cluster := &types.Cluster{Name: "management-cluster", KubeconfigFile: "kc.kubeconfig"}
	if err := provider.applyHardware(ctx, cluster); err != nil {
		t.Fatalf("applyHardware: %v", err)
	}
	if err := provider.applyHardwareUpgrade(ctx, cluster); err != nil {
		t.Fatalf("applyHardwareUpgrade: %v", err)
	}
}

func TestApplyHardwareUpgradeManagementClusterAppliesClusterHardware(t *testing.T) {
	clusterSpecManifest := "cluster_tinkerbell_stacked_etcd.yaml"
	mockCtrl := gomock.NewController(t)
	clusterSpec := givenClusterSpec(t, clusterSpecManifest)
	datacenterConfig := givenDatacenterConfig(t, clusterSpecManifest)
	machineConfigs := givenMachineConfigs(t, clusterSpecManifest)
	docker := stackmocks.NewMockDocker(mockCtrl)
	helm := stackmocks.NewMockHelm(mockCtrl)
	kubectl := mocks.NewMockProviderKubectlClient(mockCtrl)
	writer := filewritermocks.NewMockFileWriter(mockCtrl)
	ctx := context.Background()
	provider := newTinkerbellProvider(datacenterConfig, machineConfigs, clusterSpec.Cluster, writer, docker, helm, kubectl)
	provider.catalogue = hardware.NewCatalogue(hardware.WithHardwareIDIndex())
	hw := otherClusterHardware()
	for i := range hw {
		if err := provider.catalogue.InsertHardware(&hw[i]); err != nil {
			t.Fatal(err)
		}
	}
	cluster := &types.Cluster{Name: "management-cluster", KubeconfigFile: "kc.kubeconfig"}

	var applied []byte
	kubectl.EXPECT().ApplyKubeSpecFromBytesForce(ctx, cluster, gomock.Any()).
		DoAndReturn(func(_ context.Context, _ *types.Cluster, data []byte) error {
			applied = data
			return nil
		})

	if err := provider.applyHardwareUpgrade(ctx, cluster); err != nil {
		t.Fatalf("applyHardwareUpgrade: %v", err)
	}
	if !bytes.Contains(applied, []byte("other-cluster-hw")) {
		t.Errorf("Hardware read from the cluster was not applied for a management cluster:\n%s", applied)
	}
}
