terraform {
  required_providers {
    mongodb = {
      source = "therealkaban9/mongodb"
    }
  }
}

# Basic configuration with connection string
provider "mongodb" {
  connection_string = "mongodb://admin:password@localhost:27017/?authSource=admin"
}

# Configuration with timeout and retries
provider "mongodb" {
  connection_string = "mongodb://admin:password@localhost:27017/?authSource=admin"
  timeout           = 30
  max_retries       = 5
}

# Configuration using environment variables
# Set MONGODB_CONNECTION_STRING environment variable
provider "mongodb" {
  # connection_string will be read from MONGODB_CONNECTION_STRING
}

# MongoDB Atlas configuration
provider "mongodb" {
  connection_string = "mongodb+srv://username:password@cluster.mongodb.net/?retryWrites=true&w=majority"
}
