package glesys

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceGlesysDatabaseEngines_Basic(t *testing.T) {
	dataName := "data.glesys_database_engines.all"

	resource.UnitTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testGlesysAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `data "glesys_database_engines" "all" {}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs(dataName, "engines.*", map[string]string{
						"engine": "mysql",
					}),
					resource.TestCheckResourceAttrSet(dataName, "engines.0.versions.0"),
				),
			},
		},
	})
}
