package kvm

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	kvmCreateVM            = 0xAE01 // _IO(KVMIO, 0x01)
	kvmCreateVCPU          = 0xAE41 // _IO(KVMIO, 0x41)
	kvmCPUMmapsize         = 0xAE04
	kvmSetUserMemoryRegion = 0x4020AE46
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
		fmt.Errorf("KVM_SET_USER_MEMORY_REGION failed %w", errno)
	}
	return nil
}
