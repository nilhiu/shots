resource "aws_security_group" "ecs_sg" {
  name        = "ecs-sg"
  description = "Allows ingress to NLB and all egress traffic for Shots ECS"
  vpc_id      = aws_vpc.this.id

  tags = local.tags
}

resource "aws_vpc_security_group_ingress_rule" "ecs_sg_to_nlb" {
  security_group_id            = aws_security_group.ecs_sg.id
  referenced_security_group_id = aws_security_group.nlb_sg.id

  from_port   = 8080
  ip_protocol = "tcp"
  to_port     = 8080

  tags = local.tags
}

resource "aws_vpc_security_group_egress_rule" "ecs_sg_allow_all" {
  security_group_id = aws_security_group.ecs_sg.id

  cidr_ipv4   = "0.0.0.0/0"
  ip_protocol = "-1"

  tags = local.tags
}

resource "aws_ecs_cluster" "this" {
  name = "shots-cluster"

  tags = local.tags
}

data "aws_iam_policy_document" "ecs_task_execution_assume" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["ecs-tasks.amazonaws.com"]
    }
  }
}

data "aws_iam_policy_document" "ecs_task_execution_secrets" {
  statement {
    actions   = ["secretsmanager:GetSecretValue"]
    resources = [aws_db_instance.shots.master_user_secret[0].secret_arn]
  }
}

data "aws_caller_identity" "current" {}

resource "aws_iam_role" "ecs_task_execution" {
  name                 = "shots-ecs-task-execution"
  assume_role_policy   = data.aws_iam_policy_document.ecs_task_execution_assume.json
  permissions_boundary = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:policy/ShotsEcsTaskBoundary"

  tags = local.tags
}

resource "aws_iam_role_policy_attachment" "ecs_task_execution" {
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
  role       = aws_iam_role.ecs_task_execution.name
}

resource "aws_iam_role_policy" "ecs_task_execution_secrets" {
  name   = "shots-ecs-read-secrets"
  role   = aws_iam_role.ecs_task_execution.id
  policy = data.aws_iam_policy_document.ecs_task_execution_secrets.json
}

resource "aws_ecs_task_definition" "shots" {
  family                   = "shots"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 256
  memory                   = 512
  execution_role_arn       = aws_iam_role.ecs_task_execution.arn
  container_definitions = jsonencode([
    {
      name      = "shots"
      image     = "ghcr.io/nilhiu/shots:${var.image_tag}"
      cpu       = 256
      memory    = 512
      essential = true
      portMappings = [
        {
          containerPort = 8080
        },
      ]
      environment = [
        {
          name  = "DATABASE_DSN"
          value = "postgres://${aws_db_instance.shots.endpoint}/shots"
        },
        {
          name  = "PGSSLMODE"
          value = "verify-full"
        },
        {
          name  = "PGSSLROOTCERT"
          value = "/etc/ssl/certs/rds-global-bundle.pem"
        },
      ]
      secrets = [
        {
          name      = "PGUSER"
          valueFrom = "${aws_db_instance.shots.master_user_secret[0].secret_arn}:username::"
        },
        {
          name      = "PGPASSWORD"
          valueFrom = "${aws_db_instance.shots.master_user_secret[0].secret_arn}:password::"
        },
      ]
      logConfiguration = {
        logDriver = "awslogs"
        options = {
          "awslogs-group"         = aws_cloudwatch_log_group.shots.name
          "awslogs-region"        = var.region
          "awslogs-stream-prefix" = "shots"
        }
      }
    },
  ])

  tags = local.tags
}

resource "aws_ecs_service" "shots" {
  name                  = "shots"
  cluster               = aws_ecs_cluster.this.id
  task_definition       = aws_ecs_task_definition.shots.arn
  desired_count         = 1
  launch_type           = "FARGATE"
  wait_for_steady_state = true

  network_configuration {
    assign_public_ip = true
    security_groups  = [aws_security_group.ecs_sg.id]
    subnets          = values(aws_subnet.public)[*].id
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.ecs_tg.arn
    container_name   = "shots"
    container_port   = 8080
  }

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  tags = local.tags

  depends_on = [
    aws_lb_listener.tcp_80,
  ]
}
