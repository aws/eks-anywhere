package stack_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"sigs.k8s.io/yaml"

	"github.com/aws/eks-anywhere/internal/test"
	"github.com/aws/eks-anywhere/pkg/api/v1alpha1"
	"github.com/aws/eks-anywhere/pkg/constants"
	"github.com/aws/eks-anywhere/pkg/features"
	filewritermocks "github.com/aws/eks-anywhere/pkg/filewriter/mocks"
	"github.com/aws/eks-anywhere/pkg/helm"
	"github.com/aws/eks-anywhere/pkg/providers/tinkerbell/stack"
	"github.com/aws/eks-anywhere/pkg/providers/tinkerbell/stack/mocks"
	"github.com/aws/eks-anywhere/pkg/registrymirror"
	"github.com/aws/eks-anywhere/pkg/types"
	releasev1alpha1 "github.com/aws/eks-anywhere/release/api/v1alpha1"
)

const (
	overridesFileName = "tinkerbell-chart-overrides.yaml"
	smee              = "smee"
	testIP            = "1.2.3.4"

	helmChartPath    = "public.ecr.aws/eks-anywhere/tinkerbell/tinkerbell-chart"
	helmChartName    = "tinkerbell-chart"
	helmChartVersion = "0.1.0"
)

var helmChartURI = fmt.Sprintf("%s:%s", helmChartPath, helmChartVersion)

func getTinkBundle() releasev1alpha1.TinkerbellBundle {
	return releasev1alpha1.TinkerbellBundle{
		TinkerbellStack: releasev1alpha1.TinkerbellStackBundle{
			Tink: releasev1alpha1.TinkBundle{
				TinkRelayInit: releasev1alpha1.Image{URI: "public.ecr.aws/eks-anywhere/tink-relay-init:latest"},
			},
			Boots: releasev1alpha1.Image{URI: "public.ecr.aws/eks-anywhere/tinkerbell:latest"},
			Hook: releasev1alpha1.HookBundle{
				Initramfs: releasev1alpha1.HookArch{
					Amd: releasev1alpha1.Archive{
						URI: "https://anywhere-assests.eks.amazonaws.com/tinkerbell/hook/initramfs-x86-64",
					},
				},
				ISO: releasev1alpha1.HookArch{
					Amd: releasev1alpha1.Archive{
						URI: "https://anywhere-assests.eks.amazonaws.com/tinkerbell/hook/hook-x86_64-efi-initrd.iso",
					},
				},
			},
			Stack: releasev1alpha1.Image{
				Name: "stack",
				URI:  "public.ecr.aws/eks-anywhere/tinkerbell/stack:0.1.0",
			},
			TinkebellChart: releasev1alpha1.Image{
				Name: helmChartName,
				URI:  helmChartURI,
			},
			TinkerbellCrds: releasev1alpha1.Image{
				Name: "tinkerbellCrds",
				URI:  "public.ecr.aws/eks-anywhere/tinkerbell/tinkerbell-crds:0.1.0",
			},
		},
		KubeVip: releasev1alpha1.Image{
			URI: "public.ecr.aws/eks-anywhere/kube-vip:latest",
		},
		Envoy: releasev1alpha1.Image{
			URI: "public.ecr.aws/eks-anywhere/envoy:latest",
		},
	}
}

func assertYamlFilesEqual(t *testing.T, wantYamlPath, gotYamlPath string) {
	processUpdate(t, wantYamlPath, gotYamlPath)

	if diff := cmp.Diff(unmarshalYamlToObject(t, wantYamlPath), unmarshalYamlToObject(t, gotYamlPath)); diff != "" {
		t.Errorf("Expected file mismatch (-want +got):\n%s", diff)
	}
}

func assertHTTPPort(t *testing.T, valuesPath string, wantPort int) {
	t.Helper()
	values := unmarshalYamlToObject(t, valuesPath)
	deployment := values["deployment"].(map[string]interface{})
	envs := deployment["envs"].(map[string]interface{})
	globals := envs["globals"].(map[string]interface{})
	assert.Equal(t, float64(wantPort), globals["httpPort"])
	service := values["service"].(map[string]interface{})
	ports := service["ports"].(map[string]interface{})
	http := ports["http"].(map[string]interface{})
	assert.Equal(t, float64(wantPort), http["port"])
}

