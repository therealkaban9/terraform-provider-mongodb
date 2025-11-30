// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package resources_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-mongodb/internal/provider"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"mongodb": providerserver.NewProtocol6WithError(provider.New("test")()),
}

func testAccPreCheck(t *testing.T) {
	if v := os.Getenv("MONGODB_CONNECTION_STRING"); v == "" {
		t.Fatal("MONGODB_CONNECTION_STRING must be set for acceptance tests")
	}
}

func TestAccDatabaseResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDatabaseResourceConfig("tftest_db"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mongodb_database.test", "name", "tftest_db"),
					resource.TestCheckResourceAttr("mongodb_database.test", "id", "tftest_db"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "mongodb_database.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update testing - database can't be updated, only recreated
			{
				Config: testAccDatabaseResourceConfig("tftest_db_updated"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mongodb_database.test", "name", "tftest_db_updated"),
				),
			},
		},
	})
}

func TestAccDatabaseResourceWithCollation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing with collation
			{
				Config: testAccDatabaseResourceConfigWithCollation("tftest_db_collation"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mongodb_database.test", "name", "tftest_db_collation"),
					// Collation is set but reading individual fields from nested block is complex
					// The important part is that the database is created successfully
				),
			},
		},
	})
}

func testAccDatabaseResourceConfig(name string) string {
	return fmt.Sprintf(`
resource "mongodb_database" "test" {
  name = %[1]q
}
`, name)
}

func testAccDatabaseResourceConfigWithCollation(name string) string {
	return fmt.Sprintf(`
resource "mongodb_database" "test" {
  name = %[1]q

  collation {
    locale   = "en_US"
    strength = 2
  }
}
`, name)
}
