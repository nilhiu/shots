locals {
  ecs_task_execution_role_arn = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/${var.ecs_task_execution_role_name}"

  github_actions_managed_policies = toset([
    "arn:aws:iam::aws:policy/AmazonECS_FullAccess",
    "arn:aws:iam::aws:policy/AmazonVPCFullAccess",
    "arn:aws:iam::aws:policy/AmazonRDSFullAccess",
  ])

  tags = merge(var.tags, {
    "Application" = "shots"
    "ManagedBy"   = "opentofu"
  })
}
