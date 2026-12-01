data "aws_region" "current" {}

data "aws_caller_identity" "current" {}

data "tfe_outputs" "networking" {
  organization = "govuk"
  workspace    = "networking-concourse"
}

data "tfe_outputs" "cluster_init" {
  organization = "govuk"
  workspace    = "cluster-init-concourse"
}

data "terraform_remote_state" "account_wide" {
  backend = "s3"

  config = {
    key    = "terraform/tools/account-wide.tfstate"
    bucket = "govuk-tools-state-files"
    region = "eu-west-1"

    use_lockfile = true
  }
}
