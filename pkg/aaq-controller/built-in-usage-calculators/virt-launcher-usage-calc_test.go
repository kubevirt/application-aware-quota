package built_in_usage_calculators

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	quota "k8s.io/apiserver/pkg/quota/v1"
	v12 "kubevirt.io/api/core/v1"
	testsutils "kubevirt.io/application-aware-quota/pkg/tests-utils"
	"kubevirt.io/application-aware-quota/staging/src/kubevirt.io/application-aware-quota-api/pkg/apis/core/v1alpha1"
	"time"
)

var _ = Describe("Test virt-launcher calculator", func() {
	fakeNs := "fakeNs"
	fakeVmiName := "fakeVmiName"
	fakeVmiUID := "123"
	fakeVmimUID := "1234"
	fakeVmimName := "fakeVmimName"
	podForTests := NewPodBuilder().
		WithName("pod").
		WithNamespace(fakeNs).
		WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
		WithLabel(v12.AppLabel, launcherLabel).
		Build()
	vmiForTests := NewVmiBuilder().
		WithName(fakeVmiName).
		WithNamespace(fakeNs).
		WithUID(fakeVmiUID).
		WithNode("node1").
		Build()
	sourcePodForTests := NewPodBuilder().
		WithName("sourcePod").
		WithNamespace(fakeNs).
		WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
		WithLabel(v12.AppLabel, launcherLabel).
		WithCreationTimestamp(parseTimeOrDie("2015-04-22T11:49:36Z")).
		WithNode("node1").
		Build()
	targetPodForTests := NewPodBuilder().
		WithName("targetPod").
		WithNamespace(fakeNs).
		WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
		WithLabel(v12.AppLabel, launcherLabel).
		WithLabel(v12.MigrationJobLabel, fakeVmimUID).
		WithAnnotations(v12.MigrationJobNameAnnotation, fakeVmimName).
		WithCreationTimestamp(parseTimeOrDie("2015-04-22T12:49:36Z")).
		WithNode("node2").
		Build()
	orphanVmiPodForTests := NewPodBuilder().
		WithName("orphanPod").
		WithNamespace(fakeNs).
		WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
		WithLabel(v12.AppLabel, launcherLabel).
		WithCreationTimestamp(parseTimeOrDie("2015-04-22T10:49:36Z")).
		WithNode("node2").
		Build()
	vmimForTests := NewVmimBuilder().
		WithName(fakeVmimName).
		WithNamespace(fakeNs).
		WithVmiName(fakeVmiName).
		WithCreationTimestamp(parseTimeOrDie("2015-04-22T12:30:36Z")).
		WithUID(fakeVmimUID).
		Build()
	DescribeTable("Test PodUsageFunc when", func(vmis []metav1.Object, vmims []metav1.Object, pod *v1.Pod, existingPods []*v1.Pod, calcConfig v1alpha1.VmiCalcConfigName, expectedRl v1.ResourceList, expectMatch bool, errExpected bool) {
		launcherClac := VirtLauncherCalculator{
			vmiInformer:       testsutils.NewFakeSharedIndexInformer(vmis),
			migrationInformer: testsutils.NewFakeSharedIndexInformer(vmims),
			calcConfig:        calcConfig,
		}
		rl, err, match := launcherClac.PodUsageFunc(pod, existingPods)
		if errExpected {
			Expect(err).To(HaveOccurred())
		} else {
			Expect(err).ToNot(HaveOccurred())
		}
		Expect(match).To(Equal(expectMatch), "match value doesn't expected value")
		Expect(quota.Equals(rl, expectedRl)).To(BeTrue(), "Word count wrong. Got %v, want %v", rl, expectedRl)
	}, Entry("the pod is not associated with a virtual machine, the pod should not match the calculator",
		[]metav1.Object{},
		[]metav1.Object{},
		&v1.Pod{},
		[]*v1.Pod{},
		v1alpha1.VmiPodUsage,
		v1.ResourceList{},
		false,
		false),
		Entry("the pod is associated with a virtual machine but the virtual machine doesn't exist, the pod should not match the calculator",
			[]metav1.Object{},
			[]metav1.Object{},
			podForTests,
			[]*v1.Pod{},
			v1alpha1.VmiPodUsage,
			v1.ResourceList{},
			false,
			false),
		Entry("the pod is associated with a virtual machine but the pod is not recognized as one of the launcher pods, error should be returned and the pod should match",
			[]metav1.Object{vmiForTests},
			[]metav1.Object{},
			podForTests,
			[]*v1.Pod{},
			v1alpha1.VmiPodUsage,
			v1.ResourceList{},
			true,
			true),
		Entry("the pod is associated with a virtual machine without migration with the VmiPodUsage configuration",
			[]metav1.Object{vmiForTests},
			[]metav1.Object{},
			sourcePodForTests,
			[]*v1.Pod{sourcePodForTests},
			v1alpha1.VmiPodUsage,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(1, resource.DecimalSI)), "count/pods": *(resource.NewQuantity(1, resource.DecimalSI))},
			true,
			false),
		Entry("the pod is a source pod of a virtual machine instance migration with the VmiPodUsage configuration",
			[]metav1.Object{vmiForTests},
			[]metav1.Object{vmimForTests},
			sourcePodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VmiPodUsage,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(1, resource.DecimalSI)), "count/pods": *(resource.NewQuantity(1, resource.DecimalSI))},
			true,
			false),
		Entry("the pod is a target pod of a virtual machine instance migration with the VmiPodUsage configuration, so the target-source difference should be calculated which is zero",
			[]metav1.Object{vmiForTests},
			[]metav1.Object{vmimForTests},
			targetPodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VmiPodUsage,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(0, resource.DecimalSI)), "count/pods": *(resource.NewQuantity(0, resource.DecimalSI))},
			true,
			false),
		Entry("the pod is a target pod and the source pod already finished, nothing should be counted until the vmi moves to the target node",
			[]metav1.Object{vmiForTests},
			[]metav1.Object{vmimForTests},
			targetPodForTests,
			[]*v1.Pod{targetPodForTests},
			v1alpha1.VmiPodUsage,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(0, resource.DecimalSI)), "count/pods": *(resource.NewQuantity(0, resource.DecimalSI))},
			true,
			false),
		Entry("the pod is a orphan pod of a virtual machine instance , the counting should be zero",
			[]metav1.Object{vmiForTests},
			[]metav1.Object{vmimForTests},
			orphanVmiPodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VmiPodUsage,
			v1.ResourceList{},
			true,
			false),
		Entry("evaluate source pod of a vmi with resource limits",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithResourcesLimitsCPU(resource.MustParse("2")).
				WithResourcesLimitsMemory(resource.MustParse("2Gi")).
				Build()},
			[]metav1.Object{vmimForTests},
			sourcePodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VirtualResources,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceRequestsMemory: resource.MustParse("2Gi"),
				v1.ResourceMemory:         resource.MustParse("2Gi"),
				v1.ResourceLimitsMemory:   resource.MustParse("2Gi"),
				v1.ResourceRequestsCPU:    resource.MustParse("2"),
				v1.ResourceCPU:            resource.MustParse("2"),
				v1.ResourceLimitsCPU:      resource.MustParse("2"),
			},
			true,
			false),
		Entry("evaluate source pod of a vmi with resource request",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithResourcesRequestCPU(resource.MustParse("2")).
				WithResourcesRequestMemory(resource.MustParse("2Gi")).
				Build()},
			[]metav1.Object{vmimForTests},
			sourcePodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VirtualResources,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceRequestsMemory: resource.MustParse("2Gi"),
				v1.ResourceMemory:         resource.MustParse("2Gi"),
				v1.ResourceLimitsMemory:   resource.MustParse("2Gi"),
				v1.ResourceRequestsCPU:    resource.MustParse("2"),
				v1.ResourceCPU:            resource.MustParse("2"),
				v1.ResourceLimitsCPU:      resource.MustParse("2"),
			},
			true,
			false),
		Entry("evaluate source pod of a vmi with both resource request and limits, request determine",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithResourcesRequestCPU(resource.MustParse("2")).
				WithResourcesRequestMemory(resource.MustParse("2Gi")).
				WithResourcesLimitsCPU(resource.MustParse("4")).
				WithResourcesLimitsMemory(resource.MustParse("4Gi")).
				Build()},
			[]metav1.Object{vmimForTests},
			sourcePodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VirtualResources,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceRequestsMemory: resource.MustParse("2Gi"),
				v1.ResourceMemory:         resource.MustParse("2Gi"),
				v1.ResourceLimitsMemory:   resource.MustParse("2Gi"),
				v1.ResourceRequestsCPU:    resource.MustParse("2"),
				v1.ResourceCPU:            resource.MustParse("2"),
				v1.ResourceLimitsCPU:      resource.MustParse("2"),
			},
			true,
			false),
		Entry("evaluate source pod of a vmi with both resource request, limits , Ram size and CPU definition, Ram size determine for memory and CPU definition determine for CPU",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithResourcesRequestCPU(resource.MustParse("2")).
				WithResourcesRequestMemory(resource.MustParse("2Gi")).
				WithResourcesLimitsCPU(resource.MustParse("4")).
				WithResourcesLimitsMemory(resource.MustParse("4Gi")).
				WithGuestMemory(resource.MustParse("5Gi")).
				WithGuestCPUCoresSocketsThreads(2, 2, 2).
				Build()},
			[]metav1.Object{vmimForTests},
			sourcePodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VirtualResources,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceRequestsMemory: resource.MustParse("5Gi"),
				v1.ResourceMemory:         resource.MustParse("5Gi"),
				v1.ResourceLimitsMemory:   resource.MustParse("5Gi"),
				v1.ResourceRequestsCPU:    *(resource.NewQuantity(8, resource.BinarySI)),
				v1.ResourceCPU:            *(resource.NewQuantity(8, resource.BinarySI)),
				v1.ResourceLimitsCPU:      *(resource.NewQuantity(8, resource.BinarySI)),
			},
			true,
			false),
		Entry("evaluate source pod of a vmi in a hot-plug process, counting for source pods is by actual usage ",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithGuestMemory(resource.MustParse("2Gi")). //desired
				WithGuestCPUCoresSocketsThreads(1, 1, 1). //desired
				WithActualCpuDuringHotPlug(2, 2, 2). //actual
				WithActualMemoryDuringHotPlug(resource.MustParse("5Gi"), resource.MustParse("5Gi")). //actual
				Build()},
			[]metav1.Object{vmimForTests},
			sourcePodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VirtualResources,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceRequestsMemory: resource.MustParse("5Gi"),
				v1.ResourceMemory:         resource.MustParse("5Gi"),
				v1.ResourceLimitsMemory:   resource.MustParse("5Gi"),
				v1.ResourceRequestsCPU:    *(resource.NewQuantity(8, resource.BinarySI)),
				v1.ResourceCPU:            *(resource.NewQuantity(8, resource.BinarySI)),
				v1.ResourceLimitsCPU:      *(resource.NewQuantity(8, resource.BinarySI)),
			},
			true,
			false),
		Entry("evaluate target pod of a vmi in a hot-plug process, counting for target pods is by difference of the desired and actual usage",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithGuestMemory(resource.MustParse("5Gi")). //desired
				WithGuestCPUCoresSocketsThreads(2, 2, 2). //desired
				WithActualCpuDuringHotPlug(1, 1, 1). //actual
				WithActualMemoryDuringHotPlug(resource.MustParse("2Gi"), resource.MustParse("2Gi")). //actual
				Build()},
			[]metav1.Object{vmimForTests},
			targetPodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VirtualResources,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(0, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(0, resource.DecimalSI)),
				v1.ResourceRequestsMemory: resource.MustParse("3Gi"),
				v1.ResourceMemory:         resource.MustParse("3Gi"),
				v1.ResourceLimitsMemory:   resource.MustParse("3Gi"),
				v1.ResourceRequestsCPU:    *(resource.NewQuantity(7, resource.BinarySI)),
				v1.ResourceCPU:            *(resource.NewQuantity(7, resource.BinarySI)),
				v1.ResourceLimitsCPU:      *(resource.NewQuantity(7, resource.BinarySI)),
			},
			true,
			false),
		Entry("evaluate target pod of a vmi in a hot-plug process, when target request less resources counting should be zero",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithGuestMemory(resource.MustParse("2Gi")). //desired
				WithGuestCPUCoresSocketsThreads(1, 1, 1). //desired
				WithActualCpuDuringHotPlug(2, 2, 2). //actual
				WithActualMemoryDuringHotPlug(resource.MustParse("5Gi"), resource.MustParse("5Gi")). //actual
				Build()},
			[]metav1.Object{vmimForTests},
			targetPodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.VirtualResources,
			v1.ResourceList{v1.ResourcePods: resource.MustParse("0"),
				"count/pods":              resource.MustParse("0"),
				v1.ResourceRequestsMemory: resource.MustParse("0"),
				v1.ResourceMemory:         resource.MustParse("0"),
				v1.ResourceLimitsMemory:   resource.MustParse("0"),
				v1.ResourceRequestsCPU:    resource.MustParse("0"),
				v1.ResourceCPU:            resource.MustParse("0"),
				v1.ResourceLimitsCPU:      resource.MustParse("0"),
			},
			true,
			false),
		Entry("evaluate target pod of a vmi in a hot-plug process, when target become the new source but the hot-plug wasn't completed yet",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithGuestMemory(resource.MustParse("2Gi")). //desired
				WithGuestCPUCoresSocketsThreads(1, 1, 1). //desired
				WithActualCpuDuringHotPlug(2, 2, 2). //actual
				//the actual memory is not 5Gi but the launcher pod has already requested more memory.
				WithActualMemoryDuringHotPlug(resource.MustParse("5Gi"), resource.MustParse("2Gi")).
				Build()},
			[]metav1.Object{vmimForTests},
			sourcePodForTests,
			[]*v1.Pod{sourcePodForTests},
			v1alpha1.VirtualResources,
			v1.ResourceList{v1.ResourcePods: *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceRequestsMemory: resource.MustParse("5Gi"),
				v1.ResourceMemory:         resource.MustParse("5Gi"),
				v1.ResourceLimitsMemory:   resource.MustParse("5Gi"),
				v1.ResourceRequestsCPU:    *(resource.NewQuantity(8, resource.BinarySI)),
				v1.ResourceCPU:            *(resource.NewQuantity(8, resource.BinarySI)),
				v1.ResourceLimitsCPU:      *(resource.NewQuantity(8, resource.BinarySI)),
			},
			true,
			false),
		Entry("evaluate source pod of a vmi with DedicatedVirtualResources Configuration",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithGuestMemory(resource.MustParse("5Gi")).
				WithGuestCPUCoresSocketsThreads(2, 2, 2).
				Build()},
			[]metav1.Object{vmimForTests},
			sourcePodForTests,
			[]*v1.Pod{sourcePodForTests, orphanVmiPodForTests, targetPodForTests},
			v1alpha1.DedicatedVirtualResources,
			v1.ResourceList{v1alpha1.ResourcePodsOfVmi: *(resource.NewQuantity(1, resource.DecimalSI)),
				v1alpha1.ResourcePodsOfVmiShort:         *(resource.NewQuantity(1, resource.DecimalSI)),
				v1alpha1.ResourceRequestsVmiCPU:         *(resource.NewQuantity(8, resource.BinarySI)),
				v1alpha1.ResourceRequestsVmiMemory:      resource.MustParse("5Gi"),
				v1alpha1.ResourceRequestsVmiCPUShort:    *(resource.NewQuantity(8, resource.BinarySI)),
				v1alpha1.ResourceRequestsVmiMemoryShort: resource.MustParse("5Gi"),
			},
			true,
			false),
		Entry("GuestEffectiveResources should only count resources from compute container",
			[]metav1.Object{vmiForTests},
			[]metav1.Object{},
			NewPodBuilder().
				WithName("pod-with-compute").
				WithNamespace(fakeNs).
				WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
				WithLabel(v12.AppLabel, launcherLabel).
				WithCreationTimestamp(parseTimeOrDie("2015-04-22T11:49:36Z")).
				WithNode("node1").
				WithContainer("compute",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("2Gi"), v1.ResourceCPU: resource.MustParse("2")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("2Gi"), v1.ResourceCPU: resource.MustParse("2")}).
				WithContainer("sidecar",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("1Gi"), v1.ResourceCPU: resource.MustParse("1")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("1Gi"), v1.ResourceCPU: resource.MustParse("1")}).
				Build(),
			[]*v1.Pod{NewPodBuilder().
				WithName("pod-with-compute").
				WithNamespace(fakeNs).
				WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
				WithLabel(v12.AppLabel, launcherLabel).
				WithCreationTimestamp(parseTimeOrDie("2015-04-22T11:49:36Z")).
				WithNode("node1").
				WithContainer("compute",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("2Gi"), v1.ResourceCPU: resource.MustParse("2")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("2Gi"), v1.ResourceCPU: resource.MustParse("2")}).
				WithContainer("sidecar",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("1Gi"), v1.ResourceCPU: resource.MustParse("1")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("1Gi"), v1.ResourceCPU: resource.MustParse("1")}).
				Build()},
			v1alpha1.GuestEffectiveResources,
			v1.ResourceList{
				v1.ResourcePods:           *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceMemory:         resource.MustParse("2Gi"),
				v1.ResourceCPU:            resource.MustParse("2"),
				v1.ResourceRequestsMemory: resource.MustParse("2Gi"),
				v1.ResourceRequestsCPU:    resource.MustParse("2"),
				v1.ResourceLimitsMemory:   resource.MustParse("2Gi"),
				v1.ResourceLimitsCPU:      resource.MustParse("2"),
			},
			true,
			false),
		Entry("GuestEffectiveResources should subtract memory overhead from the pod annotation",
			[]metav1.Object{vmiForTests},
			[]metav1.Object{},
			NewPodBuilder().
				WithName("pod-with-overhead").
				WithNamespace(fakeNs).
				WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
				WithLabel(v12.AppLabel, launcherLabel).
				WithAnnotations(v12.MemoryOverheadAnnotationBytes, "1000").
				WithCreationTimestamp(parseTimeOrDie("2015-04-22T11:49:36Z")).
				WithNode("node1").
				WithContainer("compute",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("3000"), v1.ResourceCPU: resource.MustParse("2")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("3000"), v1.ResourceCPU: resource.MustParse("2")}).
				Build(),
			[]*v1.Pod{NewPodBuilder().
				WithName("pod-with-overhead").
				WithNamespace(fakeNs).
				WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
				WithLabel(v12.AppLabel, launcherLabel).
				WithAnnotations(v12.MemoryOverheadAnnotationBytes, "1000").
				WithCreationTimestamp(parseTimeOrDie("2015-04-22T11:49:36Z")).
				WithNode("node1").
				WithContainer("compute",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("3000"), v1.ResourceCPU: resource.MustParse("2")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("3000"), v1.ResourceCPU: resource.MustParse("2")}).
				Build()},
			v1alpha1.GuestEffectiveResources,
			v1.ResourceList{
				v1.ResourcePods:           *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceMemory:         resource.MustParse("2000"),
				v1.ResourceCPU:            resource.MustParse("2"),
				v1.ResourceRequestsMemory: resource.MustParse("2000"),
				v1.ResourceRequestsCPU:    resource.MustParse("2"),
				v1.ResourceLimitsMemory:   resource.MustParse("2000"),
				v1.ResourceLimitsCPU:      resource.MustParse("2"),
			},
			true,
			false),
		Entry("GuestEffectiveResources with overcommitGuestOverhead should subtract memory overhead only from limits, since KubeVirt does not add it to requests",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithOvercommitGuestOverhead().
				Build()},
			[]metav1.Object{},
			NewPodBuilder().
				WithName("pod-overcommit-overhead").
				WithNamespace(fakeNs).
				WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
				WithLabel(v12.AppLabel, launcherLabel).
				WithAnnotations(v12.MemoryOverheadAnnotationBytes, "1000").
				WithCreationTimestamp(parseTimeOrDie("2015-04-22T11:49:36Z")).
				WithNode("node1").
				WithContainer("compute",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("2000"), v1.ResourceCPU: resource.MustParse("2")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("3000"), v1.ResourceCPU: resource.MustParse("2")}).
				Build(),
			[]*v1.Pod{NewPodBuilder().
				WithName("pod-overcommit-overhead").
				WithNamespace(fakeNs).
				WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
				WithLabel(v12.AppLabel, launcherLabel).
				WithAnnotations(v12.MemoryOverheadAnnotationBytes, "1000").
				WithCreationTimestamp(parseTimeOrDie("2015-04-22T11:49:36Z")).
				WithNode("node1").
				WithContainer("compute",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("2000"), v1.ResourceCPU: resource.MustParse("2")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("3000"), v1.ResourceCPU: resource.MustParse("2")}).
				Build()},
			v1alpha1.GuestEffectiveResources,
			v1.ResourceList{
				v1.ResourcePods:           *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceMemory:         resource.MustParse("2000"),
				v1.ResourceCPU:            resource.MustParse("2"),
				v1.ResourceRequestsMemory: resource.MustParse("2000"),
				v1.ResourceRequestsCPU:    resource.MustParse("2"),
				v1.ResourceLimitsMemory:   resource.MustParse("2000"),
				v1.ResourceLimitsCPU:      resource.MustParse("2"),
			},
			true,
			false),
		Entry("GuestEffectiveResources with overcommitGuestOverhead and hugepages should still subtract memory overhead from requests, since KubeVirt adds it to requests for hugepages",
			[]metav1.Object{NewVmiBuilder().
				WithName(fakeVmiName).
				WithNamespace(fakeNs).
				WithUID(fakeVmiUID).
				WithNode("node1").
				WithOvercommitGuestOverhead().
				WithHugepages("2Mi").
				Build()},
			[]metav1.Object{},
			NewPodBuilder().
				WithName("pod-overcommit-overhead-hugepages").
				WithNamespace(fakeNs).
				WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
				WithLabel(v12.AppLabel, launcherLabel).
				WithAnnotations(v12.MemoryOverheadAnnotationBytes, "1000").
				WithCreationTimestamp(parseTimeOrDie("2015-04-22T11:49:36Z")).
				WithNode("node1").
				WithContainer("compute",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("1000"), v1.ResourceCPU: resource.MustParse("2")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("1000"), v1.ResourceCPU: resource.MustParse("2")}).
				Build(),
			[]*v1.Pod{NewPodBuilder().
				WithName("pod-overcommit-overhead-hugepages").
				WithNamespace(fakeNs).
				WithOwnerReference(v12.VirtualMachineInstanceGroupVersionKind.Kind, fakeVmiName, fakeVmiUID).
				WithLabel(v12.AppLabel, launcherLabel).
				WithAnnotations(v12.MemoryOverheadAnnotationBytes, "1000").
				WithCreationTimestamp(parseTimeOrDie("2015-04-22T11:49:36Z")).
				WithNode("node1").
				WithContainer("compute",
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("1000"), v1.ResourceCPU: resource.MustParse("2")},
					v1.ResourceList{v1.ResourceMemory: resource.MustParse("1000"), v1.ResourceCPU: resource.MustParse("2")}).
				Build()},
			v1alpha1.GuestEffectiveResources,
			v1.ResourceList{
				v1.ResourcePods:           *(resource.NewQuantity(1, resource.DecimalSI)),
				"count/pods":              *(resource.NewQuantity(1, resource.DecimalSI)),
				v1.ResourceMemory:         resource.MustParse("0"),
				v1.ResourceCPU:            resource.MustParse("2"),
				v1.ResourceRequestsMemory: resource.MustParse("0"),
				v1.ResourceRequestsCPU:    resource.MustParse("2"),
				v1.ResourceLimitsMemory:   resource.MustParse("0"),
				v1.ResourceLimitsCPU:      resource.MustParse("2"),
			},
			true,
			false),
	)
})

