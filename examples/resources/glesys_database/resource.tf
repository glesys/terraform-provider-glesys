# engineversion forces a new database when it changes, so pin it.
# Use the glesys_database_engines data source to find the versions
# that can be used to create a database, and to check the pinned one.
data "glesys_database_engines" "all" {}

resource "glesys_database" "mydb" {
  datacenterkey = "dc-fbg1"
  name          = "tf-test1"
  engine        = "mysql"
  engineversion = "8.4"
  plankey       = "plan-1core-4gib-25gib"
  allowlist     = ["127.0.0.1", "127.0.0.2"]

  lifecycle {
    precondition {
      condition = contains(
        one([for e in data.glesys_database_engines.all.engines : e.versions if e.engine == "mysql"]),
        "8.4",
      )
      error_message = "MySQL 8.4 can no longer be used to create a database."
    }
  }
}
