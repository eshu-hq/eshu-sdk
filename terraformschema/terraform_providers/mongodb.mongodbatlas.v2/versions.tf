# Schema-extraction pin for mongodb.mongodbatlas.v2 (terraformschema bundle mongodb.mongodbatlas.v2.json.gz).
# No provider block: `terraform providers schema -json` reads the schema
# from the downloaded plugin and needs no credentials or configuration.
terraform {
  required_providers {
    mongodbatlas = {
      source  = "mongodb/mongodbatlas"
      version = "~> 2.0"
    }
  }
}