func unmarshalYamlToObject(t *testing.T, filepath string) map[string]interface{} {
	unmarshaledObject := make(map[string]interface{})
	bytes := test.ReadFileAsBytes(t, filepath)
	if err := yaml.Unmarshal(bytes, &unmarshaledObject); err != nil {
		t.Fatalf("failed to unmarshal %s: %v", filepath, err)
	}

	return unmarshaledObject
}

func processUpdate(t *testing.T, goldenFilePath, generatedFilePath string) {
	if *test.UpdateGoldenFiles {
		if err := os.WriteFile(goldenFilePath, test.ReadFileAsBytes(t, generatedFilePath), 0o644); err != nil {
			t.Fatalf("failed to update golden file %s: %v", goldenFilePath, err)
		}
		log.Printf("Golden file updated: %s", goldenFilePath)
	}
}

// Note: This test contains generated files
// To automatically update the generated files, run the following
// go test -timeout 30s -run ^TestTinkerbellStackInstallWithDifferentOptions$ github.com/aws/eks-anywhere/pkg/providers/tinkerbell/stack -update -count=1 -v.
func TestTinkerbellStackInstallWithDifferentOptions(t *testing.T) {
	t.Setenv(features.TinkerbellSNPOnlyEnabledEnvVar, "")
	features.ClearCache()
	t.Cleanup(features.ClearCache)
	stackTests := []struct {
		name              string
		hookImageOverride string
		hookIsoOverride   string
		expectedFile      string
		installOnDocker   bool
		expectedHTTPPort  int
		registryMirror    *registrymirror.RegistryMirror
		proxyConfig       *v1alpha1.ProxyConfiguration
		opts              []stack.InstallOption
	}{
		{
			name:             "with_boots_on_docker",
			expectedFile:     "testdata/expected_with_boots_on_docker.yaml",
			installOnDocker:  true,
			expectedHTTPPort: 7172,
			opts:             []stack.InstallOption{stack.WithSmeeOnDocker()},
		},
		{
			name:         "with_boots_on_kubernetes",
			expectedFile: "testdata/expected_with_boots_on_kubernetes.yaml",
			opts:         []stack.InstallOption{stack.WithSmeeOnKubernetes()},
		},
		{
			name:         "with_host_port_enabled_true",
			expectedFile: "testdata/expected_with_host_port_enabled_true.yaml",
			opts:         []stack.InstallOption{stack.WithHostNetworkEnabled(true)},
		},
		{
			name:         "with_host_port_enabled_false",
			expectedFile: "testdata/expected_with_host_port_enabled_false.yaml",
			opts:         []stack.InstallOption{stack.WithHostNetworkEnabled(false)},
		},
		{
			name:         "with_load_balancer_enabled_true",
			expectedFile: "testdata/expected_with_load_balancer_enabled_true.yaml",
			opts:         []stack.InstallOption{stack.WithLoadBalancerEnabled(true)},
		},
		{
			name:         "with_load_balancer_enabled_false",
			expectedFile: "testdata/expected_with_load_balancer_enabled_false.yaml",
			opts:         []stack.InstallOption{stack.WithLoadBalancerEnabled(false)},
		},
		{
			name:         "with_load_balancer_interface",
			expectedFile: "testdata/expected_with_load_balancer_interface.yaml",
			opts:         []stack.InstallOption{stack.WithLoadBalancerInterface("test-interface")},
		},
		{
			name:         "with_kubernetes_options",
			expectedFile: "testdata/expected_with_kubernetes_options.yaml",
			opts: []stack.InstallOption{
				stack.WithSmeeOnKubernetes(),
				stack.WithLoadBalancerEnabled(true),
			},
		},
		{
			name:             "with_docker_options",
			expectedFile:     "testdata/expected_with_docker_options.yaml",
			installOnDocker:  true,
			expectedHTTPPort: 7172,
			opts: []stack.InstallOption{
				stack.WithSmeeOnDocker(),
				stack.WithHostNetworkEnabled(true),
				stack.WithLoadBalancerEnabled(false),
			},
		},
		{
			name:              "with_hook_override",
			hookImageOverride: "https://my-local-web-server/hook",
			expectedFile:      "testdata/expected_with_hook_override.yaml",
			opts:              []stack.InstallOption{},
		},
		{
			name:            "with_hook_iso_override",
			hookIsoOverride: "https://my-local-web-server/hook.iso",
			expectedFile:    "testdata/expected_with_hook_iso_override.yaml",
			opts:            []stack.InstallOption{},
		},
		{
			name:         "with_registry_mirror",
			expectedFile: "testdata/expected_with_registry_mirror.yaml",
			registryMirror: &registrymirror.RegistryMirror{
				BaseRegistry: "1.2.3.4:443",
				NamespacedRegistryMap: map[string]string{
					"public.ecr.aws": "1.2.3.4:443/custom",
				},
				Auth: true,
			},
			opts: []stack.InstallOption{},
		},
		{
			name:         "with_proxy_config",
			expectedFile: "testdata/expected_with_proxy_config.yaml",
			proxyConfig: &v1alpha1.ProxyConfiguration{
				HttpProxy:  "1.2.3.4:3128",
				HttpsProxy: "1.2.3.4:3128",
			},
			opts: []stack.InstallOption{},
		},
	}

	for _, stackTest := range stackTests {
		t.Run(stackTest.name, func(t *testing.T) {
			mockCtrl := gomock.NewController(t)
			docker := mocks.NewMockDocker(mockCtrl)
			helm := mocks.NewMockHelm(mockCtrl)
			folder, writer := test.NewWriter(t)
			cluster := &types.Cluster{Name: "test"}
			ctx := context.Background()
			s := stack.NewInstaller(docker, writer, helm, stackTest.hookIsoOverride, constants.EksaSystemNamespace, "192.168.0.0/16", stackTest.registryMirror, stackTest.proxyConfig)

			generatedOverridesPath := filepath.Join(folder, "generated", overridesFileName)
			if stackTest.registryMirror != nil && stackTest.registryMirror.Auth {
				t.Setenv("REGISTRY_USERNAME", "username")
				t.Setenv("REGISTRY_PASSWORD", "password")
				helm.EXPECT().RegistryLogin(ctx, "1.2.3.4:443", "username", "password")
				helm.EXPECT().UpgradeInstallChartWithValuesFile(ctx, "stack", fmt.Sprintf("oci://%s", "1.2.3.4:443/custom/eks-anywhere/tinkerbell/stack"), helmChartVersion, cluster.KubeconfigFile, constants.EksaSystemNamespace, generatedOverridesPath, gomock.Any())
			} else {
				helm.EXPECT().UpgradeInstallChartWithValuesFile(ctx, "stack", fmt.Sprintf("oci://%s", "public.ecr.aws/eks-anywhere/tinkerbell/stack"), helmChartVersion, cluster.KubeconfigFile, constants.EksaSystemNamespace, generatedOverridesPath, gomock.Any())
			}

			if stackTest.installOnDocker {
				docker.EXPECT().Run(ctx, "public.ecr.aws/eks-anywhere/tinkerbell:latest",
					smee,
					[]string{}, // Mono-repo binary uses env vars, not command line args
					"-v", gomock.Any(),
					"--network", "host",
					// Global settings
					"-e", "TINKERBELL_BACKEND=kube",
					"-e", "TINKERBELL_BACKEND_KUBE_CONFIG=/kubeconfig",
					"-e", gomock.Any(), // TINKERBELL_BACKEND_KUBE_NAMESPACE
					"-e", gomock.Any(), // TINKERBELL_PUBLIC_IPV4
					// Listeners must bind to the same IP that is advertised to
					// netbooting machines (multi-NIC admin machines).
					"-e", "TINKERBELL_BIND_ADDRESS="+testIP,
					"-e", "TINKERBELL_HTTP_PORT=7171",
					"-e", gomock.Any(), // TINKERBELL_TRUSTED_PROXIES
					// Enable flags
					"-e", "TINKERBELL_ENABLE_SMEE=true",
					"-e", "TINKERBELL_ENABLE_TOOTLES=false",
					"-e", "TINKERBELL_ENABLE_TINK_SERVER=false",
					"-e", "TINKERBELL_ENABLE_TINK_CONTROLLER=false",
					"-e", "TINKERBELL_ENABLE_RUFIO_CONTROLLER=false",
					"-e", "TINKERBELL_ENABLE_SECONDSTAR=false",
					"-e", "TINKERBELL_ENABLE_CRD_MIGRATIONS=false",
					// DHCP settings
					"-e", "TINKERBELL_DHCP_ENABLED=true",
					"-e", "TINKERBELL_DHCP_MODE=reservation",
					"-e", gomock.Any(), // TINKERBELL_DHCP_IP_FOR_PACKET
					"-e", gomock.Any(), // TINKERBELL_DHCP_SYSLOG_IP
					"-e", gomock.Any(), // TINKERBELL_DHCP_TFTP_IP
					"-e", gomock.Any(), // TINKERBELL_DHCP_IPXE_HTTP_BINARY_HOST
					"-e", gomock.Any(), // TINKERBELL_DHCP_IPXE_HTTP_BINARY_PORT
					"-e", gomock.Any(), // TINKERBELL_DHCP_IPXE_HTTP_SCRIPT_HOST
					"-e", gomock.Any(), // TINKERBELL_DHCP_IPXE_HTTP_SCRIPT_PORT
					// HTTP/iPXE settings
					"-e", gomock.Any(), // TINKERBELL_IPXE_HTTP_SCRIPT_OSIE_URL
					"-e", "TINKERBELL_IPXE_HTTP_SCRIPT_BIND_ADDR="+testIP,
					"-e", "TINKERBELL_IPXE_HTTP_SCRIPT_BIND_PORT=7171",
					"-e", gomock.Any(), // TINKERBELL_IPXE_HTTP_SCRIPT_EXTRA_KERNEL_ARGS
					"-e", gomock.Any(), // TINKERBELL_IPXE_SCRIPT_TINK_SERVER_ADDR_PORT
					"-e", "TINKERBELL_IPXE_SCRIPT_TINK_SERVER_INSECURE_TLS=true",
					// ISO settings
					"-e", "TINKERBELL_ISO_ENABLED=true",
					"-e", "TINKERBELL_ISO_STATIC_IPAM_ENABLED=true",
					"-e", gomock.Any(), // TINKERBELL_ISO_UPSTREAM_URL
					// TFTP settings
					"-e", "TINKERBELL_TFTP_SERVER_ENABLED=true",
					"-e", "TINKERBELL_TFTP_SERVER_BIND_ADDR="+testIP,
					// Syslog settings
					"-e", "TINKERBELL_SYSLOG_ENABLED=true",
					"-e", "TINKERBELL_SYSLOG_BIND_ADDR="+testIP,
				)

			}

			if err := s.Install(
				ctx,
				getTinkBundle(),
				testIP,
				cluster.KubeconfigFile,
				stackTest.hookImageOverride,
				stackTest.opts...,
			); err != nil {
				t.Fatalf("failed to install Tinkerbell stack: %v", err)
			}

			assertYamlFilesEqual(t, stackTest.expectedFile, generatedOverridesPath)
			wantPort := stackTest.expectedHTTPPort
			if wantPort == 0 {
				wantPort = 7171
			}
			assertHTTPPort(t, generatedOverridesPath, wantPort)
		})
	}
}

