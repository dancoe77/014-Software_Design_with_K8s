package main

import "fmt"

func main() {
	zz := "###############################################################################"
	aa := "Class uses kind for K8s but there are many options available"
	ab := "Excalidraw is a nice tool for using a whiteboard inside the IDE"
	ac := "kind will actually create a K8s cluster to be used by the project"
	ad := "We will be using one node to provide resources for the cluster in the dev environment"
	ae := "For production or staging we should using a minimum of three nodes"
	af := "the whole point of having multiple nodes is such that if a node dies, there are other nodes running the software"
	ag := "kind is providing the K8s but docker/podman is actually what is running the containers"
	ah := "inside K8s the containers will be running inside pods"
	ai := "in order for the container to be run we need to create an 'image'"
	aj := "the image runs inside a container but the pod sets the scope for deployment and service"
	ak := "while we have Sales and Metrics running in the same pod, it will be good to have the authentication running in a separate pod"
	al := "eventually we will need to run a database and for that it needs a new pod"
	am := "It is ok to run the database inside the cluster for the dev environment"
	an := "but it should be outside the cluster in both the staging and production environments"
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
	fmt.Println(zz)
}
