// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package resources_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccUserResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccUserResourceConfig("tftest_user_db", "tftest_user", "password123"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mongodb_user.test", "username", "tftest_user"),
					resource.TestCheckResourceAttr("mongodb_user.test", "database", "tftest_user_db"),
					resource.TestCheckResourceAttr("mongodb_user.test", "id", "tftest_user_db/tftest_user"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "mongodb_user.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"password"}, // password can't be retrieved
			},
			// Update testing - change password and roles
			{
				Config: testAccUserResourceConfigMultipleRoles("tftest_user_db", "tftest_user", "newpassword456"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mongodb_user.test", "username", "tftest_user"),
					resource.TestCheckResourceAttr("mongodb_user.test", "database", "tftest_user_db"),
				),
			},
		},
	})
}

func testAccUserResourceConfig(dbName, username, password string) string {
	return fmt.Sprintf(`
resource "mongodb_database" "test" {
  name = %[1]q
}

resource "mongodb_user" "test" {
  username = %[2]q
  password = %[3]q
  database = mongodb_database.test.name

  roles {
    role     = "readWrite"
    database = mongodb_database.test.name
  }
}
`, dbName, username, password)
}

func testAccUserResourceConfigMultipleRoles(dbName, username, password string) string {
	return fmt.Sprintf(`
resource "mongodb_database" "test" {
  name = %[1]q
}

resource "mongodb_user" "test" {
  username = %[2]q
  password = %[3]q
  database = mongodb_database.test.name

  roles {
    role     = "readWrite"
    database = mongodb_database.test.name
  }

  roles {
    role     = "read"
    database = "admin"
  }
}
`, dbName, username, password)
}
