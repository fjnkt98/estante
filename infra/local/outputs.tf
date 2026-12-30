output "imports_bucket" {
  value = aws_s3_bucket.imports.bucket
}

output "catalog_queue_url" {
  value = aws_sqs_queue.catalog.url
}

output "cognito_user_pool_id" {
  value = aws_cognito_user_pool.console.id
}

output "cognito_client_id" {
  value = aws_cognito_user_pool_client.console.id
}

output "cognito_issuer" {
  value = "http://localhost:4566/${aws_cognito_user_pool.console.id}"
}

output "cognito_jwks_url" {
  value = "http://localhost:4566/${aws_cognito_user_pool.console.id}/.well-known/jwks.json"
}

output "console_username" {
  value = aws_cognito_user.console.username
}
