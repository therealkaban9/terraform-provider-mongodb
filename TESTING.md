# Testing Guide

This document provides instructions for testing the MongoDB Terraform Provider locally.

## Prerequisites

- Go 1.24.0 or later
- Docker and Docker Compose
- Make (optional, but recommended)
- Terraform 1.5.0 or later

## Quick Start

### 1. Start Local MongoDB Instance

```bash
make docker-up
```

This will start a MongoDB instance on `localhost:27017` with:
- Username: `admin`
- Password: `password`
- Authentication Database: `admin`

### 2. Run Unit Tests

```bash
make testunit
```

### 3. Run Acceptance Tests

```bash
make testacc
```

Or run tests with custom MongoDB connection:

```bash
MONGODB_CONNECTION_STRING="mongodb://admin:password@localhost:27017/?authSource=admin" make testacc
```

### 4. Run Full Test Suite with Docker

```bash
make docker-test
```

This command will:
1. Start MongoDB in Docker
2. Run all acceptance tests
3. Clean up and stop MongoDB

### 5. Stop MongoDB

```bash
make docker-down
```

## Manual Testing

### Set Up Provider for Local Development

1. Build the provider:

```bash
make build
```

2. Create a `~/.terraformrc` file with the following content:

```hcl
provider_installation {
  dev_overrides {
    "therealkaban9/mongodb" = "/path/to/terraform-provider-mongodb/bin"
  }

  direct {}
}
```

3. Create a test Terraform configuration:

```hcl
terraform {
  required_providers {
    mongodb = {
      source = "therealkaban9/mongodb"
    }
  }
}

provider "mongodb" {
  connection_string = "mongodb://admin:password@localhost:27017/?authSource=admin"
}

resource "mongodb_database" "test" {
  name = "testdb"
}

resource "mongodb_user" "test_user" {
  username = "testuser"
  password = "testpass"
  database = "testdb"

  roles {
    role     = "readWrite"
    database = "testdb"
  }
}

resource "mongodb_role" "custom_role" {
  role_name = "customRole"
  database  = "testdb"

  privileges {
    resource {
      database   = "testdb"
      collection = ""
    }
    actions = ["find", "insert", "update"]
  }

  inherited_roles {
    role     = "read"
    database = "testdb"
  }
}
```

4. Run Terraform commands:

```bash
terraform init
terraform plan
terraform apply
```

## Testing with MongoDB Atlas

You can also test against MongoDB Atlas:

```bash
MONGODB_CONNECTION_STRING="mongodb+srv://<username>:<password>@<cluster>.mongodb.net/?retryWrites=true&w=majority" make testacc
```

## Environment Variables

- `MONGODB_CONNECTION_STRING` - MongoDB connection string (required for tests)
- `MONGODB_DATABASE` - Default database for authentication (optional)
- `TF_ACC` - Set to `1` to run acceptance tests
- `TF_LOG` - Set to `DEBUG` or `TRACE` for verbose logging

## Writing Tests

### Unit Tests

Unit tests should be placed in `*_test.go` files next to the code they test. Example:

```go
func TestClientCreateDatabase(t *testing.T) {
    mockClient := client.NewMockClient()
    ctx := context.Background()

    err := mockClient.CreateDatabase(ctx, "testdb", nil)
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }

    db, err := mockClient.GetDatabase(ctx, "testdb")
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }
    if db.Name != "testdb" {
        t.Fatalf("expected database name 'testdb', got '%s'", db.Name)
    }
}
```

### Acceptance Tests

Acceptance tests should be placed in `internal/provider/*_test.go` files. Example:

```go
func TestAccDatabaseResource(t *testing.T) {
    resource.Test(t, resource.TestCase{
        PreCheck:                 func() { testAccPreCheck(t) },
        ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
        Steps: []resource.TestStep{
            // Create and Read testing
            {
                Config: testAccDatabaseResourceConfig("testdb"),
                Check: resource.ComposeAggregateTestCheckFunc(
                    resource.TestCheckResourceAttr("mongodb_database.test", "name", "testdb"),
                ),
            },
            // ImportState testing
            {
                ResourceName:      "mongodb_database.test",
                ImportState:       true,
                ImportStateVerify: true,
            },
        },
    })
}
```

## Troubleshooting

### MongoDB Connection Errors

If you encounter connection errors:

1. Check MongoDB is running: `docker ps`
2. Check MongoDB logs: `make docker-logs`
3. Test connection manually:
   ```bash
   docker exec -it terraform-mongodb-test mongosh -u admin -p password --authenticationDatabase admin
   ```

### Build Errors

If you encounter build errors:

1. Ensure Go 1.24.0 or later is installed: `go version`
2. Update dependencies: `go mod tidy`
3. Clean and rebuild: `make clean && make build`

### Test Failures

If tests fail:

1. Check MongoDB is accessible
2. Verify connection string is correct
3. Check for port conflicts (port 27017)
4. Review test logs for specific error messages

## CI/CD

Tests are automatically run on pull requests via GitHub Actions. The workflow:

1. Starts MongoDB in Docker
2. Runs unit tests
3. Runs acceptance tests
4. Reports coverage

See `.github/workflows/test.yml` for configuration.
