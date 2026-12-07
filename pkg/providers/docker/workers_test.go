package docker_test

import (
	"context"
	"testing"
	"time"

	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	bootstrapv1beta2 "sigs.k8s.io/cluster-api/api/bootstrap/kubeadm/v1beta2"
	clusterv1beta2 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	dockerv1 "sigs.k8s.io/cluster-api/test/infrastructure/docker/api/v1beta2"

	"github.com/aws/eks-anywhere/internal/test"
	anywherev1 "github.com/aws/eks-anywhere/pkg/api/v1alpha1"
	"github.com/aws/eks-anywhere/pkg/clients/kubernetes"
	"github.com/aws/eks-anywhere/pkg/cluster"
	"github.com/aws/eks-anywhere/pkg/clusterapi"
	"github.com/aws/eks-anywhere/pkg/controller/clientutil"
	"github.com/aws/eks-anywhere/pkg/providers/docker"
	"github.com/aws/eks-anywhere/pkg/utils/ptr"
	releasev1 "github.com/aws/eks-anywhere/release/api/v1alpha1"
)

func TestWorkersSpecNewCluster(t *testing.T) {
	g := NewWithT(t)
	logger := test.NewNullLogger()
	ctx := context.Background()
	spec := testClusterSpec()
	client := test.NewFakeKubeClient()

	workers, err := docker.WorkersSpec(ctx, logger, client, spec)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(workers).NotTo(BeNil())
	g.Expect(workers.Groups).To(HaveLen(2))
	g.Expect(workers.Groups).To(ConsistOf(
		clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
			KubeadmConfigTemplate:   kubeadmConfigTemplate(),
			MachineDeployment:       machineDeployment(),
			ProviderMachineTemplate: dockerMachineTemplate("test-md-0-1"),
		},
		clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
			KubeadmConfigTemplate: kubeadmConfigTemplate(
				func(kct *bootstrapv1beta2.KubeadmConfigTemplate) {
					kct.Name = "test-md-1-1"
				},
			),
			MachineDeployment: machineDeployment(
				func(md *clusterv1beta2.MachineDeployment) {
					md.Name = "test-md-1"
					md.Spec.Template.Spec.InfrastructureRef.Name = "test-md-1-1"
					md.Spec.Template.Spec.Bootstrap.ConfigRef.Name = "test-md-1-1"
				},
			),
			ProviderMachineTemplate: dockerMachineTemplate("test-md-1-1"),
		},
	))
}

func TestWorkersSpecUpgradeCluster(t *testing.T) {
	g := NewWithT(t)
	logger := test.NewNullLogger()
	ctx := context.Background()
	spec := testClusterSpec()

	currentGroup1 := clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
		KubeadmConfigTemplate:   kubeadmConfigTemplate(),
		MachineDeployment:       machineDeployment(),
		ProviderMachineTemplate: dockerMachineTemplate("test-md-0-1"),
	}

	currentGroup2 := clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
		KubeadmConfigTemplate: kubeadmConfigTemplate(
			func(kct *bootstrapv1beta2.KubeadmConfigTemplate) {
				kct.Name = "test-md-1-1"
			},
		),
		MachineDeployment: machineDeployment(
			func(md *clusterv1beta2.MachineDeployment) {
				md.Name = "test-md-1"
				md.Spec.Template.Spec.InfrastructureRef.Name = "test-md-1-1"
				md.Spec.Template.Spec.Bootstrap.ConfigRef.Name = "test-md-1-1"
			},
		),
		ProviderMachineTemplate: dockerMachineTemplate("test-md-1-1"),
	}

	// Always make copies before passing to client since it does modifies the api objects
	// Like for example, the ResourceVersion
	expectedGroup1 := currentGroup1.DeepCopy()
	expectedGroup2 := currentGroup2.DeepCopy()

	objs := make([]kubernetes.Object, 0, 6)
	objs = append(objs, currentGroup1.Objects()...)
	objs = append(objs, currentGroup2.Objects()...)
	client := test.NewFakeKubeClient(clientutil.ObjectsToClientObjects(objs)...)

	// This will cause a change in the kubeadmconfigtemplate which we also treat as immutable
	spec.Cluster.Spec.WorkerNodeGroupConfigurations[0].Taints = []corev1.Taint{
		{
			Key:    "a",
			Value:  "accept",
			Effect: corev1.TaintEffectNoSchedule,
		},
	}
	expectedGroup1.KubeadmConfigTemplate.Spec.Template.Spec.JoinConfiguration.NodeRegistration.Taints = &[]corev1.Taint{
		{
			Key:    "a",
			Value:  "accept",
			Effect: corev1.TaintEffectNoSchedule,
		},
	}
	expectedGroup1.KubeadmConfigTemplate.Name = "test-md-0-2"
	expectedGroup1.MachineDeployment.Spec.Template.Spec.Bootstrap.ConfigRef.Name = "test-md-0-2"

	// This will cause a change in the docker machine templates, which are immutable
	spec.VersionsBundles["1.23"].EksD.KindNode = releasev1.Image{
		URI: "my-new-kind-image:tag",
	}
	expectedGroup1.ProviderMachineTemplate.Spec.Template.Spec.CustomImage = "my-new-kind-image:tag"
	expectedGroup1.ProviderMachineTemplate.Name = "test-md-0-2"
	expectedGroup1.MachineDeployment.Spec.Template.Spec.InfrastructureRef.Name = "test-md-0-2"

	expectedGroup2.ProviderMachineTemplate.Spec.Template.Spec.CustomImage = "my-new-kind-image:tag"
	expectedGroup2.ProviderMachineTemplate.Name = "test-md-1-2"
	expectedGroup2.MachineDeployment.Spec.Template.Spec.InfrastructureRef.Name = "test-md-1-2"

	workers, err := docker.WorkersSpec(ctx, logger, client, spec)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(workers).NotTo(BeNil())
	g.Expect(workers.Groups).To(HaveLen(2))
	g.Expect(workers.Groups).To(ConsistOf(*expectedGroup1, *expectedGroup2))
}

