# Shots' AWS Infrastructure

This directory contains the OpenTofu (`~> 1.13`) configurations to run Shots on
AWS (default region: `eu-north-1`). It is split into two stacks: `bootstrap`
(applied once first) and `infra`.

## Bootstrap

The [`bootstrap`](./bootstrap/README.md) stack sets up the one-time account
prerequisites: GitHub Actions OIDC/IAM access, the ECS task permissions
boundary, and the S3 state bucket used by `infra`.

## Infra

The [`infra`](./infra/README.md) stack deploys Shots on AWS using ECS Fargate
behind a Network Load Balancer.
