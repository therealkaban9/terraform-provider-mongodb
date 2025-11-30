terraform {
  required_providers {
    mongodb = {
      source = "registry.terraform.io/therealkaban9/mongodb"
    }
  }
}

# Example 3: Using environment variables
# Set the following environment variables:
# export MONGODB_HOST=localhost
# export MONGODB_PORT=27017
# export MONGODB_USERNAME=admin
# export MONGODB_PASSWORD=password
# export MONGODB_AUTH_DATABASE=admin

provider "mongodb" {
  # Configuration will be read from environment variables
}

resource "mongodb_database" "example" {
  name = "example_db"
}
