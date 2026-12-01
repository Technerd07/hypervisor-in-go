package kvm

import (
	"encoding/binary"
	"fmt"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	kvmCreateVM            = 0xAE01 // _IO(KVMIO, 0x01)
	kvmCreateVCPU          = 0xAE41 // _IO(KVMIO, 0x41)
	kvmCPUMmapsize         = 0xAE04
	kvmSetUserMemoryRegion = 0x4020AE46
	kvmRun                 = 0xAE80 // _IO(KVMIO, 0x80)
)

type userSpaceMemoryRegion struct {
	Slot          uint32
	Flags         uint32
	GuestPhyAddr  uint64
	MemorySize    uint64
	UserSpaceAddr uint64
}

func OpenKVM() (int, error) {
	fd, err := unix.Open("/dev/kvm", unix.O_RDWR|unix.O_CLOEXEC, 0)

	if err != nil {
		return -1, fmt.Errorf("failed to Open /dev/kvm: %w", err)
	}
	return fd, nil
	//this function makes sure to open the file and return fd to create a vm
}

// function to create a vcpu and return its fd value
func CreateVM(kvmfd int) (int, error) {
	//now use kvmfd to create a vm
	vmFd, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(kvmfd), kvmCreateVM, 0)
	//vmfd is a pointer text value so it needs to be converted to int
	if errno != 0 {
		return -1, fmt.Errorf("KVM_CREATE_VM failed: %w", errno)
	}
	return int(vmFd), nil
}
func CreateVCPU(vmFd int, vcpuID int) (int, error) {
	vcpuFd, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(vmFd), kvmCreateVCPU, uintptr(vcpuID))
	if errno != 0 {
		return -1, fmt.Errorf("KVM_CREATE_VCPU failed: %w", errno)
	}
	return int(vcpuFd), nil
}

// GetVCPUMmapSize returns the size of the vCPU run-state mapping required by KVM.
func GetVCPUMmapSize(kvmfd int) (int, error) {
	size, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(kvmfd), kvmCPUMmapsize, 0)
	if errno != 0 {
		return -1, fmt.Errorf("KVM_GET_VCPU_MMAP_SIZE failed: %w", errno)
	}
	return int(size), nil
}

// AllocateGuestMemory creates host memory and registers it as guest physical RAM.
func AllocateGuestMemory(vmFd int, size int) ([]byte, error) {
	mem, err := unix.Mmap(-1, 0, size,
		unix.PROT_READ|unix.PROT_WRITE,
		unix.MAP_SHARED|unix.MAP_ANON)
	if err != nil {
		return nil, fmt.Errorf("mmap guest RAM: %w", err)
	}
	return mem, nil
}

// MapVCPURunState maps KVM's shared run-state page for a vCPU.
func MapVCPURunState(vcpuFd int, size int) ([]byte, error) {
	mem, err := unix.Mmap(vcpuFd, 0, size,
		unix.PROT_READ|unix.PROT_WRITE,
		unix.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("mmap vCPU run state: %w", err)
	}
	return mem, nil
}
func RegisterGuestMemory(vmFd int, guestPhyAddr uint64, memory []byte, slot uint32) error {
	if (len(memory)) == 0 {
		return fmt.Errorf("Guest memory cant be empty!")
	}
	region := userSpaceMemoryRegion{
		Slot:          slot,
		GuestPhyAddr:  guestPhyAddr,
		MemorySize:    uint64(len(memory)),
		UserSpaceAddr: uint64(uintptr(unsafe.Pointer(&memory[0]))),
	}
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(vmFd), kvmSetUserMemoryRegion, uintptr(unsafe.Pointer(&region)))
	if errno != 0 {
		return fmt.Errorf("KVM_SET_USER_MEMORY_REGION failed %w", errno)
	}
	return nil
}

//load the hlt instruction on the memory and make v-cpu execute the instruction

type Regs struct {
	RAX, RBX, RCX, RDX, RSI, RDI, RSP, RBP uint64
	R8, R9, R10, R11, R12, R13, R14, R15   uint64
	RIP, RFLAGS                            uint64
}

func RunSingleHLT(vcpufd int, guestmem []byte, kvmrunmem []byte) (uint32, error) {
	// A newly created x86 vCPU starts at physical address 0xFFFFFFF0.
	// The 4 KiB guest RAM region must therefore be registered at 0xFFFFF000,
	// and the HLT opcode goes at offset 0xFF0 within that region.
	if len(guestmem) < 0x1000 {
		return 0, fmt.Errorf("guest memory must be at least 4096 bytes")
	}
	if len(kvmrunmem) < 12 {
		return 0, fmt.Errorf("KVM run-state mapping is too small")
	}
	guestmem[0xFF0] = 0xF4 // x86 HLT instruction

	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(vcpufd), kvmRun, 0)
	if errno != 0 {
		return 0, fmt.Errorf("KVM_RUN failed: %w", errno)
	}

	// struct kvm_run stores exit_reason at byte offset 8.
	exitReason := binary.LittleEndian.Uint32(kvmrunmem[8:12])
	return exitReason, nil
}
