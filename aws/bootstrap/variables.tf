variable "region" {
  type        = string
  description = "AWS region for provider configuration"
  default     = "eu-north-1"
}

variable "github_oidc_sub" {
  type        = string
  description = "GitHub OIDC subject claim allowed to assume the deploy role (e.g. repo:<owner>/<repo>:environment:ephemeral)"
}

variable "github_actions_role_name" {
  type        = string
  description = "Name of the IAM role assumed by GitHub Actions"
  default     = "GitHubActionsRole"
}

variable "ecs_task_execution_role_name" {
  type        = string
  description = "Name of the ECS task execution role managed by aws/infra"
  default     = "shots-ecs-task-execution"
}

variable "ecs_task_boundary_name" {
  type        = string
  description = "Name of the IAM permissions boundary policy enforced on the ECS task execution role"
  default     = "ShotsEcsTaskBoundary"
}

variable "tags" {
  type        = map(string)
  description = "Tags to add onto all resources in the module"
  default     = {}
}
