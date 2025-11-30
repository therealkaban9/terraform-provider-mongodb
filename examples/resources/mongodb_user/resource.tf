# Basic user with readWrite role
resource "mongodb_user" "app_user" {
  username = "app_service"
  password = "secure_password_123"
  database = "my_database"

  roles {
    role     = "readWrite"
    database = "my_database"
  }
}

# User with multiple roles
resource "mongodb_user" "multi_role" {
  username = "data_analyst"
  password = var.analyst_password
  database = "admin"

  roles {
    role     = "read"
    database = "production"
  }

  roles {
    role     = "read"
    database = "analytics"
  }

  roles {
    role     = "readWrite"
    database = "reports"
  }
}

# Admin user
resource "mongodb_user" "admin" {
  username = "db_admin"
  password = var.admin_password
  database = "admin"

  roles {
    role     = "dbAdminAnyDatabase"
    database = "admin"
  }

  roles {
    role     = "readWriteAnyDatabase"
    database = "admin"
  }
}

# User with custom role
resource "mongodb_user" "custom_role_user" {
  username = "processor"
  password = var.processor_password
  database = "jobs"

  roles {
    role     = mongodb_role.job_processor.role_name
    database = mongodb_role.job_processor.database
  }
}
