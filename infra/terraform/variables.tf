variable "project_name" {
  type    = string
  default = "support-ticket-queue"
}

variable "aws_region" {
  description = "AWS Region"
  type        = string
}

variable "environment" {
  description = "Environment (dev, prod, etc.)"
  type        = string
}

variable "lambda_runtime" {
  description = "Runtime for lambdas"
  type        = string
  default     = "provided.al2023"
}

variable "lambda_handler" {
  description = "Handler for lambdas"
  type        = string
  default     = "bootstrap"
}

variable "lambda_architecture" {
  description = "Architecture for lambdas"
  type        = string
  default     = "arm64"
}

variable "lambda_role_arn" {
  description = "ARN from role execution for lambdas"
  type        = string
}

variable "lambda_timeout_seconds" {
  type    = number
  default = 10
}

variable "lambda_memory_mb" {
  type    = number
  default = 128
}

variable "queue_visibility_timeout_seconds" {
  type    = number
  default = 60
}

variable "max_receive_count" {
  type    = number
  default = 3
}
