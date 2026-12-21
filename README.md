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


## Full AlertOnDown Developer Ecosystem

- **25 Free Zero-Signup Edge Tools**: [5-in-1 Site Audit](https://alertondown.com/tools/site-audit), [Global DNS Propagation](https://alertondown.com/tools/dns-propagation), [Email Deliverability (SPF/DKIM/DMARC/RBL)](https://alertondown.com/tools/email-deliverability), [robots.txt & Sitemap Simulator](https://alertondown.com/tools/robots-sitemap-checker), [SSL Chain & PEM Decoder](https://alertondown.com/tools/ssl-chain-decoder), [SLO Burn-Rate Calculator](https://alertondown.com/tools/slo-burn-rate), [CSP Generator](https://alertondown.com/tools/csp-generator) & more at [alertondown.com/tools](https://alertondown.com/tools)
- **Zero-API-Key GitHub Action (`v1.1.0`)**: `uses: dubeychandan996/alertondown-action@v1` with `mode: audit` (`fail-under: "80"`), `mode: seo`, `mode: email`, deploy markers & `alertondown.yaml` sync
- **Terminal CLI (`v1.3.0`)**: `npx @alertondown/cli audit https://yourapp.com --fail-under 80` · Homebrew `brew install dubeychandan996/tap/alertondown` · Docker `ghcr.io/dubeychandan996/alertondown-cli`
- **8 Official Zero-Dependency SDKs**: [alertondown.com/sdks](https://alertondown.com/sdks) (JS/TS, Python, Go, PHP, Rust, Ruby, Java, .NET)
- **OpenTofu & Terraform Provider**: [search.opentofu.org/provider/dubeychandan996/alertondown](https://search.opentofu.org/provider/dubeychandan996/alertondown/latest)
- **Hosted OAuth 2.1 MCP Server**: `https://alertondown.com/api/mcp` ([Docs](https://alertondown.com/docs/api)) · **25 Commercial Monitors Free Forever**: [alertondown.com](https://alertondown.com)

