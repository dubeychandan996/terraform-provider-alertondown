# Terraform Provider for AlertOnDown

[![OpenTofu Registry](https://img.shields.io/badge/OpenTofu%20Registry-dubeychandan996%2Falertondown-FFDA18?logo=opentofu&logoColor=black)](https://search.opentofu.org/provider/dubeychandan996/alertondown/latest)

Official [Terraform](https://www.terraform.io/) & [OpenTofu](https://opentofu.org/) provider for [AlertOnDown.com](https://alertondown.com) — manage multi-ASN uptime monitors declaratively as Infrastructure-as-Code.

## Features

- **`alertondown_monitor` resource** — Full CRUD + `terraform import` support for HTTP, Keyword, API, API Chain, WebSocket, Ping, Port, UDP, DNS, Heartbeat, Visual, and SMTP monitors.
- **`alertondown_monitors` data source** — Query existing workspace monitors inside your Terraform modules.
- Built on the official **HashiCorp Terraform Plugin Framework (Protocol v6)**.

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
  # Or set ALERTONDOWN_API_KEY in your environment
  api_key = var.alertondown_api_key
}

resource "alertondown_monitor" "checkout_api" {
  friendly_name         = "Checkout API (Prod)"
  target_url            = "https://api.example.com/health"
  monitor_type          = "http"
  interval_sec          = 60
  expected_status_codes = "200"
  check_ssl_errors      = true
}
```

## Local Development & Testing

```bash
go mod tidy
go test -v ./...
go build -o terraform-provider-alertondown .
```

## Links

- Free Workspace (25 Monitors): [alertondown.com/sign-up](https://alertondown.com/sign-up)
- REST API v1, OpenAPI 3.1 & MCP Docs: [alertondown.com/docs/api](https://alertondown.com/docs/api)
- GitHub Action (CI/CD + `alertondown.yaml` Sync): [dubeychandan996/alertondown-action](https://github.com/dubeychandan996/alertondown-action)
- Terminal Waterfall CLI: [dubeychandan996/alertondown-cli](https://github.com/dubeychandan996/alertondown-cli)
- Multi-Agent MCP & Skills: [dubeychandan996/alertondown-mcp](https://github.com/dubeychandan996/alertondown-mcp)
