# metric
resource "aws_cloudwatch_metric_alarm" "this" {
  count               = var.type == "metric" ? 1 : 0
  alarm_name          = var.alarm_name
  alarm_description   = var.alarm_description
  comparison_operator = var.metric_alert_settings.comparison_operator
  evaluation_periods  = var.metric_alert_settings.evaluation_periods
  metric_name         = var.metric_alert_settings.metric_name
  namespace           = var.metric_alert_settings.namespace
  period              = var.metric_alert_settings.period
  statistic           = var.metric_alert_settings.statistic
  threshold           = var.metric_alert_settings.threshold
  treat_missing_data  = var.metric_alert_settings.treat_missing_data
  dimensions          = var.metric_alert_settings.dimensions
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  tags = {
    Name        = var.alarm_name
    environment = var.environment
    Owner       = var.owner_tag
    Terraform   = "true"
  }
}

# eventbridge
resource "aws_cloudwatch_event_rule" "this" {
  count         = var.type == "eventbridge" ? 1 : 0
  name          = var.alarm_name
  description   = var.alarm_description
  event_pattern = jsonencode(var.eventbridge_alert_settings.event_pattern)

  tags = {
    Name        = var.alarm_name
    environment = var.environment
    Owner       = var.owner_tag
    Terraform   = "true"
  }
}

resource "aws_cloudwatch_event_target" "sns" {
  count     = var.type == "eventbridge" ? 1 : 0
  rule      = aws_cloudwatch_event_rule.this[0].name
  target_id = "SendToSNS"
  arn       = aws_sns_topic.this.arn

  # dynamic to not choke on unset vars
  dynamic "input_transformer" {
    for_each = var.eventbridge_alert_settings.input_template != null ? [1] : []
    content {
      input_paths    = var.eventbridge_alert_settings.input_paths
      input_template = var.eventbridge_alert_settings.input_template
    }
  }
}

# codestar (ci)
resource "aws_codestarnotifications_notification_rule" "this" {
  for_each = var.type == "codestar" ? {
    for c in var.codestar_alert_settings.notification_rules : c.pipeline_name => c
  } : {}

  name           = each.key
  resource       = each.value.pipeline_arn
  event_type_ids = each.value.event_type_ids
  detail_type    = "BASIC"
  status         = each.value.status

  target {
    type    = "SNS"
    address = aws_sns_topic.this.arn
  }
}
