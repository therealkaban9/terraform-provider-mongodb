---
page_title: "MongoDB Provider"
description: |-
  Terraform provider for managing MongoDB resources including databases, users, and roles.
subcategory: "Compute"
---

# MongoDB Provider

The MongoDB provider allows you to manage MongoDB resources using Terraform. It supports creating and managing databases, users, and custom roles with granular permissions.

## Features

- **Database Management**: Create and manage MongoDB databases with collation settings
- **User Management**: Create users with role-based access control
- **Role Management**: Define custom roles with specific privileges
- **Flexible Connection**: Connect using connection string or individual parameters (host, port, credentials)
- **Environment Variables**: Configure using environment variables for CI/CD pipelines
- **TLS/SSL Support**: Secure connections to MongoDB Atlas and other TLS-enabled instances
- **Idempotent Operations**: Safe to run multiple times
- **Connection Pooling**: Efficient connection management with retry logic

## Example Usage

### Method 1: Connection String (Recommended)

```terraform
terraform {
  required_providers {
    mongodb = {
      source  = "therealkaban9/mongodb"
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
```

### Method 2: Individual Parameters

```terraform
provider "mongodb" {
  host          = "localhost"
  port          = 27017
  username      = "admin"
  password      = "password"
  auth_database = "admin"
}

resource "mongodb_database" "example" {
  name = "my_database"
}
```

### MongoDB Atlas with TLS

```terraform
provider "mongodb" {
  host          = "cluster0.example.mongodb.net"
  username      = var.mongodb_username
  password      = var.mongodb_password
  auth_database = "admin"
  use_tls       = true
}
```

Or using connection string:

```terraform
provider "mongodb" {
  connection_string = "mongodb+srv://username:password@cluster.mongodb.net/?retryWrites=true&w=majority"
}
```

### Using Environment Variables

```terraform
provider "mongodb" {
  # All configuration will be read from environment variables
}
```

```bash
export MONGODB_HOST=localhost
export MONGODB_PORT=27017
export MONGODB_USERNAME=admin
export MONGODB_PASSWORD=password
export MONGODB_AUTH_DATABASE=admin
terraform apply
```

## Argument Reference

### Optional

- `connection_string` (String, Sensitive) MongoDB connection string (e.g., `mongodb://localhost:27017` or `mongodb+srv://cluster.mongodb.net`). Can also be set via `MONGODB_CONNECTION_STRING` environment variable. Mutually exclusive with host/port configuration.

- `host` (String) MongoDB server hostname or IP address. Can also be set via `MONGODB_HOST` environment variable. Used when connection_string is not provided.

- `port` (Number) MongoDB server port. Defaults to 27017. Can also be set via `MONGODB_PORT` environment variable.

- `username` (String) Username for MongoDB authentication. Can also be set via `MONGODB_USERNAME` environment variable.

- `password` (String, Sensitive) Password for MongoDB authentication. Can also be set via `MONGODB_PASSWORD` environment variable.

- `auth_database` (String) Database to use for authentication. Defaults to 'admin'. Can also be set via `MONGODB_AUTH_DATABASE` environment variable.

- `use_tls` (Boolean) Enable TLS/SSL connection. Defaults to false. Can also be set via `MONGODB_USE_TLS` environment variable.

- `timeout` (Number) Connection timeout in seconds. Defaults to 10 seconds.

- `max_retries` (Number) Maximum number of retries for transient errors. Defaults to 3.

## Configuration Methods

The provider supports two configuration methods:

### Connection String

Use a full MongoDB connection string. This is the recommended method for most use cases.

**Pros:**
- Simple and concise
- Supports all MongoDB connection options
- Standard MongoDB format

**Example:**
```terraform
provider "mongodb" {
  connection_string = "mongodb://admin:password@localhost:27017/?authSource=admin&ssl=true"
}
```

### Individual Parameters

Specify connection details as separate parameters. Useful when you want to use variables or environment variables for different parts of the connection.

**Pros:**
- More granular control
- Easier to use with separate variables
- Clear separation of credentials

**Example:**
```terraform
provider "mongodb" {
  host          = var.mongodb_host
  port          = var.mongodb_port
  username      = var.mongodb_username
  password      = var.mongodb_password
  auth_database = "admin"
  use_tls       = var.use_tls
}
```

**Note:** The `connection_string` and `host/port` methods are mutually exclusive. If you provide a `connection_string`, the individual parameters will be ignored.

## Environment Variables

All provider configuration can be set using environment variables:

| Argument | Environment Variable |
|----------|---------------------|
| `connection_string` | `MONGODB_CONNECTION_STRING` |
| `host` | `MONGODB_HOST` |
| `port` | `MONGODB_PORT` |
| `username` | `MONGODB_USERNAME` |
| `password` | `MONGODB_PASSWORD` |
| `auth_database` | `MONGODB_AUTH_DATABASE` |
| `use_tls` | `MONGODB_USE_TLS` |

Configuration precedence (highest to lowest):
1. Terraform configuration
2. Environment variables
3. Default values

## Authentication

The provider supports MongoDB's standard authentication mechanisms:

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

2. Configure provider (choose one method):

**Method A - Connection String:**
```terraform
provider "mongodb" {
  connection_string = "mongodb://admin:password@localhost:27017/?authSource=admin"
}
```

**Method B - Individual Parameters:**
```terraform
provider "mongodb" {
  host          = "localhost"
  port          = 27017
  username      = "admin"
  password      = "password"
  auth_database = "admin"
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
