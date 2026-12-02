# KVM HLT Demo in Go

A small learning project that uses Linux KVM from Go to create a virtual machine, create one virtual CPU, provide a page of guest RAM, and run one x86 `HLT` instruction.

This is a **KVM-based virtual machine monitor (VMM) experiment**. KVM in the Linux kernel and the host CPU perform the virtualization. This program sets up and controls the guest through KVM's ioctl interface; it does not implement a CPU or a hypervisor from scratch.

## What it demonstrates

The program demonstrates this path:

```text
Go process
  ├─ opens /dev/kvm
  ├─ asks KVM to create a VM and a vCPU
  ├─ allocates host memory and registers it as guest RAM
  ├─ maps the vCPU's shared kvm_run area
  └─ asks KVM to run the vCPU
       └─ guest executes HLT
            └─ KVM returns an exit reason to the Go process
```

The guest program is only one instruction long. It does not boot Linux or any other operating system.

## Requirements and scope

- Linux with KVM available through `/dev/kvm`.
- An x86-64 host with hardware virtualization enabled in firmware and available to the running kernel.
- Go, plus the `golang.org/x/sys/unix` dependency declared in `go.mod`.
- Permission to open `/dev/kvm` (often provided by membership in the system's `kvm` group, depending on the distribution).

This example uses x86 KVM reset behavior and Linux ioctl request values. It is not a portable example for ARM or other host architectures.

## Run it

From the repository directory:

```sh
go run .
```

File descriptor numbers and the reported KVM mapping size depend on the machine and process, so they will vary. A successful run should end with an exit reason of `5`, which is `KVM_EXIT_HLT` on x86:

```text
file descriptor value ...
VMFD value: ...
VCPUFD value: ...
KVM_MMAP_SIZE: ...
Registered 4096 bytes of guest RAM at guest physical address 0xFFFFF000
vm exited with reason : 5 (5= hlt)
```

If opening `/dev/kvm` fails with `no such file or directory`, KVM is not exposed by that Linux environment. If it fails with `permission denied`, the current user cannot open the device. Running inside a container or a virtual machine can also require KVM to be explicitly passed through by the outer environment.

## What the code does

### 1. Open KVM

`kvm.OpenKVM` opens `/dev/kvm` and returns a file descriptor. A file descriptor is the process-local number Go passes to Linux when making operations on an open device.

### 2. Create the VM

`kvm.CreateVM` sends the `KVM_CREATE_VM` ioctl using the KVM device descriptor. The kernel returns a new file descriptor representing this VM.

### 3. Create one virtual CPU

`kvm.CreateVCPU` sends `KVM_CREATE_VCPU` using the VM descriptor and vCPU id `0`. The returned descriptor represents that virtual CPU.

### 4. Map KVM's vCPU run-state area

`kvm.GetVCPUMmapSize` asks KVM how large the vCPU run-state mapping must be. `kvm.MapVCPURunState` maps that area into this process using `mmap`.

KVM and the VMM use this shared area to exchange run information. This example reads the `exit_reason` field after the vCPU stops. In the Linux `kvm_run` layout, that field begins at byte offset 8.

### 5. Allocate and register guest RAM

`kvm.AllocateGuestMemory` allocates a 4096-byte mapping in the host process. `kvm.RegisterGuestMemory` then describes that mapping to KVM with `KVM_SET_USER_MEMORY_REGION`.

There are two address spaces involved:

- **Host userspace address:** where the backing bytes live in this Go process.
- **Guest physical address:** where the VM sees those bytes as RAM.

The example maps the page at guest physical address `0xFFFFF000`. The host pointer is passed to KVM as the backing memory address; it is not the guest address.

### 6. Put `HLT` at the x86 reset address

On x86, a newly created KVM vCPU starts in its architectural reset state. Its initial instruction address is `0xFFFFFFF0`. The registered 4 KiB page covers `0xFFFFF000` through `0xFFFFFFFF`, so that instruction address is at offset `0xFF0` within `guestmem`:

```text
guest physical page base: 0xFFFFF000
offset in guestmem:       0x00000FF0
instruction address:      0xFFFFFFF0
```

`RunSingleHLT` writes byte `0xF4` at `guestmem[0xFF0]`. On x86, `0xF4` is the machine-code encoding of `HLT`.

### 7. Run the vCPU and inspect why it stopped

`RunSingleHLT` calls `KVM_RUN` on the vCPU descriptor. KVM runs the guest instruction. `HLT` stops the guest vCPU and causes KVM to return to the VMM. The function reads `exit_reason` from the shared run-state mapping and returns it to `main`.

An exit reason of `5` is `KVM_EXIT_HLT`. It means the guest executed the halt instruction and KVM returned control to userspace for that reason.

## Important terms

| Term | Meaning in this project |
| --- | --- |
| Host | The Linux machine and process running this Go program. |
| Guest | The virtual machine being set up through KVM. |
| VMM | Userspace software that creates and controls a VM. This Go program is a tiny VMM example. |
| vCPU | A virtual CPU exposed to the guest. KVM runs it using Linux KVM and host CPU virtualization support. |
| Guest RAM | Host memory that KVM maps into the guest's physical address space. |
| `ioctl` | A system call used to request device-specific operations such as creating a VM or running a vCPU. |
| `KVM_RUN` | The ioctl that asks KVM to run a vCPU until it exits back to userspace. |
| Exit reason | A value KVM records to explain why the guest stopped running. |

## Current limitations

- Runs only a single `HLT` instruction; it does not load a guest program from a file.
- Uses one vCPU and one 4 KiB memory region.
- Does not set up devices, interrupts, a console, disk, networking, or a guest operating system.
- Does not implement CPU arithmetic. To explore arithmetic next, place x86 instructions such as `MOV` and `ADD` in guest RAM, run them, and read the resulting vCPU registers through KVM.
- Uses low-level ioctl numbers and Go structs that must match the Linux KVM ABI exactly.

## Learning path from here

After confirming the HLT exit on a machine with KVM available, a useful next experiment is a tiny guest instruction sequence that performs one calculation and then halts. The VMM can read the vCPU registers after the exit and compare the result with the expected value. Later steps can add guest output handling, more memory, and eventually the setup required to boot a kernel.
