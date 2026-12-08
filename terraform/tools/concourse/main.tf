module "database" {
  source           = "./modules/database"
  environment_name = var.environment_name
  database_subnet_ids = data.tfe_outputs.networking.nonsensitive_values.concourse_database_subnet_ids
}