func NewPodBuilder() *PodBuilder {
	return &PodBuilder{&v1.Pod{}}
}

type PodBuilder struct {
	pod *v1.Pod
}

func (b *PodBuilder) WithNamespace(ns string) *PodBuilder {
	b.pod.ObjectMeta.Namespace = ns
	return b
}

func (b *PodBuilder) WithCreationTimestamp(time metav1.Time) *PodBuilder {
	b.pod.ObjectMeta.CreationTimestamp = time
	return b
}

func (b *PodBuilder) WithName(name string) *PodBuilder {
	b.pod.ObjectMeta.Name = name
	return b
}

func (b *PodBuilder) WithNode(name string) *PodBuilder {
	b.pod.Spec.NodeName = name
	return b
}

func (b *PodBuilder) WithOwnerReference(kind, name, uid string) *PodBuilder {
	b.pod.ObjectMeta.OwnerReferences = []metav1.OwnerReference{{Kind: kind, Name: name, UID: types.UID(uid)}}
	return b
}

func (b *PodBuilder) WithLabel(key, value string) *PodBuilder {
	if b.pod.Labels == nil {
		b.pod.Labels = map[string]string{}
	}
	b.pod.Labels[key] = value
	return b
}

func (b *PodBuilder) WithAnnotations(key, value string) *PodBuilder {
	if b.pod.Annotations == nil {
		b.pod.Annotations = map[string]string{}
	}
	b.pod.Annotations[key] = value
	return b
}

