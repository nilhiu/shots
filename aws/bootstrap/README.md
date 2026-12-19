# AWS Bootstrap

One-time OpenTofu stack that sets up the AWS prerequisites for
[`../infra`](../infra) and GitHub Actions deployments. State for this stack is
stored locally.

## Resources

- **GitHub OIDC Provider** (`oidc.tf`): Trusts GitHub Actions for keyless AWS
  auth.
- **GitHub Actions IAM Role** (`iam.tf`): Assumable only by `github_oidc_sub`,
  with permissions to deploy `aws/infra`, access `infra/*` in the state bucket,
  and manage the ECS task execution role under its permissions boundary.
- **ECS Task Permissions Boundary** (`iam.tf`): IAM policy
  (`ShotsEcsTaskBoundary` by default) applied to the ECS task execution role
  created by `aws/infra`.
- **State Bucket** (`bucket.tf`): Private, versioned S3 bucket
  (`shots-tfstate-<account_id>-<region>`) with `prevent_destroy = true` for
  `aws/infra` remote state.

## Requirements

- [OpenTofu](https://opentofu.org/) `~> 1.13`
- AWS credentials with IAM and S3 permissions

## Usage

Run from `aws/bootstrap` (or pass `-chdir=aws/bootstrap`):

```sh
tofu init
tofu apply -var="github_oidc_sub=repo:<owner>/<repo>:environment:ephemeral"
```

You can also put `github_oidc_sub` in `terraform.tfvars` (gitignored).

### GitHub Actions Variables

Set these outputs as variables in your GitHub Actions environment (e.g.
`ephemeral`):

| GitHub Variable | Bootstrap Output |
| :--- | :--- |
| `AWS_DEPLOY_ROLE_ARN` | `github_actions_role_arn` |
| `TOFU_STATE_BUCKET` | `tfstate_bucket_name` |

## Inputs

| Name | Description | Default | Required |
| :--- | :--- | :--- | :--- |
| `github_oidc_sub` | GitHub OIDC `sub` claim allowed to assume the deploy role | - | Yes |
| `region` | AWS region | `"eu-north-1"` | No |
| `github_actions_role_name` | IAM role name for GitHub Actions | `"GitHubActionsRole"` | No |
| `ecs_task_execution_role_name` | ECS task execution role name managed by `aws/infra` | `"shots-ecs-task-execution"` | No |
| `ecs_task_boundary_name` | Permissions boundary policy name for the ECS task role | `"ShotsEcsTaskBoundary"` | No |
| `tags` | Extra tags for all resources | `{}` | No |

## Outputs

| Name | Description |
| :--- | :--- |
| `github_actions_role_arn` | Deploy IAM role ARN for GitHub Actions |
| `ecs_task_boundary_arn` | Permissions boundary policy ARN for the ECS task role |
| `github_oidc_provider_arn` | GitHub Actions OIDC provider ARN |
| `tfstate_bucket_name` | S3 bucket name for OpenTofu state |
