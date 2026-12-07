package main

import "fmt"

func main() {
	zz := "######################################################################################################"
	aa := "Avoid using the context package to store the logger and pass it around the program"
	ab := "Logging should be at the business layer"
	ac := "and the business layer should always work with an empty context"
	ad := "if a logger is placed at the business layer it says that the APIs no longer work with an empty context"
	ae := "pass the logger around and be very precise about who, what, when, where, and why"
	af := "we can use receivers to bring the loggers in"
	fmt.Println(zz)
	fmt.Println(aa)
	fmt.Println(ab)
	fmt.Println(ac)
	fmt.Println(ad)
	fmt.Println(ae)
	fmt.Println(af)
	fmt.Println(zz)

	ba := "build packages that provide purpose"
	fmt.Println(ba)
	fmt.Println(zz)
}
