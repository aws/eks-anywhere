package v1alpha1_test

import (
	"testing"

	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/aws/eks-anywhere/pkg/api/v1alpha1"
)

func TestTinkerbellDatacenterConfigValidateFail(t *testing.T) {
	tests := []struct {
		name    string
		tinkDC  *v1alpha1.TinkerbellDatacenterConfig
		wantErr string
	}{
		{
			name: "Empty Tink IP",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.TinkerbellIP = ""
			}),
			wantErr: "missing spec.tinkerbellIP field",
		},
		{
			name: "Invalid Tink IP",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.TinkerbellIP = "10"
			}),
			wantErr: "invalid tinkerbell ip: ",
		},
		{
			name: "Invalid DHCPv6 pool",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.DHCPv6Config = &v1alpha1.DHCPv6Config{DerivedAddressPool: "192.0.2.0/24"}
			}),
			wantErr: "DHCPv6 derivedAddressPool must be a usable IPv6 unicast prefix between /1 and /64",
		},
		{
			name: "DHCPv6 pool too narrow",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.DHCPv6Config = &v1alpha1.DHCPv6Config{DerivedAddressPool: "2001:db8::/96"}
			}),
			wantErr: "DHCPv6 derivedAddressPool must be a usable IPv6 unicast prefix between /1 and /64",
		},
		{
			name: "DHCPv6 pool overlaps multicast space",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.DHCPv6Config = &v1alpha1.DHCPv6Config{DerivedAddressPool: "8000::/1"}
			}),
			wantErr: "DHCPv6 derivedAddressPool must be a usable IPv6 unicast prefix between /1 and /64",
		},
		{
			name: "DHCPv6 zero pool",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.DHCPv6Config = &v1alpha1.DHCPv6Config{DerivedAddressPool: "::/0"}
			}),
			wantErr: "DHCPv6 derivedAddressPool must be a usable IPv6 unicast prefix between /1 and /64",
		},
		{
			name: "DHCPv6 link-local pool",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.DHCPv6Config = &v1alpha1.DHCPv6Config{DerivedAddressPool: "fe80::/64"}
			}),
			wantErr: "DHCPv6 derivedAddressPool must be a usable IPv6 unicast prefix between /1 and /64",
		},
		{
			name: "DHCPv6 multicast pool",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.DHCPv6Config = &v1alpha1.DHCPv6Config{DerivedAddressPool: "ff00::/8"}
			}),
			wantErr: "DHCPv6 derivedAddressPool must be a usable IPv6 unicast prefix between /1 and /64",
		},
		{
			name: "DHCPv6 IPv4-mapped pool",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.DHCPv6Config = &v1alpha1.DHCPv6Config{DerivedAddressPool: "::ffff:0:0/64"}
			}),
			wantErr: "DHCPv6 derivedAddressPool must be a usable IPv6 unicast prefix between /1 and /64",
		},
		{
			name: "Invalid OS Image URL",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.OSImageURL = "test"
			}),
			wantErr: "parsing osImageOverride: parse \"test\": invalid URI for request",
		},
		{
			name: "ISO URL set, isoBoot not enabled",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.HookIsoURL = "127.0.0.1:8080/hook.iso"
			}),
			wantErr: "isoURL can be set, only when isoBoot is set to true",
		},
		{
			name: "BMC ISO URL without ISO boot",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.IsoBootURL = "http://192.0.2.10:7172/iso6/hook.iso"
			}),
			wantErr: "isoBootURL can be set only when isoBoot is true",
		},
		{
			name: "Relative BMC ISO URL",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.IsoBoot = true
				dc.Spec.IsoBootURL = "/iso6/hook.iso"
			}),
			wantErr: "isoBootURL must be an absolute HTTP or HTTPS URL",
		},
		{
			name: "Non-HTTP BMC ISO URL",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.IsoBoot = true
				dc.Spec.IsoBootURL = "ftp://192.0.2.10/iso6/hook.iso"
			}),
			wantErr: "isoBootURL must be an absolute HTTP or HTTPS URL",
		},
		{
			name: "IPv6 BMC ISO URL uses IPv4 handler",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.TinkerbellIP = "2001:db8::10"
				dc.Spec.IsoBoot = true
				dc.Spec.IsoBootURL = "http://192.0.2.10:7172/iso/hook.iso"
			}),
			wantErr: "isoBootURL path must end with /iso6/hook.iso",
		},
		{
			name: "IPv4 BMC ISO URL uses IPv6 handler",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.IsoBoot = true
				dc.Spec.IsoBootURL = "http://192.0.2.10:7172/iso6/hook.iso"
			}),
			wantErr: "isoBootURL path must end with /iso/hook.iso",
		},
		{
			name: "Invalid ISO URL",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.IsoBoot = true
				dc.Spec.HookIsoURL = "test"
			}),
			wantErr: "parsing hookIsoURL: parse \"test\": invalid URI for request",
		},
		{
			name: "Invalid hook Image URL",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.Spec.HookImagesURLPath = "test"
			}),
			wantErr: "parsing hookOverride: parse \"test\": invalid URI for request",
		},
		{
			name: "invalid object data",
			tinkDC: newTinkerbellDatacenterConfig(func(dc *v1alpha1.TinkerbellDatacenterConfig) {
				dc.ObjectMeta.Name = ""
			}),
			wantErr: "TinkerbellDatacenterConfig: missing name",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(tt.tinkDC.Validate()).To(MatchError(ContainSubstring(tt.wantErr)))
		})
	}
}

