package main

import "fmt"

func main() {
	zz := "##################################################################################"
	aa := "Kubernetes is very much an event driven system"
	ab := "We ask it to deploy a pod that looks like 'this'"
	ac := "Kubernetes is supposed to figure out a way to do it, it is very asynchronous"
	ad := "There is no system inside kubernetes to notify when something fails"
	ae := "it is for this reason to include extra tooling that will have the ability to notify when this happens"
	af := "this project is going to use kustomize to provide the extra tooling nut there are many tools out there"
	ag := "tools such as Helm and knative can also provide the extra tooling"
	ah := "under the zarf folder is k8s and then base and dev, the base environment is configuration that is the same"
	ai := "regardless of whether we are deploying to dev or staging or production"
	aj := "under base is where the different pods are configured, in the base folder there will be a sales folder with two files"
	ak := "the first is the base-sales configuration yaml, the second is the kustomization yaml"
	al := "Namespace is a good thing to add to the file but it has to be added to every file"
	am := "if it is added to the command line as an argument it doesn't have to be added to a file"
	an := "adding it to the files though provides additional configuration context"
	ao := "the second section is the Deployment section and it is necessary to tell kubernetes how to deploy the pod"
	ap := "the next section is to determine the containers that will be running inside the pod"
	aq := "in order to run a container it will need an image, instead of hard-coding the image into this file"
	ar := "we will use a designator that will point to a kustomize variable, kustomize will then replace the variable"
	as := "in the image designation with the actual proper name of the image whatever it is"
	at := "at the very bottom we will add the service section which allows us to start to setup the networking"
	au := "the kustomization yaml is simply telling kubectl to include everything in the base-sales.yaml"
	av := "within the dev folders will include all the configuration options for deploying the image inside the dev environment"
	aw := "for the dev service yaml it will include just the very basic networking information"
	ax := "under the dev folder for sales the kustomization yaml will include the base resources"
	ay := "and it will patch the both the deploy and the service configurations to the base configuration"
	az := "in addition this is where the image variable is configured with the full image specification"
	ba := "within the make file it is important to include the dev-load section in order to tell kind to load the image from the local image store"
	bb := "once dev-load is completed it is time to apply the kustomizations and that is where kustomize and kubectl work together to deploy the pod"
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
	fmt.Println(aw)
	fmt.Println(ax)
	fmt.Println(ay)
	fmt.Println(az)
	fmt.Println(ba)
	fmt.Println(bb)
	fmt.Println(zz)
}
