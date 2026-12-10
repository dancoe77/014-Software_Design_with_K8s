package main

import "fmt"

func main() {
	zz := "############################################################################"
	aa := "Under zarf folder add the docker folder which the docker files will go into"
	ab := "While the services could go into one dockerfile it is easier to debug if we separate them"
	ac := "for three to five services it is ok to separate the docker files"
	ad := "for larger numbers though it becomes unmaintainable"
	ae := "the third line is important because it disables all C libraries that might get imported into the image"
	af := "ARG BUILD_REF is an argument that gets passed in so there is data that is built into the image"
	ag := "by vendoring the dependencies we can use COPY . /service to get all the source code"
	ah := "by adding a dockerignore file we can exclude any directories that we don't need during the copy command"
	ai := "next is to build the image and that is where WORKDIR and RUN go build commands belong"
	aj := "in the main.go file is the line var build and it is important to version the software"
	ak := "it is important to know what source code was used to build the image and that is done by using the version"
	al := "make sure to add this build version as a log INFO entry so that we get the version in the log on build"
	am := "the BUILD_REF is the info whether it is a tag or a version number or something else"
	an := "that tells us what source code was used when building the image"
	ao := "lastly use include the base image whether it is alpine or ubi9"
	ap := "since docker uses root to run the base image might run as root as well, use RUN addgroup to restrict the access"
	aq := "when copying the source code use chown to restrict the source code"
	ar := "with the dockerfile completed, we need to add the build commands to the makefile"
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
	fmt.Println(zz)
}
