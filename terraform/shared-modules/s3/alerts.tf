locals {
  enabled_replication_rules = var.replication_config != null ? {
    for rule in var.replication_config.rules : rule.id => rule
    if rule.status == "Enabled"
  } : {}
}

module "replication_alarm" {
  for_each = local.enabled_replication_rules

  source              = "../chatbot-slack-notifications" # adjust relative path in your repo
  type                = "metric"
  environment         = var.govuk_environment
  owner_tag           = "govuk-platform"
  alarm_name          = "s3-replication-errors-${aws_s3_bucket.this.id}-${each.key}"
  alarm_description   = "S3 replication failed for ${aws_s3_bucket.this.id} (rule: ${each.key})"
  namespace           = "AWS/S3"
  metric_name         = "OperationsFailedReplication"
  statistic           = "Sum"
  comparison_operator = "GreaterThanThreshold"
  threshold           = 0
  period              = 300
  evaluation_periods  = 1
  treat_missing_data  = "notBreaching"

  dimensions = {
    SourceBucket      = aws_s3_bucket.this.id
    DestinationBucket = provider::aws::arn_parse(each.value.destination.bucket).resource
    RuleId            = each.key
  }
}