func TestTinkerbellSNPOnlyEnabled(t *testing.T) {
	t.Setenv(features.TinkerbellSNPOnlyEnabledEnvVar, "true")
	features.ClearCache()
	t.Cleanup(features.ClearCache)

	const mapping = "7=snponly-x86_64.efi,16=snponly-x86_64.efi"
	ctrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(ctrl)
	helmClient := mocks.NewMockHelm(ctrl)
	folder, writer := test.NewWriter(t)
	ctx := context.Background()
	s := stack.NewInstaller(docker, writer, helmClient, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)
	valuesPath := filepath.Join(folder, "generated", overridesFileName)
	helmClient.EXPECT().UpgradeInstallChartWithValuesFile(ctx, "stack", gomock.Any(), helmChartVersion, "", constants.EksaSystemNamespace, valuesPath, gomock.Any()).Times(4)
	docker.EXPECT().Run(ctx, getTinkBundle().TinkerbellStack.Boots.URI, smee, gomock.Any(), gomock.Any()).Do(
		func(_ context.Context, _, _ string, _ []string, flags ...string) {
			assert.Contains(t, flags, "TINKERBELL_IPXE_OVERRIDE_ARCH_MAPPING="+mapping)
		},
	)
	if err := s.Install(ctx, getTinkBundle(), testIP, "", "", stack.WithSmeeOnDocker()); err != nil {
		t.Fatal(err)
	}
	if err := s.Install(ctx, getTinkBundle(), testIP, "", "", stack.WithSmeeOnKubernetes()); err != nil {
		t.Fatal(err)
	}
	smeeValues := func() map[string]any {
		values := unmarshalYamlToObject(t, valuesPath)
		return values["deployment"].(map[string]any)["envs"].(map[string]any)["smee"].(map[string]any)
	}
	assert.Equal(t, mapping, smeeValues()["ipxeOverrideArchMapping"])

	if err := s.Upgrade(ctx, getTinkBundle(), testIP, "", ""); err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, mapping, smeeValues()["ipxeOverrideArchMapping"])

	// A management cluster upgrade in a new CLI process uses the current environment.
	t.Setenv(features.TinkerbellSNPOnlyEnabledEnvVar, "")
	features.ClearCache()
	if err := s.Upgrade(ctx, getTinkBundle(), testIP, "", ""); err != nil {
		t.Fatal(err)
	}
	assert.NotContains(t, smeeValues(), "ipxeOverrideArchMapping")
}

