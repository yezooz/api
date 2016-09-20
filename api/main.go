package main

import (
	"gitlab.com/epicglue/api/api/api"
	"gitlab.com/epicglue/api/connection"
)

func main() {
	connection.SystemCheck()

	api.Run()
}