func (b *PodBuilder) WithContainer(name string, requests, limits v1.ResourceList) *PodBuilder {
	container := v1.Container{
		Name: name,
		Resources: v1.ResourceRequirements{
			Requests: requests,
			Limits:   limits,
		},
	}
	b.pod.Spec.Containers = append(b.pod.Spec.Containers, container)
	return b
}

func (b *PodBuilder) Build() *v1.Pod {
	return b.pod
}

func NewVmiBuilder() *VmiBuilder {
	return &VmiBuilder{&v12.VirtualMachineInstance{}}
}

type VmiBuilder struct {
	vmi *v12.VirtualMachineInstance
}

func (b *VmiBuilder) WithNamespace(ns string) *VmiBuilder {
	b.vmi.ObjectMeta.Namespace = ns
	return b
}

func (b *VmiBuilder) WithName(name string) *VmiBuilder {
	b.vmi.ObjectMeta.Name = name
	return b
}

func (b *VmiBuilder) WithNode(nodeName string) *VmiBuilder {
	b.vmi.Status.NodeName = nodeName
	return b
}

func (b *VmiBuilder) WithUID(uid string) *VmiBuilder {
	b.vmi.ObjectMeta.UID = types.UID(uid)
	return b
}

func (b *VmiBuilder) WithOvercommitGuestOverhead() *VmiBuilder {
	b.vmi.Spec.Domain.Resources.OvercommitGuestOverhead = true
	return b
}

