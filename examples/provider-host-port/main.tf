terraform {
  required_providers {
    mongodb = {
      source = "registry.terraform.io/therealkaban9/mongodb"
    }
  }
}

# Example 2: Using individual host/port configuration
provider "mongodb" {
  host          = "localhost"
  port          = 27017
  username      = "admin"
  password      = "password"
  auth_database = "admin"
}

resource "mongodb_database" "example" {
  name = "example_db"
}