func TestTinkerbellDatacenterConfigValidateSuccess(t *testing.T) {
	tinkDC := createTinkerbellDatacenterConfig()

	g := NewWithT(t)
	g.Expect(tinkDC.Validate()).To(Succeed())
}

func TestTinkerbellDatacenterConfigIPXEBinary(t *testing.T) {
	for _, binary := range []string{"ipxe.efi", "snponly-x86_64.efi"} {
		t.Run(binary, func(t *testing.T) {
			dc := createTinkerbellDatacenterConfig()
			dc.Spec.IPXEBinary = binary
			NewWithT(t).Expect(dc.Validate()).To(Succeed())
		})
	}
	dc := createTinkerbellDatacenterConfig()
	dc.Spec.IPXEBinary = "unknown.efi"
	NewWithT(t).Expect(dc.Validate()).To(MatchError(ContainSubstring("unsupported spec.ipxeBinary")))
}

func TestTinkerbellDatacenterConfigIsoBootValidateSuccess(t *testing.T) {
	tinkDC := createTinkerbellDatacenterConfig()
	tinkDC.Spec.IsoBoot = true

	g := NewWithT(t)
	g.Expect(tinkDC.Validate()).To(Succeed())
}

func TestTinkerbellDatacenterConfigIsoURLValidateSuccess(t *testing.T) {
	tinkDC := createTinkerbellDatacenterConfig()
	tinkDC.Spec.IsoBoot = true
	tinkDC.Spec.HookIsoURL = "http://127.0.0.1:8080/hook.iso"

	g := NewWithT(t)
	g.Expect(tinkDC.Validate()).To(Succeed())
}

func TestTinkerbellDatacenterConfigDHCPv6ValidateSuccess(t *testing.T) {
	tinkDC := createTinkerbellDatacenterConfig()
	tinkDC.Spec.TinkerbellIP = "2001:db8::10"
	tinkDC.Spec.DHCPv6Config = &v1alpha1.DHCPv6Config{DerivedAddressPool: "2001:db8:1::/64"}

	g := NewWithT(t)
	g.Expect(tinkDC.Validate()).To(Succeed())
}

func TestTinkerbellDatacenterConfigISOBootURLValidateSuccess(t *testing.T) {
	for _, address := range []string{
		"http://192.0.2.10:7172/iso6/hook.iso",
		"https://[2001:db8::10]:7443/iso6/hook.iso",
	} {
		t.Run(address, func(t *testing.T) {
			tinkDC := createTinkerbellDatacenterConfig()
			tinkDC.Spec.TinkerbellIP = "2001:db8::10"
			tinkDC.Spec.IsoBoot = true
			tinkDC.Spec.IsoBootURL = address
			NewWithT(t).Expect(tinkDC.Validate()).To(Succeed())
		})
	}
}

func TestTinkerbellDatacenterConfigIPv4ISOBootURLValidateSuccess(t *testing.T) {
	tinkDC := createTinkerbellDatacenterConfig()
	tinkDC.Spec.IsoBoot = true
	tinkDC.Spec.IsoBootURL = "http://192.0.2.10:7172/media/iso/hook.iso"
	NewWithT(t).Expect(tinkDC.Validate()).To(Succeed())
}

func newTinkerbellDatacenterConfig(opts ...func(*v1alpha1.TinkerbellDatacenterConfig)) *v1alpha1.TinkerbellDatacenterConfig {
	c := createTinkerbellDatacenterConfig()
	for _, o := range opts {
		o(c)
	}

	return c
}

type tinkerbellDatacenterOpt func(dc *v1alpha1.TinkerbellDatacenterConfig)

func createTinkerbellDatacenterConfig(opts ...tinkerbellDatacenterOpt) *v1alpha1.TinkerbellDatacenterConfig {
	dc := &v1alpha1.TinkerbellDatacenterConfig{
		TypeMeta: metav1.TypeMeta{},
		ObjectMeta: metav1.ObjectMeta{
			Annotations: make(map[string]string, 1),
			Name:        "tinkerbelldatacenterconfig",
		},
		Spec: v1alpha1.TinkerbellDatacenterConfigSpec{
			TinkerbellIP: "1.1.1.1",
		},
		Status: v1alpha1.TinkerbellDatacenterConfigStatus{},
	}

	for _, opt := range opts {
		opt(dc)
	}

	return dc
}
