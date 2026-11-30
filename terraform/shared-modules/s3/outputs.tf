output "name" {
  value = aws_s3_bucket.this.id
}

output "arn" {
  value = aws_s3_bucket.this.arn
}

output "replication_alarm_sns_topic_arns" {
  description = "List of SNS topic ARNs for S3 replication alerts"
  value       = [for alarm in module.replication_alarm : alarm.sns_topic_arn]
}
