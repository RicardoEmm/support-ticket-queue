locals {
  prefix = "${var.project_name}-${var.environment}"

  lambda_routes = {
    health = { method = "ANY", path = "/health" }
  }
}
