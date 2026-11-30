package main

import (
	"fmt"
	"go-kvm-vmm/kvm"
	"log"

	"golang.org/x/sys/unix"
)

func main() {
	kvmFd, error := kvm.OpenKVM()
	if error != nil {
		log.Fatalf("Open Kvm Error: %v", error)
	}
	defer unix.Close(kvmFd)
	fmt.Printf("file descriptor value %d\n", kvmFd)

	//get vmfd from createvm
	vmfd, error := kvm.CreateVM(kvmFd)
	if error != nil {
		log.Fatalf("Createvm error: %v", error)
	}
	defer unix.Close(vmfd)
	fmt.Printf("VMFD value: %v\n", vmfd)

	//create a new vcpu
	vcpufd, error := kvm.CreateVCPU(vmfd, 0)
	if error != nil {
		log.Fatalf("CREATE_VCPU error %v", error)
	}
	defer unix.Close(vcpufd)
	fmt.Printf("VCPUFD value: %v\n", vcpufd)

}
