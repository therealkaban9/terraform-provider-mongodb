# Basic database
resource "mongodb_database" "simple" {
  name = "my_application"
}

# Database with collation
resource "mongodb_database" "with_collation" {
  name = "multilingual_app"

  collation {
    locale   = "en_US"
    strength = 2
  }
}

# Database with advanced collation settings
resource "mongodb_database" "french" {
  name = "french_application"

  collation {
    locale           = "fr"
    strength         = 1
    case_first       = "upper"
    numeric_ordering = true
  }
}
