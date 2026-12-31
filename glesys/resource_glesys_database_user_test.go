package glesys

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccGlesysDatabaseUser_basic(t *testing.T) {
	resourceName := "glesys_database_user.test"
	instanceName := randomName("tf-acc-", 6)
	dbName := "tfacc" + acctest.RandString(6)
	username := "tfacc" + acctest.RandString(6)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testGlesysAccProviderFactories,
		Steps: []resource.TestStep{
			{
				// User without permissions, API defaults are kept without a diff
				Config: testAccGlesysDatabaseUserConfig(instanceName, dbName, username, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "username", username),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttrSet(resourceName, "password"),
					resource.TestCheckResourceAttrPair(resourceName, "instanceid", "glesys_database.test", "id"),
				),
			},
			{
				// Grant READ on the instance database
				Config: testAccGlesysDatabaseUserConfig(instanceName, dbName, username, "READ"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "username", username),
					resource.TestCheckResourceAttr(resourceName, "permission.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "permission.*.databaseid", "glesys_database_instancedb.test", "id"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "permission.*", map[string]string{"permission": "READ"}),
				),
			},
			{
				// Change to WRITE
				Config: testAccGlesysDatabaseUserConfig(instanceName, dbName, username, "WRITE"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "permission.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "permission.*", map[string]string{"permission": "WRITE"}),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccGlesysDatabaseChildImportID(resourceName),
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func testAccGlesysDatabaseUserConfig(instanceName, dbName, username, permission string) string {
	permissionBlock := ""
	if permission != "" {
		permissionBlock = fmt.Sprintf(`
  permission {
    databaseid = glesys_database_instancedb.test.id
    permission = "%s"
  }`, permission)
	}

	return testAccGlesysDatabaseInstanceDBConfig(instanceName, dbName) + fmt.Sprintf(`
resource "glesys_database_user" "test" {
  instanceid = glesys_database.test.id
  username   = "%s"
%s
}
`, username, permissionBlock)
}
