# Changelog v1.9

## Features


 - **[api]** Added the Attached condition and printer column to NodeUSBDevice by mirroring USBDevice attachment state. [#2221](https://github.com/deckhouse/virtualization/pull/2221)
 - **[core]** CLI lifecycle commands (start, stop, restart, evict, migrate) now support multiple VM targets, --all flag, --label-selector flag for label-based targeting, and --yes flag for non-interactive confirmation. [#2412](https://github.com/deckhouse/virtualization/pull/2412)
 - **[core]** Allow compatible VirtualMachineOperations to supersede older active operations. [#2338](https://github.com/deckhouse/virtualization/pull/2338)
 - **[core]** Add the Uptime printable column for VirtualMachine resources. [#2279](https://github.com/deckhouse/virtualization/pull/2279)
 - **[vm]** Provide "no bootable device" info into status. [#2404](https://github.com/deckhouse/virtualization/pull/2404)
 - **[vm]** Add domain jobs and block-jobs info subcommands to vlctl. [#2280](https://github.com/deckhouse/virtualization/pull/2280)
 - **[vm]** Enable live change for cpu fraction [#2210](https://github.com/deckhouse/virtualization/pull/2210)
 - **[vm]** support hotplug/hotunplug of additional network interfaces [#2187](https://github.com/deckhouse/virtualization/pull/2187)
 - **[vm]** add webhook to validate disk node availability before attach [#2132](https://github.com/deckhouse/virtualization/pull/2132)
 - **[vm]** run virt-launcher as non-root user [#2097](https://github.com/deckhouse/virtualization/pull/2097)
 - **[vm]** support hotplug/unplug block devices via spec.blockDeviceRefs [#2033](https://github.com/deckhouse/virtualization/pull/2033)

## Fixes


 - **[core]** False no-bootable-device events are no longer reported when EFI shell is launched with startup parameters. [#2460](https://github.com/deckhouse/virtualization/pull/2460)
 - **[core]** Create network interfaces with deckhouse user ownership (UID/GID 64535). [#2430](https://github.com/deckhouse/virtualization/pull/2430)
 - **[core]** Prevent hotplug volume mount leaks on failed migration cleanup by bumping KubeVirt. [#2385](https://github.com/deckhouse/virtualization/pull/2385)
 - **[core]** Prevent empty tsc labels on Nodes. [#2351](https://github.com/deckhouse/virtualization/pull/2351)
 - **[core]** Better handling Windows guests: start and migration should work in clusters with frequent CPU frequencies drifts [#2345](https://github.com/deckhouse/virtualization/pull/2345)
 - **[module]** Make virtualization hooks use only valid copied module config and avoid queue blocking on invalid module settings. [#2246](https://github.com/deckhouse/virtualization/pull/2246)
 - **[module]** fix virtualization overview dashboard duplicate series issue [#2189](https://github.com/deckhouse/virtualization/pull/2189)
 - **[vd]** Do not fail VD/VI restore from VDSnapshot when original PVC is missing; skip storage class compatibility validation on NotFound. [#2431](https://github.com/deckhouse/virtualization/pull/2431)
 - **[vd]** The time spent in the WaitForFirstConsumer phase is no longer included in totalProvisioning. [#2379](https://github.com/deckhouse/virtualization/pull/2379)
 - **[vd]** Allow ingress from virtualization namespace to importer pods [#2356](https://github.com/deckhouse/virtualization/pull/2356)
 - **[vm]** The No bootable device error is no longer cleared when a failed VM is migrated. [#2463](https://github.com/deckhouse/virtualization/pull/2463)
 - **[vm]** pin VM pod to local disk node for hotplug volumes on restart [#2438](https://github.com/deckhouse/virtualization/pull/2438)
 - **[vm]** Fixed disk update for stopped VMs with WaitForFirstConsumer storage class. Previously, when a VM was stopped and disks were changed, the KVVM was not updated, causing the VM to get stuck in starting phase. [#2407](https://github.com/deckhouse/virtualization/pull/2407)
 - **[vm]** Fix VM migration failure caused by incorrect target disk size for filesystem-backed hotplug volumes. [#2402](https://github.com/deckhouse/virtualization/pull/2402)
 - **[vm]** Fix VirtualMachineAdditionalNetworkInterfaces e2e test [#2377](https://github.com/deckhouse/virtualization/pull/2377)
 - **[vm]** Bump KubeVirt with fix for `disk.img` creation on migration target for filesystem hotplug PVCs. [#2367](https://github.com/deckhouse/virtualization/pull/2367)
 - **[vm]** Fix VM pod placement for local disks with hotplug volumes. [#2363](https://github.com/deckhouse/virtualization/pull/2363)
 - **[vm]** preserve spec.blockDeviceRefs order in hotplug handler [#2360](https://github.com/deckhouse/virtualization/pull/2360)
 - **[vm]** Fix possible scheduling problems after changing vmclass from Discovery type to Model type. [#2352](https://github.com/deckhouse/virtualization/pull/2352)
 - **[vm]** fix stuck block-migration jobs after abort so new migrations can start [#2282](https://github.com/deckhouse/virtualization/pull/2282)
 - **[vm]** propagate PV nodeAffinity to VM pod for correct scheduling [#2127](https://github.com/deckhouse/virtualization/pull/2127)

## Chore


 - **[api]** Remove deprecated VirtualMachineRestore resource and its controller. [#2368](https://github.com/deckhouse/virtualization/pull/2368)
 - **[core]** Fixed vulnerability:
    - CVE-2026-29181
    - CVE-2026-33811
    - CVE-2026-33814
    - CVE-2026-39820
    - CVE-2026-39823
    - CVE-2026-39825
    - CVE-2026-39826
    - CVE-2026-39836
    - CVE-2026-41520
    - CVE-2026-42499 [#2340](https://github.com/deckhouse/virtualization/pull/2340)
 - **[vd]** Migrate vdsnapshots e2e to new framefork. [#2350](https://github.com/deckhouse/virtualization/pull/2350)
 - **[vm]** CPU and memory changes are always require restart if VM in NonMigratable. [#2406](https://github.com/deckhouse/virtualization/pull/2406)
 - **[vm]** Migrate VirtualDiskResizing e2e test to new framework. [#2341](https://github.com/deckhouse/virtualization/pull/2341)
 - **[vm]** Migrate VirtualMachineEvacuation e2e test to new framework. [#2323](https://github.com/deckhouse/virtualization/pull/2323)
 - **[vm]** Disable internal DHCP configurator [#2270](https://github.com/deckhouse/virtualization/pull/2270)