func (b *VmiBuilder) WithHugepages(pageSize string) *VmiBuilder {
	if b.vmi.Spec.Domain.Memory == nil {
		b.vmi.Spec.Domain.Memory = &v12.Memory{}
	}
	b.vmi.Spec.Domain.Memory.Hugepages = &v12.Hugepages{PageSize: pageSize}
	return b
}

func (b *VmiBuilder) WithResourcesRequestMemory(q resource.Quantity) *VmiBuilder {
	if b.vmi.Spec.Domain.Resources.Requests == nil {
		b.vmi.Spec.Domain.Resources.Requests = v1.ResourceList{}
	}
	b.vmi.Spec.Domain.Resources.Requests[v1.ResourceMemory] = q
	return b
}

func (b *VmiBuilder) WithResourcesRequestCPU(q resource.Quantity) *VmiBuilder {
	if b.vmi.Spec.Domain.Resources.Requests == nil {
		b.vmi.Spec.Domain.Resources.Requests = v1.ResourceList{}
	}
	b.vmi.Spec.Domain.Resources.Requests[v1.ResourceCPU] = q
	return b
}

func (b *VmiBuilder) WithResourcesLimitsMemory(q resource.Quantity) *VmiBuilder {
	if b.vmi.Spec.Domain.Resources.Limits == nil {
		b.vmi.Spec.Domain.Resources.Limits = v1.ResourceList{}
	}
	b.vmi.Spec.Domain.Resources.Limits[v1.ResourceMemory] = q
	return b
}

