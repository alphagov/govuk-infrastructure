resource "google_project_iam_member" "data_engineer" {
  project = "govuk-knowledge-graph"
  role    = module.data_engineer_custom_role.role_name
  member  = "group:gcp-gds-data-engineers@digital.cabinet-office.gov.uk"
}