func TestTinkerbellStackServiceEnabled(t *testing.T) {
	for _, tt := range []struct {
		name    string
		enabled bool
	}{
		{name: "bootstrap", enabled: false},
		{name: "workload", enabled: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			docker := mocks.NewMockDocker(ctrl)
			helm := mocks.NewMockHelm(ctrl)
			folder, writer := test.NewWriter(t)
			ctx := context.Background()
			s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)
			valuesPath := filepath.Join(folder, "generated", overridesFileName)
			helm.EXPECT().UpgradeInstallChartWithValuesFile(
				ctx, "stack", "oci://public.ecr.aws/eks-anywhere/tinkerbell/stack",
				helmChartVersion, "", constants.EksaSystemNamespace, valuesPath, gomock.Any(),
			)
			err := s.Install(ctx, getTinkBundle(), testIP, "", "",
				stack.WithHostNetworkEnabled(!tt.enabled),
				stack.WithLoadBalancerEnabled(tt.enabled),
				stack.WithStackServiceEnabled(tt.enabled),
			)
			if err != nil {
				t.Fatalf("failed to install Tinkerbell stack: %v", err)
			}
			values := unmarshalYamlToObject(t, valuesPath)
			service := values["service"].(map[string]interface{})
			assert.Equal(t, tt.enabled, service["enabled"])
		})
	}
}