func (b *VmiBuilder) WithResourcesLimitsCPU(q resource.Quantity) *VmiBuilder {
	if b.vmi.Spec.Domain.Resources.Limits == nil {
		b.vmi.Spec.Domain.Resources.Limits = v1.ResourceList{}
	}
	b.vmi.Spec.Domain.Resources.Limits[v1.ResourceCPU] = q
	return b
}

func (b *VmiBuilder) WithGuestMemory(q resource.Quantity) *VmiBuilder {
	if b.vmi.Spec.Domain.Memory == nil {
		b.vmi.Spec.Domain.Memory = &v12.Memory{}
	}
	b.vmi.Spec.Domain.Memory.Guest = &q
	return b
}

func (b *VmiBuilder) WithGuestCPUCoresSocketsThreads(core, socket, thread uint32) *VmiBuilder {
	if b.vmi.Spec.Domain.CPU == nil {
		b.vmi.Spec.Domain.CPU = &v12.CPU{}
	}
	b.vmi.Spec.Domain.CPU.Cores = core
	b.vmi.Spec.Domain.CPU.Sockets = socket
	b.vmi.Spec.Domain.CPU.Threads = thread
	return b
}

func (b *VmiBuilder) WithActualCpuDuringHotPlug(core, socket, thread uint32) *VmiBuilder {
	if b.vmi.Status.CurrentCPUTopology == nil {
		b.vmi.Status.CurrentCPUTopology = &v12.CPUTopology{}
	}
	b.vmi.Status.CurrentCPUTopology.Cores = core
	b.vmi.Status.CurrentCPUTopology.Sockets = socket
	b.vmi.Status.CurrentCPUTopology.Threads = thread
	return b
}

