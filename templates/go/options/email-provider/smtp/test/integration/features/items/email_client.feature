#language: en
#utf-8

@all @email_client
Feature: The email client needs its credential to start

  @email_client_required_config
  Scenario: Starting without SMTP_HOST fails
    Then starting the application with "SMTP_HOST" set to "" should fail with "SMTP_HOST is required"