func TestTinkerbellStackInstallIPv6(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helmClient := mocks.NewMockHelm(mockCtrl)
	_, writer := test.NewWriter(t)
	ctx := context.Background()
	cluster := &types.Cluster{Name: "test", KubeconfigFile: "test.kubeconfig"}

	helmClient.EXPECT().UpgradeInstallChartWithValuesFile(
		ctx,
		"stack",
		"oci://public.ecr.aws/eks-anywhere/tinkerbell/stack",
		helmChartVersion,
		cluster.KubeconfigFile,
		constants.EksaSystemNamespace,
		gomock.Any(),
		gomock.Any(),
	).Do(func(_ context.Context, _, _, _, _, _, valuesPath string, _ ...helm.Opt) {
		values := unmarshalYamlToObject(t, valuesPath)
		assert.Equal(t, "2001:db8::10", values["publicIPv6"])
		assert.NotContains(t, values, "publicIP")

		envs := values["deployment"].(map[string]interface{})["envs"].(map[string]interface{})
		globals := envs["globals"].(map[string]interface{})
		assert.Equal(t, float64(7171), globals["httpPort"])
		service := values["service"].(map[string]interface{})
		assert.Equal(t, true, service["enabled"])
		serviceHTTP := service["ports"].(map[string]interface{})["http"].(map[string]interface{})
		assert.Equal(t, globals["httpPort"], serviceHTTP["port"])
		smeeValues := envs["smee"].(map[string]interface{})
		assert.Equal(t, globals["httpPort"], smeeValues["dhcpv6IpxeHttpBinaryPort"])
		assert.Equal(t, globals["httpPort"], smeeValues["dhcpv6IpxeHttpScriptPort"])
		assert.Equal(t, true, smeeValues["dhcpv6Enabled"])
		assert.Equal(t, "derived", smeeValues["dhcpv6Mode"])
		assert.Equal(t, "2001:db8:1::/64", smeeValues["dhcpv6DerivedDirectAddressPool"])
		assert.Equal(t, "[2001:db8::10]:42113", smeeValues["ipxeScriptTinkServerAddrPortV6"])
		assert.Equal(t, false, smeeValues["isoStaticIPAMEnabled"])

		tootlesValues := envs["tootles"].(map[string]interface{})
		assert.Equal(t, true, tootlesValues["instanceEndpoint"])
	})

	s := stack.NewInstaller(docker, writer, helmClient, "", constants.EksaSystemNamespace, "fd00:10:244::/56", nil, nil)
	err := s.Install(
		ctx,
		getTinkBundle(),
		"2001:db8::10",
		cluster.KubeconfigFile,
		"",
		stack.WithSmeeOnKubernetes(),
		stack.WithStackServiceEnabled(true),
		stack.WithDHCPv6Config(&v1alpha1.DHCPv6Config{DerivedAddressPool: "2001:db8:1::/64"}),
	)
	assert.NoError(t, err)
}

