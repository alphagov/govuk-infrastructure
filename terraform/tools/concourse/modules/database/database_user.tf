locals {
  init_db_lambda_fn_name        = "${var.environment_name}-init-db-user"
  rotate_db_user_lambda_fn_name = "${var.environment_name}-rotate-db-user-secret"
}
resource "aws_secretsmanager_secret" "db_user" {
  name        = "${var.environment_name}/concourse-db/user-credentials"
  description = "Database credentials for the Concourse database user, including hostname and port"
}

resource "aws_secretsmanager_secret_rotation" "db_user_rotation" {
  secret_id           = aws_secretsmanager_secret.db_user.id
  rotation_lambda_arn = aws_lambda_function.rotate_db_user.arn

  rotation_rules {
    automatically_after_days = 30
  }

  depends_on = [aws_rds_cluster_instance.instance]
}

resource "aws_lambda_function" "init_db_user" {
  function_name = local.init_db_lambda_fn_name
  description   = "Creates / synchronises the Concourse DB user in the ${var.environment_name} environment"

  role = aws_iam_role.db_user_lambdas.arn

  filename         = data.archive_file.init_db_lambda_zip.output_path
  source_code_hash = data.archive_file.init_db_lambda_zip.output_base64sha256
  package_type     = "Zip"
  handler          = "bootstrap"
  runtime          = "provided.al2023"
  architectures    = ["arm64"] # Graviton2
  memory_size      = 128
  timeout          = 10

  vpc_config {
    security_group_ids = var.database_security_group_ids
    subnet_ids         = var.database_subnet_ids
  }

  environment {
    variables = {
      LOG_LEVEL = "info"
    }
  }

  depends_on = [
    aws_rds_cluster_instance.instance,
    aws_secretsmanager_secret.db_user,

    # without this explicit dependency, the Lambda function is
    # created and run before the IAM policy is attached
    aws_iam_role.db_user_lambdas,
    aws_iam_role_policy.db_user_actions
  ]

}

resource "aws_lambda_invocation" "invoke_init_db_user" {
  function_name = aws_lambda_function.init_db_user.function_name
  input = jsonencode({
    MasterSecretARN = aws_rds_cluster.cluster.master_user_secret[0].secret_arn
    UserSecretARN   = aws_secretsmanager_secret.db_user.arn
    DatabaseHost    = aws_rds_cluster.cluster.endpoint
    DatabasePort    = aws_rds_cluster.cluster.port
  })

  # we want the lambda to be invoked every time,
  # so we pick a trigger that will be different every time.
  triggers = {
    timestamp = timestamp()
  }

  depends_on = [
    # without this explicit dependency, the Lambda function is
    # created and run before the IAM policy is attached
    aws_iam_role.db_user_lambdas,
    aws_iam_role_policy.db_user_actions
  ]
}

resource "aws_lambda_function" "rotate_db_user" {
  function_name = local.rotate_db_user_lambda_fn_name
  description   = "Rotates the credentials of the Concourse DB user in the ${var.environment_name} environment"

  role = aws_iam_role.db_user_lambdas.arn

  package_type = "Zip"
  filename     = data.archive_file.rotate_db_user_script.output_path
  handler      = "rotate_user_secret.lambda_handler"
  runtime      = "python3.12"

  vpc_config {
    security_group_ids = var.database_security_group_ids
    subnet_ids         = var.database_subnet_ids
  }

  timeout = 30

  depends_on = [
    aws_rds_cluster_instance.instance,
    aws_secretsmanager_secret.db_user,

    # without this explicit dependency, the Lambda function is
    # created and run before the IAM policy is attached
    aws_iam_role.db_user_lambdas,
    aws_iam_role_policy.db_user_actions
  ]
}

resource "aws_lambda_resource_policy" "rotate_db_user" {
  resource_arn = aws_lambda_function.rotate_db_user.arn
  policy       = data.aws_iam_policy_document.rotate_db_user_fn_policy.json
}

data "aws_iam_policy_document" "rotate_db_user_fn_policy" {
  statement {
    sid    = "AllowInvokeFromS3"
    effect = "Allow"

    principals {
      type        = "Service"
      identifiers = ["secretsmanager.amazonaws.com"]
    }

    actions   = ["lambda:InvokeFunction"]
    resources = [aws_lambda_function.rotate_db_user.arn]
  }
}

resource "aws_security_group" "db_user_lambdas" {
  name        = "${aws_lambda_function.rotate_db_user.function_name}-sg"
  description = "Outbound-only access for Secrets Manager rotation Lambda to Aurora and Secrets Manager VPC endpoint"
  vpc_id      = var.vpc_id

  egress {
    from_port = 5432
    to_port   = 5432
    protocol  = "tcp"
  }

  egress {
    from_port = 443
    to_port   = 443
    protocol  = "tcp"
  }
}

resource "aws_iam_role" "db_user_lambdas" {
  name               = "${var.environment_name}-db-user-lambda"
  assume_role_policy = data.aws_iam_policy_document.db_user_lambda_assume_role.json
}

resource "aws_iam_role_policy" "db_user_actions" {
  policy = data.aws_iam_policy_document.db_user_actions.json
  role   = aws_iam_role.db_user_lambdas.id
}

data "aws_iam_policy_document" "db_user_lambda_assume_role" {
  statement {
    effect = "Allow"

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }

    actions = ["sts:AssumeRole"]
  }
}

data "aws_iam_policy_document" "db_user_actions" {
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
    sid    = "VPCAccessForAurora"
    effect = "Allow"
    actions = [
      "ec2:CreateNetworkInterface",
      "ec2:DeleteNetworkInterface",
      "ec2:DescribeNetworkInterfaces",
      "ec2:DetachNetworkInterface",
    ]
    resources = ["*"]

    condition {
      test     = "ForAllValues:StringEquals"
      values   = ["lambda.amazonaws.com"]
      variable = "aws:CalledVia"
    }
  }

  statement {
    sid    = "CloudWatchLogging"
    effect = "Allow"
    actions = [
      "logs:CreateLogGroup",
      "logs:CreateLogStream",
      "logs:PutLogEvents",
    ]
    resources = [
      "arn:aws:logs:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:log-group:/aws/lambda/${local.rotate_db_user_lambda_fn_name}:*",
      "arn:aws:logs:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:log-group:/aws/lambda/${local.init_db_lambda_fn_name}:*"
    ]
  }

  # The lambda reads the master secret (referenced by `masterarn` in the child
  # secret) to log in to the database and create/update the child user. The
  # master secret is RDS-made (JSON contains only username/password), so the
  # lambda also needs DescribeSecret to read the system tag carrying the
  # cluster ARN.
  statement {
    effect = "Allow"
    actions = [
      "secretsmanager:DescribeSecret",
      "secretsmanager:GetSecretValue"
    ]
    resources = [aws_rds_cluster.cluster.master_user_secret[0].secret_arn]
  }

  statement {
    sid       = "GenerateRandomPassword"
    effect    = "Allow"
    actions   = ["secretsmanager:GetRandomPassword"]
    resources = ["*"]
  }

  # The lambda calls DescribeDBClusters to fetch connection params (host/port/
  # engine) from the cluster ARN in the master secret's system tag, and to
  # check whether the child secret's database is a replica of the master.
  statement {
    effect = "Allow"
    actions = [
      "rds:DescribeDBClusters"
    ]
    resources = [aws_rds_cluster.cluster.arn]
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

data "archive_file" "init_db_lambda_zip" {
  type        = "zip"
  source_file = "${path.module}/init-database/dist/bootstrap"
  output_path = "${path.module}/init-database/dist/function.zip"
}
