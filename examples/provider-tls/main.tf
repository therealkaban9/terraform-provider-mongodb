terraform {
  required_providers {
    mongodb = {
      source = "registry.terraform.io/therealkaban9/mongodb"
    }
  }
}

# Example 4: Using TLS/SSL connection (MongoDB Atlas or secured instance)
provider "mongodb" {
  host          = "cluster0.example.mongodb.net"
  username      = "admin"
  password      = var.mongodb_password
  auth_database = "admin"
  use_tls       = true
}

variable "mongodb_password" {
  description = "MongoDB password"
  type        = string
  sensitive   = true
}

resource "mongodb_database" "example" {
  name = "example_db"
}