func TestTinkerbellDockerIPv6ListenerAddresses(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helmClient := mocks.NewMockHelm(mockCtrl)
	_, writer := test.NewWriter(t)
	ctx := context.Background()
	helmClient.EXPECT().UpgradeInstallChartWithValuesFile(
		ctx, "stack", "oci://public.ecr.aws/eks-anywhere/tinkerbell/stack",
		helmChartVersion, "test.kubeconfig", constants.EksaSystemNamespace,
		gomock.Any(), gomock.Any(),
	).Do(func(_ context.Context, _, _, _, _, _, valuesPath string, _ ...helm.Opt) {
		values := unmarshalYamlToObject(t, valuesPath)
		service := values["service"].(map[string]interface{})
		assert.Equal(t, false, service["enabled"])
		globals := values["deployment"].(map[string]interface{})["envs"].(map[string]interface{})["globals"].(map[string]interface{})
		assert.Equal(t, float64(7172), globals["httpPort"])
	})
	docker.EXPECT().Run(
		ctx, getTinkBundle().TinkerbellStack.Boots.URI, smee, gomock.Any(), gomock.Any(),
	).DoAndReturn(func(_ context.Context, _, _ string, _ []string, flags ...string) error {
		env := map[string]string{}
		for i := 0; i+1 < len(flags); i++ {
			if flags[i] == "-e" {
				key, value, _ := strings.Cut(flags[i+1], "=")
				env[key] = value
			}
		}
		for _, key := range []string{"TINKERBELL_BIND_ADDRESS", "TINKERBELL_IPXE_HTTP_SCRIPT_BIND_ADDR", "TINKERBELL_TFTP_SERVER_BIND_ADDR", "TINKERBELL_SYSLOG_BIND_ADDR"} {
			assert.Equal(t, "::1", env[key])
		}
		assert.Equal(t, "::", env["TINKERBELL_DHCPV6_BIND_ADDR"])
		iface, err := net.InterfaceByName(env["TINKERBELL_DHCPV6_BIND_INTERFACE"])
		assert.NoError(t, err)
		if iface != nil {
			assert.NotZero(t, iface.Flags&net.FlagLoopback)
		}
		assert.Equal(t, "false", env["TINKERBELL_DHCP_ENABLED"])
		assert.Equal(t, "true", env["TINKERBELL_DHCPV6_ENABLED"])
		assert.Equal(t, "7171", env["TINKERBELL_DHCPV6_IPXE_HTTP_BINARY_PORT"])
		return nil
	})
	s := stack.NewInstaller(docker, writer, helmClient, "", constants.EksaSystemNamespace, "fd00:10:244::/56", nil, nil)
	err := s.Install(ctx, getTinkBundle(), "::1", "test.kubeconfig", "",
		stack.WithSmeeOnDocker(),
		stack.WithDHCPv6Config(&v1alpha1.DHCPv6Config{DerivedAddressPool: "2001:db8:1::/64"}),
	)
	assert.NoError(t, err)
}

func TestTinkerbellStackUninstallLocalSucess(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)
	writer := filewritermocks.NewMockFileWriter(mockCtrl)
	ctx := context.Background()

	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)

	docker.EXPECT().ForceRemove(ctx, smee)

	err := s.UninstallLocal(ctx)
	if err != nil {
		t.Fatalf("failed to install Tinkerbell stack: %v", err)
	}
}

