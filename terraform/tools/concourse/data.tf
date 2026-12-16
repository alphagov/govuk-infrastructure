data "aws_region" "current" {}

data "aws_caller_identity" "current" {}

data "tfe_outputs" "cluster_init" {
  organization = "govuk"
  workspace    = "cluster-init-concourse"
}

data "tfe_outputs" "networking" {
  organization = "govuk"
  workspace    = "networking-concourse"
}

