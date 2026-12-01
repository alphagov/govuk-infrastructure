module "root-dns-ephemeral" {
  source = "github.com/alphagov/terraform-govuk-tfe-workspacer"

  organization        = var.organization
  workspace_name      = "root-dns-ephemeral"
  workspace_desc      = "Internal and external DNS zones for ephemeral environment"
  workspace_tags      = ["ephemeral", "root-dns", "aws"]
  terraform_version   = var.terraform_version
  execution_mode      = "remote"
  working_directory   = "/terraform/deployments/root-dns/"
  trigger_patterns    = ["/terraform/deployments/root-dns/**/*"]
  global_remote_state = true

  project_name = "govuk-infrastructure"
  vcs_repo = {
    identifier     = "alphagov/govuk-infrastructure"
    branch         = "main"
    oauth_token_id = data.tfe_oauth_client.github.oauth_token_id
  }

  team_access = {
    "GOV.UK Non-Production (r/o)" = "write"
    "GOV.UK Production"           = "write"
  }

  variable_set_ids = [
    local.aws_credentials["test"],
    module.variable-set-ephemeral.id
  ]
}

module "root-dns-integration" {
  source = "github.com/alphagov/terraform-govuk-tfe-workspacer"

  organization      = var.organization
  workspace_name    = "root-dns-integration"
  workspace_desc    = "Internal and external DNS zones for integration environment"
  workspace_tags    = ["integration", "root-dns", "aws"]
  terraform_version = var.terraform_version
  execution_mode    = "remote"
  working_directory = "/terraform/deployments/root-dns/"
  trigger_patterns = [
    "/terraform/deployments/root-dns/**/*",
    "/terraform/variables/integration/common.tfvars",
    "/terraform/variables/variables-common.tf",
    "/terraform/variables/integration/root-dns.tfvars"
  ]
  global_remote_state = true

  project_name = "govuk-infrastructure"
  vcs_repo = {
    identifier     = "alphagov/govuk-infrastructure"
    branch         = "main"
    oauth_token_id = data.tfe_oauth_client.github.oauth_token_id
  }

  team_access = {
    "GOV.UK Non-Production (r/o)" = "write"
    "GOV.UK Production"           = "write"
  }

  tfvars_files = [
    "integration/common.tfvars",
    "integration/root-dns.tfvars"
  ]

  variable_set_ids = [
    local.aws_credentials["integration"],
    local.gcp_credentials["integration"]
  ]
}

module "root-dns-staging" {
  source = "github.com/alphagov/terraform-govuk-tfe-workspacer"

  organization      = var.organization
  workspace_name    = "root-dns-staging"
  workspace_desc    = "Internal and external DNS zones for staging environment"
  workspace_tags    = ["staging", "root-dns", "aws"]
  terraform_version = var.terraform_version
  execution_mode    = "remote"
  working_directory = "/terraform/deployments/root-dns/"
  trigger_patterns = [
    "/terraform/deployments/root-dns/**/*",
    "/terraform/variables/staging/common.tfvars",
    "/terraform/variables/variables-common.tf",
    "/terraform/variables/staging/root-dns.tfvars"
  ]
  global_remote_state = true

  project_name = "govuk-infrastructure"
  vcs_repo = {
    identifier     = "alphagov/govuk-infrastructure"
    branch         = "main"
    oauth_token_id = data.tfe_oauth_client.github.oauth_token_id
  }

  team_access = {
    "GOV.UK Production" = "write"
  }

  tfvars_files = [
    "staging/common.tfvars",
    "staging/root-dns.tfvars"
  ]

  variable_set_ids = [
    local.aws_credentials["staging"],
    local.gcp_credentials["staging"]
  ]
}

module "root-dns-production" {
  source = "github.com/alphagov/terraform-govuk-tfe-workspacer"

  speculative_enabled = false

  organization      = var.organization
  workspace_name    = "root-dns-production"
  workspace_desc    = "Internal and external DNS zones for production environment"
  workspace_tags    = ["production", "root-dns", "aws"]
  terraform_version = var.terraform_version
  execution_mode    = "remote"
  working_directory = "/terraform/deployments/root-dns/"
  trigger_patterns = [
    "/terraform/deployments/root-dns/**/*",
    "/terraform/variables/production/common.tfvars",
    "/terraform/variables/variables-common.tf",
    "/terraform/variables/production/root-dns.tfvars"
  ]
  global_remote_state = true

  project_name = "govuk-infrastructure"
  vcs_repo = {
    identifier     = "alphagov/govuk-infrastructure"
    branch         = "main"
    oauth_token_id = data.tfe_oauth_client.github.oauth_token_id
  }

  team_access = {
    "GOV.UK Production" = "write"
  }

  tfvars_files = [
    "production/common.tfvars",
    "production/root-dns.tfvars"
  ]

  variable_set_ids = [
    local.aws_credentials["production"],
    local.gcp_credentials["production"]
  ]
}
