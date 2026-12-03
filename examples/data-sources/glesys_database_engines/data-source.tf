# glesys_database_engines datasource
data "glesys_database_engines" "all" {}

output "database-engines" {
  value = data.glesys_database_engines.all.engines
}
