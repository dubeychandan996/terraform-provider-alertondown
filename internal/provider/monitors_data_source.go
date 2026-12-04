package provider

import (
	"context"
	"fmt"

	"github.com/dubeychandan996/terraform-provider-alertondown/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &MonitorsDataSource{}

type MonitorsDataSource struct {
	client *client.Client
}

type MonitorItemModel struct {
	ID           types.Int64  `tfsdk:"id"`
	FriendlyName types.String `tfsdk:"friendly_name"`
	TargetURL    types.String `tfsdk:"target_url"`
	MonitorType  types.String `tfsdk:"monitor_type"`
	IntervalSec  types.Int64  `tfsdk:"interval_sec"`
	Status       types.String `tfsdk:"status"`
}

type MonitorsDataSourceModel struct {
	Monitors []MonitorItemModel `tfsdk:"monitors"`
}

func NewMonitorsDataSource() datasource.DataSource {
	return &MonitorsDataSource{}
}

func (d *MonitorsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitors"
}

func (d *MonitorsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all active uptime monitors in your AlertOnDown workspace.",
		Attributes: map[string]schema.Attribute{
			"monitors": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":            schema.Int64Attribute{Computed: true},
						"friendly_name": schema.StringAttribute{Computed: true},
						"target_url":    schema.StringAttribute{Computed: true},
						"monitor_type":  schema.StringAttribute{Computed: true},
						"interval_sec":  schema.Int64Attribute{Computed: true},
						"status":        schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *MonitorsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Data Source Configure Type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *MonitorsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	list, err := d.client.ListMonitors(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Failed to list AlertOnDown monitors", err.Error())
		return
	}

	var state MonitorsDataSourceModel
	for _, m := range list {
		state.Monitors = append(state.Monitors, MonitorItemModel{
			ID:           types.Int64Value(m.ID),
			FriendlyName: types.StringValue(m.FriendlyName),
			TargetURL:    types.StringValue(m.TargetURL),
			MonitorType:  types.StringValue(m.MonitorType),
			IntervalSec:  types.Int64Value(m.IntervalSec),
			Status:       types.StringValue(m.Status),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
