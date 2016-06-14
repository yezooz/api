package robot

import (
	"github.com/yezooz/api/common/config"
	"github.com/yezooz/api/common/helpers"
)

var (
	log  = helpers.GetLogger("worker")
	conf = config.LoadConfig()
)

// fetch tasks queue
// process tasks queue

// spawn index/update tasks directly
