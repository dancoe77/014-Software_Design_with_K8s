package main

import "fmt"

func main() {
	zz := "##########################################################################"
	aa := "Use the dev-up section of the makefile to bring the kind K8s cluster up"
	ab := "also include the makefile dependency section when executing the makefile"
	ac := "this way all the variables are set that are necessary"
	ad := "the kind config is ok to use in the dev environment to make the task easier"
	ae := "in staging and production there are other tools that are used instead of the kind config"
	af := "use the dev-down section to bring the cluster down while in the dev environment"
	ag := "a makefile could be used for stage-up and stage-down but there are likely other tools"
	ah := "like ArgoCD that can be used for stage-up and stage-down"
	ai := "include the dev-status sections in order to keep awareness on the cluster during development"
	aj := "dev-status also includes the watch command in order to keep the status clean and up-to-date"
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
}
