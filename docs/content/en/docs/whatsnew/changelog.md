---
title: "Changelog"
linkTitle: "Changelog"
weight: 10
aliases:
    /docs/reference/changelog/
description: >
  Changelog for EKS Anywhere releases
---

{{% alert title="Announcements" color="warning" %}}
* The eMudhra (emSign) certificate authorities `emSign ECC Root CA - G3`, `emSign Root CA - C1` and `emSign ECC Root CA - C3` were compromised (CVE-2026-113470), and Go distrusts the affected intermediates starting with Go `v1.26.10` (CVE-2026-111943). EKS Anywhere releases `v0.26.4` and `v0.25.5` remove trust in these authorities from their components, EKS Distro, HookOS and Bottlerocket `v1.68.0` node images. Ubuntu and Red Hat node images are built by you, so to fix this in your new/existing EKS-A clusters you **MUST** build new OS images using the image-builder CLI pertaining to `v0.26.4` or `v0.25.5` and create/upgrade your clusters with these images.<br>
  Refer to the following links for more information on the steps to mitigate the CVE.
  * [Building Ubuntu and Red Hat node images]({{< relref "../osmgmt/artifacts/#building-node-images" >}})
  * [Downloading Bottlerocket node images]({{< relref "../osmgmt/artifacts/#download-bottlerocket-node-images" >}})
  * [Upgrading an EKS Anywhere cluster]({{< relref "../clustermgmt/cluster-upgrades" >}})
