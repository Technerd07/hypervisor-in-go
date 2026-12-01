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

	//now call the vpu memory size function and allocate function to give the memory access
	mMapsize, err := kvm.GetVCPUMmapSize(kvmFd)
	if err != nil {
		log.Fatalf("GET vcpu mmap error %v", err)
	}
	fmt.Printf("KVM_MMAP_SIZE: %v\n", mMapsize)
	//get the allocated memory size
	kvm_runmem, err := kvm.MapVCPURunState(vcpufd, mMapsize)
	if err != nil {
		log.Fatalf("Unable to allocate memory %v\n", err)
	}
	defer unix.Munmap(kvm_runmem)
	guestram, err := kvm.AllocateGuestMemory(vmfd, 4096)
	if err != nil {
		log.Fatalf("Allocate guest ram error %v\n", err)
	}
	defer unix.Munmap(guestram)
	if err := kvm.RegisterGuestMemory(vmfd, 0xFFFFF000, guestram, 0); err != nil {
		log.Fatalf("Register guest RAM error: %v\n", err)
	}
	fmt.Printf("Registered %d bytes of guest RAM at guest physical address 0xFFFFF000\n", len(guestram))
	exitReason, err := kvm.RunSingleHLT(vcpufd, guestram, kvm_runmem)
	if err != nil {
		log.Fatalf("Run single HLT error: %v", err)
	}
	fmt.Printf("\nvm exited with reason : %d (5= hlt)\n", exitReason)
}
