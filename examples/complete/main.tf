terraform {
  required_version = ">= 1.5.0"

  required_providers {
    mongodb = {
      source  = "registry.terraform.io/therealkaban9/mongodb"
    }
  }
}

provider "mongodb" {
  connection_string = var.mongodb_connection_string
}

# Create application database
resource "mongodb_database" "app" {
  name = var.database_name

  collation {
    locale   = "en_US"
    strength = 2
  }
}

# Create custom role for application service
resource "mongodb_role" "app_service" {
  role_name = "appServiceRole"
  database  = mongodb_database.app.name

  # Full access to application collections
  privileges {
    resource {
      database   = mongodb_database.app.name
      collection = ""
    }
    actions = [
      "find",
      "insert",
      "update",
      "remove",
      "createIndex",
      "dropIndex"
    ]
  }
}

# Create custom role for read-only analytics
resource "mongodb_role" "analytics_reader" {
  role_name = "analyticsReader"
  database  = mongodb_database.app.name

  privileges {
    resource {
      database   = mongodb_database.app.name
      collection = ""
    }
    actions = ["find"]
  }
}

# Create custom role for background jobs
resource "mongodb_role" "job_processor" {
  role_name = "jobProcessor"
  database  = mongodb_database.app.name

  # Access to jobs collection
  privileges {
    resource {
      database   = mongodb_database.app.name
      collection = "jobs"
    }
    actions = ["find", "update", "remove"]
  }

  # Read-only access to other collections
  inherited_roles {
    role     = "read"
    database = mongodb_database.app.name
  }
}

# Create application service user
resource "mongodb_user" "app_service" {
  username = "app_service"
  password = var.app_service_password
  database = mongodb_database.app.name

  roles {
    role     = mongodb_role.app_service.role_name
    database = mongodb_role.app_service.database
  }
}

# Create read-only user for analytics
resource "mongodb_user" "analytics" {
  username = "analytics_user"
  password = var.analytics_password
  database = mongodb_database.app.name

  roles {
    role     = mongodb_role.analytics_reader.role_name
    database = mongodb_role.analytics_reader.database
  }
}

# Create background job processor user
resource "mongodb_user" "job_processor" {
  username = "job_processor"
  password = var.job_processor_password
  database = mongodb_database.app.name

  roles {
    role     = mongodb_role.job_processor.role_name
    database = mongodb_role.job_processor.database
  }
}

# Create admin user with full access
resource "mongodb_user" "admin" {
  username = var.admin_username
  password = var.admin_password
  database = "admin"

  roles {
    role     = "dbOwner"
    database = mongodb_database.app.name
  }

  roles {
    role     = "userAdmin"
    database = mongodb_database.app.name
  }
}
