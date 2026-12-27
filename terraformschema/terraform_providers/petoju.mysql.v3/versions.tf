# Schema-extraction pin for petoju.mysql.v3 (terraformschema bundle petoju.mysql.v3.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    mysql = {
      source  = "petoju/mysql"
      version = "~> 3.0"
    }
  }
}