* Starting with EKS Anywhere release `v0.26.0`, the CloudStack provider has been removed. EKS Anywhere no longer includes the Cluster API provider for CloudStack, and AWS will no longer support this provider. Users currently relying on this provider are encouraged to find alternative support.
* If you are upgrading your management cluster to `v0.22.x` patch versions prior to `v0.22.3`, you may encounter a bug related to extended Kubernetes versions support that blocks lifecycle management (LCM) operations on workload clusters running versions prior to `v0.22.0`. To avoid this issue, we recommend upgrading your management cluster directly to `v0.22.3` before performing any workload cluster LCM operations.
* If you are running EKS Anywhere versions `v0.22.0` or `v0.22.1` in an air-gapped environment with proxy enabled, you may be affected by a Helm `v3.17.1` bug that impacts proxy functionality in air-gapped environments. To resolve this, we recommend upgrading to EKS Anywhere `v0.22.2` or above. More details can be found [here](https://github.com/aws/eks-anywhere-build-tooling/pull/4497)
* Due to a bug in Cilium introduced in 1.14, which is present in `v0.21.0`-`v0.21.6`, we recommend that you upgrade to `v0.21.7` or above to fix an issue when using hostport. More details listed [here](https://github.com/aws/eks-anywhere-build-tooling/pull/4330)
* Due to a bug in the `sigs.k8s.io/yaml` module that EKS Anywhere uses, Kubernetes versions whose minor versions are multiples of 10, such as `1.30`, `1.40`, etc, will be parsed as `float64` instead of `string` if specified without quotes in the cluster config file. This causes the trailing zero to get dropped and be evaluated as `1.3` and `1.4` respectively. This issue has been fixed in EKS Anywhere release `v0.21.5` so we recommend you to upgrade to that version for a better user experience. If you are unable to upgrade to `v0.21.5`, you must use single or double quotes around Kubernetes version(s) whose minor versions are multiples of 10.
  Refer to the following links for more information regarding this issue:
  * [EKS Anywhere issue regarding truncation of trailing zeros in Kubernetes version](https://github.com/aws/eks-anywhere/issues/9184)
  * [Kubernetes SIGs YAML parser issue](https://github.com/kubernetes-sigs/yaml/issues/45)
  * [Go YAML parser issue #1](https://github.com/go-yaml/yaml/issues/430)
  * [Go YAML parser issue #2](https://github.com/go-yaml/yaml/issues/671)
* EKS Anywhere release `v0.19.0` introduces support for creating Kubernetes version v1.29 clusters. A conformance test was promoted in Kubernetes v1.29 that verifies that `Service`s serving different L4 protocols with the same port number can co-exist in a Kubernetes cluster. This is not supported in Cilium, the CNI deployed on EKS Anywhere clusters, because Cilium currently does not differentiate between TCP and UDP protocols for Kubernetes `Service`s. Hence EKS Anywhere v1.29 and above clusters will not pass this specific conformance test. This service protocol differentiation is being tracked in an upstream Cilium issue and will be supported in a future Cilium release. A future release of EKS Anywhere will include the patched Cilium version when it is available.<br>
  Refer to the following links for more information regarding the conformance test:
  * [PR promoting multi-protocol `Service` test in Kubernetes v1.29](https://github.com/kubernetes/kubernetes/pull/120069)
  * [Cilium issue for the multi-protocol `Service` feature](https://github.com/cilium/cilium/issues/9207)
  * [Cilium issue for the Kubernetes v1.29 conformance failures](https://github.com/cilium/cilium/issues/29913)
* The Bottlerocket project will not be releasing bare metal variants for Kubernetes versions v1.29 and beyond. Hence Bottlerocket is not a supported operating system for creating EKS Anywhere bare metal clusters with Kubernetes versions v1.29 and above. However, Bottlerocket is still supported for bare metal clusters running Kubernetes versions v1.28 and below.<br>
  Refer to the following links for more information regarding the deprecation:
  * [Bottlerocket announcement regarding deprecation of bare metal variants](https://github.com/bottlerocket-os/bottlerocket/issues/3794)
  * [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)
* On January 31, 2024, a **High**-severity vulnerability CVE-2024-21626 was published affecting all `runc` versions <= `v1.1.11`. This CVE has been fixed in runc version `v1.1.12`, which has been included in EKS Anywhere release `v0.18.6`. In order to fix this CVE in your new/existing EKS-A cluster, you **MUST** build or download new OS images pertaining to version `v0.18.6` and create/upgrade your cluster with these images.<br>
  Refer to the following links for more information on the steps to mitigate the CVE.
  * [AWS Security bulletin for the `runc` issue](https://aws.amazon.com/security/security-bulletins/AWS-2024-001)
  * [Building Ubuntu and Red Hat node images]({{< relref "../osmgmt/artifacts/#building-node-images" >}})
  * [Downloading Bottlerocket node images]({{< relref "../osmgmt/artifacts/#download-bottlerocket-node-images" >}})
  * [Upgrading an EKS Anywhere cluster]({{< relref "../clustermgmt/cluster-upgrades" >}})
* On October 11, 2024, a security issue CVE-2024-9594 was discovered in the Kubernetes Image Builder where default credentials are enabled during the image build process when using the Nutanix, OVA, QEMU or raw providers. The credentials can be used to gain root access. The credentials are disabled at the conclusion of the image build process. Kubernetes clusters are only affected if their nodes use VM images created via the Image Builder project. Clusters using virtual machine images built with [Kubernetes Image Builder](https://github.com/kubernetes-sigs/image-builder) version `v0.1.37` or earlier are affected if built with the Nutanix, OVA, QEMU or raw providers. These images built using previous versions of image-builder will be vulnerable only during the image build process, if an attacker was able to reach the VM where the image build was happening, login using these default credentials and modify the image at the time the image build was occurring. This CVE has been fixed in image-builder versions >= `v0.1.38`, which has been included in EKS Anywhere releases `v0.19.11` and `v0.20.8`.
  * [CVE-2024-9594: VM images built with Image Builder with some providers use default credentials during builds](https://github.com/kubernetes/kubernetes/issues/128007)
{{% /alert %}}

{{% alert title="General Information" color="info" %}}
* When upgrading to a new minor version, a new OS image must be created using the new image-builder CLI pertaining to that release.
{{% /alert %}}

## [v0.27.1](https://github.com/aws/eks-anywhere/releases/tag/v0.27.1)

### Security fixes

Updated EKS Distro for Kubernetes 1.31 through 1.37 to address [CVE-2026-124275](https://github.com/kubernetes/kubernetes/issues/144789) in kube-apiserver and [CVE-2026-126533](https://github.com/kubernetes/kubernetes/issues/144790) in kube-controller-manager ([#5817](https://github.com/aws/eks-anywhere-build-tooling/pull/5817)).

### Other fixes

- Fixed a vSphere upgrade stall on Bottlerocket control plane nodes when the KMS provider runs as a DaemonSet. New nodes can now register so that the KMS provider can start ([#5814](https://github.com/aws/eks-anywhere-build-tooling/pull/5814)).

### Added

- Added DHCPv6 network boot for Ubuntu and RHEL nodes using the bare metal provider's beta IPv6 configuration ([#11077](https://github.com/aws/eks-anywhere/pull/11077)).

### Supported OS version details

|                     | vSphere | Bare Metal | Nutanix | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |  —   |
| Bottlerocket 1.68.1 |    ✔    |     —      |    —    |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |  —   |

\* Bottlerocket `v1.68.1` applies to Kubernetes versions 1.31 through 1.37.
\* RHEL 8's default kernel is not supported by kubeadm for Kubernetes versions 1.32 and above. Use RHEL 9 for these Kubernetes versions.

### Changed

- EKS Distro
  - [`v1-37-eks-6`](https://distro.eks.amazonaws.com/releases/1-37/6/)
  - [`v1-36-eks-12`](https://distro.eks.amazonaws.com/releases/1-36/12/)
  - [`v1-35-eks-18`](https://distro.eks.amazonaws.com/releases/1-35/18/)
  - [`v1-34-eks-27`](https://distro.eks.amazonaws.com/releases/1-34/27/)
  - [`v1-33-eks-36`](https://distro.eks.amazonaws.com/releases/1-33/36/)
  - [`v1-32-eks-46`](https://distro.eks.amazonaws.com/releases/1-32/46/)
  - [`v1-31-eks-53`](https://distro.eks.amazonaws.com/releases/1-31/53/)

## [v0.27.0](https://github.com/aws/eks-anywhere/releases/tag/v0.27.0)

### Must read before upgrade

- Kubernetes v1.30 reached the end of extended support on August 31, 2026. Upgrade clusters running Kubernetes v1.30 to a supported Kubernetes version before upgrading to EKS Anywhere v0.27.0.

### Planned updates to supported Kubernetes versions

- Kubernetes v1.31 reaches the end of extended support on December 31, 2026. No further patches will be available after this date.
- Kubernetes v1.34 reaches the end of standard support on December 31, 2026. Extended support continues until December 31, 2027 for clusters with valid license tokens.

For complete version support details, see the [Kubernetes version support table](https://anywhere.eks.amazonaws.com/docs/concepts/support-versions/#kubernetes-versions).

### Supported OS version details

|                     | vSphere | Bare Metal | Nutanix | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |  —   |
| Bottlerocket 1.68.1 |    ✔    |     —      |    —    |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |  —   |

\* Bottlerocket `v1.68.1` applies to Kubernetes versions 1.31 through 1.37.
\* RHEL 8's default kernel is not supported by kubeadm for Kubernetes versions 1.32 and above. Use RHEL 9 for these Kubernetes versions.

### Added

- Support for Kubernetes v1.37 ([#10991](https://github.com/aws/eks-anywhere/pull/10991)).
- IPv6 networking is available as a **beta feature** for the bare metal provider.

### Changed

- EKS Distro:
  - [`v1-37-eks-4`](https://distro.eks.amazonaws.com/releases/1-37/4/)
  - [`v1-36-eks-10`](https://distro.eks.amazonaws.com/releases/1-36/10/)
  - [`v1-35-eks-16`](https://distro.eks.amazonaws.com/releases/1-35/16/)
  - [`v1-34-eks-25`](https://distro.eks.amazonaws.com/releases/1-34/25/)
  - [`v1-33-eks-34`](https://distro.eks.amazonaws.com/releases/1-33/34/)
  - [`v1-32-eks-44`](https://distro.eks.amazonaws.com/releases/1-32/44/)
  - [`v1-31-eks-51`](https://distro.eks.amazonaws.com/releases/1-31/51/)
- Bottlerocket: `v1.68.0` to `v1.68.1` ([#5786](https://github.com/aws/eks-anywhere-build-tooling/pull/5786)).
- Cluster API (CAPI): `v1.13.7` to `v1.14.3` ([#5771](https://github.com/aws/eks-anywhere-build-tooling/pull/5771)).
- Cluster API Provider vSphere (CAPV): `v1.16.1` to `v1.17.0` ([#5650](https://github.com/aws/eks-anywhere-build-tooling/pull/5650)).
- Cluster API Provider Nutanix (CAPX): `v1.6.1` to `v1.10.3` ([#5429](https://github.com/aws/eks-anywhere-build-tooling/pull/5429), [#10770](https://github.com/aws/eks-anywhere/pull/10770)).
- Cluster API Provider AWS Snow (CAPAS): `v0.3.3` to `v0.3.5` ([#5691](https://github.com/aws/eks-anywhere-build-tooling/pull/5691)).
- Cluster API Provider Tinkerbell (CAPT): `v0.6.6` to the v0.7.0 development commit `c3ee56df719e83851e015fa3cac157324fddfbf0` ([#5681](https://github.com/aws/eks-anywhere-build-tooling/pull/5681)).
- cert-manager: `v1.20.2` to `v1.21.2` ([#5740](https://github.com/aws/eks-anywhere-build-tooling/pull/5740)).
- Flux: `v2.8.8` to `v2.10.0` ([#5546](https://github.com/aws/eks-anywhere-build-tooling/pull/5546)).
- EKS Anywhere packages controller: `v0.4.17` to `v0.4.20`.
- cri-tools: `v1.36.0` to `v1.37.0`.
- govmomi: `v0.54.2` to `v0.56.2` ([#5534](https://github.com/aws/eks-anywhere-build-tooling/pull/5534)).
- Helm: `v4.2.0` to `v4.3.1` ([#5460](https://github.com/aws/eks-anywhere-build-tooling/pull/5460)).
- Kind: `v0.32.0` to `v0.33.0` ([#5645](https://github.com/aws/eks-anywhere-build-tooling/pull/5645)).
- kube-vip: `v1.2.3` to `v1.3.1` ([#5234](https://github.com/aws/eks-anywhere-build-tooling/pull/5234)).
- Troubleshoot: `v0.130.0` to `v0.134.2` ([#5572](https://github.com/aws/eks-anywhere-build-tooling/pull/5572)).

### Fixed

- Avoid importing the CLI tools image twice during air-gapped image import ([#11025](https://github.com/aws/eks-anywhere/pull/11025)).

## [v0.26.6](https://github.com/aws/eks-anywhere/releases/tag/v0.26.6)

### Security fixes

Updated EKS Distro for Kubernetes 1.31 through 1.36 to address [CVE-2026-124275](https://github.com/kubernetes/kubernetes/issues/144789) in kube-apiserver and [CVE-2026-126533](https://github.com/kubernetes/kubernetes/issues/144790) in kube-controller-manager ([#5816](https://github.com/aws/eks-anywhere-build-tooling/pull/5816)).

### Other fixes

- Fixed a vSphere upgrade stall on Bottlerocket control plane nodes when the KMS provider runs as a DaemonSet. New nodes can now register so that the KMS provider can start ([#5813](https://github.com/aws/eks-anywhere-build-tooling/pull/5813)).
- Fixed air-gapped Docker cluster creation when kubeadm requests a different tag for the pause image than the one in the registry mirror ([#11087](https://github.com/aws/eks-anywhere/pull/11087)).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |  —   |
| Bottlerocket 1.68.1 |    ✔    |     —      |    —    |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |  —   |

\* Bottlerocket `v1.68.1` applies to Kubernetes versions 1.31 through 1.36. Kubernetes version 1.30 remains on Bottlerocket `v1.62.0`.

### Changed

- EKS Distro
  - [`v1-36-eks-12`](https://distro.eks.amazonaws.com/releases/1-36/12/)
  - [`v1-35-eks-18`](https://distro.eks.amazonaws.com/releases/1-35/18/)
  - [`v1-34-eks-27`](https://distro.eks.amazonaws.com/releases/1-34/27/)
  - [`v1-33-eks-36`](https://distro.eks.amazonaws.com/releases/1-33/36/)
  - [`v1-32-eks-46`](https://distro.eks.amazonaws.com/releases/1-32/46/)
  - [`v1-31-eks-53`](https://distro.eks.amazonaws.com/releases/1-31/53/)

## [v0.26.5](https://github.com/aws/eks-anywhere/releases/tag/v0.26.5)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |  —   |
| Bottlerocket 1.68.1 |    ✔    |     —      |    —    |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |  —   |

\* Bottlerocket `v1.68.1` applies to Kubernetes versions 1.31 through 1.36. Kubernetes version 1.30 remains on Bottlerocket `v1.62.0`.

### Changed
- Bottlerocket: `v1.68.0` to `v1.68.1` for Kubernetes versions 1.31 through 1.36 ([#5787](https://github.com/aws/eks-anywhere-build-tooling/pull/5787))

### Fixed
- Updated Bottlerocket node images to `v1.68.1` to address Linux kernel vulnerabilities, including [CVE-2026-98432](https://nvd.nist.gov/vuln/detail/CVE-2026-98432), [CVE-2026-98374](https://nvd.nist.gov/vuln/detail/CVE-2026-98374), and [CVE-2026-98276](https://nvd.nist.gov/vuln/detail/CVE-2026-98276) ([#5787](https://github.com/aws/eks-anywhere-build-tooling/pull/5787)).

## [v0.26.4](https://github.com/aws/eks-anywhere/releases/tag/v0.26.4)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |  —   |
| Bottlerocket 1.68.0 |    ✔    |     —      |    —    |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |  —   |

\* Bottlerocket `v1.68.0` applies to Kubernetes versions 1.31 through 1.36. Kubernetes version 1.30 remains on Bottlerocket `v1.62.0`.

### Changed
- EKS Distro:
  - [`v1-36-eks-10`](https://distro.eks.amazonaws.com/releases/1-36/10/)
  - [`v1-35-eks-16`](https://distro.eks.amazonaws.com/releases/1-35/16/)
  - [`v1-34-eks-25`](https://distro.eks.amazonaws.com/releases/1-34/25/)
  - [`v1-33-eks-34`](https://distro.eks.amazonaws.com/releases/1-33/34/)
  - [`v1-32-eks-44`](https://distro.eks.amazonaws.com/releases/1-32/44/)
  - [`v1-31-eks-51`](https://distro.eks.amazonaws.com/releases/1-31/51/)
- Cilium: `v1.19.6` to `v1.19.10` ([#5761](https://github.com/aws/eks-anywhere-build-tooling/pull/5761))
- Bottlerocket: `v1.64.0` to `v1.68.0` for Kubernetes versions 1.31 through 1.36 ([#5765](https://github.com/aws/eks-anywhere-build-tooling/pull/5765))

### Fixed
- Removed trust in the compromised eMudhra (emSign) certificate authorities (CVE-2026-113470, CVE-2026-111943). EKS Anywhere binaries and component images are now built with Go `v1.26.10`, and EKS Distro base images, HookOS, Cilium and Bottlerocket no longer trust the `emSign ECC Root CA - G3`, `emSign Root CA - C1` and `emSign ECC Root CA - C3` roots. ([#10992](https://github.com/aws/eks-anywhere/pull/10992), [#5734](https://github.com/aws/eks-anywhere-build-tooling/pull/5734), [#5738](https://github.com/aws/eks-anywhere-build-tooling/pull/5738), [#5742](https://github.com/aws/eks-anywhere-build-tooling/pull/5742), [#5749](https://github.com/aws/eks-anywhere-build-tooling/pull/5749), [#5761](https://github.com/aws/eks-anywhere-build-tooling/pull/5761), [#5765](https://github.com/aws/eks-anywhere-build-tooling/pull/5765))

## [v0.26.3](https://github.com/aws/eks-anywhere/releases/tag/v0.26.3)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |  —   |
| Bottlerocket 1.64.0 |    ✔    |     —      |    —    |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |  —   |

\* Bottlerocket `v1.64.0` applies to Kubernetes versions 1.33 through 1.36. Kubernetes versions 1.30 through 1.32 remain on Bottlerocket `v1.62.0`.

### Changed
- EKS Distro:
  - [`v1-36-eks-9`](https://distro.eks.amazonaws.com/releases/1-36/9/)
  - [`v1-35-eks-15`](https://distro.eks.amazonaws.com/releases/1-35/15/)
  - [`v1-34-eks-24`](https://distro.eks.amazonaws.com/releases/1-34/24/)
  - [`v1-33-eks-33`](https://distro.eks.amazonaws.com/releases/1-33/33/)
  - [`v1-32-eks-43`](https://distro.eks.amazonaws.com/releases/1-32/43/)
  - [`v1-31-eks-50`](https://distro.eks.amazonaws.com/releases/1-31/50/)
- Cluster API (CAPI): `v1.13.2` to `v1.13.7` ([#5694](https://github.com/aws/eks-anywhere-build-tooling/pull/5694))

### Fixed
- Preserve EKS Anywhere default Cilium configuration when custom Helm values are provided ([#10964](https://github.com/aws/eks-anywhere/pull/10964))
- Honor the kubeadm-selected kubelet API server endpoint during Bottlerocket control plane joins ([#5664](https://github.com/aws/eks-anywhere-build-tooling/pull/5664))

## [v0.26.2](https://github.com/aws/eks-anywhere/releases/tag/v0.26.2)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |  —   |
| Bottlerocket 1.64.0 |    ✔    |     —      |    —    |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |  —   |

\* Bottlerocket `v1.64.0` applies to Kubernetes versions 1.33 through 1.36. Kubernetes versions 1.30 through 1.32 remain on Bottlerocket `v1.62.0`.

### Changed
- EKS Distro:
  - [`v1-36-eks-7`](https://distro.eks.amazonaws.com/releases/1-36/7/)
  - [`v1-35-eks-13`](https://distro.eks.amazonaws.com/releases/1-35/13/)
  - [`v1-34-eks-22`](https://distro.eks.amazonaws.com/releases/1-34/22/)
  - [`v1-33-eks-31`](https://distro.eks.amazonaws.com/releases/1-33/31/)
  - [`v1-32-eks-41`](https://distro.eks.amazonaws.com/releases/1-32/41/)
  - [`v1-31-eks-48`](https://distro.eks.amazonaws.com/releases/1-31/48/)
  - [`v1-30-eks-59`](https://distro.eks.amazonaws.com/releases/1-30/59/)
- govmomi: `v0.54.1` to `v0.54.2` ([#5566](https://github.com/aws/eks-anywhere-build-tooling/pull/5566))
- Cilium: `v1.19.4` to `v1.19.6` ([#5616](https://github.com/aws/eks-anywhere-build-tooling/pull/5616))
- kube-vip: `v1.2.0` to `v1.2.3` ([#5531](https://github.com/aws/eks-anywhere-build-tooling/pull/5531))

## [v0.26.1](https://github.com/aws/eks-anywhere/releases/tag/v0.26.1)

### Planned updates to supported kubernetes versions
- Kubernetes 1.33 reaches end of standard support on August 31, 2026
  - Extended support continues until August 31, 2027 for clusters with valid license tokens
  - Clusters will continue to function but will not receive CVE patches or bug fixes after standard support ends
- Kubernetes 1.30 reaches end of extended support on August 31, 2026
  - No further patches will be available after this date
  - Existing clusters will continue to function but upgrading is strongly recommended

For complete version support details, see the [Kubernetes version support table](https://anywhere.eks.amazonaws.com/docs/concepts/support-versions/#kubernetes-versions).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |  —   |
| Bottlerocket 1.64.0 |    ✔    |     —      |    —    |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |  —   |

\* Bottlerocket `v1.64.0` applies to Kubernetes versions 1.33 through 1.36. Kubernetes versions 1.30 through 1.32 remain on Bottlerocket `v1.62.0`.

### Added
- `redhat_epel_rpm` and `epel_rpm_gpg_key` image-builder configuration options, allowing RHEL images to be built in networks that cannot reach the Fedora EPEL mirrors ([#5632](https://github.com/aws/eks-anywhere-build-tooling/pull/5632))

### Changed
- EKS Distro:
  - [`v1-36-eks-6`](https://distro.eks.amazonaws.com/releases/1-36/6/)
  - [`v1-35-eks-12`](https://distro.eks.amazonaws.com/releases/1-35/12/)
  - [`v1-34-eks-21`](https://distro.eks.amazonaws.com/releases/1-34/21/)
  - [`v1-33-eks-30`](https://distro.eks.amazonaws.com/releases/1-33/30/)
  - [`v1-32-eks-40`](https://distro.eks.amazonaws.com/releases/1-32/40/)
  - [`v1-31-eks-47`](https://distro.eks.amazonaws.com/releases/1-31/47/)
  - [`v1-30-eks-58`](https://distro.eks.amazonaws.com/releases/1-30/58/)
- Bottlerocket (Kubernetes 1.33-1.36): `v1.62.0` to `v1.64.0` ([#5626](https://github.com/aws/eks-anywhere-build-tooling/pull/5626))
- Cluster API Provider AWS Snow (CAPAS): `v0.3.1` to `v0.3.3` ([#5606](https://github.com/aws/eks-anywhere-build-tooling/pull/5606))

### Fixed
- Fix registry mirror image pulls failing on Bottlerocket nodes running Kubernetes 1.33 and above, caused by a containerd v2 regression in Bottlerocket. Resolved by the Bottlerocket `v1.64.0` bump ([#5626](https://github.com/aws/eks-anywhere-build-tooling/pull/5626))
- Fix Tinkerbell binding address ([#10921](https://github.com/aws/eks-anywhere/pull/10921))
- Fix feature flags not propagating to the controller during an upgrade with no version difference ([#10907](https://github.com/aws/eks-anywhere/pull/10907))
- Fix MachineHealthCheck timeout duration overflow in v1beta2 conversion ([#10874](https://github.com/aws/eks-anywhere/pull/10874))
- Increase Tinkerbell node deletion timeout to 30s ([#10906](https://github.com/aws/eks-anywhere/pull/10906))

## [v0.26.0](https://github.com/aws/eks-anywhere/releases/tag/v0.26.0)

### Must read before upgrade

- **CloudStack provider has been removed.** Starting with this release, EKS Anywhere no longer includes the Cluster API provider for CloudStack. Users currently on this provider should migrate to an alternative before upgrading to v0.26.0.
- **AWS Snowball Edge is no longer available to new customers**
- **Kubernetes v1.29 has been dropped.** Clusters running Kubernetes v1.29 must upgrade to a supported version (v1.30 or above) before upgrading to EKS Anywhere v0.26.0.

### Planned updates to supported kubernetes versions
- Kubernetes 1.33 reaches end of standard support on August 31, 2026
  - Extended support continues until August 31, 2027 for clusters with valid license tokens
  - Clusters will continue to function but will not receive CVE patches or bug fixes after standard support ends
- Kubernetes 1.30 reaches end of extended support on August 31, 2026
  - No further patches will be available after this date
  - Existing clusters will continue to function but upgrading is strongly recommended

For complete version support details, see the [Kubernetes version support table](https://anywhere.eks.amazonaws.com/docs/concepts/support-versions/#kubernetes-versions).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |  —   |
| Bottlerocket 1.62.0 |    ✔    |     —      |    —    |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |  —   |

### Added
- Support for Kubernetes v1.36 ([#10804](https://github.com/aws/eks-anywhere/pull/10804), [#10827](https://github.com/aws/eks-anywhere/pull/10827))

### Changed
- EKS Distro:
  - [`v1-36-eks-4`](https://distro.eks.amazonaws.com/releases/1-36/4/)
  - [`v1-35-eks-10`](https://distro.eks.amazonaws.com/releases/1-35/10/)
  - [`v1-34-eks-19`](https://distro.eks.amazonaws.com/releases/1-34/19/)
  - [`v1-33-eks-28`](https://distro.eks.amazonaws.com/releases/1-33/28/)
  - [`v1-32-eks-38`](https://distro.eks.amazonaws.com/releases/1-32/38/)
  - [`v1-31-eks-45`](https://distro.eks.amazonaws.com/releases/1-31/45/)
  - [`v1-30-eks-56`](https://distro.eks.amazonaws.com/releases/1-30/56/)
- New EKS-Distro base images
- Bottlerocket: `v1.56.0` to `v1.62.0`
- govmomi: `v0.53.0` to `v0.54.1`
- Cert-manager: `v1.19.3` to `v1.20.2`
- Cilium: `v1.18.5` to `v1.19.4`
- Cluster API (CAPI): `v1.12.2` to `v1.13.2`
- Cluster API Provider vSphere (CAPV): `v1.15.2` to `v1.16.1`
- Cluster API Provider AWS Snow (CAPAS): `v0.2.9` to `v0.3.1`
- cloud-provider-nutanix: `v0.5.5` to `v0.6.1`
- Cri-tools: `v1.35.0` to `v1.36.0`
- etcdadm-controller: `v1.0.27` to `v1.0.28`
- etcdadm-bootstrap-provider: `v1.0.19` to `v1.0.22`
- fluxcd/flux2: `v2.7.5` to `v2.8.8`
- fluxcd/helm-controller: `v1.4.5` to `v1.6.0`
- fluxcd/kustomize-controller: `v1.7.3` to `v1.9.0`
- fluxcd/notification-controller: `v1.7.5` to `v1.9.0`
- fluxcd/source-controller: `v1.7.4` to `v1.9.0`
- Helm: `v4.1.4` to `v4.2.0`
- Kind: `v0.31.0` to `v0.32.0`
- kube-vip: `v1.0.4` to `v1.2.0`
- rancher/local-path-provisioner: `v0.0.35` to `v0.0.36`
- replicatedhq/troubleshoot: `v0.123.18` to `v0.130.0`

### Fixed
- Fix registry mirror `hosts.toml` double `/v2/` regression from containerd v2 migration ([#10765](https://github.com/aws/eks-anywhere/pull/10765), [#58](https://github.com/aws/etcdadm-bootstrap-provider/pull/58))
- Increase Tinkerbell pod memory limit from 128Mi to 256Mi to prevent OOMKill during upgrades ([#5578](https://github.com/aws/eks-anywhere-build-tooling/pull/5578))
- Disable unused tinkerbell UI component ([#5520](https://github.com/aws/eks-anywhere-build-tooling/pull/5520))
- Fix `import images` command failing with OCI namespace in `--registry` flag ([#10800](https://github.com/aws/eks-anywhere/pull/10800))
- Use server-side apply for Bundles to avoid 256KB annotation limit ([#10807](https://github.com/aws/eks-anywhere/pull/10807))
- Fix missing control-plane toleration for kube-vip DaemonSet ([#10828](https://github.com/aws/eks-anywhere/pull/10828))
- Fix control plane taint and label not set for CAPI v1.13+ readiness gate ([#10838](https://github.com/aws/eks-anywhere/pull/10838), [#10840](https://github.com/aws/eks-anywhere/pull/10840))

### Removed
- Dropped Kubernetes v1.29 support ([#5521](https://github.com/aws/eks-anywhere-build-tooling/pull/5521))
- Removed CloudStack provider ([#10786](https://github.com/aws/eks-anywhere/pull/10786), [#10814](https://github.com/aws/eks-anywhere/pull/10814))

## [v0.25.6](https://github.com/aws/eks-anywhere/releases/tag/v0.25.6)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.68.1 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Bottlerocket `v1.68.1` applies to Kubernetes versions 1.31 through 1.35. Kubernetes versions 1.29 and 1.30 remain on Bottlerocket `v1.54.0`.
\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder will no longer support Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- Bottlerocket: `v1.68.0` to `v1.68.1` for Kubernetes versions 1.31 through 1.35 ([#5788](https://github.com/aws/eks-anywhere-build-tooling/pull/5788))

### Fixed
- Updated Bottlerocket node images to `v1.68.1` to address Linux kernel vulnerabilities, including [CVE-2026-98432](https://nvd.nist.gov/vuln/detail/CVE-2026-98432), [CVE-2026-98374](https://nvd.nist.gov/vuln/detail/CVE-2026-98374), and [CVE-2026-98276](https://nvd.nist.gov/vuln/detail/CVE-2026-98276) ([#5788](https://github.com/aws/eks-anywhere-build-tooling/pull/5788)).

## [v0.25.5](https://github.com/aws/eks-anywhere/releases/tag/v0.25.5)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.68.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Bottlerocket `v1.68.0` applies to Kubernetes versions 1.31 through 1.35. Kubernetes versions 1.29 and 1.30 remain on Bottlerocket `v1.54.0`.
\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder will no longer support Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-35-eks-16`](https://distro.eks.amazonaws.com/releases/1-35/16/)
  - [`v1-34-eks-25`](https://distro.eks.amazonaws.com/releases/1-34/25/)
  - [`v1-33-eks-34`](https://distro.eks.amazonaws.com/releases/1-33/34/)
  - [`v1-32-eks-44`](https://distro.eks.amazonaws.com/releases/1-32/44/)
  - [`v1-31-eks-51`](https://distro.eks.amazonaws.com/releases/1-31/51/)
- Cilium: `v1.18.9-1` to `v1.18.16-3` ([#5762](https://github.com/aws/eks-anywhere-build-tooling/pull/5762))
- Bottlerocket: `v1.54.0` to `v1.68.0` for Kubernetes versions 1.31 through 1.35 ([#5766](https://github.com/aws/eks-anywhere-build-tooling/pull/5766))

### Fixed
- Removed trust in the compromised eMudhra (emSign) certificate authorities (CVE-2026-113470, CVE-2026-111943). EKS Anywhere binaries and component images are now built with Go `v1.26.10`, and EKS Distro base images, HookOS, Cilium and Bottlerocket no longer trust the `emSign ECC Root CA - G3`, `emSign Root CA - C1` and `emSign ECC Root CA - C3` roots. ([#10993](https://github.com/aws/eks-anywhere/pull/10993), [#5735](https://github.com/aws/eks-anywhere-build-tooling/pull/5735), [#5739](https://github.com/aws/eks-anywhere-build-tooling/pull/5739), [#5743](https://github.com/aws/eks-anywhere-build-tooling/pull/5743), [#5748](https://github.com/aws/eks-anywhere-build-tooling/pull/5748), [#5751](https://github.com/aws/eks-anywhere-build-tooling/pull/5751), [#5762](https://github.com/aws/eks-anywhere-build-tooling/pull/5762), [#5766](https://github.com/aws/eks-anywhere-build-tooling/pull/5766))

## [v0.25.4](https://github.com/aws/eks-anywhere/releases/tag/v0.25.4)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.56.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder will no longer support Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Added
- `redhat_epel_rpm` and `epel_rpm_gpg_key` image-builder configuration options, allowing RHEL images to be built in networks that cannot reach the Fedora EPEL mirrors ([#5631](https://github.com/aws/eks-anywhere-build-tooling/pull/5631))

### Changed
- EKS Distro:
  - [`v1-35-eks-13`](https://distro.eks.amazonaws.com/releases/1-35/13/)
  - [`v1-34-eks-22`](https://distro.eks.amazonaws.com/releases/1-34/22/)
  - [`v1-33-eks-31`](https://distro.eks.amazonaws.com/releases/1-33/31/)
  - [`v1-32-eks-41`](https://distro.eks.amazonaws.com/releases/1-32/41/)
  - [`v1-31-eks-48`](https://distro.eks.amazonaws.com/releases/1-31/48/)
  - [`v1-30-eks-59`](https://distro.eks.amazonaws.com/releases/1-30/59/)
- New EKS-Distro base images
- Cluster API (CAPI): `v1.12.2` to `v1.12.11` ([#5655](https://github.com/aws/eks-anywhere-build-tooling/pull/5655))

### Fixed
- Fix Kubernetes 1.34 control plane upgrades losing API server permissions for `kubectl logs` and `kubectl exec`, resolved by the Cluster API `v1.12.11` bump ([#5655](https://github.com/aws/eks-anywhere-build-tooling/pull/5655))
- Honor the kubeadm-selected kubelet API server endpoint during Bottlerocket control plane joins ([#5667](https://github.com/aws/eks-anywhere-build-tooling/pull/5667))
- Preserve EKS Anywhere default Cilium configuration when custom Helm values are provided ([#10965](https://github.com/aws/eks-anywhere/pull/10965))
- Fix Tinkerbell binding address ([#10922](https://github.com/aws/eks-anywhere/pull/10922))
- Fix feature flags not propagating to the controller during an upgrade with no version difference ([#10908](https://github.com/aws/eks-anywhere/pull/10908))
- Increase Tinkerbell node deletion timeout to 30s to prevent orphaned nodes during control plane scale-down ([#10905](https://github.com/aws/eks-anywhere/pull/10905))

## [v0.25.3](https://github.com/aws/eks-anywhere/releases/tag/v0.25.3)

### Planned updates to supported kubernetes versions
- Kubernetes 1.33 reaches end of standard support on August 31, 2026
  - Extended support continues until August 31, 2027 for clusters with valid license tokens
  - Clusters will continue to function but will not receive CVE patches or bug fixes after standard support ends
- Kubernetes 1.30 reaches end of extended support on August 31, 2026
  - No further patches will be available after this date
  - Existing clusters will continue to function but upgrading is strongly recommended

For complete version support details, see the [Kubernetes version support table](https://anywhere.eks.amazonaws.com/docs/concepts/support-versions/#kubernetes-versions).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.56.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder will no longer support Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-35-eks-11`](https://distro.eks.amazonaws.com/releases/1-35/11/)
  - [`v1-34-eks-20`](https://distro.eks.amazonaws.com/releases/1-34/20/)
  - [`v1-33-eks-29`](https://distro.eks.amazonaws.com/releases/1-33/29/)
  - [`v1-32-eks-39`](https://distro.eks.amazonaws.com/releases/1-32/39/)
  - [`v1-31-eks-46`](https://distro.eks.amazonaws.com/releases/1-31/46/)
  - [`v1-30-eks-57`](https://distro.eks.amazonaws.com/releases/1-30/57/)
- New EKS-Distro base images
- Cilium: `v1.18.7` to `v1.18.9`
- Cluster API Provider vSphere (CAPV): `v1.15.2` to `v1.15.3`
- Cluster API Provider AWS Snow (CAPAS): `v0.2.9` to `v0.3.1`
- cloud-provider-nutanix: `v0.5.5` to `v0.5.7`
- Cert-manager: `v1.19.4` to `v1.19.5`
- etcdadm-bootstrap-provider: `v1.0.19` to `v1.0.22` ([#5517](https://github.com/aws/eks-anywhere-build-tooling/pull/5517))
- EKS Anywhere Packages controller: `v0.4.15` to `v0.4.17` for CVE fixes ([#5538](https://github.com/aws/eks-anywhere-build-tooling/pull/5538))

### Fixed
- Fix registry mirror `hosts.toml` double `/v2/` regression from containerd v2 migration ([#10779](https://github.com/aws/eks-anywhere/pull/10779))
- Fix `import images` command failing with OCI namespace in `--registry` flag ([#10803](https://github.com/aws/eks-anywhere/pull/10803))
- Fix missing control-plane toleration for kube-vip DaemonSet ([#10829](https://github.com/aws/eks-anywhere/pull/10829))
- Fix MachineHealthCheck timeout duration overflow in v1beta2 conversion ([#10873](https://github.com/aws/eks-anywhere/pull/10873))
- Increase Tinkerbell pod memory limit from 128Mi to 256Mi to prevent OOMKill during upgrades ([#5581](https://github.com/aws/eks-anywhere-build-tooling/pull/5581))
- Disable unused tinkerbell UI component ([#5522](https://github.com/aws/eks-anywhere-build-tooling/pull/5522))
- Allowlist certBundles during upgrades on Bottlerocket config ([#5382](https://github.com/aws/eks-anywhere-build-tooling/pull/5382))

## [v0.25.2](https://github.com/aws/eks-anywhere/releases/tag/v0.25.2)

### Planned updates to supported kubernetes versions
- Kubernetes 1.32 reaches end of standard support on April 30, 2026
  - Extended support continues until April 30, 2027 for clusters with valid license tokens
  - Clusters will continue to function but will not receive CVE patches or bug fixes after standard support ends
- Kubernetes 1.29 reaches end of extended support on April 30, 2026
  - No further patches will be available after this date
  - Existing clusters will continue to function but upgrading is strongly recommended

For complete version support details, see the [Kubernetes version support table](https://anywhere.eks.amazonaws.com/docs/concepts/support-versions/#kubernetes-versions).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.56.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder will no longer support Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-35-eks-8`](https://distro.eks.amazonaws.com/releases/1-35/8/)
  - [`v1-34-eks-17`](https://distro.eks.amazonaws.com/releases/1-34/17/)
  - [`v1-33-eks-26`](https://distro.eks.amazonaws.com/releases/1-33/26/)
  - [`v1-32-eks-36`](https://distro.eks.amazonaws.com/releases/1-32/36/)
  - [`v1-31-eks-43`](https://distro.eks.amazonaws.com/releases/1-31/43/)
  - [`v1-30-eks-54`](https://distro.eks.amazonaws.com/releases/1-30/54/)
- New EKS-Distro base images
- cloud-provider-vsphere 1-35: `v1.35.0` to `v1.35.1`
- Helm: `v4.1.3` to `v4.1.4`

### Fixed
- Update BMCLib to latest commit that includes critical Gofish fixes ([#5319](https://github.com/aws/eks-anywhere-build-tooling/pull/5319))

## [v0.25.1](https://github.com/aws/eks-anywhere/releases/tag/v0.25.1)

### Planned updates to supported kubernetes versions
- Kubernetes 1.32 reaches end of standard support on April 30, 2026
  - Extended support continues until April 30, 2027 for clusters with valid license tokens
  - Clusters will continue to function but will not receive CVE patches or bug fixes after standard support ends
- Kubernetes 1.29 reaches end of extended support on April 30, 2026
  - No further patches will be available after this date
  - Existing clusters will continue to function but upgrading is strongly recommended

For complete version support details, see the [Kubernetes version support table](https://anywhere.eks.amazonaws.com/docs/concepts/support-versions/#kubernetes-versions).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.56.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder will no longer support Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-35-eks-7`](https://distro.eks.amazonaws.com/releases/1-35/7/)
  - [`v1-34-eks-16`](https://distro.eks.amazonaws.com/releases/1-34/16/)
  - [`v1-33-eks-25`](https://distro.eks.amazonaws.com/releases/1-33/25/)
  - [`v1-32-eks-35`](https://distro.eks.amazonaws.com/releases/1-32/35/)
  - [`v1-31-eks-42`](https://distro.eks.amazonaws.com/releases/1-31/42/)
  - [`v1-30-eks-53`](https://distro.eks.amazonaws.com/releases/1-30/53/)
  - [`v1-29-eks-60`](https://distro.eks.amazonaws.com/releases/1-29/60/)
- New EKS-Distro base images
- Bottlerocket: `v1.54.0` to `v1.56.0`
- Cert-manager: `v1.19.3` to `v1.19.4`
- Cilium: `v1.18.5` to `v1.18.7`
- Cluster-api-provider-nutanix: `v1.6.1` to `v1.6.2`
- Helm: `v4.1.0` to `v4.1.3`
- rancher/local-path-provisioner `v0.0.34` to `v0.0.35`
- replicatedhq/troubleshoot: `v0.123.17` to `v0.123.18`

### Fixed
- Patch kube-vip to retry exponentially on transient 403/401 errors ([#5267](https://github.com/aws/eks-anywhere-build-tooling/pull/5267))
- Patch BMCLib to try all matching slots during virtual media mount to fix ISO boot workflow on IDRAC 10 ([#5263](https://github.com/aws/eks-anywhere-build-tooling/pull/5263))

## [v0.25.0](https://github.com/aws/eks-anywhere/releases/tag/v0.25.0)

### Planned updates to supported kubernetes versions
- Kubernetes 1.32 reaches end of standard support on April 30, 2026
  - Extended support continues until April 30, 2027 for clusters with valid license tokens
  - Clusters will continue to function but will not receive CVE patches or bug fixes after standard support ends
- Kubernetes 1.29 reaches end of extended support on April 30, 2026
  - No further patches will be available after this date
  - Existing clusters will continue to function but upgrading is strongly recommended

For complete version support details, see the [Kubernetes version support table]({{< relref "../concepts/support-versions#kubernetes-versions" >}}).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.54.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Added
- Support for Kubernetes v1.35 ([#10517](https://github.com/aws/eks-anywhere/pull/10517), [#5112](https://github.com/aws/eks-anywhere-build-tooling/pull/5112))
- Migrate all Cluster API resources to v1beta2 contract ([#10545](https://github.com/aws/eks-anywhere/pull/10545), [#10547](https://github.com/aws/eks-anywhere/pull/10547)
- Add HardwareAffinity field to TinkerbellMachineConfig API for advanced hardware selection using Kubernetes-style label selectors with required and preferred terms ([#10472](https://github.com/aws/eks-anywhere/pull/10472))
- Add Intel ICE E800 series out-of-tree driver support in Hook ([#5156](https://github.com/aws/eks-anywhere-build-tooling/pull/5156))
- Consolidate tinkerbell components into a single mono-repo with unified helm chart ([#10518](https://github.com/aws/eks-anywhere/pull/10518), [#5074](https://github.com/aws/eks-anywhere-build-tooling/pull/5074)

### Changed
- EKS Distro:
  - [`v1-35-eks-5`](https://distro.eks.amazonaws.com/releases/1-35/5/)
  - [`v1-34-eks-14`](https://distro.eks.amazonaws.com/releases/1-34/14/)
  - [`v1-33-eks-23`](https://distro.eks.amazonaws.com/releases/1-33/23/)
  - [`v1-32-eks-33`](https://distro.eks.amazonaws.com/releases/1-32/33/)
  - [`v1-31-eks-40`](https://distro.eks.amazonaws.com/releases/1-31/40/)
  - [`v1-30-eks-51`](https://distro.eks.amazonaws.com/releases/1-30/51/)
  - [`v1-29-eks-58`](https://distro.eks.amazonaws.com/releases/1-29/58/)
- Cluster API (CAPI): `v1.11.1` to `v1.12.2`
- Cluster API Provider vSphere: `v1.13.1` to `v1.15.2`
- Cluster API Provider Tinkerbell: `v0.6.5` to `v0.6.6`
- Cluster API Provider AWS Snow: `v0.2.8` to `v0.2.9`
- Bottlerocket: `v1.51.0` to `v1.54.0`
- Cert-manager: `v1.18.5` to `v1.19.3`
- Cilium: `v1.17.12` to `v1.18.5`
- Helm: `v3.16.4` to `v4.1.0`
- Image builder: `v0.1.44` to `v0.1.48`
- Kind: `v0.29.0` to `v0.31.0`
- Cri-tools: `v1.34.0` to `v1.35.0`
- Kube-rbac-proxy: `v0.20.0` to `v0.20.2`
- CloudStack cloudmonkey: `6.4.0` to `6.5.0`
- etcdadm-controller: `v1.0.26` to `v1.0.27`
- etcdadm-bootstrap-provider: `v1.0.18` to `v1.0.19`

### Planned updates to provider support
- Starting with EKS-A minor release v0.26, EKS-A will no longer include Cluster API providers for CloudStack or AWS Snow, and AWS will no longer support these providers. Users are encouraged to find alternative support.

### Removed
- Dropped Kubernetes v1.28 support ([#5128](https://github.com/aws/eks-anywhere-build-tooling/pull/5128))
- Dropped Ubuntu 20.04 image-builder support
- Removed unused old tinkerbell components from bundle ([#10612](https://github.com/aws/eks-anywhere/pull/10612))

## [v0.24.6](https://github.com/aws/eks-anywhere/releases/tag/v0.24.6)

### Planned updates to supported kubernetes versions
- Kubernetes 1.32 reaches end of standard support on April 30, 2026
  - Extended support continues until April 30, 2027 for clusters with valid license tokens
  - Clusters will continue to function but will not receive CVE patches or bug fixes after standard support ends
- Kubernetes 1.29 reaches end of extended support on April 30, 2026
  - No further patches will be available after this date
  - Existing clusters will continue to function but upgrading is strongly recommended

For complete version support details, see the [Kubernetes version support table](https://anywhere.eks.amazonaws.com/docs/concepts/support-versions/#kubernetes-versions).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.56.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder will no longer support Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-34-eks-17`](https://distro.eks.amazonaws.com/releases/1-34/17/)
  - [`v1-33-eks-26`](https://distro.eks.amazonaws.com/releases/1-33/26/)
  - [`v1-32-eks-36`](https://distro.eks.amazonaws.com/releases/1-32/36/)
  - [`v1-31-eks-43`](https://distro.eks.amazonaws.com/releases/1-31/43/)
  - [`v1-30-eks-54`](https://distro.eks.amazonaws.com/releases/1-30/54/)
- New EKS-Distro base images
- Cert-manager: `v1.18.5` to `v1.18.6`
- Cilium: `v1.17.12` to `v1.17.13`
- fluxcd/flux2: `v2.7.5` to `v2.8.3`
- fluxcd/helm-controller: `v1.4.5` to `v1.5.3`
- fluxcd/notification-controller: `v1.7.5` to `v1.8.2`

### Fixed
- Patch BMCLib to try all matching slots during virtual media mount to fix ISO boot workflow on IDRAC 10 ([#5264](https://github.com/aws/eks-anywhere-build-tooling/pull/5264))

## [v0.24.5](https://github.com/aws/eks-anywhere/releases/tag/v0.24.5)

### Planned updates to supported kubernetes versions
- Kubernetes 1.32 reaches end of standard support on April 30, 2026
  - Extended support continues until April 30, 2027 for clusters with valid license tokens
  - Clusters will continue to function but will not receive CVE patches or bug fixes after standard support ends
- Kubernetes 1.29 reaches end of extended support on April 30, 2026
  - No further patches will be available after this date
  - Existing clusters will continue to function but upgrading is strongly recommended

For complete version support details, see the [Kubernetes version support table]({{< relref "../concepts/support-versions#kubernetes-versions" >}}).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.56.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder will no longer support Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-34-eks-16`](https://distro.eks.amazonaws.com/releases/1-34/16/)
  - [`v1-33-eks-25`](https://distro.eks.amazonaws.com/releases/1-33/25/)
  - [`v1-32-eks-35`](https://distro.eks.amazonaws.com/releases/1-32/35/)
  - [`v1-31-eks-42`](https://distro.eks.amazonaws.com/releases/1-31/42/)
  - [`v1-30-eks-53`](https://distro.eks.amazonaws.com/releases/1-30/53/)
  - [`v1-29-eks-60`](https://distro.eks.amazonaws.com/releases/1-29/60/)
- New EKS-Distro base images
- Bottlerocket: `v1.54.0` to `v1.56.0`
- aws/etcdadm-bootstrap-provider `1.0.18` to `1.0.19`
- aws/etcdadm-bootstrap-controller `v1.0.26` to `v1.0.27`
- replicatedhq/troubleshoot `v0.123.17` to `v0.123.18`
- rancher/local-path-provisioner `v0.0.34` to `v0.0.35`

### Fixed
- Patch kube-vip to retry exponentially on transient 403/401 errors ([#5257](https://github.com/aws/eks-anywhere-build-tooling/pull/5257))
- Patch Tinkerbell and Rufio to use a BMCLib forks with fixes for Idrac 10 ([#5248](https://github.com/aws/eks-anywhere-build-tooling/pull/5248))
- Add a patch to bump bmclib to include virtual media mount fix ([#5222](https://github.com/aws/eks-anywhere-build-tooling/pull/5222))


## [v0.24.4](https://github.com/aws/eks-anywhere/releases/tag/v0.24.4)

### Planned updates to supported kubernetes versions
- Kubernetes 1.32 reaches end of standard support on April 30, 2026
  - Extended support continues until April 30, 2027 for clusters with valid license tokens
  - Clusters will continue to function but will not receive CVE patches or bug fixes after standard support ends
- Kubernetes 1.29 reaches end of extended support on April 30, 2026
  - No further patches will be available after this date
  - Existing clusters will continue to function but upgrading is strongly recommended

For complete version support details, see the [Kubernetes version support table]({{< relref "../concepts/support-versions#kubernetes-versions" >}}).

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.51.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* Starting with EKS-A minor release v0.25.0, the bundled Kubernetes Image Builder will no longer support Ubuntu 20.04 LTS builds, as Ubuntu 20.04 LTS Standard Support has ended, and the upstream Kubernetes Image Builder no longer supports Ubuntu 20.04 LTS.
\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-33-eks-22`](https://distro.eks.amazonaws.com/releases/1-33/22/)
  - [`v1-32-eks-32`](https://distro.eks.amazonaws.com/releases/1-32/32/)
  - [`v1-31-eks-39`](https://distro.eks.amazonaws.com/releases/1-31/39/)
  - [`v1-30-eks-50`](https://distro.eks.amazonaws.com/releases/1-30/50/)
  - [`v1-29-eks-57`](https://distro.eks.amazonaws.com/releases/1-29/57/)

- cilium `v1.17.10` to `v1.17.12`
- kube-vip `v1.0.2` to `v1.0.4`
- cert-manager `v1.18.3` to `v1.18.5`
- fluxcd/flux2 `v2.7.0` to `v2.7.5`
- fluxcd/notification-controller `v1.7.1` to `v1.7.5`
- fluxcd/helm-controller `v1.4.0` to `v1.4.5`
- fluxcd/kustomize-controller `v1.7.0` to `v1.7.3`
- fluxcd/source-controller `v1.7.0` to `v1.7.4`
- replicatedhq/troubleshoot `v0.123.12` to `v0.123.17`
- rancher/local-path-provisioner `v0.0.32` to `v0.0.34`

### Fixed
- Fixed bottlerocket hostOSConfiguration values getting lost during upgrade to EKS-A v0.24 from previous minor versions ([5103](https://github.com/aws/eks-anywhere-build-tooling/pull/5103))
- Improved garbage collection of cluster resources for Nutanix provider ([10494](https://github.com/aws/eks-anywhere/pull/10494))
- Fixed Snow provider support for k8s 1.34 by migrating containerd configuration to v2 format ([#10491](https://github.com/aws/eks-anywhere/pull/10491))

## [v0.24.3](https://github.com/aws/eks-anywhere/releases/tag/v0.24.3)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.51.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.


### Bug Fixes
- Use cluster spec for worker maxSurge validation instead of generated CAPI object ([#10465](https://github.com/aws/eks-anywhere/pull/10465))
- Remove older etcd machines after new etcd machines are rolled out ([#5055](https://github.com/aws/eks-anywhere-build-tooling/pull/5055))
- Fix containerd socket race condition in kind node image build ([#5063](https://github.com/aws/eks-anywhere-build-tooling/pull/5063))

### Other Changes
- Docs for newly released package versions ([#10454](https://github.com/aws/eks-anywhere/pull/10454))
- Improve ADOT and IRSA docs: automate RBAC, dedicated ServiceAccounts ([#10458](https://github.com/aws/eks-anywhere/pull/10458))
- Update documentation: CAPI cluster pause/resume behavior during management cluster upgrades ([#10470](https://github.com/aws/eks-anywhere/pull/10470))



## [v0.24.2](https://github.com/aws/eks-anywhere/releases/tag/v0.24.2)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.51.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-34-eks-12`](https://distro.eks.amazonaws.com/releases/1-34/12/)
  - [`v1-33-eks-21`](https://distro.eks.amazonaws.com/releases/1-33/21/)
  - [`v1-32-eks-31`](https://distro.eks.amazonaws.com/releases/1-32/31/)
  - [`v1-31-eks-38`](https://distro.eks.amazonaws.com/releases/1-31/38/)
  - [`v1-30-eks-49`](https://distro.eks.amazonaws.com/releases/1-30/49/)
  - [`v1-29-eks-56`](https://distro.eks.amazonaws.com/releases/1-29/56/)
  - [`v1-28-eks-66`](https://distro.eks.amazonaws.com/releases/1-28/66/)
- New EKS-Distro base images with CVE fixes for Amazon Linux 2 and Amazon Linux 2023
- Cilium: `v1.17.8-0` to `v1.17.10-0`
- Kube-vip: `v1.0.0` to `v1.0.2`
- cloud-provider-nutanix: `v0.5.2` to `v0.5.5`
- cloud-provider-vsphere 1-33: `v1.33.0` to `v1.33.1`
- cloud-provider-vsphere 1-32: `v1.32.2` to `v1.32.3`
- cluster-api-provider-aws-snow `v0.2.7` to `v0.2.8`
- Cert-manager: `v1.18.2` to `v1.18.3`
- cluster-api-provider-nutanix: `v1.6.1` to `v1.6.2`
- Rufio: `55a6a8c` to `126069b950a57d571df90dfec7cd98e6d64692be`

### Fixed
- Update custom TinkerbellTemplateConfig to use new static IPAM logic ([#10340](https://github.com/aws/eks-anywhere/pull/10340))
- Set DHCP relay sourceInterface from LoadBalancerInterface config ([#10424](https://github.com/aws/eks-anywhere/pull/10424))
- Eliminate race condition in package ctlr installation ([#10433](https://github.com/aws/eks-anywhere/pull/10433))

## [v0.24.1](https://github.com/aws/eks-anywhere/releases/tag/v0.24.1)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.51.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Added
- Enable second network interface configuration for VSphere (Bottlerocket) ([#4972](https://github.com/aws/eks-anywhere-build-tooling/pull/4972),[#4998](https://github.com/aws/eks-anywhere-build-tooling/pull/4998),[#10373](https://github.com/aws/eks-anywhere/pull/10373))
- Add support for skipping BMC contact checks for specific Rufio Machines ([#10362](https://github.com/aws/eks-anywhere/pull/10362),[#10366](https://github.com/aws/eks-anywhere/pull/10366))
-  Allow user to specify ssh_timeout and ssh_handshake_attempts in image-builder CLI ([#4975](https://github.com/aws/eks-anywhere-build-tooling/pull/4975))
- Support Ubuntu24.04 on Nutanix

### Changed
- EKS Distro:
  - [`v1-34-eks-10`](https://distro.eks.amazonaws.com/releases/1-34/10/)
  - [`v1-33-eks-19`](https://distro.eks.amazonaws.com/releases/1-33/19/)
  - [`v1-32-eks-29`](https://distro.eks.amazonaws.com/releases/1-32/29/)
  - [`v1-31-eks-36`](https://distro.eks.amazonaws.com/releases/1-31/36/)
  - [`v1-30-eks-47`](https://distro.eks.amazonaws.com/releases/1-30/47/)
  - [`v1-29-eks-54`](https://distro.eks.amazonaws.com/releases/1-29/54/)
  - [`v1-28-eks-65`](https://distro.eks.amazonaws.com/releases/1-28/65/)
- Troubleshoot: `v0.122.0` to `v0.123.12`

### Fixed
- Fix Bottlerocket cert renewal: Add 30s sleep and duplicate container ([#10360](https://github.com/aws/eks-anywhere/pull/10360))

## [v0.24.0](https://github.com/aws/eks-anywhere/releases/tag/v0.24.0)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
|    Ubuntu 24.04     |    ✔    |     ✔      |    —    |     —      |  —   |
| Bottlerocket 1.50.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Added
- Support for Kubernetes v1.34
- Enable second network interface configuration for VSphere (Ubuntu, Redhat) [#10211](https://github.com/aws/eks-anywhere/pull/10211)
- Configure Audit Policy content for Control Plane nodes [#10004](https://github.com/aws/eks-anywhere/pull/10004)
- Add support for protection of system resources from admission webhooks [#10179](https://github.com/aws/eks-anywhere/pull/10179)
- Add support for First-party Supported Cilium CNI [#10157](https://github.com/aws/eks-anywhere/pull/10157), [#10256](https://github.com/aws/eks-anywhere/pull/10256), [#10158](https://github.com/aws/eks-anywhere/pull/10158)
- Add Cilium helmValues feature support to configure cilium parameters [#10161](https://github.com/aws/eks-anywhere/pull/10161), [#10222](https://github.com/aws/eks-anywhere/pull/10222)
- Add diagnostic address flag to eksa controller, etcdadm-bootstrap-provider and etcdadm-controller to support secure serving of metrics, pprof endpoint, and dynamic log level changes in production [#10282](https://github.com/aws/eks-anywhere/pull/10282), [#49](https://github.com/aws/etcdadm-bootstrap-provider/pull/49), [#73](https://github.com/aws/etcdadm-controller/pull/73)
- VSphere image clone builder [#4784](https://github.com/aws/eks-anywhere-build-tooling/pull/4784)
- Support addition or removal of aws iam authentication using cluster upgrade [#9897](https://github.com/aws/eks-anywhere/pull/9897)
- Enable support for in-place upgrades on RedHat for Bare Metal clusters [#10290](https://github.com/aws/eks-anywhere/pull/10290)
- Allow toggling Cilium skipUpgrade from true to false [#10231](https://github.com/aws/eks-anywhere/pull/10231)
- EKS Distro:
  - [`v1-34-eks-8`](https://distro.eks.amazonaws.com/releases/1-34/8/)
  - [`v1-33-eks-17`](https://distro.eks.amazonaws.com/releases/1-33/17/)
  - [`v1-32-eks-27`](https://distro.eks.amazonaws.com/releases/1-32/27/)
  - [`v1-31-eks-34`](https://distro.eks.amazonaws.com/releases/1-31/34/)
  - [`v1-30-eks-45`](https://distro.eks.amazonaws.com/releases/1-30/45/)
  - [`v1-29-eks-52`](https://distro.eks.amazonaws.com/releases/1-29/52/)
  - [`v1-28-eks-63`](https://distro.eks.amazonaws.com/releases/1-28/63/)
- Containerd: `v2.1.4` for Kubernetes `1.34`
- Autoscaler: `cluster-autoscaler-1.34.1` for Kubernetes `1.34`

### Changed
- Cluster-api (CAPI): `v1.10.2` to `v1.11.1`
- Runc: `v1.1.15` to `1.3.3` ([CVE-2025-31133](https://github.com/opencontainers/runc/security/advisories/GHSA-9493-h29p-rfm2), [CVE-2025-52565](https://github.com/opencontainers/runc/security/advisories/GHSA-qw9x-cqr3-wc7r), [CVE-2025-52881](https://github.com/opencontainers/runc/security/advisories/GHSA-cgrx-mc8f-2prm))
- Cert-manager: `v1.17.2` to `v1.18.2`
- kube-rbac-proxy: `v0.19.1` to `v0.20.0`
- Cri-tools: `v1.33.0` to `v1.34.0`
- Govmomi: `v0.51.0` to `v0.52.0`
- Flux:
  - Cli: `v2.6.4` to `v2.7.0`
  - Source Controller: `v1.6.2` to `v1.7.0`
  - Helm Controller: `v1.3.0` to `v1.4.0`
  - Kustomize Controller: `v1.6.1` to `v1.7.0`
  - Notification Controller: `v1.6.0` to `v1.7.1`
- Troubleshoot: `v0.121.2` to `v0.122.0`
- Image builder CLI: `v0.6.0` to `0.7.0`
- Kube-vip: `v0.9.2` to `v1.0.0`
- etcdadm-controller: `v1.0.24` to `v1.0.26`
- etcdadm-bootstrap-provider: `v1.0.16` to `v1.0.18`
- controller-runtime: `v0.20.4` to `v0.21.0`

## [v0.23.7](https://github.com/aws/eks-anywhere/releases/tag/v0.23.7)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.50.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-33-eks-22`](https://distro.eks.amazonaws.com/releases/1-33/22/)
  - [`v1-32-eks-32`](https://distro.eks.amazonaws.com/releases/1-32/32/)
  - [`v1-31-eks-39`](https://distro.eks.amazonaws.com/releases/1-31/39/)
  - [`v1-30-eks-50`](https://distro.eks.amazonaws.com/releases/1-30/50/)
  - [`v1-29-eks-57`](https://distro.eks.amazonaws.com/releases/1-29/57/)
- containerd `v1.7.28` to `v1.7.30`
- rancher/local-path-provisioner `v0.0.32` to `v0.0.34`

### Fixed
- Ensure maxSurge value updates in Tinkerbell machine configurations are properly applied during ongoing cluster upgrades instead of using stale values ([#10466](https://github.com/aws/eks-anywhere/pull/10466))

## [v0.23.6](https://github.com/aws/eks-anywhere/releases/tag/v0.23.6)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.50.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-33-eks-21`](https://distro.eks.amazonaws.com/releases/1-33/21/)
  - [`v1-32-eks-31`](https://distro.eks.amazonaws.com/releases/1-32/31/)
  - [`v1-31-eks-38`](https://distro.eks.amazonaws.com/releases/1-31/38/)
  - [`v1-30-eks-49`](https://distro.eks.amazonaws.com/releases/1-30/49/)
  - [`v1-29-eks-56`](https://distro.eks.amazonaws.com/releases/1-29/56/)
  - [`v1-28-eks-66`](https://distro.eks.amazonaws.com/releases/1-28/66/)
- New EKS-Distro base images with CVE fixes for Amazon Linux 2 and Amazon Linux 2023
- cloud-provider-nutanix `v0.5.3` to `v0.5.5`
- cluster-api-provider-aws-snow `v0.2.7` to `v0.2.8`
- eks-anywhere-packages: `v0.4.8` to `v0.4.9`

### Added
- Add support for skipping BMC contact checks for specific Rufio Machines [#10368](https://github.com/aws/eks-anywhere/pull/10368)

### Fixed
- Set DHCP relay sourceInterface from LoadBalancerInterface config ([#10425](https://github.com/aws/eks-anywhere/pull/10425))
- Eliminate race condition in package ctlr installation ([#10434](https://github.com/aws/eks-anywhere/pull/10434))
- Fix Bottlerocket cert renewal: Add 30s sleep and duplicate container ([#10435](https://github.com/aws/eks-anywhere/pull/10435))

## [v0.23.5](https://github.com/aws/eks-anywhere/releases/tag/v0.23.5)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.50.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- Runc: `v1.1.15` to `1.3.3` ([CVE-2025-31133](https://github.com/opencontainers/runc/security/advisories/GHSA-9493-h29p-rfm2), [CVE-2025-52565](https://github.com/opencontainers/runc/security/advisories/GHSA-qw9x-cqr3-wc7r), [CVE-2025-52881](https://github.com/opencontainers/runc/security/advisories/GHSA-cgrx-mc8f-2prm))
- cloud-provider-nutanix `v0.5.2` to `v0.5.3`
- cluster-api-provider-nutanix `v1.6.1` to `v1.6.2`
- cloud-provider-vsphere 1-33 `v1.33.0` to `v1.33.1`
- cloud-provider-vsphere 1-32 `v1.32.2` to `v1.32.3`
- cluster-api-provider-aws-snow `v0.2.6` to `v0.2.7`
- Upgraded tinkerbell/ipxedust and tinkerbell/rufio to latest versions

### Added
- Enable support for in-place upgrades on RedHat for Bare Metal clusters [#10290](https://github.com/aws/eks-anywhere/pull/10290)

### Fixed
- Collect management cluster support bundle as well when target is a workload cluster [#10277](https://github.com/aws/eks-anywhere/pull/10277)

## [v0.23.4](https://github.com/aws/eks-anywhere/releases/tag/v0.23.4)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.46.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-33-eks-16`](https://distro.eks.amazonaws.com/releases/1-33/16/)
  - [`v1-32-eks-26`](https://distro.eks.amazonaws.com/releases/1-32/26/)
  - [`v1-31-eks-33`](https://distro.eks.amazonaws.com/releases/1-31/33/)
  - [`v1-30-eks-44`](https://distro.eks.amazonaws.com/releases/1-30/44/)
  - [`v1-29-eks-51`](https://distro.eks.amazonaws.com/releases/1-29/51/)
  - [`v1-28-eks-62`](https://distro.eks.amazonaws.com/releases/1-28/62/)

- Upgraded Hook Os Linux Kernel version from 5.5.y to 6.6.y

### Added
- Configure static IPAM through Tinkerbell templates for Ubuntu and Redhat ([#10163](https://github.com/aws/eks-anywhere/pull/10163))

### Fixed
- Fix Hook OS iso image booting in blind mode ([#4879](https://github.com/aws/eks-anywhere-build-tooling/pull/4879))
- Remove DHCP info accessed during Tinkerbell Workflows ([#4887](https://github.com/aws/eks-anywhere-build-tooling/pull/4887))


## [v0.23.3](https://github.com/aws/eks-anywhere/releases/tag/v0.23.3)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.46.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-33-eks-12`](https://distro.eks.amazonaws.com/releases/1-33/12/)
  - [`v1-32-eks-22`](https://distro.eks.amazonaws.com/releases/1-32/22/)
  - [`v1-31-eks-29`](https://distro.eks.amazonaws.com/releases/1-31/29/)
  - [`v1-30-eks-40`](https://distro.eks.amazonaws.com/releases/1-30/40/)
  - [`v1-29-eks-47`](https://distro.eks.amazonaws.com/releases/1-29/47/)
  - [`v1-28-eks-58`](https://distro.eks.amazonaws.com/releases/1-28/58/)

- cluster-api-provider-aws-snow: `v0.2.1` to `v0.2.6`

### Added
- Support configuring builder vm disk_size for building raw images using image-builder ([#4841](https://github.com/aws/eks-anywhere-build-tooling/pull/4841))
- Support configuring os minor version for redhat images using image-builder  ([#4844](https://github.com/aws/eks-anywhere-build-tooling/pull/4844))

### Fixed
- Apply hardware CSV entries during workload cluster upgrades ([#10103](https://github.com/aws/eks-anywhere/pull/10103))

## [v0.23.2](https://github.com/aws/eks-anywhere/releases/tag/v0.23.2)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.40.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Changed
- EKS Distro:
  - [`v1-33-eks-11`](https://distro.eks.amazonaws.com/releases/1-33/11/)
  - [`v1-32-eks-21`](https://distro.eks.amazonaws.com/releases/1-32/21/)
  - [`v1-31-eks-28`](https://distro.eks.amazonaws.com/releases/1-31/28/)
  - [`v1-30-eks-39`](https://distro.eks.amazonaws.com/releases/1-30/39/)
  - [`v1-29-eks-46`](https://distro.eks.amazonaws.com/releases/1-29/46/)
  - [`v1-28-eks-57`](https://distro.eks.amazonaws.com/releases/1-28/57/)

- New EKS-Distro base images with CVE fixes for Amazon Linux 2
- eks-anywhere-packages: `v0.4.6` to `v0.4.8`
- cert-manager: `v1.17.2` to `v1.17.4`
- containerd: `v1.7.27` to `v1.7.28`

### Fixed
- Pull tink-worker and action images into hook-os at build time ([#10032](https://github.com/aws/eks-anywhere/pull/10032))
- Honour bundles override flag while installing package controller using helm chart ([#10010](https://github.com/aws/eks-anywhere/pull/10010))

## [v0.23.1](https://github.com/aws/eks-anywhere/releases/tag/v0.23.1)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.33.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Added
- Add certificate renewal command for control-plane and external etcd components for Ubuntu, Rhel and Bottlerocket OS ([#9781](https://github.com/aws/eks-anywhere/pull/9781),[#9782](https://github.com/aws/eks-anywhere/pull/9782))
- Enable control plane tolerations for Tinkerbell stack components ([#9972](https://github.com/aws/eks-anywhere/pull/9972), [#4748](https://github.com/aws/eks-anywhere-build-tooling/pull/4748))
- Support external CNI ([#9956](https://github.com/aws/eks-anywhere/pull/9956))

### Changed
- EKS Distro:
  - [`v1-33-eks-8`](https://distro.eks.amazonaws.com/releases/1-33/8/)
  - [`v1-32-eks-18`](https://distro.eks.amazonaws.com/releases/1-32/18/)
  - [`v1-31-eks-25`](https://distro.eks.amazonaws.com/releases/1-31/25/)
  - [`v1-30-eks-36`](https://distro.eks.amazonaws.com/releases/1-30/36/)
  - [`v1-29-eks-43`](https://distro.eks.amazonaws.com/releases/1-29/43/)
  - [`v1-28-eks-54`](https://distro.eks.amazonaws.com/releases/1-28/54/)

- Cluster API Provider Cloudstack: `v0.6.0` to `v0.6.1`
- local-path-provisioner: `v0.0.31` to `v0.0.32`
- etcdadm-bootstrap-provider:  `v1.0.15` to `v1.0.16`
- cloud-provider-nutanix: `v0.5.0` to `v0.5.2`


### Fixed
- Fix workload cluster aws.kubeconfig file ([#9905](https://github.com/aws/eks-anywhere/pull/9905))


## [v0.23.0](https://github.com/aws/eks-anywhere/releases/tag/v0.23.0)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.33.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

### Added
- Support for monitoring certificate expiration for external etcd and control plane (https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-certs/#certificate-expiration) machines through the EKS Anywhere cluster status field. This helps track certificates that have a default validity period of one year.([#9854](https://github.com/aws/eks-anywhere/pull/9854))
- Support for CAPI diagnostics feature in CAPI, CAPX, CAPV, CAPC, CAPX controller pod 

### Changed
- Added EKS-D for 1-33::
  - [`v1-33-eks-5`](https://distro.eks.amazonaws.com/releases/1-33/5/)
- Cert-manager: `v1.16.5` to `v1.17.2`
- Cluster API: `v1.9.6` to `v1.10.2`
- Cluster API Provider Cloudstack: `v0.5.0` to `v0.6.0`
- Cluster API Provider Nutanix: `v1.5.4` to `v1.6.1`
- Cluster API Provider Tinkerbell: `v0.6.4` to `v0.6.5`
- Cluster API Provider vSphere: `v1.12.0` to `v1.13.0`
- Controller-runtime:  `v0.16.5` to `v0.20.4`
- Kube-rbac-proxy: `v0.19.0` to `v0.19.1`
- Cri-tools: `v1.32.0` to `v1.33.0`
- Flux:
  - Cli: `v2.5.1` to `v2.6.0`
  - Helm Controller: `v1.2.0` to `v1.3.0`
  - Kustomize Controller: `v1.5.1` to `v1.6.0`
  - Notification Controller: `v1.5.0` to `v1.6.0`
  - Source Controller: `v1.5.0` to `v1.6.0`
- Govmomi: `v0.48.1` to `v0.50.0`
- Image builder: `v0.1.42` to `v0.1.44`
- Kind: `v0.26.0` to `v0.29.0`
- Kube-vip: `v0.8.10` to `v0.9.1`
- Troubleshoot: `v0.117.0` to `v0.119.0`

### Removed
- With CAPI diagnostics enabled, removed the redundant kube-rbac-proxy metrics server from the CloudStack provider controller.
- Removed vSphere failure domain feature gate `VSPHERE_FAILURE_DOMAIN_ENABLED` which gradated to GA in this version([#9827](https://github.com/aws/eks-anywhere/pull/9827))

## [v0.22.8](https://github.com/aws/eks-anywhere/releases/tag/v0.22.8)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.46.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-32-eks-21`](https://distro.eks.amazonaws.com/releases/1-32/21/)
  - [`v1-31-eks-28`](https://distro.eks.amazonaws.com/releases/1-31/28/)
  - [`v1-30-eks-39`](https://distro.eks.amazonaws.com/releases/1-30/39/)
  - [`v1-29-eks-46`](https://distro.eks.amazonaws.com/releases/1-29/46/)
  - [`v1-28-eks-57`](https://distro.eks.amazonaws.com/releases/1-28/57/)
- Containerd: `v1.7.27` to `v1.7.28`
- cloud-provider-nutanix: `v0.5.0` to `v0.5.2`
- local-path-provisioner: `v0.0.31` to `v0.0.32`

### Fixed
- Apply hardware CSV entries during workload cluster upgrades ([#10103](https://github.com/aws/eks-anywhere/pull/10103))
- Pull locally embedded tink-worker image ([#10031](https://github.com/aws/eks-anywhere/pull/10031))
- Enable control plane tolerations for Tinkerbell stack components ([#9971](https://github.com/aws/eks-anywhere/pull/9971))
- Generate kubeconfig file for workload cluster with aws iam authentication ([#9905](https://github.com/aws/eks-anywhere/pull/9905))

## [v0.22.7](https://github.com/aws/eks-anywhere/releases/tag/v0.22.7)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.32.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-32-eks-17`](https://distro.eks.amazonaws.com/releases/1-32/17/)
  - [`v1-31-eks-24`](https://distro.eks.amazonaws.com/releases/1-31/24/)
  - [`v1-30-eks-35`](https://distro.eks.amazonaws.com/releases/1-30/35/)
  - [`v1-29-eks-42`](https://distro.eks.amazonaws.com/releases/1-29/42/)
  - [`v1-28-eks-53`](https://distro.eks.amazonaws.com/releases/1-28/53/)
- Cluster API Provider Vsphere: `v1.12.0` to `v1.12.1`


### Fixed
- Fix filesystem permission errors caused by cexec action in custom Tinkerbell template ([#4699](https://github.com/aws/eks-anywhere-build-tooling/pull/4699))
- Update corefile-migration patch to support CoreDNS v1.12.1 ([#4714](https://github.com/aws/eks-anywhere-build-tooling/pull/4714))
- More robust iPXE script with interface checks, retries, VLAN fallback ([#4733](https://github.com/aws/eks-anywhere-build-tooling/pull/4733))
- For baremtal upgrades, apply hardware objects after updating the schema ([#9880](https://github.com/aws/eks-anywhere/pull/9880))

## [v0.22.6](https://github.com/aws/eks-anywhere/releases/tag/v0.22.6)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.32.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-32-eks-15`](https://distro.eks.amazonaws.com/releases/1-32/15/)
  - [`v1-31-eks-22`](https://distro.eks.amazonaws.com/releases/1-31/22/)
  - [`v1-30-eks-33`](https://distro.eks.amazonaws.com/releases/1-30/33/)
  - [`v1-29-eks-40`](https://distro.eks.amazonaws.com/releases/1-29/40/)
  - [`v1-28-eks-51`](https://distro.eks.amazonaws.com/releases/1-28/51/)
- Cert-manager: `v1.16.4` to `v1.16.5`
- Cluster API Provider Nutanix: `v1.5.3` to `v1.5.4`
- Cluster API Provider Tinkerbell: `v0.6.4` to `v0.6.5`
- Cilium: `v1.15.14-eksa.1` to `v1.15.16-eksa.1`
- Kube-rbac-proxy: `v0.19.0` to `v0.19.1`


### Fixed
- Tinkerbell workflow updates running into Rate limit issues during concurrent provisioning ([#4616](https://github.com/aws/eks-anywhere-build-tooling/pull/4616))
- Some Tinkerbell workflows getting stuck at STATE_PENDING ([#4616](https://github.com/aws/eks-anywhere-build-tooling/pull/4616))
- Honor the --no-timeouts flag during BMC checks ([#9786](https://github.com/aws/eks-anywhere/pull/9786))
- Improve latency for BMC interactions ([#9791](https://github.com/aws/eks-anywhere/pull/9791))
- Add retries around mount action to address race conditions in device becoming available ([#4639](https://github.com/aws/eks-anywhere-build-tooling/pull/4639))
- Validate Eks-distro manifest signature for extended kubernetes version support ([#9801](https://github.com/aws/eks-anywhere/pull/9801))

## [v0.22.5](https://github.com/aws/eks-anywhere/releases/tag/v0.22.5)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.32.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-32-eks-13`](https://distro.eks.amazonaws.com/releases/1-32/13/)
  - [`v1-31-eks-20`](https://distro.eks.amazonaws.com/releases/1-31/20/)
  - [`v1-30-eks-31`](https://distro.eks.amazonaws.com/releases/1-30/31/)
  - [`v1-29-eks-38`](https://distro.eks.amazonaws.com/releases/1-29/38/)
  - [`v1-28-eks-49`](https://distro.eks.amazonaws.com/releases/1-28/49/)
- kube-vip: `v0.8.9` to `v0.8.10`
- New base images with CVE fixes for Amazon Linux 2

### Fixed
- Assign multiple vcenter tags to a machine ([#9707](https://github.com/aws/eks-anywhere/pull/9707))
- Fix an issue when creating vSphere group via EKS-A CLI ([#9458](https://github.com/aws/eks-anywhere/pull/9458))
- Expose CLI flag on Smee to bind interface ([#9720](https://github.com/aws/eks-anywhere/pull/9720))
- VSphere failure domain delete cluster bug fix ([#9711](https://github.com/aws/eks-anywhere/pull/9711))

## [v0.22.4](https://github.com/aws/eks-anywhere/releases/tag/v0.22.4)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.32.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-32-eks-11`](https://distro.eks.amazonaws.com/releases/1-32/11/)
  - [`v1-31-eks-18`](https://distro.eks.amazonaws.com/releases/1-31/18/)
  - [`v1-30-eks-29`](https://distro.eks.amazonaws.com/releases/1-30/29/)
  - [`v1-29-eks-36`](https://distro.eks.amazonaws.com/releases/1-29/36/)
  - [`v1-28-eks-47`](https://distro.eks.amazonaws.com/releases/1-28/47/)
- New base images with CVE fixes for Amazon Linux 2

### Fixed
- Fix bundles override flag issue for upgrade cluster command ([#9672](https://github.com/aws/eks-anywhere/pull/9672))
- Address vulnerability [GO-2025-3595](https://pkg.go.dev/vuln/GO-2025-3595) in golang.org/x/net package v0.37.0 ([#9668](https://github.com/aws/eks-anywhere/pull/9668))

## [v0.22.3](https://github.com/aws/eks-anywhere/releases/tag/v0.22.3)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.32.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

### Added
- Add support for specifying vm_version in the image builder config ([#4510](https://github.com/aws/eks-anywhere-build-tooling/pull/4510))

### Fixed
- Skip bundle signature validation for EKS-A versions prior to v0.22.0 ([#9587](https://github.com/aws/eks-anywhere/pull/9587))

## [v0.22.2](https://github.com/aws/eks-anywhere/releases/tag/v0.22.2)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.32.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-32-eks-10`](https://distro.eks.amazonaws.com/releases/1-32/10/)
  - [`v1-31-eks-17`](https://distro.eks.amazonaws.com/releases/1-31/17/)
  - [`v1-30-eks-28`](https://distro.eks.amazonaws.com/releases/1-30/28/)
  - [`v1-29-eks-35`](https://distro.eks.amazonaws.com/releases/1-29/35/)
  - [`v1-28-eks-46`](https://distro.eks.amazonaws.com/releases/1-28/46/)
- Helm: `v3.17.1` to `v3.16.4`
- Rufio: `v0.6.4` to `v0.6.5`
- Cilium: `v1.15.13-eksa.2` to `v1.15.14-eksa.1`
- Curated package controller: `v0.4.5` to `v0.4.6`
- Capas: `v0.2.0` to `v0.2.1`
- Containerd: `v1.7.26` to `v1.7.27`

### Added
- Support for RHEL 9 for vSphere provider

### Fixed
- Fix airgapped proxy enviroment issue with the new Helm version `v3.17.1` by downgrading helm to `v3.16.4` ([#4497](https://github.com/aws/eks-anywhere-build-tooling/pull/4497))


## [v0.22.1](https://github.com/aws/eks-anywhere/releases/tag/v0.22.1)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.32.0 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-31-eks-15`](https://distro.eks.amazonaws.com/releases/1-31/15/)
  - [`v1-30-eks-26`](https://distro.eks.amazonaws.com/releases/1-30/26/)
  - [`v1-29-eks-33`](https://distro.eks.amazonaws.com/releases/1-29/33/)
  - [`v1-28-eks-44`](https://distro.eks.amazonaws.com/releases/1-28/44/)
- Golang: `1.21` to `1.23` ([#9312](https://github.com/aws/eks-anywhere/pull/9312))
- CAPAS: `v0.1.30` to `v0.2.0`

### Fixed
- Address vulnerability [GO-2025-3503](https://pkg.go.dev/vuln/GO-2025-3503) in golang.org/x/net package v0.33.0 ([#9405](https://github.com/aws/eks-anywhere/pull/9405))
- Fixing cilium routingMode parameters in helm configuration ([#9401](https://github.com/aws/eks-anywhere/pull/9401))
- Update RHEL OS version validation from image builder ([#4423](https://github.com/aws/eks-anywhere-build-tooling/pull/4423))
- Update Bottlerocket host containers source extraction logic ([#4400](https://github.com/aws/eks-anywhere-build-tooling/pull/4400))

## [v0.22.0](https://github.com/aws/eks-anywhere/releases/tag/v0.22.0)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.32.0 |    ✔    |     -      |    —    |     —      |  —   |
|      RHEL 8.x (*)   |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

\* RHEL 8's kernel version (4.18) is not supported by kubeadm for Kubernetes versions 1.32 and above (see Kubernetes GitHub issue [#129462](https://github.com/kubernetes/kubernetes/issues/129462)). As a result, EKS Anywhere does not support using RHEL 8 as the node operating system for Kubernetes versions 1.32 and above.

### Added
- Support for Kubernetes v1.32
- Extended support for Kubernetes versions ([#6793](https://github.com/aws/eks-anywhere/issues/6793), [#4174](https://github.com/aws/eks-anywhere-build-tooling/pull/4174), [#9112](https://github.com/aws/eks-anywhere/pull/9112), [#9115](https://github.com/aws/eks-anywhere/pull/9115), [#9150](https://github.com/aws/eks-anywhere/pull/9150), [#9209](https://github.com/aws/eks-anywhere/pull/9209), [#9218](https://github.com/aws/eks-anywhere/pull/9218), [#9222](https://github.com/aws/eks-anywhere/pull/9222), [#9225](https://github.com/aws/eks-anywhere/pull/9225))
- Support for deploying EKS-A clusters across vSphere Failure Domains. Available behind feature flag `VSPHERE_FAILURE_DOMAIN_ENABLED` ([#9239](https://github.com/aws/eks-anywhere/pull/9239))
- Enable hardware Provisioning through ISO booting for baremetal Provider ([#9213](https://github.com/aws/eks-anywhere/pull/9213)). Provides an alternative for customers who do not have L2 connectivity between management and workload clusters as this feature removes the dependency on DHCP for bare metal deployments.

### Changed
- Added EKS-D for 1-32:
  - [`v1-32-eks-6`](https://distro.eks.amazonaws.com/releases/1-32/6/)
- Cert Manager: `v1.15.3` to `v1.16.3`
- Cilium: `v1.14.12` to `v1.15.13`
- Cluster API: `v1.8.3` to `v1.9.4`
- Cluster API Provider Nutanix: `v1.4.0` to `v1.5.3`
- Cluster API Provider Tinkerbell: `v0.5.3` to `v0.6.4`
- Cluster API Provider vSphere: `v1.11.2` to `v1.12.0`
- Cri-tools: `v1.31.1` to `v1.32.0`
- Flux: `v2.4.0` to `v2.5.0`
- Govmomi: `v0.44.1` to `v0.48.1`
- Helm: `v3.16.4` to `v3.17.1`
- Image builder: `v0.1.40` to `v0.1.41`
- Kind: `v0.24.0` to `v0.26.0`
- Kube-vip: `v0.8.0` to `v0.8.9`
- Tinkerbell Stack:
  - Rufio: `v0.4.1` to `v0.6.4`
  - Hegel: `v0.12.0` to `v0.14.2`
  - Hook: `v0.9.1` to `v0.10.0`
- Troubleshoot: `v0.107.4` to `v0.117.0`

### Removed
- Support for Kubernetes v1.27

## [v0.21.8](https://github.com/aws/eks-anywhere/releases/tag/v0.21.8)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.26.2 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-31-eks-20`](https://distro.eks.amazonaws.com/releases/1-31/20/)
  - [`v1-30-eks-31`](https://distro.eks.amazonaws.com/releases/1-30/31/)
  - [`v1-29-eks-38`](https://distro.eks.amazonaws.com/releases/1-29/38/)
  - [`v1-28-eks-49`](https://distro.eks.amazonaws.com/releases/1-28/49/)
- Golang: `1.21` to `1.23` ([#9382](https://github.com/aws/eks-anywhere/pull/9382))
- Image builder: `v0.1.40` to `v0.1.42`
- Curated package controller: `v0.4.5` to `v0.4.6`
- Containerd: `v1.7.25` to `v1.7.27`

### Fixed
- Assign multiple vcenter tags to a machine ([#9707](https://github.com/aws/eks-anywhere/pull/9707))
- Fix an issue when creating vSphere group via EKS-A CLI ([#9458](https://github.com/aws/eks-anywhere/pull/9458))

## [v0.21.7](https://github.com/aws/eks-anywhere/releases/tag/v0.21.7)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.26.2 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-31-eks-14`](https://distro.eks.amazonaws.com/releases/1-31/14/)
  - [`v1-30-eks-25`](https://distro.eks.amazonaws.com/releases/1-30/25/)
  - [`v1-29-eks-32`](https://distro.eks.amazonaws.com/releases/1-29/32/)
  - [`v1-28-eks-43`](https://distro.eks.amazonaws.com/releases/1-28/43/)
- Cilium: `v1.14.12-eksa.2` to `v1.14.12-eksa.3`
- cluster-api-provider-aws-snow: `v0.1.27` to `v0.1.30` 
- New base images with CVE fixes for Amazon Linux 2

### Fixed
- Update cilium 1.14 to fix issue with hostport functionality ([#4330](https://github.com/aws/eks-anywhere-build-tooling/pull/4330))
- Add namespace to external etcd ref ([#9252](https://github.com/aws/eks-anywhere/pull/9252))

## [v0.21.6](https://github.com/aws/eks-anywhere/releases/tag/v0.21.6)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.26.2 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-31-eks-13`](https://distro.eks.amazonaws.com/releases/1-31/13/)
  - [`v1-30-eks-24`](https://distro.eks.amazonaws.com/releases/1-30/24/)
  - [`v1-29-eks-31`](https://distro.eks.amazonaws.com/releases/1-29/31/)
  - [`v1-28-eks-42`](https://distro.eks.amazonaws.com/releases/1-28/42/)
- local-path-provisioner: `v0.0.30` to `v0.0.31`
- New base images with CVE fixes for Amazon Linux 2

### Fixed
- Update corefile-migration patch to support CoreDNS v1.11.4 ([#4285](https://github.com/aws/eks-anywhere-build-tooling/pull/4285))

## [v0.21.5](https://github.com/aws/eks-anywhere/releases/tag/v0.21.5)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.26.2 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-31-eks-11`](https://distro.eks.amazonaws.com/releases/1-31/11/)
  - [`v1-30-eks-22`](https://distro.eks.amazonaws.com/releases/1-30/22/)
  - [`v1-29-eks-29`](https://distro.eks.amazonaws.com/releases/1-29/29/)
  - [`v1-28-eks-40`](https://distro.eks.amazonaws.com/releases/1-28/40/)
- Cert Manager: `v1.15.3` to `v1.15.5`
- containerd: `v1.7.23` to `v1.7.25`
- kube-vip: `v0.8.7` to `v0.8.9`
- linuxkit: `v1.5.2` to `v1.5.3`
- hook: `v0.9.1` to `v0.9.2`
- New base images with CVE fixes for Amazon Linux 2

### Fixed

- Ensure Kubernetes version is always parsed as string ([#9188](https://github.com/aws/eks-anywhere/pull/9188))

## [v0.21.4](https://github.com/aws/eks-anywhere/releases/tag/v0.21.4)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.26.2 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-31-eks-10`](https://distro.eks.amazonaws.com/releases/1-31/10/)
  - [`v1-30-eks-21`](https://distro.eks.amazonaws.com/releases/1-30/21/)
  - [`v1-29-eks-28`](https://distro.eks.amazonaws.com/releases/1-29/28/)
  - [`v1-28-eks-39`](https://distro.eks.amazonaws.com/releases/1-28/39/)

## [v0.21.3](https://github.com/aws/eks-anywhere/releases/tag/v0.21.3)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.26.2 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - [`v1-31-eks-9`](https://distro.eks.amazonaws.com/releases/1-31/9/)
  - [`v1-30-eks-20`](https://distro.eks.amazonaws.com/releases/1-30/20/)
  - [`v1-29-eks-27`](https://distro.eks.amazonaws.com/releases/1-29/27/)
  - [`v1-28-eks-38`](https://distro.eks.amazonaws.com/releases/1-28/38/)
- Helm: `v3.16.3` to `v3.16.4`
- Metallb: `v0.14.8` to `v0.14.9`
- New base images with CVE fixes for Amazon Linux 2

### Fixed
- Add kube-vip and optional list of ip addresses to CCM node ip addresses ignore list for Nutanix Provider. ([#9072](https://github.com/aws/eks-anywhere/pull/9072))

## [v0.21.2](https://github.com/aws/eks-anywhere/releases/tag/v0.21.2)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.26.1 |    ✔    |     *      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Upgraded
- Bumped EKS-D:
  - [`v1-31-eks-8`](https://distro.eks.amazonaws.com/releases/1-31/8/)
  - [`v1-30-eks-19`](https://distro.eks.amazonaws.com/releases/1-30/19/)
  - [`v1-29-eks-26`](https://distro.eks.amazonaws.com/releases/1-29/26/)
  - [`v1-28-eks-37`](https://distro.eks.amazonaws.com/releases/1-28/37/)
- Kube-rbac-proxy: `v0.18.1` to `v0.18.2`
- Kube-vip: `v0.8.6` to `v0.8.7`

### Fixed
- Fix iam kubeconfig generation in workload clusters [#9048](https://github.com/aws/eks-anywhere/pull/9048)
- Update collectors for curated packages namespaces [#9044](https://github.com/aws/eks-anywhere/pull/9044)
- Fixed redhat image builds for ansible version v10.0.0 and up [#4109](https://github.com/aws/eks-anywhere-build-tooling/pull/4109)

## [v0.21.1](https://github.com/aws/eks-anywhere/releases/tag/v0.21.1)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.26.1 |    ✔    |     *      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Upgraded
- Bumped EKS-D:
  - [`v1-31-eks-7`](https://distro.eks.amazonaws.com/releases/1-31/7/)
  - [`v1-30-eks-18`](https://distro.eks.amazonaws.com/releases/1-30/18/)
  - [`v1-29-eks-25`](https://distro.eks.amazonaws.com/releases/1-29/25/)
  - [`v1-28-eks-36`](https://distro.eks.amazonaws.com/releases/1-28/36/)
- Cluster API Provider vSphere: `v1.11.2` to `v1.11.3`
- Govmomi: `v0.44.1` to `v0.46.1`
- Helm: `v3.16.2` to `v3.16.3`
- Troubleshoot: `v0.107.4` to `v0.107.5`

## [v0.21.0](https://github.com/aws/eks-anywhere/releases/tag/v0.21.0)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.26.1 |    ✔    |     *      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Added
- Support for Kubernetes v1.31
- Support for configuring tinkerbell stack load balancer interface in cluster spec ([#8805](https://github.com/aws/eks-anywhere/pull/8805))
- GPU support for Nutanix provider ([#8745](https://github.com/aws/eks-anywhere/pull/8745))
- Support for worker nodes failure domains on Nutanix ([#8837](https://github.com/aws/eks-anywhere/pull/8837))

### Upgraded
- Added EKS-D for 1-31:
  - [`v1-31-eks-6`](https://distro.eks.amazonaws.com/releases/1-31/6/)
- Cert Manager: `v1.14.7` to `v1.15.3`
- Cilium: `v1.13.20` to `v1.14.12`
- Cluster API: `v1.7.2` to `v1.8.3`
- Cluster API Provider CloudStack: `v0.4.10-rc.1` to `v0.5.0`
- Cluster API Provider Nutanix: `v1.3.5` to `v1.4.0`
- Cluster API Provider vSphere: `v1.10.4` to `v1.11.2`
- Cri-tools: `v1.30.1` to `v1.31.1`
- Flux: `v2.3.0` to `v2.4.0`
- Govmomi: `v0.37.3` to `v0.44.1`
- Kind: `v0.23.0` to `v0.24.0`
- Kube-vip: `v0.7.0` to `v0.8.0`
- Tinkerbell Stack:
  - Rufio: `v0.3.3` to `v0.4.1`
  - Hook: `v0.8.1` to `v0.9.1`
- Troubleshoot: `v0.93.2` to `v0.107.4`

### Changed
- Use HookOS embedded images in Tinkerbell Templates by default ([#8708](https://github.com/aws/eks-anywhere/pull/8708) and [#3471](https://github.com/aws/eks-anywhere-build-tooling/pull/3471))

### Removed
- Support for Kubernetes v1.26

## [v0.20.11](https://github.com/aws/eks-anywhere/releases/tag/v0.20.11)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Upgraded
- EKS Distro:
  - `v1-28-eks-38` to [`v1-28-eks-40`](https://distro.eks.amazonaws.com/releases/1-28/40/)
  - `v1-29-eks-27` to [`v1-29-eks-29`](https://distro.eks.amazonaws.com/releases/1-29/29/)
  - `v1-30-eks-20`  to [`v1-30-eks-22`](https://distro.eks.amazonaws.com/releases/1-30/22/)
- eks-anywhere-packages: `v0.4.4` to `v0.4.5`
- image-builder: `v0.1.39` to `v0.1.40`
- containerd: `v1.7.23` to `v1.7.24`

## [v0.20.10](https://github.com/aws/eks-anywhere/releases/tag/v0.20.10)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - `v1-28-eks-35` to [`v1-28-eks-38`](https://distro.eks.amazonaws.com/releases/1-28/38/)
  - `v1-29-eks-24` to [`v1-29-eks-27`](https://distro.eks.amazonaws.com/releases/1-29/27/)
  - `v1-30-eks-17`  to [`v1-30-eks-20`](https://distro.eks.amazonaws.com/releases/1-30/20/)
- cloud-provider-nutanix: `v0.3.2` to `v0.4.1`
- kube-rbac-proxy: `v0.18.1` to `v0.18.2`
- kube-vip: `v0.8.6` to `v0.8.7`

### Fixed
- Add retries for transient error `server doesn't have a Resource type errors` after `clusterctl move`. ([#9065](https://github.com/aws/eks-anywhere/pull/9065))

## [v0.20.9](https://github.com/aws/eks-anywhere/releases/tag/v0.20.9)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- cilium: `v1.13.20-eksa.1` to `v1.13.21-eksa.5`
- cloud-provider-vsphere
  - `v1.29.1` to `v1.29.2`
  - `v1.30.1` to `v1.30.2`
- EKS Distro:
  - `v1-28-eks-34` to [`v1-28-eks-35`](https://distro.eks.amazonaws.com/releases/1-28/35/)
  - `v1-29-eks-23` to [`v1-29-eks-24`](https://distro.eks.amazonaws.com/releases/1-29/24/)
  - `v1-30-eks-16`  to [`v1-30-eks-17`](https://distro.eks.amazonaws.com/releases/1-30/17/)
- cluster-api-provider-vsphere(CAPV): `v1.10.3` to `v1.10.4`
- etcdadm-bootstrap-provider:  `v1.0.14` to `v1.0.15`
- kube-vip: `v0.8.4` to `v0.8.6`

### Fixed
- Release init-lock when the owner machine fails to launch. ([#41](https://github.com/aws/etcdadm-bootstrap-provider/pull/41))

## [v0.20.8](https://github.com/aws/eks-anywhere/releases/tag/v0.20.8)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - `v1-28-eks-33` to [`v1-28-eks-34`](https://distro.eks.amazonaws.com/releases/1-28/34/)
  - `v1-29-eks-22` to [`v1-29-eks-23`](https://distro.eks.amazonaws.com/releases/1-29/23/)
  - `v1-30-eks-15`  to [`v1-30-eks-16`](https://distro.eks.amazonaws.com/releases/1-30/16/)
- image-builder: `v0.1.36` to `v0.1.39`
- cluster-api-provider-vsphere(CAPV): `v1.10.3` to `v1.10.4`
- etcdadm-controller: `v1.0.23` to `v1.0.24`
- etcdadm-bootstrap-provider:  `v1.0.13` to `v1.0.14`
- kube-vip: `v0.8.3` to `v0.8.4`
- containerd: `v1.7.22` to `v1.7.23`
- runc: `v1.1.14` to `v1.1.15`
- local-path-provisioner: `v0.0.29` to `v0.0.30`

### Fixed
- Skip hardware validation logic for InPlace upgrades. [#8779](https://github.com/aws/eks-anywhere/pull/8779)
- Status reconciliation of etcdadm cluster in etcdadm-controller when etcd-machines are unhealthy. [#63](https://github.com/aws/etcdadm-controller/pull/63)
- Skip generating AWS IAM Kubeconfig on cluster upgrade. [#8851](https://github.com/aws/eks-anywhere/pull/8851)

## [v0.20.7](https://github.com/aws/eks-anywhere/releases/tag/v0.20.7)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - `v1-27-eks-39` to [`v1-27-eks-40`](https://distro.eks.amazonaws.com/releases/1-27/40/)
  - `v1-28-eks-32` to [`v1-28-eks-33`](https://distro.eks.amazonaws.com/releases/1-28/33/)
  - `v1-29-eks-21` to [`v1-29-eks-22`](https://distro.eks.amazonaws.com/releases/1-29/22/)
  - `v1-30-eks-14`  to [`v1-30-eks-15`](https://distro.eks.amazonaws.com/releases/1-30/14/)
- cilium: `v1.13.19` to `v1.13.20`
- image-builder: `v0.1.30` to `v0.1.36`
- cluster-api-provider-vsphere(CAPV): `v1.10.2` to `v1.10.3`

### Fixed
- Fixed support for efi on rhel 9 raw builds. ([#3824](https://github.com/aws/eks-anywhere-build-tooling/pull/3824))


## [v0.20.6](https://github.com/aws/eks-anywhere/releases/tag/v0.20.6)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - `v1-27-eks-38` to [`v1-27-eks-39`](https://distro.eks.amazonaws.com/releases/1-27/39/)
  - `v1-28-eks-31` to [`v1-28-eks-32`](https://distro.eks.amazonaws.com/releases/1-28/32/)
  - `v1-29-eks-20` to [`v1-29-eks-21`](https://distro.eks.amazonaws.com/releases/1-29/21/)
  - `v1-30-eks-13`  to [`v1-30-eks-14`](https://distro.eks.amazonaws.com/releases/1-30/14/)
- cilium: `v1.13.18` to `v1.13.19`
- containerd `v1.7.21` to `v.1.7.22`
- etcdadm-controller: `v1.0.22` to `v1.0.23`
- kube-vip: `v0.8.2` to `v0.8.3`
- Kube-rbac-proxy: `v0.18.0` to `v0.18.1`

### Added
- Enable EFI boot support on RHEL9 images for bare-meal. ([#3684](https://github.com/aws/eks-anywhere-build-tooling/pull/3684))

### Fixed
- Status reconciliation of etcdadm cluster in etcdadm-controller when `etcd-machines` are unhealthy. ([#63](https://github.com/aws/etcdadm-controller/pull/63))
- Skip hardware validation logic for InPlace upgrades. ([#8779]https://github.com/aws/eks-anywhere/pull/8779))

## [v0.20.5](https://github.com/aws/eks-anywhere/releases/tag/v0.20.5)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - `v1-27-eks-37` to [`v1-27-eks-38`](https://distro.eks.amazonaws.com/releases/1-27/38/)
  - `v1-28-eks-30` to [`v1-28-eks-31`](https://distro.eks.amazonaws.com/releases/1-28/31/)
  - `v1-29-eks-19` to [`v1-29-eks-20`](https://distro.eks.amazonaws.com/releases/1-29/20/)
  - `v1-30-eks-12`  to [`v1-30-eks-13`](https://distro.eks.amazonaws.com/releases/1-30/13/)
- Tinkerbell Stack:
  - tink `v0.10.0` to `v0.10.1`
- runc `v1.1.13` to `v1.1.14`
- containerd `v1.7.20` to `v.1.7.21`
- local-path-provisioner `v0.0.28` to `v0.0.29`

### Fixed
- Rollout new nodes for OSImageURL change on spec without changing K8s version ([#8656](https://github.com/aws/eks-anywhere/pull/8656))

## [v0.20.4](https://github.com/aws/eks-anywhere/releases/tag/v0.20.4)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - `v1-27-eks-36` to [`v1-27-eks-37`](https://distro.eks.amazonaws.com/releases/1-27/37/)
  - `v1-28-eks-29` to [`v1-28-eks-30`](https://distro.eks.amazonaws.com/releases/1-28/30/)
  - `v1-29-eks-18` to [`v1-29-eks-19`](https://distro.eks.amazonaws.com/releases/1-29/19/)
  - `v1-30-eks-11`  to [`v1-30-eks-12`](https://distro.eks.amazonaws.com/releases/1-30/12/)
- EKS Anywhere Packages Controller: `v0.4.3` to `v0.4.4`
- Helm: `v3.15.3` to `v3.15.4`

### Fixed
- Fix Kubelet Configuration apply when host OS config is specified. ([#8606](https://github.com/aws/eks-anywhere/pull/8606))

## [v0.20.3](https://github.com/aws/eks-anywhere/releases/tag/v0.20.3)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     —      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

### Changed
- EKS Distro:
  - `v1-27-eks-35` to [`v1-27-eks-36`](https://distro.eks.amazonaws.com/releases/1-27/36/)
  - `v1-28-eks-28` to [`v1-28-eks-29`](https://distro.eks.amazonaws.com/releases/1-28/29/)
  - `v1-29-eks-17` to [`v1-29-eks-18`](https://distro.eks.amazonaws.com/releases/1-29/18/)
  - `v1-30-eks-10`  to [`v1-30-eks-11`](https://distro.eks.amazonaws.com/releases/1-30/11/)

### Added
- Enable Tinkerbell stack to use dhcprelay instead of using smee in hostNetwork mode. ([#8568](https://github.com/aws/eks-anywhere/pull/8568))

### Fixed
- Enable `lb_class_only` env var on kube-vip so that it only manages IP for services with `LoadBalancerClass` set to `kube-vip.io/kube-vip-class` on the service. ([#8493](https://github.com/aws/eks-anywhere/pull/8493))
- Nil pointer panic for etcdadm-controller when `apiserver-etcd-client` secret got deleted. ([#62](https://github.com/aws/etcdadm-controller/pull/62))

### Changed
- kube-vip: `v0.8.1` to `v0.8.2`
- cilium: `v1.13.16` to `v1.13.18`
- cert-manager: `v1.14.5` to `v1.14.7`
- etcdadm-controller: `v1.0.21` to `v1.0.22`
- local-path-provisioner: `v0.0.27` to `v0.0.28`

## [v0.20.2](https://github.com/aws/eks-anywhere/releases/tag/v0.20.2)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.0 |    ✔    |     —      |    —    |     —      |  —   |
| Bottlerocket 1.19.4 |    —    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Changed
- EKS Distro:
  - `v1-27-eks-34` to [`v1-27-eks-35`](https://distro.eks.amazonaws.com/releases/1-27/35/)
  - `v1-28-eks-27` to [`v1-28-eks-28`](https://distro.eks.amazonaws.com/releases/1-28/28/)
  - `v1-29-eks-16` to [`v1-29-eks-17`](https://distro.eks.amazonaws.com/releases/1-29/17/)
  - `v1-30-eks-9`  to [`v1-30-eks-10`](https://distro.eks.amazonaws.com/releases/1-30/10/)

### Fixed
- Fix panic when datacenter obj is not found ([8495](https://github.com/aws/eks-anywhere/pull/8495))
- Fix Subnet Validation Bug for Nutanix provider ([8499](https://github.com/aws/eks-anywhere/pull/8499))
- Fix machine config panic when ref object not found ([8533](https://github.com/aws/eks-anywhere/pull/8533))

## [v0.20.1](https://github.com/aws/eks-anywhere/releases/tag/v0.20.1)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.0 |    ✔    |     —      |    —    |     —      |  —   |
| Bottlerocket 1.19.4 |    —    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Changed
- EKS Distro:
  - `v1-26-eks-38` to [`v1-26-eks-39`](https://distro.eks.amazonaws.com/releases/1-26/39/)
  - `v1-27-eks-32` to [`v1-27-eks-34`](https://distro.eks.amazonaws.com/releases/1-27/34/)
  - `v1-28-eks-25` to [`v1-28-eks-27`](https://distro.eks.amazonaws.com/releases/1-28/27/)
  - `v1-29-eks-14` to [`v1-29-eks-16`](https://distro.eks.amazonaws.com/releases/1-29/16/)
  - `v1-30-eks-7`  to [`v1-30-eks-9`](https://distro.eks.amazonaws.com/releases/1-30/9/)

### Fixed
- Fix cluster status reconciliation for control plane and worker nodes ([8455](https://github.com/aws/eks-anywhere/pull/8455))

## [v0.20.0](https://github.com/aws/eks-anywhere/releases/tag/v0.20.0)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.0 |    ✔    |     —      |    —    |     —      |  —   |
| Bottlerocket 1.19.4 |    —    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     ✔      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Added
- Support for Kubernetes v1.30
- Support for configuring kube-apiserver flags in cluster spec ([#7755](https://github.com/aws/eks-anywhere/pull/7755))
- Redhat 9 support for Bare Metal ([#3032](https://github.com/aws/eks-anywhere-build-tooling/pull/3032))
- Support for configuring kubelet settings in cluster spec ([#7708](https://github.com/aws/eks-anywhere/issues/7708))
- Support for control plane failure domains on Nutanix ([#8192](https://github.com/aws/eks-anywhere/pull/8192))

### Changed
- Generate cluster config command includes OSImageURL in tinkerbell machine config objects ([#8226](https://github.com/aws/eks-anywhere/pull/8226))
- Added EKS-D for 1-30:
  - [`v1-30-eks-7`](https://distro.eks.amazonaws.com/releases/1-30/7/)
- Cilium: `v1.13.9` to `v1.13.16`
- Cluster API: `v1.6.1` to `v1.7.2`
- Cluster API Provider vSphere: `v1.8.5` to `v1.10.0`
- Cluster API Provider Nutanix: `v1.2.3` to `v1.3.5`
- Flux: `v2.2.3` to `v2.3.0`
- Kube-vip: `v0.7.0` to `v0.8.0`
- Image-builder: `v0.1.24` to `v0.1.26`
- Kind: `v0.22.0` to `v0.23.0`
- Etcdadm Controller: `v1.0.17` to `v1.0.21`
- Tinkerbell Stack:
  - Cluster API Provider Tinkerbell: `v0.4.0` to `v0.5.3`
  - Hegel: `v0.10.1` to `v0.12.0`
  - Rufio: `afd7cd82fa08dae8f9f3ffac96eb030176f3abbd` to `v0.3.3`
  - Tink: `v0.8.0` to `v0.10.0`
  - Boots/Smee: `v0.8.1` to `v0.11.0`
  - Hook: `9d54933a03f2f4c06322969b06caa18702d17f66` to `v0.8.1`
  - Charts: `v0.4.5`

**Note:** The Boots service has been renamed to Smee by the upstream tinkerbell community with this version upgrade. Any reference to Boots or Smee in our docs refer to the same service.

### Removed
- Support for Kubernetes v1.25
- Support for certain curated packages CLI commands ([#8240](https://github.com/aws/eks-anywhere/pull/8240))

### Fixed
- CLI commands for packages to honor the registry mirror setup in cluster spec ([#8026](https://github.com/aws/eks-anywhere/pull/8026))


## [v0.19.11](https://github.com/aws/eks-anywhere/releases/tag/v0.19.11)
### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.5 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Upgraded
- EKS Distro:
  - `v1-27-eks-38` to [`v1-27-eks-40`](https://distro.eks.amazonaws.com/releases/1-27/40/)
  - `v1-28-eks-31` to [`v1-28-eks-34`](https://distro.eks.amazonaws.com/releases/1-28/34/)
  - `v1-29-eks-20` to [`v1-29-eks-23`](https://distro.eks.amazonaws.com/releases/1-29/23/)
- Image-builder: `v0.1.36` to `v0.1.39` ([CVE-2024-9594](https://github.com/kubernetes/kubernetes/issues/128007))
- containerd: `v1.7.22` to `v1.7.23`
- Cilium: `v1.13.19` to `v1.13.20`
- etcdadm-controller: `v1.0.23` to `v1.0.24`
- etcdadm-bootstrap-provider:  `v1.0.13` to `v1.0.14`
- local-path-provisioner: `v0.0.29` to `v0.0.30`
- runc: `v1.1.14` to `v1.1.15`

### Fixed
- Skip hardware validation logic for InPlace upgrades. [#8779](https://github.com/aws/eks-anywhere/pull/8779)
- Status reconciliation of etcdadm cluster in etcdadm-controller when etcd-machines are unhealthy. [#63](https://github.com/aws/etcdadm-controller/pull/63)
- Skip generating AWS IAM Kubeconfig on cluster upgrade. [#8851](https://github.com/aws/eks-anywhere/pull/8851)


## [v0.19.10](https://github.com/aws/eks-anywhere/releases/tag/v0.19.10)
### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.20.0 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Upgraded
- EKS Distro:
  - `v1-27-eks-36` to [`v1-27-eks-38`](https://distro.eks.amazonaws.com/releases/1-27/38/)
  - `v1-28-eks-29` to [`v1-28-eks-31`](https://distro.eks.amazonaws.com/releases/1-28/31/)
  - `v1-29-eks-18` to [`v1-29-eks-20`](https://distro.eks.amazonaws.com/releases/1-29/20/)
- EKS Anywhere Packages: `v0.4.3` to `v0.4.4`
- Cilium: `v1.13.18` to `v1.13.19`
- containerd: `v1.7.20` to `v1.7.22`
- runc: `v1.1.13` to `v1.1.14`
- local-path-provisioner: `v0.0.28` to `v0.0.29`
- etcdadm-controller: `v1.0.22` to `v1.0.23`
- New base images with CVE fixes for Amazon Linux 2

## [v0.19.9](https://github.com/aws/eks-anywhere/releases/tag/v0.19.9)
### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.2 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Upgraded
- EKS Distro:
  - `v1-25-eks-39` to [`v1-25-eks-40`](https://distro.eks.amazonaws.com/releases/1-25/40/)
  - `v1-26-eks-35` to [`v1-26-eks-38`](https://distro.eks.amazonaws.com/releases/1-26/39/)
  - `v1-27-eks-35` to [`v1-27-eks-36`](https://distro.eks.amazonaws.com/releases/1-27/36/)
  - `v1-28-eks-28` to [`v1-28-eks-29`](https://distro.eks.amazonaws.com/releases/1-28/29/)
  - `v1-29-eks-17` to [`v1-29-eks-18`](https://distro.eks.amazonaws.com/releases/1-29/18/)

## [v0.19.8](https://github.com/aws/eks-anywhere/releases/tag/v0.19.8)
### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.2 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Upgraded
- Kube-rbac-proxy: `v0.16.0` to `v0.16.1`
- Containerd: `v1.7.13` to `v1.7.20`
- Kube VIP: `v0.7.0` to `v0.7.2`
- Helm: `v3.14.3` to `v3.14.4`
- Cluster API Provider vSphere: `v1.8.5` to `v1.8.10`
- Runc: `v1.1.12` to `v1.1.13`

- EKS Distro:
  - `v1-26-eks-38` to [`v1-26-eks-39`](https://distro.eks.amazonaws.com/releases/1-26/39/)
  - `v1-27-eks-32` to [`v1-27-eks-35`](https://distro.eks.amazonaws.com/releases/1-27/35/)
  - `v1-28-eks-25` to [`v1-28-eks-28`](https://distro.eks.amazonaws.com/releases/1-28/28/)
  - `v1-29-eks-14` to [`v1-29-eks-17`](https://distro.eks.amazonaws.com/releases/1-29/17/)

### Changed
- Added additional validation before marking controlPlane and workers ready [#8455](https://github.com/aws/eks-anywhere/pull/8455)

### Fixed
- Fix panic when datacenter obj is not found [#8494](https://github.com/aws/eks-anywhere/pull/8494)

## [v0.19.7](https://github.com/aws/eks-anywhere/releases/tag/v0.19.7)
### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.2 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Upgraded
- Cluster API Provider Nutanix: `v1.3.3` to `v1.3.5`
- Image Builder: `v0.1.24` to `v0.1.26`
- EKS Distro:
  - `v1-25-eks-39` to [`v1-25-eks-40`](https://distro.eks.amazonaws.com/releases/1-25/40/)
  - `v1-26-eks-35` to [`v1-26-eks-38`](https://distro.eks.amazonaws.com/releases/1-26/38/)
  - `v1-27-eks-29` to [`v1-27-eks-32`](https://distro.eks.amazonaws.com/releases/1-27/32/)
  - `v1-28-eks-22` to [`v1-28-eks-25`](https://distro.eks.amazonaws.com/releases/1-28/25/)
  - `v1-29-eks-11` to [`v1-29-eks-14`](https://distro.eks.amazonaws.com/releases/1-29/14/)

### Changed
- Updated cluster status reconciliation logic for worker node groups with [autoscaling](https://anywhere.eks.amazonaws.com/docs/getting-started/optional/autoscaling/) configuration [#8254](https://github.com/aws/eks-anywhere/pull/8254)
- Added logic to apply new hardware on baremetal cluster upgrades [#8288](https://github.com/aws/eks-anywhere/pull/8288)

### Fixed
- Fixed bug when installer does not create CCM secret for Nutanix workload cluster [#8191](https://github.com/aws/eks-anywhere/pull/8191)
- Fixed upgrade workflow for registry mirror certificates in EKS Anywhere packages [#7114](https://github.com/aws/eks-anywhere/issues/7114)

## [v0.19.6](https://github.com/aws/eks-anywhere/releases/tag/v0.19.6)
### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.2 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Changed
- Backporting dependency bumps to fix vulnerabilities [#8118](https://github.com/aws/eks-anywhere/pull/8118)
- Upgraded EKS-D:
  - `v1-25-eks-37` to [`v1-25-eks-39`](https://distro.eks.amazonaws.com/releases/1-25/39/)
  - `v1-26-eks-33` to [`v1-26-eks-35`](https://distro.eks.amazonaws.com/releases/1-26/35/)
  - `v1-27-eks-27` to [`v1-27-eks-29`](https://distro.eks.amazonaws.com/releases/1-27/29/)
  - `v1-28-eks-20` to [`v1-28-eks-22`](https://distro.eks.amazonaws.com/releases/1-28/22/)
  - `v1-29-eks-9` to [`v1-29-eks-11`](https://distro.eks.amazonaws.com/releases/1-29/11/)

### Fixed
- Fixed cluster directory being created with root ownership [#8120](https://github.com/aws/eks-anywhere/pull/8120)

## [v0.19.5](https://github.com/aws/eks-anywhere/releases/tag/v0.19.5)
### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.2 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Changed
- Upgraded EKS-Anywhere Packages from `v0.4.2` to [`v0.4.3`](https://github.com/aws/eks-anywhere-packages/releases/tag/v0.4.3)

### Fixed
- Fixed registry mirror with authentication for EKS Anywhere packages

## [v0.19.4](https://github.com/aws/eks-anywhere/releases/tag/v0.19.4)
### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.2 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Changed
- Support Docs site for penultime EKS-A version [#8010](https://github.com/aws/eks-anywhere/pull/8010)
- Update Ubuntu 22.04 ISO URLs to latest stable release [#3114](https://github.com/aws/eks-anywhere-build-tooling/pull/3114)
- Upgraded EKS-D:
  - `v1-25-eks-35` to [`v1-25-eks-37`](https://distro.eks.amazonaws.com/releases/1-25/37/)
  - `v1-26-eks-31` to [`v1-26-eks-33`](https://distro.eks.amazonaws.com/releases/1-26/33/)
  - `v1-27-eks-25` to [`v1-27-eks-27`](https://distro.eks.amazonaws.com/releases/1-27/27/)
  - `v1-28-eks-18` to [`v1-28-eks-20`](https://distro.eks.amazonaws.com/releases/1-28/20/)
  - `v1-29-eks-7` to [`v1-29-eks-9`](https://distro.eks.amazonaws.com/releases/1-29/9/)

### Fixed
- Added processor for Tinkerbell Template Config [#7816](https://github.com/aws/eks-anywhere/issues/7816)
- Added nil check for eksa-version when setting etcd url [#8018](https://github.com/aws/eks-anywhere/pull/8018)
- Fixed registry mirror secret credentials set to empty [#7933](https://github.com/aws/eks-anywhere/pull/7933)

## [v0.19.3](https://github.com/aws/eks-anywhere/releases/tag/v0.19.3)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.2 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Changed
- Updated helm to v3.14.3 [#3050](https://github.com/aws/eks-anywhere-build-tooling/pull/3050)

### Fixed
- Bumped golang.org/x/net that has a fix for [vulnerability GO-2024-2687](https://pkg.go.dev/vuln/GO-2024-2687)
- Fixed proxy configurations for airgapped environments [#7913](https://github.com/aws/eks-anywhere/pull/7913)

## [v0.19.2](https://github.com/aws/eks-anywhere/releases/tag/v0.19.2)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.2 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Changed
- Update CAPC to 0.4.10-rc1 [#3105](https://github.com/aws/eks-anywhere-build-tooling/pull/3015)
- Upgraded EKS-D:
  - `v1-25-eks-34` to [`v1-25-eks-35`](https://distro.eks.amazonaws.com/releases/1-25/35/)
  - `v1-26-eks-30` to [`v1-26-eks-31`](https://distro.eks.amazonaws.com/releases/1-26/31/)
  - `v1-27-eks-24` to [`v1-27-eks-25`](https://distro.eks.amazonaws.com/releases/1-27/25/)
  - `v1-28-eks-17` to [`v1-28-eks-18`](https://distro.eks.amazonaws.com/releases/1-28/18/)
  - `v1-29-eks-6` to [`v1-29-eks-7`](https://distro.eks.amazonaws.com/releases/1-29/7/)

### Fixed
- Fixing tinkerbell action image URIs while using registry mirror with proxy cache.

## [v0.19.1](https://github.com/aws/eks-anywhere/releases/tag/v0.19.1)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.2 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Changed
- Upgraded EKS-D:
  - `v1-25-eks-32` to [`v1-25-eks-34`](https://distro.eks.amazonaws.com/releases/1-25/34/)
  - `v1-26-eks-28` to [`v1-26-eks-30`](https://distro.eks.amazonaws.com/releases/1-26/30/)
  - `v1-27-eks-22` to [`v1-27-eks-24`](https://distro.eks.amazonaws.com/releases/1-27/24/)
  - `v1-28-eks-15` to [`v1-28-eks-17`](https://distro.eks.amazonaws.com/releases/1-28/17/)
  - `v1-29-eks-4` to [`v1-29-eks-6`](https://distro.eks.amazonaws.com/releases/1-29/6/)

### Added
- Preflight check for upgrade management components such that it ensures management components is at most 1 EKS Anywhere minor version greater than the EKS Anywhere version of cluster components [#7800](https://github.com/aws/eks-anywhere/pull/7800).

### Fixed
- EKS Anywhere package [bundles](https://gallery.ecr.aws/eks-anywhere/eks-anywhere-packages-bundles) ending with 152, 153, 154, 157 have image tag issues which have been resolved in bundle 158. Example for kubernetes version v1.29 we have `public.ecr.aws/eks-anywhere/eks-anywhere-packages-bundles:v1-29-158`
- Fixed InPlace custom resources from being created again after a successful node upgrade due to delay in objects in client cache [#7779](https://github.com/aws/eks-anywhere/pull/7779).
- Fixed [#7623](https://github.com/aws/eks-anywhere/issues/7623) by encoding the basic auth credentials to base64 when using them in templates [#7829](https://github.com/aws/eks-anywhere/pull/7829).
- Added a [fix](https://github.com/aws/eks-anywhere/pull/7787) for error that may occur during upgrading management components where if the cluster object is modified by another process before applying, it throws the conflict error prompting a retry.

## [v0.19.0](https://github.com/aws/eks-anywhere/releases/tag/v0.19.0)

### Supported OS version details
|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.0 |    ✔    |     \*      |    —    |     —      |  —   |
|      RHEL 8.x       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     ✔      |  —   |

\* [EKS Anywhere issue regarding deprecation of Bottlerocket bare metal variants](https://github.com/aws/eks-anywhere/issues/7754)

### Added
- Support for Kubernetes v1.29
- Support for in-place EKS Anywhere and Kubernetes version upgrades on Bare Metal clusters
- Support for horizontally scaling `etcd` count in clusters with external `etcd` deployments ([#7127](https://github.com/aws/eks-anywhere/pull/7127))
- External `etcd` support for Nutanix ([#7550](https://github.com/aws/eks-anywhere/pull/7550))
- Etcd encryption for Nutanix ([#7565](https://github.com/aws/eks-anywhere/pull/7565))
- Nutanix Cloud Controller Manager integration ([#7534](https://github.com/aws/eks-anywhere/pull/7534))
- Enable image signing for all images used in cluster operations
- RedHat 9 support for CloudStack ([#2842](https://github.com/aws/eks-anywhere-build-tooling/pull/2842))
- New `upgrade management-components` command which upgrades management components independently of cluster components ([#7238](https://github.com/aws/eks-anywhere/pull/7238))
- New `upgrade plan management-components` command which provides new release versions for the next management components upgrade ([#7447](https://github.com/aws/eks-anywhere/pull/7447))
- Make `maxUnhealthy` count configurable for control plane and worker machines ([#7281](https://github.com/aws/eks-anywhere/pull/7281))

### Changed
- Unification of controller and CLI workflows for cluster lifecycle operations such as create, upgrade, and delete
- Perform CAPI Backup on workload cluster during upgrade([#7364](https://github.com/aws/eks-anywhere/pull/7364))
- Extend `maxSurge` and `maxUnavailable` configuration support to all providers
- Upgraded Cilium to v1.13.19
- Upgraded EKS-D:
  - `v1-25-eks-30` to [`v1-25-eks-32`](https://distro.eks.amazonaws.com/releases/1-25/32/)
  - `v1-26-eks-26` to [`v1-26-eks-28`](https://distro.eks.amazonaws.com/releases/1-26/28/)
  - `v1-27-eks-20` to [`v1-27-eks-22`](https://distro.eks.amazonaws.com/releases/1-27/22/)
  - `v1-28-eks-13` to [`v1-28-eks-15`](https://distro.eks.amazonaws.com/releases/1-28/15/)
  - [`v1-29-eks-4`](https://distro.eks.amazonaws.com/releases/1-29/4/)
- Cluster API Provider AWS Snow: `v0.1.26` to `v0.1.27`
- Cluster API: `v1.5.2` to `v1.6.1`
- Cluster API Provider vSphere: `v1.7.4` to `v1.8.5`
- Cluster API Provider Nutanix: `v1.2.3` to `v1.3.1`
- Flux: `v2.0.0` to `v2.2.3`
- Kube-vip: `v0.6.0` to `v0.7.0`
- Image-builder: `v0.1.19` to `v0.1.24`
- Kind: `v0.20.0` to `v0.22.0`

### Removed
- Support for Kubernetes v1.24
- Support for bare metal Bottlerocket clusters running Kubernetes versions v1.29 and above (https://github.com/aws/eks-anywhere/issues/7754)
- Support for `MachineHealthCheck`-related CLI flags

### Fixed
- Validate OCI namespaces for registry mirror on Bottlerocket ([#7257](https://github.com/aws/eks-anywhere/pull/7257))
- Make Cilium reconciler use provider namespace when generating network policy ([#7705](https://github.com/aws/eks-anywhere/pull/7705))

## [v0.18.7](https://github.com/aws/eks-anywhere/releases/tag/v0.18.7)

### Tool Upgrade
- EKS Anywhere v0.18.7 Admin AMI with CVE fixes for Amazon Linux 2

### Supported Operating Systems

|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow |
|:-------------------:|:-------:|:----------:|:-------:|:----------:|:----:|
|    Ubuntu 20.04     |    ✔    |     ✔      |    ✔    |     —      |  ✔   |
|    Ubuntu 22.04     |    ✔    |     ✔      |    ✔    |     —      |  —   |
| Bottlerocket 1.19.0 |    ✔    |     ✔      |    —    |     —      |  —   |
|      RHEL 8.7       |    ✔    |     ✔      |    ✔    |     ✔      |  —   |
|      RHEL 9.x       |    —    |     —      |    ✔    |     —      |  —   |

## [v0.18.6](https://github.com/aws/eks-anywhere/releases/tag/v0.18.6)

### **Tool Upgrade**
- EKS Anywhere v0.18.6 Admin AMI with CVE fixes for `runc`
- New base images with CVE fixes for Amazon Linux 2
- Bottlerocket `v1.15.1` to `1.19.0`
- runc `v1.1.10` to `v1.1.12` ([CVE-2024-21626](https://nvd.nist.gov/vuln/detail/CVE-2024-21626))
- containerd `v1.7.11` to `v.1.7.12`

### Supported Operating Systems

|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow  |
| :----------:        | :-----: | :--------: | :-----: | :--------: | :---: |
| Ubuntu 20.04        | ✔       | ✔          | ✔       | —          | ✔     |
| Ubuntu 22.04        | ✔       | ✔          | ✔       | —          | —     |
| Bottlerocket 1.19.0 | ✔       | ✔          | —       | —          | —     |
| RHEL 8.x            | ✔       | ✔          | ✔       | ✔          | —     |
| RHEL 9.x            | —       | —          | ✔       | —          | —     |

## [v0.18.5](https://github.com/aws/eks-anywhere/releases/tag/v0.18.5)

### Tool Upgrade
* New EKS Anywhere Admin AMI with CVE fixes for Amazon Linux 2
* New base images with CVE fixes for Amazon Linux 2

### Supported Operating Systems

|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow  |
| :----------:        | :-----: | :--------: | :-----: | :--------: | :---: |
| Ubuntu 20.04        | ✔       | ✔          | ✔       | —          | ✔     |
| Ubuntu 22.04        | ✔       | ✔          | ✔       | —          | —     |
| Bottlerocket 1.15.1 | ✔       | ✔          | —       | —          | —     |
| RHEL 8.7            | ✔       | ✔          | ✔       | ✔          | —     |
| RHEL 9.x            | —       | —          | ✔       | —          | —     |

## [v0.18.4](https://github.com/aws/eks-anywhere/releases/tag/v0.18.4)

### Feature
* Nutanix: Enable api-server audit logging for Nutanix ([#2664](https://github.com/aws/eks-anywhere/pull/7190))

### Bug
* CNI reconciler now properly pulls images from registry mirror instead of public ECR in airgapped environments: [#7170](https://github.com/aws/eks-anywhere/pull/7170)

### Supported Operating Systems

|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow  |
| :----------:        | :-----: | :--------: | :-----: | :--------: | :---: |
| Ubuntu 20.04        | ✔       | ✔          | ✔       | —          | ✔     |
| Ubuntu 22.04        | ✔       | ✔          | ✔       | —          | —     |
| Bottlerocket 1.15.1 | ✔       | ✔          | —       | —          | —     |
| RHEL 8.7            | ✔       | ✔          | ✔       | ✔          | —     |
| RHEL 9.x            | —       | —          | ✔       | —          | —     |

## [v0.18.3](https://github.com/aws/eks-anywhere/releases/tag/v0.18.3)

### Fixed
* Etcdadm: Renew client certificates when nodes rollover ([etcdadm/#56](https://github.com/aws/etcdadm-controller/pull/56))
* Include DefaultCNIConfigured condition in Cluster Ready status except when Skip Upgrades is enabled ([#7132](https://github.com/aws/eks-anywhere/pull/7132))

### Tool Upgrade
* EKS Distro (Kubernetes):
    * `v1.25.15` to `v1.25.16`
    * `v1.26.10` to `v1.26.11`
    * `v1.27.7` to `v1.27.8`
    * `v1.28.3` to `v1.28.4`
* Etcdadm Controller: `v1.0.15` to `v1.0.16`

### Supported Operating Systems

|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow  |
| :----------:        | :-----: | :--------: | :-----: | :--------: | :---: |
| Ubuntu 20.04        | ✔       | ✔          | ✔       | —          | ✔     |
| Ubuntu 22.04        | ✔       | ✔          | ✔       | —          | —     |
| Bottlerocket 1.15.1 | ✔       | ✔          | —       | —          | —     |
| RHEL 8.7            | ✔       | ✔          | ✔       | ✔          | —     |
| RHEL 9.x            | —       | —          | ✔       | —          | —     |

## [v0.18.2](https://github.com/aws/eks-anywhere/releases/tag/v0.18.2)

### Fixed
* Image Builder: Correctly parse `no_proxy` inputs when both Red Hat Satellite and Proxy is used in image-builder. ([#2664](https://github.com/aws/eks-anywhere-build-tooling/pull/2664))
* vSphere: Fix template tag validation by specifying the full template path ([#6437](https://github.com/aws/eks-anywhere/pull/6437))
* Bare Metal: Skip `kube-vip` deployment when `TinkerbellDatacenterConfig.skipLoadBalancerDeployment` is set to true. ([#6990](https://github.com/aws/eks-anywhere/pull/6990))

### Other
* Security: Patch incorrect conversion between uint64 and int64 ([#7048](https://github.com/aws/eks-anywhere/pull/7048))
* Security: Fix incorrect regex for matching curated package registry URL ([#7049](https://github.com/aws/eks-anywhere/pull/7049))
* Security: Patch malicious tarballs directory traversal vulnerability ([#7057](https://github.com/aws/eks-anywhere/pull/7057))

### Supported Operating Systems

|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow  |
| :----------:        | :-----: | :--------: | :-----: | :--------: | :---: |
| Ubuntu 20.04        | ✔       | ✔          | ✔       | —          | ✔     |
| Ubuntu 22.04        | ✔       | ✔          | ✔       | —          | —     |
| Bottlerocket 1.15.1 | ✔       | ✔          | —       | —          | —     |
| RHEL 8.7            | ✔       | ✔          | ✔       | ✔          | —     |
| RHEL 9.x            | —       | —          | ✔       | —          | —     |


## [v0.18.1](https://github.com/aws/eks-anywhere/releases/tag/v0.18.1)

### Tool Upgrade
* EKS Distro (Kubernetes):
	* `v1.25.14` to `v1.25.15`
	* `v1.26.9` to `v1.26.10`
	* `v1.27.6` to `v1.27.7`
	* `v1.28.2` to `v1.28.3`
* Etcdadm Bootstrap Provider: `v1.0.9` to `v1.0.10`
* Etcdadm Controller: `v1.0.14` to `v1.0.15`
* Cluster API Provider CloudStack: `v0.4.9-rc7` to `v0.4.9-rc8`
* EKS Anywhere Packages Controller : `v0.3.12` to `v0.3.13`

### Bug
* Bare Metal: Ensure the Tinkerbell stack continues to run on management clusters when worker nodes are scaled to 0 ([#2624](https://github.com/aws/eks-anywhere-build-tooling/pull/2624))

### Supported Operating Systems

|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow  |
| :----------:        | :-----: | :--------: | :-----: | :--------: | :---: |
| Ubuntu 20.04        | ✔       | ✔          | ✔       | —          | ✔     |
| Ubuntu 22.04        | ✔       | ✔          | ✔       | —          | —     |
| Bottlerocket 1.15.1 | ✔       | ✔          | —       | —          | —     |
| RHEL 8.7            | ✔       | ✔          | ✔       | ✔          | —     |
| RHEL 9.x            | —       | —          | ✔       | —          | —     |

## [v0.18.0](https://github.com/aws/eks-anywhere/releases/tag/v0.18.0)

### Supported OS version details
|              | vSphere | Bare Metal |  Nutanix | CloudStack | Snow  |
|    :---:     |  :---:  |   :---:   |   :---:  |    :---:   | :---: |
| Ubuntu       | 20.04	 | 20.04     |	20.04             | Not supported	     | 20.04 |
|              | 22.04   | 22.04     |  22.04             | Not supported      | Not supported   |
| Bottlerocket | 1.15.1  | 1.15.1    |  Not supported     | Not supported	     | Not supported   |
| RHEL         | 8.7	   | 8.7	     |  9.x, 8.7          | 8.7	               | Not supported   |


### Added
- Etcd encryption for CloudStack and vSphere: [#6557](https://github.com/aws/eks-anywhere/pull/6557)
- Generate TinkerbellTemplateConfig command: [#3588](https://github.com/aws/eks-anywhere/issues/3588)
- Support for modular Kubernetes version upgrades with bare metal: [#6735](https://github.com/aws/eks-anywhere/pull/6735)
  - OSImageURL added to Tinkerbell Machine Config
- Bare metal out-of-band webhook: [#5738](https://github.com/aws/eks-anywhere/issues/5738)
- Support for Kubernetes v1.28
- Support for air gapped image building: [#6457](https://github.com/aws/eks-anywhere/issues/6457)
- Support for RHEL 8 and RHEL 9 for Nutanix provider: [#6822](https://github.com/aws/eks-anywhere/pull/6822)
- Support proxy configuration on Redhat image building [#2466](https://github.com/aws/eks-anywhere-build-tooling/issues/2466)
- Support Redhat Satellite in image building [#2467](https://github.com/aws/eks-anywhere-build-tooling/issues/2467)


### Changed
- KinD-less upgrades: [#6622](https://github.com/aws/eks-anywhere/pull/6622)
  - Management cluster upgrades don't require a local bootstrap cluster anymore.
  - The control plane of management clusters can be upgraded through the API. Previously only changes to the worker nodes were allowed.
- Increased control over upgrades by separating external etcd reconciliation from control plane nodes: [#6496](https://github.com/aws/eks-anywhere/pull/6496)
- Upgraded Cilium to 1.12.15
- Upgraded EKS-D:
  - `v1-24-eks-26` to [`v1-24-eks-27`](https://distro.eks.amazonaws.com/releases/1-24/27/)
  - `v1-25-eks-22` to [`v1-25-eks-23`](https://distro.eks.amazonaws.com/releases/1-25/23/)
  - `v1-26-eks-18` to [`v1-26-eks-19`](https://distro.eks.amazonaws.com/releases/1-26/19/)
  - `v1-27-eks-12` to [`v1-27-eks-13`](https://distro.eks.amazonaws.com/releases/1-27/13/)
  - [`v1-28-eks-26`](https://distro.eks.amazonaws.com/releases/1-28/6/)
- Cluster API Provider CloudStack: `v0.4.9-rc6` to `v0.4.9-rc7`
- Cluster API Provider AWS Snow: `v0.1.26` to `v0.1.27`
- Upgraded CAPI to `v1.5.2`

### Removed
- Support for Kubernetes v1.23

### Fixed
- Fail on `eksctl anywhere upgrade cluster plan -f`: [#6716](https://github.com/aws/eks-anywhere/issues/6716)
- Error out when management kubeconfig is not present for workload cluster operations: [6501](https://github.com/aws/eks-anywhere/pull/6501)
- Empty vSphereMachineConfig users fails CLI upgrade: [5420](https://github.com/aws/eks-anywhere/issues/5420)
- CLI stalls on upgrade with Flux Gitops: [6453](https://github.com/aws/eks-anywhere/issues/6453)

## [v0.17.6](https://github.com/aws/eks-anywhere/releases/tag/v0.17.6)

### Bug
* CNI reconciler now properly pulls images from registry mirror instead of public ECR in airgapped environments: [#7170](https://github.com/aws/eks-anywhere/pull/7170)
* Waiting for control plane to be fully upgraded: [#6764](https://github.com/aws/eks-anywhere/pull/6764)

### Other
* Check for k8s version in the Cloudstack template name: [#7130](https://github.com/aws/eks-anywhere/pull/7130)

### Supported Operating Systems

|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow  |
| :----------:        | :-----: | :--------: | :-----: | :--------: | :---: |
| Ubuntu 20.04        | ✔       | ✔          | ✔       | —          | ✔     |
| Ubuntu 22.04        | ✔       | ✔          | ✔       | —          | —     |
| Bottlerocket 1.14.3 | ✔       | ✔          | —       | —          | —     |
| RHEL 8.7            | ✔       | ✔          | _       | ✔          | —     |

## [v0.17.5](https://github.com/aws/eks-anywhere/releases/tag/v0.17.5)

### Tool Upgrade
* Cluster API Provider CloudStack: `v0.4.9-rc7` to `v0.4.9-rc8`

### Supported Operating Systems

|                     | vSphere | Bare Metal | Nutanix | CloudStack | Snow  |
| :----------:        | :-----: | :--------: | :-----: | :--------: | :---: |
| Ubuntu 20.04        | ✔       | ✔          | ✔       | —          | ✔     |
| Ubuntu 22.04        | ✔       | ✔          | ✔       | —          | —     |
| Bottlerocket 1.14.3 | ✔       | ✔          | —       | —          | —     |
| RHEL 8.7            | ✔       | ✔          | _       | ✔          | —     |

## [v0.17.4](https://github.com/aws/eks-anywhere/releases/tag/v0.17.4)

### Supported OS version details
|              | vSphere | Bare Metal |  Nutanix | CloudStack | Snow  |
|    :---:     |  :---:  |   :---:   |   :---:  |    :---:   | :---: |
| Ubuntu       | 20.04	 | 20.04     |	20.04             | Not supported	     | 20.04 |
|              | 22.04   | 22.04     |  22.04             | Not supported      | Not supported   |
| Bottlerocket | 1.14.3  | 1.14.3    |  Not supported     | Not supported	     | Not supported   |
| RHEL         | 8.7	   | 8.7	     |  Not supported     | 8.7	               | Not supported   |


### Added
-  Enabled audit logging for `kube-apiserver` on baremetal provider ([#6779](https://github.com/aws/eks-anywhere/pull/6779)).

## [v0.17.3](https://github.com/aws/eks-anywhere/releases/tag/v0.17.3)

### Supported OS version details
|              | vSphere | Bare Metal |  Nutanix | CloudStack | Snow  |
|    :---:     |  :---:  |   :---:   |   :---:  |    :---:   | :---: |
| Ubuntu       | 20.04	 | 20.04     |	20.04             | Not supported	     | 20.04 |
|              | 22.04   | 22.04     |  22.04             | Not supported      | Not supported   |
| Bottlerocket | 1.14.3  | 1.14.3    |  Not supported     | Not supported	     | Not supported   |
| RHEL         | 8.7	   | 8.7	     |  Not supported     | 8.7	               | Not supported   |


### Fixed
- Fixed cli upgrade mgmt kubeconfig flag ([#6666](https://github.com/aws/eks-anywhere/pull/6666))
- Ignore node taints when scheduling Cilium preflight daemonset ([#6697](https://github.com/aws/eks-anywhere/pull/6697))
- Baremetal: Prevent bare metal machine config references from changing to existing machine configs ([#6674](https://github.com/aws/eks-anywhere/pull/6674))

## [v0.17.2](https://github.com/aws/eks-anywhere/releases/tag/v0.17.2)

### Supported OS version details
|              | vSphere | Bare Metal |  Nutanix | CloudStack | Snow  |
|    :---:     |  :---:  |   :---:   |   :---:  |    :---:   | :---: |
| Ubuntu       | 20.04	 | 20.04     |	20.04             | Not supported	     | 20.04 |
|              | 22.04   | 22.04     |  22.04             | Not supported      | Not supported   |
| Bottlerocket | 1.14.0  | 1.14.0    |  Not supported     | Not supported	     | Not supported   |
| RHEL         | 8.7	   | 8.7	     |  Not supported     | 8.7	               | Not supported   |


### Fixed
- Bare Metal: Ensure new worker node groups can reference new machine configs ([#6615](https://github.com/aws/eks-anywhere/issues/6615))
- Bare Metal: Fix `writefile` action to ensure Bottlerocket configs write content or error ([#2441](https://github.com/aws/eks-anywhere-build-tooling/pull/2441))

### Added
- Added support for configuring healthchecks on EtcdadmClusters using `etcdcluster.cluster.x-k8s.io/healthcheck-retries` annotation ([aws/etcdadm-controller#44](https://github.com/aws/etcdadm-controller/pull/44))
- Add check for making sure quorum is maintained before deleting etcd machines ([aws/etcdadm-controller#46](https://github.com/aws/etcdadm-controller/pull/46))

### Changed
- Only delete one etcd machine at a time when multiple are failing healthchecks ([aws/etcdadm-controller#46](https://github.com/aws/etcdadm-controller/pull/46))

## [v0.17.1](https://github.com/aws/eks-anywhere/releases/tag/v0.17.1)

### Supported OS version details
|              | vSphere | Bare Metal |  Nutanix | CloudStack | Snow  |
|    :---:     |  :---:  |   :---:   |   :---:  |    :---:   | :---: |
| Ubuntu       | 20.04	 | 20.04     |	20.04             | Not supported	     | 20.04 |
|              | 22.04   | 22.04     |  22.04             | Not supported      | Not supported   |
| Bottlerocket | 1.14.0  | 1.14.0    |  Not supported     | Not supported	     | Not supported   |
| RHEL         | 8.7	   | 8.7	     |  Not supported     | 8.7	               | Not supported   |


### Fixed
- Fix worker node groups being rolled when labels adjusted [#6330](https://github.com/aws/eks-anywhere/issues/6330)
- Fix worker node groups being rolled out when taints are changed [#6482](https://github.com/aws/eks-anywhere/issues/6481)
- Fix vSphere template tags validation to run on the control plane and etcd `VSpherMachinesConfig` [#6591](https://github.com/aws/eks-anywhere/pull/6591)
- Fix Bare Metal upgrade with custom pod CIDR [#6442](https://github.com/aws/eks-anywhere/issues/6442)

### Added
- Add validation for missing management cluster kubeconfig during workload cluster operations [#6501](https://github.com/aws/eks-anywhere/pull/6501)

## [v0.17.0](https://github.com/aws/eks-anywhere/releases/tag/v0.17.0)

### Supported OS version details
|              | vSphere | Bare Metal |  Nutanix | CloudStack | Snow  |
|    :---:     |  :---:  |   :---:   |   :---:  |    :---:   | :---: |
| Ubuntu       | 20.04	 | 20.04     |	20.04             | Not supported	     | 20.04 |
|              | 22.04   | 22.04     |  22.04             | Not supported      | Not supported   |
| Bottlerocket | 1.14.0  | 1.14.0    |  Not supported     | Not supported	     | Not supported   |
| RHEL         | 8.7	   | 8.7	     |  Not supported     | 8.7	               | Not supported   |

**Note:** We have updated the image-builder docs to include the latest enhancements. Please refer to the [image-builder docs](https://anywhere.eks.amazonaws.com/docs/osmgmt/artifacts/) for more details.

### Added
- Add support for AWS CodeCommit repositories in FluxConfig with git configuration [#4290](https://github.com/aws/eks-anywhere/issues/4290)
- Add new information to the EKS Anywhere Cluster status [#5628](https://github.com/aws/eks-anywhere/issues/5628):
  - Add the `ControlPlaneInitialized`, `ControlPlaneReady`, `DefaultCNIConfigured`, `WorkersReady`, and `Ready` conditions.
  - Add the `observedGeneration` field.
  - Add the `failureReason` field.
- Add support for different machine templates for control plane, etcd, and worker node in vSphere provider [#4255](https://github.com/aws/eks-anywhere/issues/4255)
- Add support for different machine templates for control plane, etcd, and worker node in Cloudstack provider [#6291](https://github.com/aws/eks-anywhere/pull/6291)
- Add support for Kubernetes version 1.25, 1.26, and 1.27 to CloudStack provider [#6167](https://github.com/aws/eks-anywhere/pull/6167)
- Add bootstrap cluster backup in the event of cluster upgrade error [#6086](https://github.com/aws/eks-anywhere/pull/6086)
- Add support for organizing virtual machines into categories with the Nutanix provider [#6014](https://github.com/aws/eks-anywhere/pull/6014)
- Add support for configuring `egressMasqueradeInterfaces` option in Cilium CNI via EKS Anywhere cluster spec [#6018](https://github.com/aws/eks-anywhere/pull/6018)
- Add support for a flag for create and upgrade cluster to skip the validation `--skip-validations=vsphere-user-privilege`
- Add support for upgrading control plane nodes separately from worker nodes for vSphere, Nutanix, Snow, and Cloudstack providers [#6180](https://github.com/aws/eks-anywhere/pull/6180)
- Add preflight validation to prevent skip eks-a minor version upgrades [#5688](https://github.com/aws/eks-anywhere/issues/5688)
- Add preflight check to block using kindnetd CNI in all providers except Docker [#6097]https://github.com/aws/eks-anywhere/issues/6097
- Added feature to configure machine health checks for API managed clusters and a new way to configure health check timeouts via the EKKSA spec. [#6176]https://github.com/aws/eks-anywhere/pull/6176

### Upgraded
- Cluster API Provider vSphere: `v1.6.1` to `v1.7.0`
- Cluster API Provider Cloudstack: `v0.4.9-rc5` to `v0.4.9-rc6`
- Cluster API Provider Nutanix: `v1.2.1` to `v1.2.3`

### Cilium Upgrades
- Cilium: `v1.11.15` to `v1.12.11`
  - [Changelog](https://github.com/cilium/cilium/releases/tag/v1.12.11)


  **Note:** If you are using the vSphere provider with the Redhat OS family, there is a known issue with VMWare and the new Cilium version that only affects our Redhat variants. To prevent this from affecting your upgrade from EKS Anywhere v0.16 to v0.17, we are adding a temporary daemonset to disable UDP offloading on the nodes before upgrading Cilium. After your cluster is upgraded, the daemonset will be deleted. This note is strictly informational as this change requires no additional effort from the user.

### Changed
- Change the default node startup timeout from 10m to 20m in Bare Metal provider [#5942](https://github.com/aws/eks-anywhere/issues/5942)
- EKS Anywhere now fails on pre-flights if a user does not have required permissions. [#5865](https://github.com/aws/eks-anywhere/issues/5865)
- `eksaVersion` field in the cluster spec is added for better representing CLI version and dependencies in EKS-A cluster [#5847](https://github.com/aws/eks-anywhere/issues/5847)
- vSphere datacenter insecure and thumbprint is now mutable for upgrades when using full lifecycle API [6143]https://github.com/aws/eks-anywhere/issues/6143

### Fixed
- Fix cluster creation failure when the `<Provider>DatacenterConfig` is missing apiVersion field [#6096](https://github.com/aws/eks-anywhere/issues/6096)
- Allow registry mirror configurations to be mutable for Bottlerocket OS [#2336](https://github.com/aws/eks-anywhere-build-tooling/pull/2336)
- Patch an issue where mutable fields in the EKS Anywhere CloudStack API failed to trigger upgrades [#5910](https://github.com/aws/eks-anywhere/issues/5910)
- image builder: Fix runtime issue with git in image-builder v0.16.2 binary [#2360](https://github.com/aws/eks-anywhere-build-tooling/pull/2360)
- Bare Metal: Fix issue where metadata requests that return non-200 responses were incorrectly treated as OK [#2256](https://github.com/aws/eks-anywhere-build-tooling/pull/2256)

### Known Issues:
- Upgrading Docker clusters from previous versions of EKS Anywhere may not work on Linux hosts due to an issue in the Cilium 1.11 to 1.12 upgrade.  Docker clusters is meant solely for testing and not recommended or support for production use cases.  There is currently no fixed planned.
- If you are installing EKS Anywhere Packages, Kubernetes versions 1.23-1.25 are incompatible with Kubernetes versions 1.26-1.27 due to an API difference. This means that you may not have worker nodes on Kubernetes version <= 1.25 when the control plane nodes are on Kubernetes version >= 1.26. Therefore, if you are upgrading your control plane nodes to 1.26, you must upgrade all nodes to 1.26 to avoid failures.
- There is a known [bug](https://github.com/cilium/cilium/issues/18706) with systemd >= 249 and all versions of Cilium. This is currently known to only affect Ubuntu 22.04. This will be fixed in future versions of EKS Anywhere. To work around this issue, run one of the follow options on all nodes.

Option A

```bash
# Does not persist across reboots.
sudo ip rule add from all fwmark 0x200/0xf00 lookup 2004 pref 9
sudo ip rule add from all fwmark 0xa00/0xf00 lookup 2005 pref 10
sudo ip rule add from all lookup local pref 100
```

Option B

```bash
# Does persist across reboots.
# Add these values /etc/systemd/networkd.conf
[Network]
ManageForeignRoutes=no
ManageForeignRoutingPolicyRules=no
```

### Deprecated
- The bundlesRef field in the cluster spec is now deprecated in favor of the new `eksaVersion` field. This field will be deprecated in three versions.

### Removed
- Installing vSphere CSI Driver as part of vSphere cluster creation. For more information on how to self-install the driver refer to the documentation [here](https://anywhere.eks.amazonaws.com/docs/clustermgmt/storage/vsphere-storage.md)

### ⚠️ Breaking changes
- CLI: `--force-cleanup` has been removed from `create cluster`, `upgrade cluster` and `delete cluster` commands. For more information on how to troubleshoot issues with the bootstrap cluster refer to the troubleshooting guide ([1](https://anywhere.eks.amazonaws.com/docs/troubleshooting/troubleshooting/#cluster-upgrade-fails-with-management-components-on-bootstrap-cluster) and [2](https://anywhere.eks.amazonaws.com/docs/troubleshooting/troubleshooting/#bootstrap-cluster-fails-to-come-up-nodes-already-exist-for-a-cluster-with-the-name)). [#6384](https://github.com/aws/eks-anywhere/pull/6384)

## [v0.16.5](https://github.com/aws/eks-anywhere/releases/tag/v0.16.5)

### Changed

- Bump up the worker count for etcdadm-controller from 1 to 10 [#34](https://github.com/aws/etcdadm-controller/pull/34)
- Add 2X replicas hard limit for rolling out new etcd machines [#37](https://github.com/aws/etcdadm-controller/pull/37)

### Fixed

- Fix code panic in healthcheck loop in etcdadm-controller [#41](https://github.com/aws/etcdadm-controller/pull/41)
- Fix deleting out of date machines in etcdadm-controller [#40](https://github.com/aws/etcdadm-controller/pull/40)

## [v0.16.4](https://github.com/aws/eks-anywhere/releases/tag/v0.16.4)

### Fixed

- Fix support for having management cluster and workload cluster in different namespaces [#6414](https://github.com/aws/eks-anywhere/pull/6414)

## [v0.16.3](https://github.com/aws/eks-anywhere/releases/tag/v0.16.3)

### Changed

- During management cluster upgrade, if the backup of CAPI objects of all workload clusters attached to the management cluster fails before upgrade starts, EKS Anywhere will only backup the management cluster [#6360](https://github.com/aws/eks-anywhere/pull/6360)
- Update kubectl wait retry policy to retry on TLS handshake errors [#6373](https://github.com/aws/eks-anywhere/pull/6373)

### Removed

- Removed the validation for checking management cluster bundle compatibility on create/upgrade workload cluster [#6365](https://github.com/aws/eks-anywhere/pull/6365)

## [v0.16.2](https://github.com/aws/eks-anywhere/releases/tag/v0.16.2)

### Fixes

- CLI: Ensure importing packages and bundles honors the insecure flag [#6056](https://github.com/aws/eks-anywhere/pull/6056)
- vSphere: Fix credential configuration when using the full lifecycle controller [#6058](https://github.com/aws/eks-anywhere/pull/6058)
- Bare Metal: Fix handling of Hardware validation errors in Tinkerbell full lifecycle cluster provisioning [#6091](https://github.com/aws/eks-anywhere/pull/6091)
- Bare Metal: Fix parsing of bare metal cluster configurations containing embedded PEM certs [#6095](https://github.com/aws/eks-anywhere/pull/6095)

### Upgrades

- AWS Cloud Provider: v1.27.0 to v1.27.1
- EKS Distro:
	- Kubernetes v1.24.13 to v1.24.15
	- Kubernetes v1.25.9 to v1.25.11
	- Kubernetes v1.26.4 to v1.26.6
	- Kubernetes v1.27.1 to v1.27.3
- Cluster API Provider Snow: v0.1.25 to v0.1.26

## [v0.16.0](https://github.com/aws/eks-anywhere/releases/tag/v0.16.0)

### Added
- Workload clusters full lifecycle API support for CloudStack provider ([#2754](https://github.com/aws/eks-anywhere/issues/2754))
- Enable proxy configuration for Bare Metal provider ([#5925](https://github.com/aws/eks-anywhere/issues/5925))
- Kubernetes 1.27 support ([#5929](https://github.com/aws/eks-anywhere/pull/5929))
- Support for upgrades for clusters with pod disruption budgets ([#5697](https://github.com/aws/eks-anywhere/pull/5697))
- BottleRocket network config uses mac addresses instead of interface names for configuring interfaces for the Bare Metal provider ([#3411](https://github.com/aws/eks-anywhere/issues/3411))
- Allow users to configure additional BottleRocket settings
  - kernel sysctl settings ([#5304](https://github.com/aws/eks-anywhere/pull/5304))
  - boot kernel parameters ([#5359](https://github.com/aws/eks-anywhere/pull/5359))
  - custom trusted cert bundles ([#5625](https://github.com/aws/eks-anywhere/pull/5625))
- Add support for IRSA on Nutanix ([#5698](https://github.com/aws/eks-anywhere/pull/5698))
- Add support for aws-iam-authenticator on Nutanix ([#5698](https://github.com/aws/eks-anywhere/pull/5698))
- Enable proxy configuration for Nutanix ([#5779](https://github.com/aws/eks-anywhere/pull/5779))

### Upgraded
- Management cluster upgrades will only move management cluster’s components to bootstrap cluster and back. ([#5914](https://github.com/aws/eks-anywhere/pull/5914))

### Fixed
- CloudStack control plane host port is only defaulted in CAPI objects if not provided. ([#5792](https://github.com/aws/eks-anywhere/pull/5792)) ([#5736](https://github.com/aws/eks-anywhere/pull/5736))

### Deprecated
- Add warning to deprecate disableCSI through CLI ([#5918](https://github.com/aws/eks-anywhere/pull/5918)). Refer to the [deprecation section]({{< relref "../clustermgmt/storage/vsphere-storage/#bundled-vsphere-csi-driver-removal" >}}) in the vSphere provider documentation for more information.

### Removed
- Kubernetes 1.22 support

## [v0.15.4](https://github.com/aws/eks-anywhere/releases/tag/v0.15.4)

### Fixed

- Add validation for tinkerbell ip for workload cluster to match management cluster (#[5798](https://github.com/aws/eks-anywhere/pull/5798))
- Update datastore usage validation to account for space that will free up during upgrade (#[5524](https://github.com/aws/eks-anywhere/issues/5524))
- Expand GITHUB_TOKEN regex to support fine-grained access tokens (#[5764](https://github.com/aws/eks-anywhere/issues/5764))
- Display the timeout flags in CLI help (#[5637](https://github.com/aws/eks-anywhere/issues/5637))

## [v0.15.3](https://github.com/aws/eks-anywhere/releases/tag/v0.15.3)

### Added

- Added bundles-override to package cli commands ([#5695](https://github.com/aws/eks-anywhere/pull/5695))

### Fixed

- Remove last-applied annotation for kubectl replace ([#5684](https://github.com/aws/eks-anywhere/pull/5684))
- Fixed bmclib timeout issues when using Tinkerbell provider with older hardware ([aws/eks-anywhere-build-tooling#2117](https://github.com/aws/eks-anywhere-build-tooling/pull/2117))

## [v0.15.2](https://github.com/aws/eks-anywhere/releases/tag/v0.15.2)

### Supported OS version details
|              | vSphere | Baremetal |  Nutanix | Cloudstack | Snow  |
|    :---:     |  :---:  |   :---:   |   :---:  |    :---:   | :---: |
| Ubuntu       | 20.04	 | 20.04     |	20.04             | Not supported	     | 20.04 |
| Bottlerocket | 1.13.1  | 1.13.1    |  Not supported     | Not supported	     | Not supported   |
| RHEL         | 8.7	   | 8.7	     |  Not supported     | 8.7	               | Not supported   |

### Added
- Support for no-timeouts to more EKS Anywhere operations (#[5565](https://github.com/aws/eks-anywhere/issues/5565))

### Changed
- Use kubectl for kube-proxy upgrader calls (#[5609](https://github.com/aws/eks-anywhere/pull/5609))

### Fixed
- Fixed the failure to delete a Tinkerbell workload cluster due to an incorrect SSH key update during reconciliation (#[5554](https://github.com/aws/eks-anywhere/issues/5554))
- Fixed `machineGroupRef` updates for CloudStack and Vsphere  (#[5313](https://github.com/aws/eks-anywhere/issues/5313))

## [v0.15.1](https://github.com/aws/eks-anywhere/releases/tag/v0.15.1)

### Supported OS version details
|              | vSphere | Baremetal |  Nutanix | Cloudstack | Snow  |
|    :---:     |  :---:  |   :---:   |   :---:  |    :---:   | :---: |
| Ubuntu       | 20.04	 | 20.04     |	20.04             | Not supported	     | 20.04 |
| Bottlerocket | 1.13.1  | 1.13.1    |  Not supported     | Not supported	     | Not supported   |
| RHEL         | 8.7	   | 8.7	     |  Not supported     | 8.7	               | Not supported   |

### Added
- Kubernetes 1.26 support

### Upgraded
- Cilium updated from version `v1.11.10` to version `v1.11.15`

### Fixed
- Fix http client in file reader to honor the provided HTTP_PROXY, HTTPS_PROXY and NO_PROXY env variables ([#5488](https://github.com/aws/eks-anywhere/pull/5488))

## [v0.15.0](https://github.com/aws/eks-anywhere/releases/tag/v0.15.0)

### Supported OS version details
|              | vSphere | Baremetal |  Nutanix | Cloudstack | Snow  |
|    :---:     |  :---:  |   :---:   |   :---:  |    :---:   | :---: |
| Ubuntu       | 20.04	 | 20.04     |	20.04             | Not supported	     | 20.04 |
| Bottlerocket | 1.13.1  | 1.13.1    |  Not supported     | Not supported	     | Not supported   |
| RHEL         | 8.7	   | 8.7	     |  Not supported     | 8.7	               | Not supported   |

### Added
- Workload clusters full lifecycle API support for Bare Metal provider ([#5237](https://github.com/aws/eks-anywhere/issues/5237))
- IRSA support for Bare Metal ([#4361](https://github.com/aws/eks-anywhere/issues/4361))
- Support for mixed disks within the same node grouping for BareMetal clusters ([#3234](https://github.com/aws/eks-anywhere/issues/3234))
- Workload clusters full lifecycle API support for Nutanix provider ([#5190](https://github.com/aws/eks-anywhere/pull/5190))
- OIDC support for Nutanix ([#4711](https://github.com/aws/eks-anywhere/pull/4711))
- Registry mirror support for Nutanix ([#5236](https://github.com/aws/eks-anywhere/pull/5236))
- Support for linking EKS Anywhere node VMs to Nutanix projects ([#5266](https://github.com/aws/eks-anywhere/pull/5266))
- Add `CredentialsRef` to `NutanixDatacenterConfig` to specify Nutanix credentials for workload clusters ([#5114](https://github.com/aws/eks-anywhere/pull/5114))
- Support for taints and labels for Nutanix provider ([#5172](https://github.com/aws/eks-anywhere/issues/5172))
- Support for InsecureSkipVerify for RegistryMirrorConfiguration across all providers. Currently only supported for Ubuntu and RHEL OS. ([#1647](https://github.com/aws/eks-anywhere/issues/1647))
- Support for configuring of Bottlerocket settings. ([#707](https://github.com/aws/eks-anywhere/issues/707))
- Support for using a custom CNI ([#5217](https://github.com/aws/eks-anywhere/issues/5217))
- Ability to configure NTP servers on EKS Anywhere nodes for vSphere and Tinkerbell providers ([#4760](https://github.com/aws/eks-anywhere/issues/4760))
- Support for nonRootVolumes option in SnowMachineConfig ([#5199](https://github.com/aws/eks-anywhere/issues/5199))
- Validate template disk size with vSphere provider using Bottlerocket ([#1571](https://github.com/aws/eks-anywhere/issues/1571))
- Allow users to specify `cloneMode` for different `VSphereMachineConfig` ([#4634](https://github.com/aws/eks-anywhere/pull/4634))
- Validate management cluster bundles version is the same or newer than bundle version used to upgrade a workload cluster([#5105](https://github.com/aws/eks-anywhere/issues/5105))
- Set hostname for Bottlerocket nodes ([#3629](https://github.com/aws/eks-anywhere/issues/3629))
- Curated Package controller as a package ([#831](https://github.com/aws/eks-anywhere-packages/pull/831))
- Curated Package Credentials Package ([#829](https://github.com/aws/eks-anywhere-packages/pull/829))
- Enable Full Cluster Lifecycle for curated packages ([#807](https://github.com/aws/eks-anywhere-packages/issues/807))
- Curated Package Controller Configuration in Cluster Spec ([#5031](https://github.com/aws/eks-anywhere/pull/5031))

### Upgraded

- Bottlerocket upgraded from `v1.13.0` to `v1.13.1`
- Upgrade EKS Anywhere admin AMI to Kernel 5.15
- Tinkerbell stack upgraded ([#3233](https://github.com/aws/eks-anywhere/issues/3233)):
  - Cluster API Provider Tinkerbell `v0.4.0`
  - Hegel `v0.10.1`
  - Rufio `v0.2.1`
  - Tink `v0.8.0`
- Curated Package Harbor upgraded from `2.5.1` to `2.7.1`
- Curated Package Prometheus upgraded from `2.39.1` to `2.41.0`
- Curated Package Metallb upgraded from `0.13.5` to `0.13.7`
- Curated Package Emissary upgraded from `3.3.0` to `3.5.1`

### Fixed
- Applied a patch that fixes vCenter sessions leak ([#1767](https://github.com/aws/eks-anywhere-build-tooling/issues/2057))

### Breaking changes
- Removed support for Kubernetes 1.21

## [v0.14.6](https://github.com/aws/eks-anywhere/releases/tag/v0.14.6)

### Fixed

- Fix clustermanager no-timeouts option ([#5445](https://github.com/aws/eks-anywhere/pull/5445))

## [v0.14.5](https://github.com/aws/eks-anywhere/releases/tag/v0.14.5)

### Fixed

- Fix kubectl get call to point to full API name ([#5342](https://github.com/aws/eks-anywhere/pull/5342))
- Expand all kubectl calls to fully qualified names ([#5347](https://github.com/aws/eks-anywhere/pull/5347))

## [v0.14.4](https://github.com/aws/eks-anywhere/releases/tag/v0.14.4)

### Added

- `--no-timeouts` flag in create and upgrade commands to disable timeout for all wait operations
- Management resources backup procedure with clusterctl

## [v0.14.3](https://github.com/aws/eks-anywhere/releases/tag/v0.14.3)

### Added

- `--aws-region` flag to `copy packages` command.

### Upgraded

- CAPAS from `v0.1.22` to `v0.1.24`.

## [v0.14.2](https://github.com/aws/eks-anywhere/releases/tag/v0.14.2)

### Added
- Enabled support for Kubernetes version 1.25

## [v0.14.1](https://github.com/aws/eks-anywhere/releases/tag/v0.14.1)

### Added
- support for authenticated pulls from registry mirror ([#4796](https://github.com/aws/eks-anywhere/pull/4796))
- option to override default nodeStartupTimeout in machine health check ([#4800](https://github.com/aws/eks-anywhere/pull/4800))
- Validate control plane endpoint with pods and services CIDR blocks([#4816](https://github.com/aws/eks-anywhere/pull/4816))


### Fixed
- Fixed a issue where registry mirror settings weren’t being applied properly on Bottlerocket nodes for Tinkerbell provider

## [v0.14.0](https://github.com/aws/eks-anywhere/releases/tag/v0.14.0)

### Added
- Add support for EKS Anywhere on AWS Snow ([#1042](https://github.com/aws/eks-anywhere/issues/1042))
- Static IP support for BottleRocket ([#4359](https://github.com/aws/eks-anywhere/pull/4359))
- Add registry mirror support for curated packages
- Add copy packages command ([#4420](https://github.com/aws/eks-anywhere/pull/4420))

### Fixed
- Improve management cluster name validation for workload clusters

## [v0.13.1](https://github.com/aws/eks-anywhere/releases/tag/v0.13.1)

### Added
- Multi-region support for all supported curated packages

### Fixed
- Fixed nil pointer in `eksctl anywhere upgrade plan` command

## [v0.13.0](https://github.com/aws/eks-anywhere/releases/tag/v0.13.0)
### Added
- Workload clusters full lifecycle API support for vSphere and Docker ([#1090](https://github.com/aws/eks-anywhere/issues/1090))
- Single node cluster support for Bare Metal provider
- Cilium updated to version `v1.11.10`
- CLI high verbosity log output is automatically included in the support bundle after a CLI `cluster` command error ([#1703](https://github.com/aws/eks-anywhere/issues/1703) implemented by [#4289](https://github.com/aws/eks-anywhere/issues/1703))
- Allow to configure machine health checks timeout through a new flag `--unhealthy-machine-timeout` ([#3918](https://github.com/aws/eks-anywhere/issues/3918) implemented by [#4123](https://github.com/aws/eks-anywhere/pull/4123))
- Ability to configure rolling upgrade for Bare Metal and Cloudstack via `maxSurge` and `maxUnavailable` parameters
- New Nutanix Provider
- Workload clusters support for Bare Metal
- VM Tagging support for vSphere VM's created in the cluster ([#4228](https://github.com/aws/eks-anywhere/pull/4228))
- Support for new curated packages:
  - Prometheus `v2.39.1`
- Updated curated packages' versions:
  - ADOT `v0.23.0` upgraded from `v0.21.1`
  - Emissary `v3.3.0` upgraded from `v3.0.0`
  - Metallb `v0.13.7` upgraded from `v0.13.5`
- Support for packages controller to create target namespaces [#601](https://github.com/aws/eks-anywhere-packages/issues/601)
- (For more EKS Anywhere packages info: [v0.13.0](https://github.com/aws/eks-anywhere-packages/releases/tag/v0.2.22))

### Fixed
- Kubernetes version upgrades from 1.23 to 1.24 for Docker clusters ([#4266](https://github.com/aws/eks-anywhere/pull/4266))
- Added missing docker login when doing authenticated registry pulls

### Breaking changes
- Removed support for Kubernetes 1.20

## [v0.12.2](https://github.com/aws/eks-anywhere/releases/tag/v0.12.2)

### Added
- Add support for Kubernetes 1.24 (CloudStack support to come in future releases)[#3491](https://github.com/aws/eks-anywhere/issues/3491)

### Fixed
- Fix authenticated registry mirror validations
- Fix capc bug causing orphaned VM's in slow environments
- Bundle activation problem for package controller

## [v0.12.1](https://github.com/aws/eks-anywhere/releases/tag/v0.12.1)

### Changed
- Setting minimum wait time for nodes and machinedeployments (#3868, fixes #3822)

### Fixed
- Fixed worker node count pointer dereference issue (#3852)
- Fixed eks-anywhere-packages reference in go.mod (#3902)
- Surface dropped error in Cloudstack validations (#3832)

## [v0.12.0](https://github.com/aws/eks-anywhere/releases/tag/v0.12.0)


### ⚠️ Breaking changes
- Certificates signed with SHA-1 are not supported anymore for Registry Mirror. Users with a registry mirror and providing a custom CA cert will need to rotate the certificate served by the registry mirror endpoint before using the new EKS-A version. This is true for both new clusters (`create cluster` command) and existing clusters (`upgrade cluster` command).
- The `--source` option was removed from several package commands. Use either `--kube-version` for registry or `--cluster` for cluster.

### Added
- Add support for EKS Anywhere with provider CloudStack
- Add support to upgrade Bare Metal cluster
- Add support for using Registry Mirror for Bare Metal
- Redhat-based node image support for vSphere, CloudStack and Bare Metal EKS Anywhere clusters
- Allow authenticated image pull using Registry Mirror for Ubuntu on vSphere cluster
- Add option to disable vSphere CSI driver [#3148](https://github.com/aws/eks-anywhere/issues/3148)
- Add support for skipping load balancer deployment for Bare Metal so users can use their own load balancers [#3608](https://github.com/aws/eks-anywhere/pull/3608)
- Add support to configure aws-iam-authenticator on workload clusters independent of management cluster [#2814](https://github.com/aws/eks-anywhere/issues/2814)
- Add EKS Anywhere Packages support for remote management on workload clusters. (For more EKS Anywhere packages info: [v0.12.0](https://github.com/aws/eks-anywhere-packages/releases/tag/v0.2.14))
- Add new EKS Anywhere Packages
  - AWS Distro for OpenTelemetry (ADOT)
  - Cert Manager
  - Cluster Autoscaler
  - Metrics Server

### Fixed
- Remove special cilium network policy with `policyEnforcementMode` set to `always` due to lack of pod network connectivity for vSphere CSI
- Fixed [#3391](https://github.com/aws/eks-anywhere/issues/3391) [#3560](https://github.com/aws/eks-anywhere/issues/3560) for AWSIamConfig upgrades on EKS Anywhere workload clusters

## [v0.11.4](https://github.com/aws/eks-anywhere/releases/tag/v0.11.4)

### Added
- Add validate session permission for vsphere

### Fixed
- Fix datacenter naming bug for vSphere [#3381](https://github.com/aws/eks-anywhere/issues/3381)
- Fix os family validation for vSphere
- Fix controller overwriting secret for vSphere [#3404](https://github.com/aws/eks-anywhere/issues/3404)
- Fix unintended rolling upgrades when upgrading from an older EKS-A version for CloudStack

## [v0.11.3](https://github.com/aws/eks-anywhere/releases/tag/v0.11.3)

### Added
- Add some bundleRef validation
- Enable kube-rbac-proxy on CloudStack cluster controller's metrics port

### Fixed
- Fix issue with fetching EKS-D CRDs/manifests with retries
- Update BundlesRef when building a Spec from file
- Fix worker node upgrade inconsistency in Cloudstack

## [v0.11.2](https://github.com/aws/eks-anywhere/releases/tag/v0.11.2)

### Added
- Add a preflight check to validate vSphere user's permissions [#2744](https://github.com/aws/eks-anywhere/issues/2744)

### Changed
- Make `DiskOffering` in `CloudStackMachineConfig` optional

### Fixed
- Fix upgrade failure when flux is enabled [#3091](https://github.com/aws/eks-anywhere/issues/3091)[#3093](https://github.com/aws/eks-anywhere/issues/3093)
- Add token-refresher to default images to fix import/download images commands
- Improve retry logic for transient issues with kubectl applies and helm pulls [#3167](https://github.com/aws/eks-anywhere/issues/3167)
- Fix issue fetching curated packages images

## [v0.11.1](https://github.com/aws/eks-anywhere/releases/tag/v0.11.1)

### Added
- Add `--insecure` flag to import/download images commands [#2878](https://github.com/aws/eks-anywhere/issues/2878)

## [v0.11.0](https://github.com/aws/eks-anywhere/releases/tag/v0.11.0)

### Breaking Changes
- EKS Anywhere no longer distributes Ubuntu OVAs for use with EKS Anywhere clusters. Building your own Ubuntu-based nodes as described in [Building node images]({{< relref "../osmgmt/artifacts.md/#building-node-images" >}}) is the only supported way to get that functionality.

### Added
- Add support for Kubernetes 1.23 [#2159](https://github.com/aws/eks-anywhere/issues/2159)
- Add support for Support Bundle for validating control plane IP with vSphere provider
- Add support for aws-iam-authenticator on Bare Metal
- Curated Packages General Availability
- Added Emissary Ingress Curated Package

### Changed
- Install and enable GitOps in the existing cluster with upgrade command

## [v0.10.1](https://github.com/aws/eks-anywhere/releases/tag/v0.10.1)

### Changed
- Updated EKS Distro versions to latest release

### Fixed
- Fixed control plane nodes not upgraded for same kube version [#2636](https://github.com/aws/eks-anywhere/issues/2636)

## [v0.10.0](https://github.com/aws/eks-anywhere/releases/tag/v0.10.0)

### Added
- Added support for EKS Anywhere on bare metal with provider [tinkerbell](https://tinkerbell.org/). EKS Anywhere on bare metal supports complete provisioning cycle, including power on/off and PXE boot for standing up a cluster with the given hardware data.
- Support for node CIDR mask config exposed via the cluster spec. [#488](https://github.com/aws/eks-anywhere/issues/488)

### Changed
- Upgraded cilium from 1.9 to 1.10. [#1124](https://github.com/aws/eks-anywhere/issues/1124)
- Changes for EKS Anywhere packages [v0.10.0](https://github.com/aws/eks-anywhere-packages/releases/tag/v0.10.0)

### Fixed
- Fix issue using self-signed certificates for registry mirror [#1857](https://github.com/aws/eks-anywhere/issues/1857)

## [v0.9.2](https://github.com/aws/eks-anywhere/releases/tag/v0.9.0)

### Fixed
- Fix issue by avoiding processing Snow images when URI is empty

## [v0.9.1](https://github.com/aws/eks-anywhere/releases/tag/v0.9.0)

## [v0.9.0](https://github.com/aws/eks-anywhere/releases/tag/v0.9.0)

### Added
- Adding support to EKS Anywhere for a generic git provider as the source of truth for GitOps configuration management. [#9](https://github.com/aws/eks-anywhere/projects/9)
- Allow users to configure Cloud Provider and CSI Driver with different credentials. [#1730](https://github.com/aws/eks-anywhere/pull/1730)
- Support to install, configure and maintain operational components that are secure and tested by Amazon on EKS Anywhere clusters.[#2083](https://github.com/aws/eks-anywhere/issues/2083)
- A new Workshop section has been added to EKS Anywhere documentation.
- Added support for curated packages behind a feature flag [#1893](https://github.com/aws/eks-anywhere/pull/1893)

### Fixed
- Fix issue specifying proxy configuration for helm template command [#2009](https://github.com/aws/eks-anywhere/issues/2009)

## [v0.8.2](https://github.com/aws/eks-anywhere/releases/tag/v0.8.2)

### Fixed
- Fix issue with upgrading cluster from a previous minor version [#1819](https://github.com/aws/eks-anywhere/issues/1819)

## [v0.8.1](https://github.com/aws/eks-anywhere/releases/tag/v0.8.1)

### Fixed
- Fix issue with downloading artifacts [#1753](https://github.com/aws/eks-anywhere/issues/1753)

## [v0.8.0](https://github.com/aws/eks-anywhere/releases/tag/v0.8.0)
### Added
- SSH keys and Users are now mutable [#1208](https://github.com/aws/eks-anywhere/issues/1208)
- OIDC configuration is now mutable [#676](https://github.com/aws/eks-anywhere/issues/676)
- Add support for Cilium's policy enforcement mode [#726](https://github.com/aws/eks-anywhere/issues/726)

### Changed
- Install Cilium networking through Helm instead of static manifest
## [v0.7.2](https://github.com/aws/eks-anywhere/releases/tag/v0.7.2) - 2022-02-28

### Fixed
- Fix issue with downloading artifacts [#1327](https://github.com/aws/eks-anywhere/pull/1327)

## [v0.7.1](https://github.com/aws/eks-anywhere/releases/tag/v0.7.1) - 2022-02-25

### Added
- Support for taints in worker node group configurations [#189](https://github.com/aws/eks-anywhere/issues/189)
- Support for taints in control plane configurations [#189](https://github.com/aws/eks-anywhere/issues/189)
- Support for labels in worker node group configuration [#486](https://github.com/aws/eks-anywhere/issues/486)
- Allow removal of worker node groups using the `eksctl anywhere upgrade` command [#1054](https://github.com/aws/eks-anywhere/issues/1054)


## [v0.7.0](https://github.com/aws/eks-anywhere/releases/tag/v0.7.0) - 2022-01-27

### Added

- Support for [`aws-iam-authenticator`](https://github.com/kubernetes-sigs/aws-iam-authenticator) as an authentication option in EKS-A clusters [#90](https://github.com/aws/eks-anywhere/issues/90)
- Support for multiple worker node groups in EKS-A clusters [#840](https://github.com/aws/eks-anywhere/issues/840)
- Support for IAM Role for Service Account (IRSA) [#601](https://github.com/aws/eks-anywhere/issues/601)
- New command `upgrade plan cluster` lists core component changes affected by `upgrade cluster` [#499](https://github.com/aws/eks-anywhere/issues/499)
- Support for workload cluster's control plane and etcd upgrade through GitOps [#1007](https://github.com/aws/eks-anywhere/issues/1007)
- Upgrading a Flux managed cluster previously required manual steps. These steps have now been automated.
  [#759](https://github.com/aws/eks-anywhere/pull/759), [#1019](https://github.com/aws/eks-anywhere/pull/1019)
- Cilium CNI will now be upgraded by the `upgrade cluster` command [#326](https://github.com/aws/eks-anywhere/issues/326)

### Changed
- EKS-A now uses Cluster API (CAPI) v1.0.1 and v1beta1 manifests, upgrading from v0.3.23 and v1alpha3 manifests.
- Kubernetes components and etcd now use TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256 as the
  configured TLS cipher suite [#657](https://github.com/aws/eks-anywhere/pull/657),
  [#759](https://github.com/aws/eks-anywhere/pull/759)
- Automated git repository structure changes during Flux component `upgrade` workflow [#577](https://github.com/aws/eks-anywhere/issues/577)


## v0.6.0 - 2021-10-29

### Added

- Support to create and manage workload clusters [#94](https://github.com/aws/eks-anywhere/issues/94)
- Support for upgrading eks-anywhere components [#93](https://github.com/aws/eks-anywhere/issues/93), [Cluster upgrades]({{< relref "../clustermgmt/cluster-upgrades" >}})
  - IMPORTANT: Currently upgrading existing flux managed clusters requires performing a few [additional steps]({{< relref "../clustermgmt/cluster-upgrades" >}}). The fix for upgrading the existing clusters will be published in `0.6.1` release
    to improve the upgrade experience.
- k8s CIS compliance [#193](https://github.com/aws/eks-anywhere/pull/192/)
- Support bundle improvements [#92](https://github.com/aws/eks-anywhere/issues/92)
- Ability to upgrade control plane nodes before worker nodes [#100](https://github.com/aws/eks-anywhere/issues/100)
- Ability to use your own container registry [#98](https://github.com/aws/eks-anywhere/issues/98)
- Make namespace configurable for anywhere resources [#177](https://github.com/aws/eks-anywhere/pull/177/files)


### Fixed
- Fix ova auto-import issue for multi-datacenter environments [#437](https://github.com/aws/eks-anywhere/issues/437)
- OVA import via EKS-A CLI sometimes fails [#254](https://github.com/aws/eks-anywhere/issues/254)
- Add proxy configuration to etcd nodes for bottlerocket [#195](https://github.com/aws/eks-anywhere/issues/195)


### Removed
- overrideClusterSpecFile field in cluster config

## v0.5.0

### Added

- Initial release of EKS-A
