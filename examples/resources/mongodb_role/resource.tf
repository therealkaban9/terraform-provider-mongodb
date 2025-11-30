# Basic custom role
resource "mongodb_role" "app_writer" {
  role_name = "applicationWriter"
  database  = "production"

  privileges {
    resource {
      database   = "production"
      collection = "users"
    }
    actions = ["find", "insert", "update"]
  }
}

# Role with multiple privileges
resource "mongodb_role" "data_processor" {
  role_name = "dataProcessor"
  database  = "analytics"

  privileges {
    resource {
      database   = "analytics"
      collection = "events"
    }
    actions = ["find", "insert", "update", "remove"]
  }

  privileges {
    resource {
      database   = "analytics"
      collection = "metrics"
    }
    actions = ["find", "insert"]
  }
}

# Role with inherited roles
resource "mongodb_role" "advanced_analyst" {
  role_name = "advancedAnalyst"
  database  = "analytics"

  privileges {
    resource {
      database   = "analytics"
      collection = "reports"
    }
    actions = ["insert", "update", "remove"]
  }

  inherited_roles {
    role     = "read"
    database = "analytics"
  }
}

# Database-wide role
resource "mongodb_role" "db_manager" {
  role_name = "databaseManager"
  database  = "application"

  privileges {
    resource {
      database   = "application"
      collection = ""  # All collections
    }
    actions = [
      "find",
      "insert",
      "update",
      "remove",
      "createCollection",
      "dropCollection",
      "createIndex",
      "dropIndex"
    ]
  }
}

# Cluster-level role
resource "mongodb_role" "cluster_monitor" {
  role_name = "customClusterMonitor"
  database  = "admin"

  privileges {
    resource {
      cluster = true
    }
    actions = [
      "serverStatus",
      "listDatabases",
      "dbStats",
      "connPoolStats"
    ]
  }
}
