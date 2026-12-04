---
page_title: "alertondown_monitor Resource - AlertOnDown"
description: |-
  Manages an AlertOnDown uptime monitor.
---

# alertondown_monitor (Resource)

Manages an AlertOnDown uptime monitor (HTTP, Keyword, API, WebSocket, Port, DNS, Ping, UDP, Heartbeat, Visual, or SMTP).

## Example Usage

```hcl
resource "alertondown_monitor" "marketing" {
  friendly_name         = "Marketing Site"
  target_url            = "https://example.com"
  monitor_type          = "http"
  interval_sec          = 60
  timeout_ms            = 10000
  http_method           = "GET"
  expected_status_codes = "200-299"
  check_ssl_errors      = true
}
```

## Import

Import an existing monitor by its numeric AlertOnDown ID:

```bash
terraform import alertondown_monitor.marketing 12
```
