#language: en
#utf-8

@all @email_client
Feature: The email client needs its credential to start

  @email_client_required_config
  Scenario: Starting without RESEND_API_KEY fails
    Then starting the application with "RESEND_API_KEY" set to "" should fail with "RESEND_API_KEY is required"
