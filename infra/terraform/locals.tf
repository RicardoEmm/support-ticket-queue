locals {
  prefix = "${var.project_name}-${var.environment}"

  lambdas = {
    health = {
      timeout     = 5
      route       = { method = "ANY", path = "/health" }
      environment = {}
    },
    create-ticket = {
      timeout     = 5
      route       = { method = "ANY", path = "/tickets" }
      environment = { QUEUE_URL = aws_sqs_queue.tickets.url }
    },
    process-ticket = {
      timeout     = 0
      route       = null
      environment = {}
    }
  }

  api_routes = {
    for name, l in local.lambdas : name => l.route if l.route != null
  }
}
