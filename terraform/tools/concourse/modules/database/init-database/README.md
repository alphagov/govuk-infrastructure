# Init DB user

We want to avoid passing around the master user for the RDS instance. This lambda is responsible for creating a new "main" user and storing those credentials in AWS Secrets Manager.
