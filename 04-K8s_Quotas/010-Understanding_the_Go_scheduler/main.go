package main

import "fmt"

func main() {
	zz := "##########################################################"
	aa := "When the Go program starts up, the Go runtime will ask how many CPUs/Cores are available"
	ab := "If it is not limited then the Go runtime will look at the machine and create the exact number of threads with available cores"
	ac := "If using an Intel Processor and Hyperthreading is available it will double the number of available cores"
	ad := "For every available hardware core, Go will create a logical processor"
	ae := "Then the runtime will create one main goroutine which is attached to the logical processor"
	af := "That one main goroutine will run and then shut down but it could also create more goroutines underneath it"
	ag := "Those sub goroutines will find themselves in the Local Run Queue(LRQ) on the different logical processors"
	ah := "The goroutine has the behavior of an application-level thread, it is very close to an OS thread"
	ai := "it has a stack, it has a state, it can be running, runnable, waiting, it has the same semantics as an OS thread"
	aj := "the difference is that is running in user space, not kernel space"
	ak := "when a context switch happens the application loses 1000ns/12k instructions of application work"
	al := "As a developer we should try to avoid context switches as much as possible since we lose work with every context switch"
	am := "When application work is being done it is either CPU bound or IO bound"
	an := "Depending on the work being done as a developer we have to be aware in order to make efficient code"
	ao := "For every application thread there a time slice within which the goroutine can act in"
	ap := "once that time slice has passed the OS preemptively switches the core to another thread"
	aq := "the Go scheduler acts the same way in that it will preemptively take a running goroutine off of the core"
	ar := "For CPU bound work, it is better to use one thread since it will complete faster then using four threads and experiencing context switches"
	as := "For IO bound work it is better to use four threads because a single thread will have to wait "
	at := "and during that wait time we can use a context switch to get more work done"
	au := "The Go scheduler is doing something powerful because it is converting IO bound workloads at the application level"
	av := "into CPU bound workloads at the os level"
	fmt.Println(zz)
	fmt.Println(aa)
	fmt.Println(ab)
	fmt.Println(ac)
	fmt.Println(ad)
	fmt.Println(ae)
	fmt.Println(af)
	fmt.Println(ag)
	fmt.Println(ah)
	fmt.Println(ai)
	fmt.Println(aj)
	fmt.Println(ak)
	fmt.Println(al)
	fmt.Println(am)
	fmt.Println(an)
	fmt.Println(ao)
	fmt.Println(ap)
	fmt.Println(aq)
	fmt.Println(ar)
	fmt.Println(as)
	fmt.Println(at)
	fmt.Println(au)
	fmt.Println(av)
	fmt.Println(zz)
}
