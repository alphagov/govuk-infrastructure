# CloudWatch dashboard for CKAN crawler traffic tracking (DGUK-1228)

resource "aws_cloudwatch_dashboard" "ckan_traffic" {
  dashboard_name = "CKAN-Traffic-${var.govuk_environment}"

  dashboard_body = jsonencode({
    widgets = [
      {
        type   = "text"
        x      = 0
        y      = 0
        width  = 24
        height = 1
        properties = {
          markdown = "# CKAN Traffic Overview - ${var.govuk_environment}"
        }
      },
      {
        type   = "metric"
        x      = 0
        y      = 1
        width  = 12
        height = 6
        properties = {
          title  = "CKAN Total Requests (Allowed vs Blocked)"
          region = "eu-west-1"
          stat   = "Sum"
          period = 300
          view   = "timeSeries"
          metrics = [
            ["AWS/WAFV2", "AllowedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-web-acl", { label = "Allowed" }],
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-web-acl", { label = "Blocked" }],
          ]
        }
      },
      {
        type   = "metric"
        x      = 12
        y      = 1
        width  = 12
        height = 6
        properties = {
          title  = "CKAN Request Rate (per second)"
          region = "eu-west-1"
          stat   = "Sum"
          period = 60
          view   = "timeSeries"
          metrics = [
            ["AWS/WAFV2", "AllowedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-web-acl", { label = "Allowed/min", id = "allowed" }],
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-web-acl", { label = "Blocked/min", id = "blocked" }],
          ]
        }
      },
      {
        type   = "text"
        x      = 0
        y      = 7
        width  = 24
        height = 1
        properties = {
          markdown = "## Bot Traffic Breakdown"
        }
      },
      {
        type   = "metric"
        x      = 0
        y      = 8
        width  = 8
        height = 6
        properties = {
          title  = "Known Bad Bots Blocked"
          region = "eu-west-1"
          stat   = "Sum"
          period = 300
          view   = "timeSeries"
          metrics = [
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-hard-bot-block", { label = "Hard Blocked Bots" }],
          ]
        }
      },
      {
        type   = "metric"
        x      = 8
        y      = 8
        width  = 8
        height = 6
        properties = {
          title  = "AI Crawler Rate Limited"
          region = "eu-west-1"
          stat   = "Sum"
          period = 300
          view   = "timeSeries"
          metrics = [
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-ai-bot-rate-limit", { label = "AI Bots Rate Limited" }],
          ]
        }
      },
      {
        type   = "metric"
        x      = 16
        y      = 8
        width  = 8
        height = 6
        properties = {
          title  = "Non-API Page Rate Limiting"
          region = "eu-west-1"
          stat   = "Sum"
          period = 300
          view   = "timeSeries"
          metrics = [
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-non-api-rate-limit-challenge", { label = "Non-API Blocked" }],
          ]
        }
      },
      {
        type   = "text"
        x      = 0
        y      = 14
        width  = 24
        height = 1
        properties = {
          markdown = "## General Rate Limiting"
        }
      },
      {
        type   = "metric"
        x      = 0
        y      = 15
        width  = 12
        height = 6
        properties = {
          title  = "IP Rate Limit Warning vs Block"
          region = "eu-west-1"
          stat   = "Sum"
          period = 300
          view   = "timeSeries"
          metrics = [
            ["AWS/WAFV2", "CountedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-rate-limit-warning", { label = "Warning (approaching limit)" }],
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-rate-limit-block", { label = "Blocked (over limit)" }],
          ]
        }
      },
      {
        type   = "metric"
        x      = 12
        y      = 15
        width  = 12
        height = 6
        properties = {
          title                = "All Blocked Traffic by Rule"
          region               = "eu-west-1"
          stat                 = "Sum"
          period               = 300
          view                 = "pie"
          setPeriodToTimeRange = true
          metrics = [
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-hard-bot-block", { label = "Bad Bots" }],
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-ai-bot-rate-limit", { label = "AI Crawlers" }],
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-non-api-rate-limit-challenge", { label = "Non-API Pages" }],
            ["AWS/WAFV2", "BlockedRequests", "WebACL", "ckan-${var.govuk_environment}-rate-limiting", "Region", "eu-west-1", "Rule", "ckan-rate-limit-block", { label = "General Rate Limit" }],
          ]
        }
      },
      {
        type   = "text"
        x      = 0
        y      = 21
        width  = 24
        height = 1
        properties = {
          markdown = "## WAF Log Analysis (Blocked/Counted Requests Only)"
        }
      },
      {
        type   = "log"
        x      = 0
        y      = 22
        width  = 12
        height = 6
        properties = {
          title  = "Top Blocked User Agents (last 1h)"
          region = "eu-west-1"
          query  = <<-EOQ
            fields @timestamp
            | parse httpRequest.headers.0.value as @ua
            | parse httpRequest.headers.1.value as @ua2
            | fields coalesce(@ua, @ua2) as userAgent
            | filter action = "BLOCK"
            | stats count(*) as requests by userAgent
            | sort requests desc
            | limit 20
          EOQ
          source = ["aws-waf-logs-ckan-${var.govuk_environment}"]
          view   = "table"
        }
      },
      {
        type   = "log"
        x      = 12
        y      = 22
        width  = 12
        height = 6
        properties = {
          title  = "Top Blocked URIs (last 1h)"
          region = "eu-west-1"
          query  = <<-EOQ
            fields @timestamp, httpRequest.uri as uri
            | filter action = "BLOCK"
            | stats count(*) as requests by uri
            | sort requests desc
            | limit 20
          EOQ
          source = ["aws-waf-logs-ckan-${var.govuk_environment}"]
          view   = "table"
        }
      },
      {
        type   = "log"
        x      = 0
        y      = 28
        width  = 12
        height = 6
        properties = {
          title  = "Top Blocked IPs (last 1h)"
          region = "eu-west-1"
          query  = <<-EOQ
            fields @timestamp, httpRequest.clientIp as clientIP
            | filter action = "BLOCK"
            | stats count(*) as requests by clientIP
            | sort requests desc
            | limit 20
          EOQ
          source = ["aws-waf-logs-ckan-${var.govuk_environment}"]
          view   = "table"
        }
      },
      {
        type   = "log"
        x      = 12
        y      = 28
        width  = 12
        height = 6
        properties = {
          title  = "Blocks by Rule Over Time (last 1h)"
          region = "eu-west-1"
          query  = <<-EOQ
            fields @timestamp, terminatingRuleId as rule
            | filter action = "BLOCK"
            | stats count(*) as requests by bin(5m), rule
          EOQ
          source = ["aws-waf-logs-ckan-${var.govuk_environment}"]
          view   = "timeSeries"
        }
      },
    ]
  })
}
