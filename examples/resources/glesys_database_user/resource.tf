resource "glesys_database" "mydb" {
  datacenterkey = "dc-fbg1"
  name          = "tf-test1"
  engine        = "mysql"
  engineversion = "8.4"
  plankey       = "plan-1core-4gib-25gib"
  allowlist     = ["127.0.0.1", "127.0.0.2"]
}

resource "glesys_database_instancedb" "appdb" {
  instanceid = glesys_database.mydb.id
  name       = "appdb"
}

resource "glesys_database_instancedb" "reportsdb" {
  instanceid = glesys_database.mydb.id
  name       = "reports"
}

# Create an additional user, permissions are optional
resource "glesys_database_user" "basic" {
  instanceid = glesys_database.mydb.id
  username   = "basicuser"
}

# Create an additional user with write access to appdb and read access to reports
resource "glesys_database_user" "appuser" {
  instanceid = glesys_database.mydb.id
  username   = "appuser"

  permission {
    databaseid = glesys_database_instancedb.appdb.id
    permission = "WRITE"
  }

  permission {
    databaseid = glesys_database_instancedb.reportsdb.id
    permission = "READ"
  }
}

output "appuser_password" {
  value     = glesys_database_user.appuser.password
  sensitive = true
}
