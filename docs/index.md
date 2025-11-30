---
page_title: "MongoDB Provider"
description: |-
  Terraform provider for managing MongoDB resources including databases, users, and roles.
---

# MongoDB Provider

The MongoDB provider allows you to manage MongoDB resources using Terraform. It supports creating and managing databases, users, and custom roles with granular permissions.

## Features

- **Database Management**: Create and manage MongoDB databases with collation settings
- **User Management**: Create users with role-based access control
- **Role Management**: Define custom roles with specific privileges
- **Idempotent Operations**: Safe to run multiple times
- **Connection Pooling**: Efficient connection management with retry logic

## Example Usage

### Basic Configuration

```terraform
terraform {
  required_providers {
    mongodb = {
      source = "therealkaban9/mongodb"
      version = "~> 1.0"
    }
  }
}

provider "mongodb" {
  connection_string = "mongodb://admin:password@localhost:27017/?authSource=admin"
}

resource "mongodb_database" "example" {
  name = "my_database"
}

resource "mongodb_user" "example" {
  username = "app_user"
  password = "secure_password"
  database = "my_database"

  roles {
    role     = "readWrite"
    database = "my_database"
  }
}
```

### MongoDB Atlas Configuration

```terraform
provider "mongodb" {
  connection_string = "mongodb+srv://username:password@cluster.mongodb.net/?retryWrites=true&w=majority"
}
```

### Using Environment Variables

```terraform
provider "mongodb" {
  # connection_string will be read from MONGODB_CONNECTION_STRING environment variable
}
```

```bash
export MONGODB_CONNECTION_STRING="mongodb://admin:password@localhost:27017/?authSource=admin"
terraform apply
```

## Schema

### Optional

- `connection_string` (String, Sensitive) MongoDB connection string. Can also be set via `MONGODB_CONNECTION_STRING` environment variable. Must start with `mongodb://` or `mongodb+srv://`.

- `database` (String) Default database for authentication. Can also be set via `MONGODB_DATABASE` environment variable.

- `timeout` (Number) Connection timeout in seconds. Defaults to 10 seconds.

- `max_retries` (Number) Maximum number of retries for transient errors. Defaults to 3.

## Authentication

The provider supports MongoDB's standard authentication mechanisms through the connection string:

### SCRAM Authentication (Recommended)

```terraform
provider "mongodb" {
  connection_string = "mongodb://username:password@host:27017/?authSource=admin"
}
```

### MongoDB Atlas

```terraform
provider "mongodb" {
  connection_string = "mongodb+srv://username:password@cluster.mongodb.net/?retryWrites=true&w=majority"
}
```

### Local Development (No Authentication)

```terraform
provider "mongodb" {
  connection_string = "mongodb://localhost:27017"
}
```

## Connection String Format

The connection string must follow MongoDB's [connection string format](https://www.mongodb.com/docs/manual/reference/connection-string/):

```
mongodb://[username:password@]host[:port][/[defaultauthdb][?options]]
```

Or for MongoDB Atlas (SRV):

```
mongodb+srv://[username:password@]host[/[defaultauthdb][?options]]
```

### Common Options

- `authSource=admin` - Specify the authentication database
- `retryWrites=true` - Enable automatic retry for write operations
- `w=majority` - Write concern level
- `ssl=true` - Enable SSL/TLS connection
- `tls=true` - Enable TLS connection (MongoDB 4.2+)

## Testing Locally

For local development and testing:

1. Start MongoDB with Docker:

```bash
docker run -d \
  --name mongodb \
  -p 27017:27017 \
  -e MONGO_INITDB_ROOT_USERNAME=admin \
  -e MONGO_INITDB_ROOT_PASSWORD=password \
  mongo:7.0
```

2. Configure provider:

```terraform
provider "mongodb" {
  connection_string = "mongodb://admin:password@localhost:27017/?authSource=admin"
}
```

See [TESTING.md](https://github.com/hashicorp/terraform-provider-mongodb/blob/main/TESTING.md) for detailed testing instructions.

## Resources

- [mongodb_database](resources/mongodb_database.md) - Manage MongoDB databases
- [mongodb_user](resources/mongodb_user.md) - Manage MongoDB users
- [mongodb_role](resources/mongodb_role.md) - Manage MongoDB custom roles

## Support

- [GitHub Issues](https://github.com/therealkaban9/terraform-provider-mongodb/issues)
- [MongoDB Documentation](https://www.mongodb.com/docs/)
