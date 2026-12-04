package provider

import (
	"context"
	"os"

	"github.com/dubeychandan996/terraform-provider-alertondown/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &AlertOnDownProvider{}

type AlertOnDownProvider struct {
	version string
}

type AlertOnDownProviderModel struct {
	APIKey   types.String `tfsdk:"api_key"`
	Endpoint types.String `tfsdk:"endpoint"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &AlertOnDownProvider{version: version}
	}
}

func (p *AlertOnDownProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "alertondown"
	resp.Version = p.version
}

func (p *AlertOnDownProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage AlertOnDown.com global uptime monitors declaratively with Terraform or OpenTofu.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "AlertOnDown API key (`aod_main_*` or `aod_mcp_*`). Can also be set via the `ALERTONDOWN_API_KEY` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "AlertOnDown API base URL. Defaults to `https://alertondown.com` or `ALERTONDOWN_ENDPOINT`.",
				Optional:            true,
			},
		},
	}
}

func (p *AlertOnDownProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data AlertOnDownProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := os.Getenv("ALERTONDOWN_API_KEY")
	if !data.APIKey.IsNull() && !data.APIKey.IsUnknown() {
		apiKey = data.APIKey.ValueString()
	}
	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing AlertOnDown API Key",
			"Configure `api_key` in the `alertondown` provider block or set the `ALERTONDOWN_API_KEY` environment variable. Generate keys at https://alertondown.com/integrations.",
		)
		return
	}

	endpoint := os.Getenv("ALERTONDOWN_ENDPOINT")
	if !data.Endpoint.IsNull() && !data.Endpoint.IsUnknown() {
		endpoint = data.Endpoint.ValueString()
	}
	if endpoint == "" {
		endpoint = "https://alertondown.com"
	}

	c := client.New(endpoint, apiKey)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *AlertOnDownProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewMonitorResource,
	}
}

func (p *AlertOnDownProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewMonitorsDataSource,
	}
}
