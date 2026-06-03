/*
Copyright 2026 Flant JSC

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

package handler

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	virtv1 "kubevirt.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/deckhouse/virtualization-controller/pkg/common/annotations"
	"github.com/deckhouse/virtualization-controller/pkg/common/object"
	"github.com/deckhouse/virtualization-controller/pkg/controller/conditions"
	"github.com/deckhouse/virtualization-controller/pkg/logger"
	"github.com/deckhouse/virtualization/api/core/v1alpha2"
	"github.com/deckhouse/virtualization-controller/pkg/featuregates"
	"github.com/deckhouse/virtualization-controller/pkg/common/kvvm"
)

const hotplugHandler = "HotplugHandler"

func NewHotplugHandler(client client.Client, migration OneShotMigration) *HotplugHandler {
	return &HotplugHandler{
		client:           client,
		oneShotMigration: migration,
	}
}

type HotplugHandler struct {
	client           client.Client
	oneShotMigration OneShotMigration
}

func (h *HotplugHandler) Handle(ctx context.Context, vm *v1alpha2.VirtualMachine) (reconcile.Result, error) {
	if vm == nil || !vm.GetDeletionTimestamp().IsZero() {
		return reconcile.Result{}, nil
	}

	kvvmi := &virtv1.VirtualMachineInstance{}
	if err := h.client.Get(ctx, object.NamespacedName(vm), kvvmi); err != nil {
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}

	if h.inplaceResizeInProgress(kvvmi) {
		infeasible, complete, err := h.inPlaceResizeInfeasible(ctx, kvvmi)
		if err != nil {
			return reconcile.Result{}, err
		}
		if !infeasible || complete {
			return reconcile.Result{}, nil
		}
		// inplace resize is not possible, but it is not complete
		// switch to resize via live migration
	}

	cond, _ := conditions.GetKVVMICondition(virtv1.VirtualMachineInstanceMemoryChange, kvvmi.Status.Conditions)
	isMemoryHotplug := cond.Status == corev1.ConditionTrue

	cond, _ = conditions.GetKVVMICondition(virtv1.VirtualMachineInstanceVCPUChange, kvvmi.Status.Conditions)
	isCPUHotplug := cond.Status == corev1.ConditionTrue

	if !isCPUHotplug && !isMemoryHotplug {
		return reconcile.Result{}, nil
	}

	log := logger.FromContext(ctx).With(logger.SlogHandler(hotplugHandler))
	ctx = logger.ToContext(ctx, log)

	migrate, err := h.oneShotMigration.OnceMigrate(ctx, vm, annotations.AnnVMOPWorkloadUpdateHotplugResourcesSum, getHotplugResourcesSum(vm))
	if migrate {
		log.Info("The virtual machine was triggered to migrate by the hotplug resources handler.")
	}

	return reconcile.Result{}, err
}

func (h *HotplugHandler) Name() string {
	return hotplugHandler
}

func (h *HotplugHandler) inplaceResizeInProgress(kvvmi *virtv1.VirtualMachineInstance) bool {
	if featuregates.Default().Enabled(featuregates.HotplugCPUInPlaceResize) || featuregates.Default().Enabled(featuregates.HotplugMemoryInPlaceResize) {
		return kvvmi.GetAnnotations()[annotations.AnnVirtualMachineInstanceInPlaceResizeInProgress] == "true"
	}

	return false
}

func (h *HotplugHandler) inPlaceResizeInfeasible(ctx context.Context, kvvmi *virtv1.VirtualMachineInstance) (bool, bool, error) {
	cond, exists := conditions.GetKVVMICondition("PodResourceResizeInProgress", kvvmi.Status.Conditions)
	if !exists {
		return false, false, fmt.Errorf("failed to get PodResourceResizeInProgress condition")
	}

	switch cond.Reason {
	case "PodResizeCompleted":
		return false, true, nil
	case "PodResizePending", "PodResizeInProgress":
	default:
		return false, false, fmt.Errorf("unexpected PodResourceResizeInProgress condition reason: %s", cond.Reason)
	}

	pod, err := kvvm.FindPodByKVVMI(ctx, h.client, kvvmi)
	if err != nil {
		return false, false, err
	}

	podResizePending, _ := conditions.GetPodCondition(corev1.PodResizePending, pod.Status.Conditions)
	// https://github.com/kubernetes/kubernetes/blob/48d5bff65612a50ba5149319810a71ee151ec076/pkg/kubelet/events/event.go#L37
	if podResizePending.Reason == "ResizeDeferred" || podResizePending.Reason == "ResizeInfeasible" {
		return false, false, nil
	}
	podResizeInProgress, _ := conditions.GetPodCondition(corev1.PodResizeInProgress, pod.Status.Conditions)
	if podResizeInProgress.Reason == "ResizeError" {
		return false, false, nil
	}

	return true, false, nil
}

func getHotplugResourcesSum(vm *v1alpha2.VirtualMachine) string {
	return fmt.Sprintf("cpu.cores=%d,cpu.coreFraction=%s,memory.size=%s", vm.Spec.CPU.Cores, vm.Spec.CPU.CoreFraction, vm.Spec.Memory.Size.String())
}