func TestTinkerbellStackUninstallLocalFailure(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)
	writer := filewritermocks.NewMockFileWriter(mockCtrl)
	ctx := context.Background()

	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)

	dockerError := "docker error"
	expectedError := fmt.Sprintf("removing local boots container: %s", dockerError)
	docker.EXPECT().ForceRemove(ctx, smee).Return(errors.New(dockerError))

	err := s.UninstallLocal(ctx)
	assert.EqualError(t, err, expectedError, "Error should be: %v, got: %v", expectedError, err)
}

func TestTinkerbellStackCheckLocalBootsExistenceDoesNotExist(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)
	writer := filewritermocks.NewMockFileWriter(mockCtrl)
	ctx := context.Background()

	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)

	docker.EXPECT().CheckContainerExistence(ctx, "smee").Return(true, nil)
	docker.EXPECT().ForceRemove(ctx, "smee")

	err := s.CleanupLocalBoots(ctx, true)
	assert.NoError(t, err)
}

func TestTinkerbellStackCheckLocalBootsExistenceDoesExist(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)
	writer := filewritermocks.NewMockFileWriter(mockCtrl)
	ctx := context.Background()

	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)
	expectedErrorMsg := "boots container already exists, delete the container manually"

	docker.EXPECT().CheckContainerExistence(ctx, "smee").Return(true, nil)

	err := s.CleanupLocalBoots(ctx, false)
	assert.EqualError(t, err, expectedErrorMsg, "Error should be: %v, got: %v", expectedErrorMsg, err)
}

func TestTinkerbellStackCheckLocalBootsExistenceDockerError(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)
	writer := filewritermocks.NewMockFileWriter(mockCtrl)
	ctx := context.Background()

	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)

	docker.EXPECT().CheckContainerExistence(ctx, "smee").Return(false, nil)

	err := s.CleanupLocalBoots(ctx, true)
	assert.NoError(t, err)
}

func TestUpgrade(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)

	folder, writer := test.NewWriter(t)
	valuesFile := filepath.Join(folder, "generated", overridesFileName)
	cluster := &types.Cluster{Name: "test"}
	ctx := context.Background()

	helm.EXPECT().
		UpgradeInstallChartWithValuesFile(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
			gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)

	err := s.Upgrade(ctx, getTinkBundle(), testIP, cluster.KubeconfigFile, "")
	assert.NoError(t, err)

	assertYamlFilesEqual(t, "testdata/expected_upgrade.yaml", valuesFile)
	assertHTTPPort(t, valuesFile, 7171)
}

func TestUpgradeWithRegistryMirrorAuthError(t *testing.T) {
	var (
		mockCtrl  = gomock.NewController(t)
		docker    = mocks.NewMockDocker(mockCtrl)
		helm      = mocks.NewMockHelm(mockCtrl)
		_, writer = test.NewWriter(t)

		cluster = &types.Cluster{Name: "test"}
		ctx     = context.Background()
	)
	registryMirror := &registrymirror.RegistryMirror{
		BaseRegistry: "1.2.3.4:443",
		NamespacedRegistryMap: map[string]string{
			"public.ecr.aws": "1.2.3.4:443/custom",
		},
		Auth: true,
	}
	t.Setenv("REGISTRY_USERNAME", "username")
	t.Setenv("REGISTRY_PASSWORD", "password")

	expectedErrorMsg := "invalid registry credentials"
	helm.EXPECT().RegistryLogin(ctx, "1.2.3.4:443", "username", "password").Return(errors.New(expectedErrorMsg))

	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", registryMirror, nil)

	err := s.Upgrade(ctx, getTinkBundle(), testIP, cluster.KubeconfigFile, "")
	assert.EqualError(t, err, expectedErrorMsg, "Error should be: %v, got: %v", expectedErrorMsg, err)
}

func TestUpdateStackInstallerNoProxyError(t *testing.T) {
	var (
		mockCtrl = gomock.NewController(t)
		docker   = mocks.NewMockDocker(mockCtrl)
		helm     = mocks.NewMockHelm(mockCtrl)
		writer   = filewritermocks.NewMockFileWriter(mockCtrl)
	)
	noProxy := []string{
		"localhost", ".svc",
	}
	proxyConfiguration := &v1alpha1.ProxyConfiguration{
		HttpProxy:  "1.2.3.4",
		HttpsProxy: "1.2.3.4",
		NoProxy:    noProxy,
	}

	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, proxyConfiguration)
	s.AddNoProxyIP("2.3.4.5")

	noProxy = append(noProxy, "2.3.4.5")
	if !reflect.DeepEqual(proxyConfiguration.NoProxy, noProxy) {
		t.Fatalf("failed upgrading no proxy list of stack installer")
	}
}

