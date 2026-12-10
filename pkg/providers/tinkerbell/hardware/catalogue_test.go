package hardware_test

import (
	"bufio"
	"bytes"
	"testing"

	"github.com/onsi/gomega"
	tinkv1alpha1 "github.com/tinkerbell/tink/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/aws/eks-anywhere/pkg/providers/tinkerbell/hardware"
)

const hardwareManifestsYAML = `
apiVersion: tinkerbell.org/v1alpha1
kind: Hardware
metadata:
  labels:
    clusterctl.cluster.x-k8s.io/move: "true"
  name: worker1
  namespace: eksa-system
spec:
  metadata:
    instance:
      id: "foo"
status: {}
---
apiVersion: tinkerbell.org/v1alpha1
kind: Machine
metadata:
  labels:
    clusterctl.cluster.x-k8s.io/move: "true"
  name: bmc-worker1
  namespace: eksa-system
spec:
  connection:
    authSecretRef:
      name: bmc-worker1-auth
      namespace: eksa-system
    host: 192.168.0.10
status: {}
---
apiVersion: v1
data:
  password: QWRtaW4=
  username: YWRtaW4=
kind: Secret
metadata:
  labels:
    clusterctl.cluster.x-k8s.io/move: "true"
  name: bmc-worker1-auth
  namespace: eksa-system
type: kubernetes.io/basic-auth
`

func TestParseYAMLCatalogueWithData(t *testing.T) {
	g := gomega.NewWithT(t)

	buffer := bufio.NewReader(bytes.NewBufferString(hardwareManifestsYAML))
	catalogue := hardware.NewCatalogue()

	err := hardware.ParseYAMLCatalogue(catalogue, buffer)
	g.Expect(err).ToNot(gomega.HaveOccurred())

	g.Expect(catalogue.TotalHardware()).To(gomega.Equal(1))
	g.Expect(catalogue.TotalBMCs()).To(gomega.Equal(1))
	g.Expect(catalogue.TotalSecrets()).To(gomega.Equal(1))
}

func TestParseYAMLCatalogueWithoutData(t *testing.T) {
	g := gomega.NewWithT(t)

	var buf bytes.Buffer
	buffer := bufio.NewReader(&buf)
	catalogue := hardware.NewCatalogue()

	err := hardware.ParseYAMLCatalogue(catalogue, buffer)
	g.Expect(err).ToNot(gomega.HaveOccurred())

	g.Expect(catalogue.TotalHardware()).To(gomega.Equal(0))
	g.Expect(catalogue.TotalBMCs()).To(gomega.Equal(0))
	g.Expect(catalogue.TotalSecrets()).To(gomega.Equal(0))
}

func TestMarshalCatalogueWithHardwareFilter(t *testing.T) {
	g := gomega.NewWithT(t)
	catalogue := hardware.NewCatalogue()
	g.Expect(hardware.ParseYAMLCatalogue(catalogue, bufio.NewReader(bytes.NewBufferString(hardwareManifestsYAML)))).To(gomega.Succeed())

	other := &tinkv1alpha1.Hardware{
		TypeMeta:   metav1.TypeMeta{Kind: "Hardware", APIVersion: "tinkerbell.org/v1alpha1"},
		ObjectMeta: metav1.ObjectMeta{Name: "other-cluster-hw", Namespace: "eksa-system", ResourceVersion: "12345"},
	}
	g.Expect(catalogue.InsertHardware(other)).To(gomega.Succeed())

	all, err := hardware.MarshalCatalogue(catalogue)
	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(string(all)).To(gomega.ContainSubstring("other-cluster-hw"))

	filtered, err := hardware.MarshalCatalogueWithHardwareFilter(catalogue, func(hw *tinkv1alpha1.Hardware) bool {
		return hw != other
	})
	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(string(filtered)).NotTo(gomega.ContainSubstring("other-cluster-hw"))
	g.Expect(string(filtered)).To(gomega.ContainSubstring("name: worker1"))
	g.Expect(string(filtered)).To(gomega.ContainSubstring("name: bmc-worker1"))
	g.Expect(string(filtered)).To(gomega.ContainSubstring("name: bmc-worker1-auth"))

	none, err := hardware.MarshalCatalogueWithHardwareFilter(hardware.NewCatalogue(), nil)
	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(none).To(gomega.BeEmpty())
}
