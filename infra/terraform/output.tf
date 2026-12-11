output "api_url" {
  description = "Base API URL"
  value       = aws_apigatewayv2_stage.this.invoke_url
}

output "endpoint_urls" {
  description = "Endpoints"
  value = [
    for name, route in local.lambda_routes : {
      name   = name
      method = route.method
      path   = route.path
      url    = "${aws_apigatewayv2_stage.this.invoke_url}${route.path}"
    }
  ]
}
