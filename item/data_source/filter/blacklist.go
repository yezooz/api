package filter

import (
	"fmt"
	"github.com/yezooz/common/helpers"
	"github.com/yezooz/common/model"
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
