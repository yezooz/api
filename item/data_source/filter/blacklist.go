package filter

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/common/model"
	"fmt"
)

type BlacklistFilter struct {
	Ids []*model.Item
}

func (f *BlacklistFilter) BuildFilter() string {
	list := []string{}
	for _, item := range f.Ids {
		list = append(list, item.Hash)
	}

	if len(list) == 0 {
		return ""
	}

	return fmt.Sprintf(`{"not":{"ids":{"values":%s}}}`, helpers.FlattenArrayOfStrings(list))
}