func TestWorkersSpecUpgradeClusterRemoveLabels(t *testing.T) {
	g := NewWithT(t)
	logger := test.NewNullLogger()
	ctx := context.Background()
	spec := testClusterSpec()

	kct := kubeadmConfigTemplate()
	kct.Spec.Template.Spec.JoinConfiguration.NodeRegistration.KubeletExtraArgs = []bootstrapv1beta2.Arg{
		{Name: "cgroup-driver", Value: ptr.String("cgroupfs")},
		{Name: "eviction-hard", Value: ptr.String("nodefs.available<0%,nodefs.inodesFree<0%,imagefs.available<0%")},
		{Name: "node-labels", Value: ptr.String("foo=bar")},
		{Name: "tls-cipher-suites", Value: ptr.String("TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256")},
	}

	currentGroup1 := clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
		KubeadmConfigTemplate:   kct,
		MachineDeployment:       machineDeployment(),
		ProviderMachineTemplate: dockerMachineTemplate("test-md-0-1"),
	}

	currentGroup2 := clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
		KubeadmConfigTemplate: kubeadmConfigTemplate(
			func(kct *bootstrapv1beta2.KubeadmConfigTemplate) {
				kct.Name = "test-md-1-1"
			},
		),
		MachineDeployment: machineDeployment(
			func(md *clusterv1beta2.MachineDeployment) {
				md.Name = "test-md-1"
				md.Spec.Template.Spec.InfrastructureRef.Name = "test-md-1-1"
				md.Spec.Template.Spec.Bootstrap.ConfigRef.Name = "test-md-1-1"
			},
		),
		ProviderMachineTemplate: dockerMachineTemplate("test-md-1-1"),
	}

	// Always make copies before passing to client since it does modifies the api objects
	// Like for example, the ResourceVersion
	expectedGroup1 := currentGroup1.DeepCopy()
	expectedGroup2 := currentGroup2.DeepCopy()

	objs := make([]kubernetes.Object, 0, 6)
	objs = append(objs, currentGroup1.Objects()...)
	client := test.NewFakeKubeClient(clientutil.ObjectsToClientObjects(objs)...)

	// This will cause a change in the kubeadmconfigtemplate which we also treat as immutable
	spec.Cluster.Spec.WorkerNodeGroupConfigurations[0].Labels = map[string]string{}

	expectedGroup1.KubeadmConfigTemplate.Spec.Template.Spec.JoinConfiguration.NodeRegistration.KubeletExtraArgs = []bootstrapv1beta2.Arg{
		{Name: "cgroup-driver", Value: ptr.String("cgroupfs")},
		{Name: "eviction-hard", Value: ptr.String("nodefs.available<0%,nodefs.inodesFree<0%,imagefs.available<0%")},
		{Name: "tls-cipher-suites", Value: ptr.String("TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256")},
	}
	expectedGroup1.KubeadmConfigTemplate.Name = "test-md-0-2"
	expectedGroup1.MachineDeployment.Spec.Template.Spec.Bootstrap.ConfigRef.Name = "test-md-0-2"

	workers, err := docker.WorkersSpec(ctx, logger, client, spec)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(workers).NotTo(BeNil())
	g.Expect(workers.Groups).To(HaveLen(2))
	g.Expect(workers.Groups).To(ConsistOf(*expectedGroup1, *expectedGroup2))
}