func (b *VmiBuilder) WithActualMemoryDuringHotPlug(gr resource.Quantity, gc resource.Quantity) *VmiBuilder {
	if b.vmi.Status.Memory == nil {
		b.vmi.Status.Memory = &v12.MemoryStatus{}
	}
	//in KubeVirt GuestRequested is update only after the migration Succeed
	b.vmi.Status.Memory.GuestRequested = &gr
	b.vmi.Status.Memory.GuestCurrent = &gc
	return b
}

func (b *VmiBuilder) Build() *v12.VirtualMachineInstance {
	return b.vmi
}

func NewVmimBuilder() *VmimBuilder {
	return &VmimBuilder{&v12.VirtualMachineInstanceMigration{}}
}

type VmimBuilder struct {
	vmim *v12.VirtualMachineInstanceMigration
}

func (b *VmimBuilder) WithNamespace(ns string) *VmimBuilder {
	b.vmim.ObjectMeta.Namespace = ns
	return b
}

func (b *VmimBuilder) WithName(name string) *VmimBuilder {
	b.vmim.ObjectMeta.Name = name
	return b
}

func (b *VmimBuilder) WithVmiName(name string) *VmimBuilder {
	b.vmim.Spec.VMIName = name
	return b
}

func (b *VmimBuilder) WithUID(uid string) *VmimBuilder {
	b.vmim.ObjectMeta.UID = types.UID(uid)
	return b
}

func (b *VmimBuilder) WithCreationTimestamp(time metav1.Time) *VmimBuilder {
	b.vmim.ObjectMeta.CreationTimestamp = time
	return b
}

func (b *VmimBuilder) Build() *v12.VirtualMachineInstanceMigration {
	return b.vmim
}

func parseTimeOrDie(ts string) metav1.Time {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		panic(err)
	}
	return metav1.Time{Time: t}
}
