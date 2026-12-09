module "database" {
  source           = "./modules/database"
  environment_name = var.environment_name

  vpc_id                      = data.tfe_outputs.networking.nonsensitive_values.vpc_id
  database_subnet_ids         = data.tfe_outputs.networking.nonsensitive_values.concourse_database_subnet_ids
  database_security_group_ids = [data.tfe_outputs.networking.nonsensitive_values.concourse_database_security_group_id]
}

