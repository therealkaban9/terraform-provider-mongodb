# Terraform Provider for MongoDB

A production-ready Terraform provider for managing MongoDB resources, including databases, users, and custom roles with granular permissions.

## Features

- **Database Management**: Create and manage MongoDB databases with collation settings
- **User Management**: Create users with role-based access control (RBAC)
- **Role Management**: Define custom roles with fine-grained privileges
- **Idempotent Operations**: Safe to run multiple times without side effects
- **Connection Pooling**: Efficient connection management with automatic retry
- **Error Handling**: Clear error messages with proper MongoDB error classification
- **Import Support**: Import existing MongoDB resources into Terraform state

## Resources

- `mongodb_database` - Manage MongoDB databases
- `mongodb_user` - Manage MongoDB users with authentication
- `mongodb_role` - Manage custom MongoDB roles

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.5.0
- [Go](https://golang.org/doc/install) >= 1.24.0
- MongoDB >= 4.4 (tested with MongoDB 7.0)

## Quick Start

### Installation

Add the provider to your Terraform configuration:

```hcl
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
```

### Basic Usage

```hcl
# Create a database
resource "mongodb_database" "app" {
  name = "my_application"
}

# Create a user with readWrite role
resource "mongodb_user" "app_user" {
  username = "app_service"
  password = var.app_password
  database = mongodb_database.app.name

  roles {
    role     = "readWrite"
    database = mongodb_database.app.name
  }
}

# Create a custom role
resource "mongodb_role" "custom_role" {
  role_name = "dataProcessor"
  database  = mongodb_database.app.name

  privileges {
    resource {
      database   = mongodb_database.app.name
      collection = "events"
    }
    actions = ["find", "insert", "update"]
  }
}
```

See the [examples](./examples) directory for more complete examples.

## Documentation

- [Provider Configuration](./docs/index.md)
- [mongodb_database Resource](./docs/resources/mongodb_database.md)
- [mongodb_user Resource](./docs/resources/mongodb_user.md)
- [mongodb_role Resource](./docs/resources/mongodb_role.md)
- [Testing Guide](./TESTING.md)

## Development

### Building the Provider

1. Clone the repository:

```bash
git clone https://github.com/hashicorp/terraform-provider-mongodb
cd terraform-provider-mongodb
```

2. Build the provider:

```bash
make build
```

This will create a binary in `bin/terraform-provider-mongodb`.

### Running Tests

#### Unit Tests

```bash
make testunit
```

#### Acceptance Tests

Start MongoDB with Docker:

```bash
make docker-up
```

Run acceptance tests:

```bash
make testacc
```

Or run both in one command:

```bash
make docker-test
```

Stop MongoDB:

```bash
make docker-down
```

See [TESTING.md](./TESTING.md) for detailed testing instructions.

### Local Development

1. Build the provider:

```bash
make build
```

2. Create `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "therealkaban9/mongodb" = "/path/to/terraform-provider-mongodb/bin"
  }

  direct {}
}
```

3. Run Terraform commands in your test configuration directory.

## Project Structure

```
.
├── cmd/
│   └── terraform-provider-mongodb/    # Main entry point
├── internal/
│   ├── client/                         # MongoDB client implementation
│   │   ├── client.go                   # Client interface and implementation
│   │   ├── errors.go                   # Error handling
│   │   └── mock_client.go              # Mock client for testing
│   ├── provider/                       # Provider implementation
│   │   ├── provider.go                 # Provider configuration
│   │   ├── resource_database.go        # Database resource
│   │   ├── resource_user.go            # User resource
│   │   └── resource_role.go            # Role resource
│   └── validators/                     # Custom validators
│       ├── mongodb_name.go             # Database/collection name validator
│       ├── connection_string.go        # Connection string validator
│       └── role_action.go              # Role action validator
├── examples/                           # Terraform configuration examples
│   ├── provider/                       # Provider examples
│   ├── resources/                      # Resource examples
│   └── complete/                       # Complete application example
├── docs/                               # Generated documentation
├── test/                               # Test utilities
├── docker-compose.yml                  # Local MongoDB for testing
├── GNUmakefile                         # Build and test commands
└── TESTING.md                          # Testing guide
```

## Architecture

### MongoDB Client

The provider uses a custom MongoDB client with the following features:

- **Interface-based design**: Easy to mock for testing
- **Connection pooling**: Efficient resource usage
- **Retry logic**: Automatic retry for transient errors with exponential backoff
- **Error classification**: Proper handling of duplicate keys, not found, auth errors
- **Graceful shutdown**: Clean connection cleanup

### Resource Implementation

All resources follow HashiCorp best practices:

- **Terraform Plugin Framework**: Modern framework with improved type safety
- **Idempotent operations**: Safe to run multiple times
- **Proper state management**: Accurate tracking of resource state
- **Import support**: Import existing resources
- **Plan modifiers**: RequiresReplace for immutable fields
- **Validators**: Input validation for MongoDB constraints

## Best Practices

1. **Use strong passwords**: Store passwords in secret management systems
2. **Least privilege**: Grant only required permissions to users and roles
3. **Environment variables**: Use `MONGODB_CONNECTION_STRING` instead of hardcoding
4. **Collation planning**: Database collation cannot be changed after creation
5. **Resource naming**: Use descriptive names for databases, users, and roles
6. **Regular testing**: Test configurations in non-production environments first

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass: `make test testacc`
6. Run linter: `make lint`
7. Format code: `make fmt`
8. Submit a pull request

## Support

- [GitHub Issues](https://github.com/hashicorp/terraform-provider-mongodb/issues)
- [MongoDB Documentation](https://www.mongodb.com/docs/)
- [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework)

## License

This provider is licensed under the Mozilla Public License 2.0. See [LICENSE](./LICENSE) for details.

## Acknowledgments

- Built with [Terraform Plugin Framework](https://github.com/hashicorp/terraform-plugin-framework)
- Uses [MongoDB Go Driver](https://github.com/mongodb/mongo-go-driver)
- Inspired by HashiCorp's provider best practices
