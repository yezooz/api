// +build integration

package item_store_elasticsearch

import (
	"bitbucket.org/epicglue/common/model"
	"bitbucket.org/epicglue/common/test_helper"
	"testing"
)

func TestGlue(t *testing.T) {
	tempItem := test_helper.TestItem()

	// TODO: index

	tempItems := model.Items{}
	tempItems.AddItem(tempItem)

	// TODO: check if item is not glued in ES

	//manager := item_manager.NewDefaultItemManager(1)
	//manager.Glue(tempItems)

	// TODO: check if item is glued in ES
}

func TestUnglue(t *testing.T) {

}