func TestWorkersSpecNoMachineTemplateChanges(t *testing.T) {
	g := NewWithT(t)
	logger := test.NewNullLogger()
	ctx := context.Background()
	spec := testClusterSpec()

	currentGroup1 := clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
		KubeadmConfigTemplate:   kubeadmConfigTemplate(),
		MachineDeployment:       machineDeployment(),
		ProviderMachineTemplate: dockerMachineTemplate("test-md-0-1"),
	}

	currentGroup2 := clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
		KubeadmConfigTemplate: kubeadmConfigTemplate(
			func(kct *bootstrapv1beta2.KubeadmConfigTemplate) {
				kct.Name = "test-md-1-1"
			},
		),
		MachineDeployment: machineDeployment(
			func(md *clusterv1beta2.MachineDeployment) {
				md.Name = "test-md-1"
				md.Spec.Template.Spec.InfrastructureRef.Name = "test-md-1-1"
				md.Spec.Template.Spec.Bootstrap.ConfigRef.Name = "test-md-1-1"
			},
		),
		ProviderMachineTemplate: dockerMachineTemplate("test-md-1-1"),
	}

	// Always make copies before passing to client since it does modifies the api objects
	// Like for example, the ResourceVersion
	expectedGroup1 := currentGroup1.DeepCopy()
	expectedGroup2 := currentGroup2.DeepCopy()

	// This mimics what would happen if the objects were returned by a real api server
	// It helps make sure that the immutable object comparison is able to deal with these
	// kind of changes.
	currentGroup1.ProviderMachineTemplate.CreationTimestamp = metav1.NewTime(time.Now())
	currentGroup1.ProviderMachineTemplate.CreationTimestamp = metav1.NewTime(time.Now())

	// This is testing defaults. It's possible that some default logic will set items that are not set in our machine templates.
	// We need to take this into consideration when checking for equality.
	currentGroup1.ProviderMachineTemplate.Spec.Template.Spec.ProviderID = "default-id"
	currentGroup2.ProviderMachineTemplate.Spec.Template.Spec.ProviderID = "default-id"

	objs := make([]kubernetes.Object, 0, 6)
	objs = append(objs, currentGroup1.Objects()...)
	objs = append(objs, currentGroup2.Objects()...)
	client := test.NewFakeKubeClient(clientutil.ObjectsToClientObjects(objs)...)

	workers, err := docker.WorkersSpec(ctx, logger, client, spec)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(workers).NotTo(BeNil())
	g.Expect(workers.Groups).To(HaveLen(2))
	g.Expect(workers.Groups).To(ConsistOf(*expectedGroup1, *expectedGroup2))
}

func TestWorkersSpecErrorFromClient(t *testing.T) {
	g := NewWithT(t)
	logger := test.NewNullLogger()
	ctx := context.Background()
	spec := testClusterSpec()
	client := test.NewFakeKubeClientAlwaysError()
	_, err := docker.WorkersSpec(ctx, logger, client, spec)
	g.Expect(err).To(MatchError(ContainSubstring("updating docker worker immutable object names")))
}

func TestWorkersSpecMachineTemplateNotFound(t *testing.T) {
	g := NewWithT(t)
	logger := test.NewNullLogger()
	ctx := context.Background()
	spec := testClusterSpec()
	client := test.NewFakeKubeClient(machineDeployment())
	_, err := docker.WorkersSpec(ctx, logger, client, spec)
	g.Expect(err).NotTo(HaveOccurred())
}

