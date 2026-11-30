package kvm

import (
	"fmt"

	"golang.org/x/sys/unix"
)

const (
	kvmCreateVM   = 0xAE01 // _IO(KVMIO, 0x01)
	kvmCreateVCPU = 0xAE41 // _IO(KVMIO, 0x41)
)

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
