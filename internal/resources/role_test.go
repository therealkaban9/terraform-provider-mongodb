// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package resources_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRoleResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccRoleResourceConfig("tftest_role_db", "tftest_custom_role"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mongodb_role.test", "role_name", "tftest_custom_role"),
					resource.TestCheckResourceAttr("mongodb_role.test", "database", "tftest_role_db"),
					resource.TestCheckResourceAttr("mongodb_role.test", "id", "tftest_role_db/tftest_custom_role"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "mongodb_role.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Reapply to verify no changes (actions order consistency)
			{
				Config: testAccRoleResourceConfig("tftest_role_db", "tftest_custom_role"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mongodb_role.test", "role_name", "tftest_custom_role"),
				),
				PlanOnly: false,
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccRoleResourceConfig(dbName, roleName string) string {
	return fmt.Sprintf(`
resource "mongodb_database" "test" {
  name = %[1]q
}

resource "mongodb_role" "test" {
  role_name = %[2]q
  database  = mongodb_database.test.name

  privileges {
    resource {
      database   = mongodb_database.test.name
      collection = "users"
    }
    actions = ["find", "insert", "update"]
  }
}
`, dbName, roleName)
}

func testAccRoleResourceConfigWithInheritedRoles(dbName, roleName string) string {
	return fmt.Sprintf(`
resource "mongodb_database" "test" {
  name = %[1]q
}

resource "mongodb_role" "test" {
  role_name = %[2]q
  database  = mongodb_database.test.name

  privileges {
    resource {
      database   = mongodb_database.test.name
      collection = "users"
    }
    actions = ["find", "insert", "update", "remove"]
  }

  privileges {
    resource {
      database   = mongodb_database.test.name
      collection = "logs"
    }
    actions = ["insert"]
  }

  inherited_roles {
    role     = "read"
    database = mongodb_database.test.name
  }
}
`, dbName, roleName)
}