func TestWorkersSpecRegistryMirrorMissingPauseImage(t *testing.T) {
	g := NewWithT(t)
	spec := testClusterSpec()
	spec.Cluster.Spec.RegistryMirrorConfiguration = test.RegistryMirrorInsecureSkipVerifyEnabled()
	spec.RootVersionsBundle().KubeDistro.Pause = releasev1.Image{}

	workers, err := docker.WorkersSpec(context.Background(), test.NewNullLogger(), test.NewFakeKubeClient(), spec)
	g.Expect(err).To(MatchError(ContainSubstring("pause image is missing from the EKS-D release")))
	g.Expect(workers).To(BeNil())
}

func TestWorkersSpecRegistryMirrorConfiguration(t *testing.T) {
	logger := test.NewNullLogger()
	ctx := context.Background()
	client := test.NewFakeKubeClient()

	tests := []struct {
		name         string
		mirrorConfig *anywherev1.RegistryMirrorConfiguration
		files        []bootstrapv1beta2.File
	}{
		{
			name:         "insecure skip verify",
			mirrorConfig: test.RegistryMirrorInsecureSkipVerifyEnabled(),
			files:        test.RegistryMirrorConfigFilesInsecureSkipVerify(),
		},
		{
			name:         "insecure skip verify with ca cert",
			mirrorConfig: test.RegistryMirrorInsecureSkipVerifyEnabledAndCACert(),
			files:        test.RegistryMirrorConfigFilesInsecureSkipVerifyAndCACert(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := testClusterSpec()
			spec.Cluster.Spec.RegistryMirrorConfiguration = tt.mirrorConfig
			workers, err := docker.WorkersSpec(ctx, logger, client, spec)

			g := NewWithT(t)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(workers).NotTo(BeNil())
			g.Expect(workers.Groups).To(HaveLen(2))
			g.Expect(workers.Groups).To(ConsistOf(
				clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
					KubeadmConfigTemplate: kubeadmConfigTemplate(func(kct *bootstrapv1beta2.KubeadmConfigTemplate) {
						kct.Spec.Template.Spec.Files = append(kct.Spec.Template.Spec.Files, tt.files...)
						kct.Spec.Template.Spec.PreKubeadmCommands = append(kct.Spec.Template.Spec.PreKubeadmCommands, test.RegistryMirrorPreKubeadmCommands()...)
						kct.Spec.Template.Spec.PreKubeadmCommands = append(kct.Spec.Template.Spec.PreKubeadmCommands, testPauseImageAliasCommand)
					}),
					MachineDeployment:       machineDeployment(),
					ProviderMachineTemplate: dockerMachineTemplate("test-md-0-1"),
				},
				clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
					KubeadmConfigTemplate: kubeadmConfigTemplate(
						func(kct *bootstrapv1beta2.KubeadmConfigTemplate) {
							kct.Name = "test-md-1-1"
							kct.Spec.Template.Spec.Files = append(kct.Spec.Template.Spec.Files, tt.files...)
							kct.Spec.Template.Spec.PreKubeadmCommands = append(kct.Spec.Template.Spec.PreKubeadmCommands, test.RegistryMirrorPreKubeadmCommands()...)
							kct.Spec.Template.Spec.PreKubeadmCommands = append(kct.Spec.Template.Spec.PreKubeadmCommands, testPauseImageAliasCommand)
						},
					),
					MachineDeployment: machineDeployment(
						func(md *clusterv1beta2.MachineDeployment) {
							md.Name = "test-md-1"
							md.Spec.Template.Spec.InfrastructureRef.Name = "test-md-1-1"
							md.Spec.Template.Spec.Bootstrap.ConfigRef.Name = "test-md-1-1"
						},
					),
					ProviderMachineTemplate: dockerMachineTemplate("test-md-1-1"),
				},
			))
		})
	}
}

