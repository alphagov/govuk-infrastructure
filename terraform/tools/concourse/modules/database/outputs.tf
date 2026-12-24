output "db_user_creds_arn" {
  value       = aws_secretsmanager_secret.db_user.arn
  description = "db user credentials aws secrets manager secret arn"
}
