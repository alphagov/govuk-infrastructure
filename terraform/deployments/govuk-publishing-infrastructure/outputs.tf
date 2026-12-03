# All SGs to attach to CDN origin ALBs (alb.ingress.kubernetes.io/security-groups).
output "origin_alb_security_group_names" {
  value = [
    aws_security_group.origin_alb_from_cloudfront.name,
    aws_security_group.origin_alb_from_fastly.name,
    aws_security_group.origin_alb_from_office.name,
    aws_security_group.origin_alb.name,
  ]
}

output "s3_replication_alarm_sns_topic_arns" {
  description = "SNS topic ARNs for S3 replication failure alerts"
  value = concat(
    module.secure_s3_bucket_db_backup_main.replication_alarm_sns_topic_arns,
    module.assets_s3_bucket.replication_alarm_sns_topic_arns,
    module.mirror_bucket.replication_alarm_sns_topic_arns,
  )
}