func TestUpgradeWithProxy(t *testing.T) {
	var (
		mockCtrl       = gomock.NewController(t)
		docker         = mocks.NewMockDocker(mockCtrl)
		helm           = mocks.NewMockHelm(mockCtrl)
		folder, writer = test.NewWriter(t)

		valuesFile = filepath.Join(folder, "generated", overridesFileName)
		cluster    = &types.Cluster{Name: "test"}
		ctx        = context.Background()
	)

	helm.EXPECT().UpgradeInstallChartWithValuesFile(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

	proxyConfiguration := &v1alpha1.ProxyConfiguration{
		HttpProxy:  "1.2.3.4",
		HttpsProxy: "1.2.3.4",
		NoProxy: []string{
			"localhost", ".svc",
		},
	}

	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, proxyConfiguration)

	err := s.Upgrade(ctx, getTinkBundle(), testIP, cluster.KubeconfigFile, "https://my-local-web-server/hook")
	assert.NoError(t, err)

	assertYamlFilesEqual(t, "testdata/expected_upgrade_with_proxy.yaml", valuesFile)
	assertHTTPPort(t, valuesFile, 7171)
}

func TestUpgradeCRDsChart(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)

	_, writer := test.NewWriter(t)
	cluster := &types.Cluster{Name: "test"}
	ctx := context.Background()

	helm.EXPECT().
		UpgradeInstallChartWithValuesFile(ctx, "tinkerbellCrds", fmt.Sprintf("oci://%s", "public.ecr.aws/eks-anywhere/tinkerbell/tinkerbell-crds"), helmChartVersion,
			cluster.KubeconfigFile, constants.EksaSystemNamespace, "", gomock.Any())
	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)

	err := s.UpgradeInstallCRDs(ctx, getTinkBundle(), cluster.KubeconfigFile)
	assert.NoError(t, err)
}

func TestLegacyUpgrade(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)

	_, writer := test.NewWriter(t)
	cluster := &types.Cluster{Name: "test"}
	ctx := context.Background()

	helm.EXPECT().
		UpgradeInstallChartWithValuesFile(ctx, "tinkerbell-chart", fmt.Sprintf("oci://%s", "public.ecr.aws/eks-anywhere/tinkerbell/tinkerbell-chart"), helmChartVersion,
			cluster.KubeconfigFile, "", "", gomock.Any())
	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)

	err := s.UpgradeLegacy(ctx, getTinkBundle(), cluster.KubeconfigFile)
	assert.NoError(t, err)
}

func TestUninstall(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)

	_, writer := test.NewWriter(t)
	cluster := &types.Cluster{Name: "test"}
	ctx := context.Background()

	helm.EXPECT().UpgradeInstallChartWithValuesFile(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
	helm.EXPECT().
		Uninstall(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
			gomock.Any())
	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)

	err := s.Upgrade(ctx, getTinkBundle(), testIP, cluster.KubeconfigFile, "")
	assert.NoError(t, err)

	err = s.UninstallChart(ctx, getTinkBundle().TinkerbellStack.TinkebellChart.Name, cluster.KubeconfigFile, "")
	assert.NoError(t, err)
}

func TestHasChart(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	docker := mocks.NewMockDocker(mockCtrl)
	helm := mocks.NewMockHelm(mockCtrl)

	_, writer := test.NewWriter(t)
	cluster := &types.Cluster{Name: "test"}
	ctx := context.Background()

	s := stack.NewInstaller(docker, writer, helm, "", constants.EksaSystemNamespace, "192.168.0.0/16", nil, nil)
	helm.EXPECT().ListCharts(ctx, cluster.KubeconfigFile, "tinkerbell-chart", constants.EksaSystemNamespace)

	_, err := s.HasChart(ctx, "tinkerbell-chart", cluster.KubeconfigFile, constants.EksaSystemNamespace)
	assert.NoError(t, err)
}
