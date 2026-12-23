resource "aws_rds_cluster" "cluster" {
  cluster_identifier = "${var.environment_name}-concourse"
  database_name      = "concourse"

  engine                   = "aurora-postgresql"
  engine_version           = "18.6"
  engine_mode              = "provisioned"
  cluster_scalability_type = "standard"
  deletion_protection      = true

  manage_master_user_password = true
  master_username             = "concourse_root_user"

  serverlessv2_scaling_configuration {
    min_capacity = 1.0
    max_capacity = 128.0
  }

  storage_encrypted = true

  backup_retention_period     = 30
  allow_major_version_upgrade = false
  auto_minor_version_upgrade  = true
  apply_immediately           = false

  skip_final_snapshot       = false
  final_snapshot_identifier = "${var.environment_name}-concourse-final-snapshot"

  database_insights_mode                = "standard"
  performance_insights_enabled          = true
  performance_insights_retention_period = 31

  db_subnet_group_name            = aws_db_subnet_group.concourse.name
  db_cluster_parameter_group_name = aws_rds_cluster_parameter_group.concourse.name
  vpc_security_group_ids          = var.database_security_group_ids
}

resource "aws_rds_cluster_instance" "instance" {
  cluster_identifier = aws_rds_cluster.cluster.id
  instance_class     = "db.serverless"
  engine             = aws_rds_cluster.cluster.engine
  engine_version     = aws_rds_cluster.cluster.engine_version

  db_subnet_group_name    = aws_db_subnet_group.concourse.name
  db_parameter_group_name = aws_db_parameter_group.concourse.name
}

resource "aws_db_subnet_group" "concourse" {
  name       = "${var.environment_name}-concourse-db"
  subnet_ids = var.database_subnet_ids
}

resource "aws_db_parameter_group" "concourse" {
  name   = "${var.environment_name}-concourse-db"
  family = "aurora-postgresql18"
  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_rds_cluster_parameter_group" "concourse" {
  name   = "${var.environment_name}-concourse-db"
  family = "aurora-postgresql18"
  lifecycle {
    create_before_destroy = true
  }
}
