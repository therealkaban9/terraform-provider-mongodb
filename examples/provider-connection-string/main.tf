terraform {
  required_providers {
    mongodb = {
      source = "registry.terraform.io/therealkaban9/mongodb"
    }
  }
}

# Example 1: Using connection string directly
provider "mongodb" {
  connection_string = "mongodb://admin:password@localhost:27017/?authSource=admin"
}

resource "mongodb_database" "example" {
  name = "example_db"
}
