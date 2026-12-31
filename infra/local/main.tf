terraform {
  required_version = ">= 1.9.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}

provider "aws" {
  region                      = var.aws_region
  access_key                  = "test"
  secret_key                  = "test"
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true
  s3_use_path_style           = true

  endpoints {
    s3         = var.aws_endpoint
    sqs        = var.aws_endpoint
    cognitoidp = var.aws_endpoint
    ses        = var.aws_endpoint
    sts        = var.aws_endpoint
    iam        = var.aws_endpoint
  }
}

resource "aws_s3_bucket" "imports" {
  bucket = "estante-imports"
}

resource "aws_sqs_queue" "catalog" {
  name = "estante-catalog"
}

resource "aws_ses_email_identity" "noreply" {
  email = "noreply@example.com"
}

resource "aws_cognito_user_pool" "console" {
  name           = "estante-console"
  user_pool_tier = "ESSENTIALS"

  sign_in_policy {
    allowed_first_auth_factors = ["EMAIL_OTP", "WEB_AUTHN"]
  }

  email_configuration {
    email_sending_account = "DEVELOPER"
    from_email_address    = "noreply@example.com"
    source_arn            = aws_ses_email_identity.noreply.arn
  }

  web_authn_configuration {
    relying_party_id  = "localhost"
    user_verification = "preferred"
  }
}

resource "aws_cognito_user_pool_client" "console" {
  name                                 = "estante-console"
  user_pool_id                         = aws_cognito_user_pool.console.id
  generate_secret                      = false
  allowed_oauth_flows_user_pool_client = true
  allowed_oauth_flows                  = ["code"]
  allowed_oauth_scopes                 = ["openid"]
  supported_identity_providers         = ["COGNITO"]
  callback_urls                        = ["http://localhost:5173/callback"]
  logout_urls                          = ["http://localhost:5173/"]
  explicit_auth_flows                  = ["ALLOW_USER_AUTH", "ALLOW_REFRESH_TOKEN_AUTH"]
  prevent_user_existence_errors        = "ENABLED"
}

resource "aws_cognito_user" "console" {
  user_pool_id = aws_cognito_user_pool.console.id
  username     = "owner@example.com"
  attributes = {
    email          = "owner@example.com"
    email_verified = "true"
  }
}
