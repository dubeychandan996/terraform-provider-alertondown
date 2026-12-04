---
page_title: "alertondown_monitors Data Source - AlertOnDown"
description: |-
  Lists all active uptime monitors in your AlertOnDown workspace.
---

# alertondown_monitors (Data Source)

Reads all active uptime monitors in your authenticated AlertOnDown workspace.

## Example Usage

```hcl
data "alertondown_monitors" "workspace" {}

output "monitor_count" {
  value = length(data.alertondown_monitors.workspace.monitors)
}
```