func TestWorkersSpecUpgradeRolloutStrategy(t *testing.T) {
	g := NewWithT(t)
	logger := test.NewNullLogger()
	ctx := context.Background()
	spec := testClusterSpec(func(s *cluster.Spec) {
		s.Cluster.Spec.WorkerNodeGroupConfigurations = []anywherev1.WorkerNodeGroupConfiguration{
			{
				Count:           ptr.Int(3),
				MachineGroupRef: &anywherev1.Ref{Name: "test"},
				Name:            "md-0",
				UpgradeRolloutStrategy: &anywherev1.WorkerNodesUpgradeRolloutStrategy{
					RollingUpdate: &anywherev1.WorkerNodesRollingUpdateParams{
						MaxSurge:       1,
						MaxUnavailable: 0,
					},
				},
			},
		}
	})
	client := test.NewFakeKubeClient()

	workers, err := docker.WorkersSpec(ctx, logger, client, spec)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(workers).NotTo(BeNil())
	g.Expect(workers.Groups).To(HaveLen(1))
	g.Expect(workers.Groups).To(ConsistOf(
		clusterapi.WorkerGroup[*dockerv1.DockerMachineTemplate]{
			KubeadmConfigTemplate: kubeadmConfigTemplate(),
			MachineDeployment: machineDeployment(func(m *clusterv1beta2.MachineDeployment) {
				maxSurge := intstr.FromInt(1)
				maxUnavailable := intstr.FromInt(0)
				m.Spec.Rollout.Strategy = clusterv1beta2.MachineDeploymentRolloutStrategy{
					Type: clusterv1beta2.RollingUpdateMachineDeploymentStrategyType,
					RollingUpdate: clusterv1beta2.MachineDeploymentRolloutStrategyRollingUpdate{
						MaxSurge:       &maxSurge,
						MaxUnavailable: &maxUnavailable,
					},
				}
			}),
			ProviderMachineTemplate: dockerMachineTemplate("test-md-0-1"),
		},
	))
}

func kubeadmConfigTemplate(opts ...func(*bootstrapv1beta2.KubeadmConfigTemplate)) *bootstrapv1beta2.KubeadmConfigTemplate {
	o := &bootstrapv1beta2.KubeadmConfigTemplate{
		TypeMeta: metav1.TypeMeta{
			Kind:       "KubeadmConfigTemplate",
			APIVersion: "bootstrap.cluster.x-k8s.io/v1beta2",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-md-0-1",
			Namespace: "eksa-system",
		},
		Spec: bootstrapv1beta2.KubeadmConfigTemplateSpec{
			Template: bootstrapv1beta2.KubeadmConfigTemplateResource{
				Spec: bootstrapv1beta2.KubeadmConfigSpec{
					JoinConfiguration: bootstrapv1beta2.JoinConfiguration{
						NodeRegistration: bootstrapv1beta2.NodeRegistrationOptions{
							CRISocket: "/var/run/containerd/containerd.sock",
							KubeletExtraArgs: []bootstrapv1beta2.Arg{
								{Name: "cgroup-driver", Value: ptr.String("cgroupfs")},
								{Name: "eviction-hard", Value: ptr.String("nodefs.available<0%,nodefs.inodesFree<0%,imagefs.available<0%")},
								{Name: "tls-cipher-suites", Value: ptr.String("TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256")},
							},
							Taints: &[]corev1.Taint{},
						},
					},
				},
			},
		},
	}

	for _, opt := range opts {
		opt(o)
	}

	return o
}

func machineDeployment(opts ...func(*clusterv1beta2.MachineDeployment)) *clusterv1beta2.MachineDeployment {
	o := &clusterv1beta2.MachineDeployment{
		TypeMeta: metav1.TypeMeta{
			Kind:       "MachineDeployment",
			APIVersion: "cluster.x-k8s.io/v1beta2",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-md-0",
			Namespace: "eksa-system",
		},
		Spec: clusterv1beta2.MachineDeploymentSpec{
			ClusterName: "test",
			Replicas:    ptr.Int32(3),
			Selector: metav1.LabelSelector{
				MatchLabels: map[string]string{},
			},
			Template: clusterv1beta2.MachineTemplateSpec{
				ObjectMeta: clusterv1beta2.ObjectMeta{},
				Spec: clusterv1beta2.MachineSpec{
					ClusterName: "test",
					Bootstrap: clusterv1beta2.Bootstrap{
						ConfigRef: clusterv1beta2.ContractVersionedObjectReference{
							Kind:     "KubeadmConfigTemplate",
							Name:     "test-md-0-1",
							APIGroup: "bootstrap.cluster.x-k8s.io",
						},
					},
					InfrastructureRef: clusterv1beta2.ContractVersionedObjectReference{
						Kind:     "DockerMachineTemplate",
						Name:     "test-md-0-1",
						APIGroup: "infrastructure.cluster.x-k8s.io",
					},
					Version: "v1.23.12-eks-1-23-6",
				},
			},
		},
	}

	for _, opt := range opts {
		opt(o)
	}

	return o
}
