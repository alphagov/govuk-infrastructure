data "aws_chatbot_slack_workspace" "gds" {
  slack_team_name = "GDS"
}

module "chatbot_role" {
  source    = "../../shared-modules/chatbot-slack-notifications-iam"
  owner_tag = "govuk-platform"
}

resource "aws_chatbot_slack_channel_configuration" "logging_s3_replication_alerts" {
  configuration_name = "logging-s3-replication-alerts-${var.govuk_environment}"
  slack_channel_id   = var.alert_slack_channel_id
  slack_team_id      = data.aws_chatbot_slack_workspace.gds.slack_team_id
  iam_role_arn       = module.chatbot_role.arn
  logging_level      = "INFO"
  sns_topic_arns     = module.aws_logging_bucket.replication_alarm_sns_topic_arns
}
