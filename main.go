package main
import ( 
	"fmt"
	"go-kvm-vmm/kvm"
	"log"
	"golang.org/x/sys/unix"
)
func main (){
	kvmFd, error := kvm.OpenKVM()
	if error != nil {
		log.Fatalf("Open Kvm Error: %v", error)
	}
	defer unix.Close(kvmFd)
	fmt.Printf("fd value %d\n",kvmFd)
}