data "tls_certificate" "tfc_certificate" {
  url = "https://${var.tfc_hostname}"
}

resource "aws_iam_openid_connect_provider" "tfc_provider" {
  url             = data.tls_certificate.tfc_certificate.url
  client_id_list  = ["aws.workload.identity"]
  thumbprint_list = [data.tls_certificate.tfc_certificate.certificates[0].sha1_fingerprint]
}

data "aws_iam_policy_document" "tfc_role" {
  statement {
    principals {
      identifiers = [aws_iam_openid_connect_provider.tfc_provider.arn]
      type        = "Federated"
    }
    actions = ["sts:AssumeRoleWithWebIdentity"]
    condition {
      test     = "StringEquals"
      variable = "${var.tfc_hostname}:aud"
      values   = [one(aws_iam_openid_connect_provider.tfc_provider.client_id_list)]
    }
    condition {
      test     = "StringLike"
      variable = "${var.tfc_hostname}:sub"
      values   = ["organization:${var.tfc_organization_name}:project:*:workspace:*:run_phase:*"]
    }
  }
}

resource "aws_iam_role" "tfc_role" {
  name                = "terraform-cloud"
  assume_role_policy  = data.aws_iam_policy_document.tfc_role.json
  managed_policy_arns = [aws_iam_policy.tfc_policy.arn]
}

module "terraform_runner_policy" {
  source = "../../shared-modules/terraform-runner-policy"
}

resource "aws_iam_policy" "tfc_policy" {
  name        = "terraform-cloud-run"
  description = "Permissions to allow Terraform Cloud to plan and apply"
  policy      = module.terraform_runner_policy.json
}

resource "tfe_variable_set" "variable_set" {
  name = "aws-credentials-${var.govuk_environment}"
  # Stop a workspace variable from overriding which role a run assumes.
  priority = true
}

resource "tfe_variable" "tfc_var_aws_provider_auth" {
  key             = "TFC_AWS_PROVIDER_AUTH"
  value           = "true"
  category        = "env"
  description     = "Configures Terraform Cloud to authenticate with AWS using dynamic credentials"
  variable_set_id = tfe_variable_set.variable_set.id
}

resource "tfe_variable" "tfc_var_aws_run_role_name" {
  key             = "TFC_AWS_RUN_ROLE_ARN"
  value           = aws_iam_role.tfc_role.arn
  category        = "env"
  description     = "The ARN of the role to assume in AWS"
  variable_set_id = tfe_variable_set.variable_set.id
}
