package glesys

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccGlesysDatabaseInstanceDB_basic(t *testing.T) {
	resourceName := "glesys_database_instancedb.test"
	instanceName := randomName("tf-acc-", 6)
	dbName := "tfacc" + acctest.RandString(6)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testGlesysAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccGlesysDatabaseInstanceDBConfig(instanceName, dbName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", dbName),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttrPair(resourceName, "instanceid", "glesys_database.test", "id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccGlesysDatabaseChildImportID(resourceName),
			},
		},
	})
}

// testAccGlesysDatabaseChildImportID builds the "<instanceid>,<id>" import ID.
func testAccGlesysDatabaseChildImportID(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("resource not found: %s", resourceName)
		}
		return fmt.Sprintf("%s,%s", rs.Primary.Attributes["instanceid"], rs.Primary.ID), nil
	}
}

func testAccGlesysDatabaseInstanceConfig(instanceName string) string {
	return fmt.Sprintf(`
resource "glesys_database" "test" {
  datacenterkey = "dc-fbg1"
  name          = "%s"
  engine        = "mysql"
  engineversion = "8.4"
  plankey       = "plan-1core-4gib-25gib"
  allowlist     = ["127.0.0.1"]
}
`, instanceName)
}

func testAccGlesysDatabaseInstanceDBConfig(instanceName, dbName string) string {
	return testAccGlesysDatabaseInstanceConfig(instanceName) + fmt.Sprintf(`
resource "glesys_database_instancedb" "test" {
  instanceid = glesys_database.test.id
  name       = "%s"
}
`, dbName)
}
