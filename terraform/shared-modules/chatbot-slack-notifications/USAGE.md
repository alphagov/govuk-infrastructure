<!-- BEGIN_TF_DOCS -->
## Providers

| Name | Version |
|------|---------|
| <a name="provider_aws"></a> [aws](#provider\_aws) | ~> 6.0 |

## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| <a name="input_owner_tag"></a> [owner\_tag](#input\_owner\_tag) | Value for 'Owner' tag of managed resources | `string` | n/a | yes |
| <a name="input_type"></a> [type](#input\_type) | Type: 'metric', 'eventbridge', or 'codestar'. | `string` | n/a | yes |
| <a name="input_alarm_description"></a> [alarm\_description](#input\_alarm\_description) | Description of the alarm | `string` | `null` | no |
| <a name="input_alarm_name"></a> [alarm\_name](#input\_alarm\_name) | Name of the alarm | `string` | `null` | no |
| <a name="input_chatbot_role_id"></a> [chatbot\_role\_id](#input\_chatbot\_role\_id) | chatbot role | `string` | `null` | no |
| <a name="input_comparison_operator"></a> [comparison\_operator](#input\_comparison\_operator) | Comparison operator for the alarm | `string` | `"GreaterThanThreshold"` | no |
| <a name="input_dimension_name"></a> [dimension\_name](#input\_dimension\_name) | The dimension key for the CloudWatch metric (e.g. FunctionName, InstanceId, DBInstanceIdentifier) | `string` | `null` | no |
| <a name="input_dimension_value"></a> [dimension\_value](#input\_dimension\_value) | The dimension value for the CloudWatch metric (e.g. function name, instance ID) | `string` | `null` | no |
| <a name="input_dimensions"></a> [dimensions](#input\_dimensions) | Map of dimensions for CloudWatch metric (overrides dimension\_name and dimension\_value) | `map(string)` | `null` | no |
| <a name="input_environment"></a> [environment](#input\_environment) | Environment name | `string` | `"production"` | no |
| <a name="input_evaluation_periods"></a> [evaluation\_periods](#input\_evaluation\_periods) | Number of periods to evaluate | `number` | `1` | no |
| <a name="input_event_pattern"></a> [event\_pattern](#input\_event\_pattern) | EventBridge event pattern (event trigger) | `any` | `null` | no |
| <a name="input_input_paths"></a> [input\_paths](#input\_input\_paths) | Input transformer path mappings (select data) | `map(string)` | `null` | no |
| <a name="input_input_template"></a> [input\_template](#input\_input\_template) | Input transformer template string (message) | `string` | `null` | no |
| <a name="input_metric_name"></a> [metric\_name](#input\_metric\_name) | CloudWatch metric name (e.g. Errors, CPUUtilization) | `string` | `null` | no |
| <a name="input_namespace"></a> [namespace](#input\_namespace) | CloudWatch metric namespace (e.g. AWS/Lambda, AWS/EC2) | `string` | `null` | no |
| <a name="input_notification_rules"></a> [notification\_rules](#input\_notification\_rules) | codestar | <pre>list(object({<br/>    pipeline_name  = string<br/>    pipeline_arn   = string<br/>    status         = string<br/>    event_type_ids = list(string)<br/>  }))</pre> | `[]` | no |
| <a name="input_period"></a> [period](#input\_period) | Alarm evaluation period in seconds | `number` | `300` | no |
| <a name="input_statistic"></a> [statistic](#input\_statistic) | Metric statistic (e.g. Sum, Average, Maximum) | `string` | `"Sum"` | no |
| <a name="input_threshold"></a> [threshold](#input\_threshold) | Alarm threshold value | `number` | `0` | no |
| <a name="input_treat_missing_data"></a> [treat\_missing\_data](#input\_treat\_missing\_data) | Sets how the metric alarm handles missing data points (missing, ignore, breaching, and notBreaching) | `string` | `"missing"` | no |

## Outputs

| Name | Description |
|------|-------------|
| <a name="output_sns_topic_arn"></a> [sns\_topic\_arn](#output\_sns\_topic\_arn) | n/a |
<!-- END_TF_DOCS -->