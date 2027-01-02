resource "aws_db_subnet_group" "private" {
  name       = "shots"
  subnet_ids = values(aws_subnet.private)[*].id

  tags = local.tags
}

resource "aws_security_group" "rds_sg" {
  name        = "rds-sg"
  description = "Allow Postgres ingress from Shots ECS"
  vpc_id      = aws_vpc.this.id

  tags = local.tags
}

resource "aws_vpc_security_group_ingress_rule" "rds_sg_from_ecs" {
  security_group_id            = aws_security_group.rds_sg.id
  referenced_security_group_id = aws_security_group.ecs_sg.id

  from_port   = 5432
  ip_protocol = "tcp"
  to_port     = 5432

  tags = local.tags
}

resource "aws_db_instance" "shots" {
  identifier                  = "shots"
  instance_class              = var.rds_instance_class
  allocated_storage           = var.rds_allocated_storage_gb
  engine                      = "postgres"
  engine_version              = "18"
  username                    = "shots"
  manage_master_user_password = true
  db_subnet_group_name        = aws_db_subnet_group.private.name
  publicly_accessible         = false
  db_name                     = "shots"
  vpc_security_group_ids      = [aws_security_group.rds_sg.id]
  skip_final_snapshot         = true
  storage_encrypted           = true

  tags = local.tags
}
