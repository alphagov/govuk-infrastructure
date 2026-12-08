resource "aws_secretsmanager_secret" "db_user" {
  name        = "${var.environment_name}/concourse-db/user-credentials"
  description = "Database credentials for the Concourse database user, including hostname and port"
}

resource "aws_secretsmanager_secret_rotation" "db_user_rotation" {
  secret_id           = aws_secretsmanager_secret.db_user
  rotate_immediately  = true
  rotation_lambda_arn = aws_lambda_function.rotate_db_user.arn

  rotation_rules {
    automatically_after_days = 30
  }
}

resource "aws_lambda_function" "rotate_db_user" {
  function_name = "${var.environment_name}-rotate-db-user"
  description   = "Rotates the credentials of the Concourse DB user in the ${var.environment_name} environment"

  role = aws_iam_role.rotate_db_user_lambda.arn

  package_type = "Zip"
  filename     = data.archive_file.rotate_db_user_script.output_path
  handler      = "rotate_user_secret.lambda_handler"
  runtime      = "python3.14"

  vpc_config {
    security_group_ids = var.database_security_group_ids
    subnet_ids         = var.database_subnet_ids
  }

  timeout = 30
}

resource "aws_iam_role" "rotate_db_user_lambda" {
  name               = "${var.environment_name}-rotate-db-user-lambda"
  assume_role_policy = data.aws_iam_policy_document.rotate_db_user_lambda_assume_role.json
}

resource "aws_iam_role_policy" "rotation_actions" {
  policy = data.aws_iam_policy_document.rotation_actions.json
  role   = aws_iam_role.rotate_db_user_lambda.id
}

data "aws_iam_policy_document" "rotate_db_user_lambda_assume_role" {
  statement {
    effect = "Allow"

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }

    actions = ["sts:AssumeRole"]
  }
}

data "aws_iam_policy_document" "rotation_actions" {
  statement {
    effect = "Allow"
    actions = [
      "secretsmanager:DescribeSecret",
      "secretsmanager:GetSecretValue",
      "secretsmanager:PutSecretValue",
      "secretsmanager:UpdateSecretVersionStage"
    ]
    resources = [aws_secretsmanager_secret.db_user.arn]
  }

  statement {
    effect    = "Allow"
    actions   = ["secretsmanager:GetRandomPassword"]
    resources = ["*"]
  }
}

data "archive_file" "rotate_db_user_script" {
  type        = "zip"
  source_file = "${path.module}/files/rotate_user_secret.py"
  output_path = "${path.module}/files/fn_rotate_user_secret.zip"
}
