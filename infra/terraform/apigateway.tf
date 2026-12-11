# Create API Gateway adding cors config
resource "aws_apigatewayv2_api" "tickets" {
  name          = "${local.prefix}-apgw"
  protocol_type = "HTTP"

  cors_configuration {
    allow_origins = ["*"]
    allow_methods = ["GET", "POST", "OPTIONS"]
    allow_headers = ["Content-Type"]
    max_age       = 300
  }
}

# Create a CloudWatch Log Group for API Gateway access logs
resource "aws_cloudwatch_log_group" "api_access" {
  name              = "/aws/apigateway/${local.prefix}"
  retention_in_days = 7
}

# Create dev stage and configure a log to see in cloudwatch
resource "aws_apigatewayv2_stage" "this" {
  api_id      = aws_apigatewayv2_api.tickets.id
  name        = var.environment
  auto_deploy = true

  default_route_settings {
    throttling_rate_limit  = 10
    throttling_burst_limit = 20
  }

  access_log_settings {
    destination_arn = aws_cloudwatch_log_group.api_access.arn

    format = jsonencode({
      requestId       = "$context.requestId"
      requestTime     = "$context.requestTime"
      ip              = "$context.identity.sourceIp"
      httpMethod      = "$context.httpMethod"
      routeKey        = "$context.routeKey"
      status          = "$context.status"
      responseLength  = "$context.responseLength"
      latencyMs       = "$context.responseLatency"
      itegrationError = "$context.integrationErrorMessage"
    })
  }
}

# Create the integrations for the lambdas
resource "aws_apigatewayv2_integration" "this" {
  for_each = local.lambda_routes

  api_id                 = aws_apigatewayv2_api.tickets.id
  integration_type       = "AWS_PROXY"
  integration_uri        = aws_lambda_function.this[each.key].invoke_arn
  payload_format_version = "2.0"
}

# Create routes for lambdas
resource "aws_apigatewayv2_route" "this" {
  for_each = local.lambda_routes

  api_id    = aws_apigatewayv2_api.tickets.id
  route_key = "${each.value.method} ${each.value.path}"
  target    = "integrations/${aws_apigatewayv2_integration.this[each.key].id}"
}

# Create the permission for lambdas
resource "aws_lambda_permission" "this" {
  for_each = local.lambda_routes

  statement_id  = "AllowAPIGatewayInvoke"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.this[each.key].function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.tickets.execution_arn}/*/*"
}
