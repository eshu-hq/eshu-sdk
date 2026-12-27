# Schema-extraction pin for cyrilgdn.rabbitmq.v1 (terraformschema bundle cyrilgdn.rabbitmq.v1.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    rabbitmq = {
      source  = "cyrilgdn/rabbitmq"
      version = "~> 1.0"
    }
  }
}
