<!-- BEGIN_TF_DOCS -->
## Providers

| Name | Version |
|------|---------|
| <a name="provider_aws"></a> [aws](#provider\_aws) | ~> 6.0 |

## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| <a name="input_alarm_name"></a> [alarm\_name](#input\_alarm\_name) | Name used for the alarm/rule and SNS topic | `string` | n/a | yes |
| <a name="input_owner_tag"></a> [owner\_tag](#input\_owner\_tag) | Value for 'Owner' tag of managed resources | `string` | n/a | yes |
| <a name="input_type"></a> [type](#input\_type) | Type: 'metric', 'eventbridge', or 'codestar' | `string` | n/a | yes |
| <a name="input_alarm_description"></a> [alarm\_description](#input\_alarm\_description) | Description of the alarm or rule | `string` | `null` | no |
| <a name="input_chatbot_role_id"></a> [chatbot\_role\_id](#input\_chatbot\_role\_id) | Optional IAM role ID for AWS Chatbot (Amazon Q) | `string` | `null` | no |
| <a name="input_codestar_alert_settings"></a> [codestar\_alert\_settings](#input\_codestar\_alert\_settings) | Configuration for CodeStar notification rules. Required when type is 'codestar' | <pre>object({<br/>    notification_rules = list(object({<br/>      pipeline_name  = string<br/>      pipeline_arn   = string<br/>      status         = string<br/>      event_type_ids = list(string)<br/>    }))<br/>  })</pre> | `null` | no |
| <a name="input_environment"></a> [environment](#input\_environment) | Environment name | `string` | `"production"` | no |
| <a name="input_eventbridge_alert_settings"></a> [eventbridge\_alert\_settings](#input\_eventbridge\_alert\_settings) | Configuration for EventBridge alerts. Required when type is 'eventbridge' | <pre>object({<br/>    event_pattern  = any<br/>    input_paths    = optional(map(string))<br/>    input_template = optional(string)<br/>  })</pre> | `null` | no |
| <a name="input_metric_alert_settings"></a> [metric\_alert\_settings](#input\_metric\_alert\_settings) | Configuration for CloudWatch metric alarms. Required when type is 'metric'. There are defaults for most options, but it is better to be explicit in your code | <pre>object({<br/>    namespace           = string<br/>    metric_name         = string<br/>    comparison_operator = optional(string, "GreaterThanThreshold")<br/>    threshold           = optional(number, 0)<br/>    period              = optional(number, 300)<br/>    evaluation_periods  = optional(number, 1)<br/>    statistic           = optional(string, "Sum")<br/>    treat_missing_data  = optional(string, "missing")<br/>    dimensions          = optional(map(string), {})<br/>  })</pre> | `null` | no |

## Outputs

| Name | Description |
|------|-------------|
| <a name="output_sns_topic_arn"></a> [sns\_topic\_arn](#output\_sns\_topic\_arn) | n/a |
<!-- END_TF_DOCS -->