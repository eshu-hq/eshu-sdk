# Schema-extraction pin for hashicorp.azurerm.v4 (terraformschema bundle hashicorp.azurerm.v4.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 4.0"
    }
  }
}
