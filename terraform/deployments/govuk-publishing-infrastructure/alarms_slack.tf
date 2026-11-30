data "aws_chatbot_slack_workspace" "gds" {
  slack_team_name = "GDS"
}

module "chatbot_role" {
  source    = "../../shared-modules/chatbot-slack-notifications-iam"
  owner_tag = "govuk-platform"
}

resource "aws_chatbot_slack_channel_configuration" "govuk_publishing_infra_s3_replication_alerts" {
  configuration_name = "govuk-publishing-infrastructure-s3-replication-alerts-${var.govuk_environment}"
  slack_channel_id   = var.alert_slack_channel_id
  slack_team_id      = data.aws_chatbot_slack_workspace.gds.slack_team_id
  iam_role_arn       = module.chatbot_role.arn
  logging_level      = "INFO"
  sns_topic_arns = concat(
    module.secure_s3_bucket_db_backup_main.replication_alarm_sns_topic_arns,
    module.asset_manager_s3.replication_alarm_sns_topic_arns,
    module.govuk_mirror_sync.replication_alarm_sns_topic_arns,
  )
}
