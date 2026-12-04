---
page_title: "AlertOnDown Provider"
subcategory: ""
description: |-
  Manage AlertOnDown.com global uptime monitors declaratively with Terraform or OpenTofu.
---

# AlertOnDown Provider

Use the AlertOnDown provider to manage global uptime monitors declaratively as Infrastructure-as-Code.

## Example Usage

```hcl
terraform {
  required_providers {
    alertondown = {
      source  = "dubeychandan996/alertondown"
      version = "~> 1.0"
    }
  }
}

provider "alertondown" {
  # Or export ALERTONDOWN_API_KEY="aod_main_..."
  api_key = var.alertondown_api_key
}

resource "alertondown_monitor" "api_health" {
  friendly_name         = "Checkout API (Prod)"
  target_url            = "https://api.example.com/health"
  monitor_type          = "http"
  interval_sec          = 60
  expected_status_codes = "200"
  check_ssl_errors      = true
}

data "alertondown_monitors" "all" {}
```

## Schema

### Optional

- `api_key` (String, Sensitive) AlertOnDown API key (`aod_main_*` or `aod_mcp_*`). Falls back to `ALERTONDOWN_API_KEY`.
- `endpoint` (String) AlertOnDown API base URL. Defaults to `https://alertondown.com` or `ALERTONDOWN_ENDPOINT`.
