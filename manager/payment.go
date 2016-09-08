package manager

import (
	"bitbucket.org/epicglue/api/model"
	"github.com/dogenzaka/go-iap/appstore"
)

type Payment interface {
	Plans() []*model.Plan
	Pay(*model.Plan, *appstore.IAPRequest) error
}
