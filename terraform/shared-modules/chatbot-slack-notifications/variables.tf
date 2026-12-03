variable "environment" {
  description = "Environment name"
  type        = string
  default     = "production"
}

variable "owner_tag" {
  description = "Value for 'Owner' tag of managed resources"
  type        = string
}

variable "chatbot_role_id" {
  description = "Optional IAM role ID for AWS Chatbot (Amazon Q)"
  type        = string
  default     = null
}

variable "alarm_name" {
  description = "Name used for the alarm/rule and SNS topic"
  type        = string
}

variable "alarm_description" {
  description = "Description of the alarm or rule"
  type        = string
  default     = null
}

variable "type" {
  description = "Type: 'metric', 'eventbridge', or 'codestar'"
  type        = string

  validation {
    condition     = contains(["metric", "eventbridge", "codestar"], var.type)
    error_message = "type must be either 'metric', 'eventbridge', or 'codestar'"
  }
}

variable "metric_alert_settings" {
  description = "Configuration for CloudWatch metric alarms. Required when type is 'metric'. There are defaults for most options, but it is better to be explicit in your code"
  type = object({
    namespace           = string
    metric_name         = string
    comparison_operator = optional(string, "GreaterThanThreshold")
    threshold           = optional(number, 0)
    period              = optional(number, 300)
    evaluation_periods  = optional(number, 1)
    statistic           = optional(string, "Sum")
    treat_missing_data  = optional(string, "missing")
    dimensions          = optional(map(string), {})
  })
  default = null

  validation {
    condition     = var.type == "metric" ? var.metric_alert_settings != null : var.metric_alert_settings == null
    error_message = "metric_alert_settings must be set if and only if type is 'metric'"
  }
}

variable "eventbridge_alert_settings" {
  description = "Configuration for EventBridge alerts. Required when type is 'eventbridge'"
  type = object({
    event_pattern  = any
    input_paths    = optional(map(string))
    input_template = optional(string)
  })
  default = null

  validation {
    condition     = var.type == "eventbridge" ? var.eventbridge_alert_settings != null : var.eventbridge_alert_settings == null
    error_message = "eventbridge_alert_settings must be set if and only if type is 'eventbridge'"
  }
}

variable "codestar_alert_settings" {
  description = "Configuration for CodeStar notification rules. Required when type is 'codestar'"
  type = object({
    notification_rules = list(object({
      pipeline_name  = string
      pipeline_arn   = string
      status         = string
      event_type_ids = list(string)
    }))
  })
  default = null

  validation {
    condition     = var.type == "codestar" ? var.codestar_alert_settings != null : var.codestar_alert_settings == null
    error_message = "codestar_alert_settings must be set if and only if type is 'codestar'"
  }
}
