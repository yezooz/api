package main

import (
	"bitbucket.org/epicglue/api/api"
	. "bitbucket.org/epicglue/connection"
)

func main() {
	SystemCheck()

	api.Run()
}
