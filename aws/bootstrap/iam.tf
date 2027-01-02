data "aws_iam_policy_document" "ecs_task_boundary" {
  statement {
    effect = "Allow"

    actions = [
      "ecr:GetAuthorizationToken",
      "ecr:BatchCheckLayerAvailability",
      "ecr:GetDownloadUrlForLayer",
      "ecr:BatchGetImage",
      "logs:CreateLogStream",
      "logs:PutLogEvents",
      "s3:*",
      "secretsmanager:GetSecretValue",
    ]

    resources = ["*"]
  }
}

resource "aws_iam_policy" "ecs_task_boundary" {
  name        = var.ecs_task_boundary_name
  description = "Permissions boundary for the Shots ECS task execution role"
  policy      = data.aws_iam_policy_document.ecs_task_boundary.json

  tags = local.tags
}

data "aws_iam_policy_document" "github_actions_assume" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRoleWithWebIdentity"]

    principals {
      type        = "Federated"
      identifiers = [aws_iam_openid_connect_provider.github.arn]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:aud"
      values   = ["sts.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:sub"
      values   = [var.github_oidc_sub]
    }
  }
}

resource "aws_iam_role" "github_actions" {
  name               = var.github_actions_role_name
  assume_role_policy = data.aws_iam_policy_document.github_actions_assume.json

  tags = local.tags
}

resource "aws_iam_role_policy_attachment" "github_actions_managed" {
  for_each = local.github_actions_managed_policies

  role       = aws_iam_role.github_actions.name
  policy_arn = each.value
}

data "aws_iam_policy_document" "tofu_scoped_iam_access" {
  statement {
    sid    = "S3TfstateBucketList"
    effect = "Allow"

    actions = ["s3:ListBucket"]

    resources = [aws_s3_bucket.tfstate.arn]
  }

  statement {
    sid    = "S3TfstateObjectAccess"
    effect = "Allow"

    actions = [
      "s3:GetObject",
      "s3:PutObject",
      "s3:DeleteObject",
    ]

    resources = ["${aws_s3_bucket.tfstate.arn}/infra/*"]
  }

  statement {
    sid       = "ElbFullAccessForTofu"
    effect    = "Allow"
    actions   = ["elasticloadbalancing:*"]
    resources = ["*"]
  }

  statement {
    sid    = "ManageScopedEcsRolesWithBoundary"
    effect = "Allow"

    actions = [
      "iam:CreateRole",
      "iam:AttachRolePolicy",
      "iam:DetachRolePolicy",
      "iam:PutRolePolicy",
      "iam:DeleteRolePolicy",
    ]

    resources = [local.ecs_task_execution_role_arn]

    condition {
      test     = "StringEquals"
      variable = "iam:PermissionsBoundary"
      values   = [aws_iam_policy.ecs_task_boundary.arn]
    }
  }

  statement {
    sid    = "ManageScopedEcsRoleLifecycleAndReads"
    effect = "Allow"

    actions = [
      "iam:DeleteRole",
      "iam:PassRole",
      "iam:TagRole",
      "iam:UntagRole",
      "iam:GetRole",
      "iam:GetRolePolicy",
      "iam:ListRolePolicies",
      "iam:ListAttachedRolePolicies",
      "iam:ListInstanceProfilesForRole",
    ]

    resources = [local.ecs_task_execution_role_arn]
  }

  statement {
    sid    = "LogsEcsLifecycle"
    effect = "Allow"

    actions = [
      "logs:CreateLogGroup",
      "logs:DeleteLogGroup",
      "logs:DescribeLogGroups",
      "logs:ListTagsForResource",
      "logs:TagResource",
      "logs:UntagResource",
      "logs:PutRetentionPolicy",
      "logs:DeleteRetentionPolicy",
    ]

    resources = ["arn:aws:logs:${var.region}:${data.aws_caller_identity.current.account_id}:log-group:/ecs/shots*"]
  }

  statement {
    sid    = "RdsKmsViaService"
    effect = "Allow"

    actions = [
      "kms:DescribeKey",
      "kms:CreateGrant",
      "kms:RetireGrant",
      "kms:Decrypt",
      "kms:GenerateDataKey*",
    ]

    resources = ["arn:aws:kms:${var.region}:${data.aws_caller_identity.current.account_id}:key/*"]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values = [
        "rds.${var.region}.amazonaws.com",
        "secretsmanager.${var.region}.amazonaws.com",
      ]
    }
  }

  statement {
    sid    = "RdsManagedSecrets"
    effect = "Allow"

    actions = [
      "secretsmanager:CreateSecret",
      "secretsmanager:DeleteSecret",
      "secretsmanager:DescribeSecret",
      "secretsmanager:TagResource",
      "secretsmanager:RotateSecret",
    ]

    resources = ["arn:aws:secretsmanager:${var.region}:${data.aws_caller_identity.current.account_id}:secret:rds!db-*"]
  }
}

resource "aws_iam_role_policy" "tofu_scoped_iam_access" {
  name   = "TofuScopedIamAccess"
  role   = aws_iam_role.github_actions.id
  policy = data.aws_iam_policy_document.tofu_scoped_iam_access.json
}
