package main

import (
	"github.com/yezooz/api/api/api"
	. "github.com/yezooz/api/connection"
)

func main() {
	SystemCheck()

	api.Run()
}
