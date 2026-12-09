module "data_engineer_custom_role" {
  source = "git::https://github.com/alphagov/govuk-data-infrastructure.git//modules/gds-data-eng-role?ref=main"

  project_id = "govuk-knowledge-graph"
}
