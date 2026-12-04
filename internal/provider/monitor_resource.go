package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/dubeychandan996/terraform-provider-alertondown/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &MonitorResource{}
	_ resource.ResourceWithImportState = &MonitorResource{}
)

type MonitorResource struct {
	client *client.Client
}

type MonitorResourceModel struct {
	ID                  types.Int64  `tfsdk:"id"`
	FriendlyName        types.String `tfsdk:"friendly_name"`
	TargetURL           types.String `tfsdk:"target_url"`
	MonitorType         types.String `tfsdk:"monitor_type"`
	IntervalSec         types.Int64  `tfsdk:"interval_sec"`
	TimeoutMs           types.Int64  `tfsdk:"timeout_ms"`
	HTTPMethod          types.String `tfsdk:"http_method"`
	ExpectedStatusCodes types.String `tfsdk:"expected_status_codes"`
	CheckSSLErrors      types.Bool   `tfsdk:"check_ssl_errors"`
	Status              types.String `tfsdk:"status"`
}

func NewMonitorResource() resource.Resource {
	return &MonitorResource{}
}

func (r *MonitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

func (r *MonitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an AlertOnDown uptime monitor (HTTP, Keyword, API, WebSocket, Port, DNS, Ping, UDP, Heartbeat, Visual, or SMTP).",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "Numeric AlertOnDown monitor ID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"friendly_name": schema.StringAttribute{
				MarkdownDescription: "Display name for the monitor.",
				Required:            true,
			},
			"target_url": schema.StringAttribute{
				MarkdownDescription: "Public URL, hostname, or endpoint to monitor.",
				Required:            true,
			},
			"monitor_type": schema.StringAttribute{
				MarkdownDescription: "Monitor protocol (`http`, `keyword`, `api`, `api_chain`, `websocket`, `ping`, `port`, `udp`, `dns`, `heartbeat`, `visual`, `smtp_email`).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("http"),
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"interval_sec": schema.Int64Attribute{
				MarkdownDescription: "Check interval in seconds (must meet workspace plan minimum).",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(60),
			},
			"timeout_ms": schema.Int64Attribute{
				MarkdownDescription: "Probe timeout in milliseconds (1000-60000).",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(10000),
			},
			"http_method": schema.StringAttribute{
				MarkdownDescription: "HTTP verb (`GET`, `POST`, `HEAD`, `PUT`, `PATCH`, `DELETE`).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("GET"),
			},
			"expected_status_codes": schema.StringAttribute{
				MarkdownDescription: "Expected HTTP status code range (for example, `200-299` or `200`).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("200-299"),
			},
			"check_ssl_errors": schema.BoolAttribute{
				MarkdownDescription: "Alert on TLS certificate validation errors.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Current live monitor status (`up`, `down`, `paused`, `maintenance`).",
				Computed:            true,
			},
		},
	}
}

func (r *MonitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *MonitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan MonitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	checkSSL := plan.CheckSSLErrors.ValueBool()
	id, err := r.client.CreateMonitor(ctx, client.CreateMonitorRequest{
		FriendlyName:        plan.FriendlyName.ValueString(),
		TargetURL:           plan.TargetURL.ValueString(),
		MonitorType:         plan.MonitorType.ValueString(),
		IntervalSec:         plan.IntervalSec.ValueInt64(),
		TimeoutMs:           plan.TimeoutMs.ValueInt64(),
		HTTPMethod:          plan.HTTPMethod.ValueString(),
		ExpectedStatusCodes: plan.ExpectedStatusCodes.ValueString(),
		CheckSSLErrors:      &checkSSL,
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to create AlertOnDown monitor", err.Error())
		return
	}

	mon, found, err := r.client.GetMonitor(ctx, id)
	if err != nil || !found {
		plan.ID = types.Int64Value(id)
		plan.Status = types.StringValue("up")
	} else {
		applyMonitorToState(&plan, mon)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *MonitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state MonitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	mon, found, err := r.client.GetMonitor(ctx, state.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read AlertOnDown monitor", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	applyMonitorToState(&state, mon)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *MonitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state MonitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.FriendlyName.ValueString()
	url := plan.TargetURL.ValueString()
	interval := plan.IntervalSec.ValueInt64()
	timeout := plan.TimeoutMs.ValueInt64()
	method := plan.HTTPMethod.ValueString()
	codes := plan.ExpectedStatusCodes.ValueString()
	ssl := plan.CheckSSLErrors.ValueBool()

	if err := r.client.UpdateMonitor(ctx, state.ID.ValueInt64(), client.UpdateMonitorRequest{
		FriendlyName:        &name,
		TargetURL:           &url,
		IntervalSec:         &interval,
		TimeoutMs:           &timeout,
		HTTPMethod:          &method,
		ExpectedStatusCodes: &codes,
		CheckSSLErrors:      &ssl,
	}); err != nil {
		resp.Diagnostics.AddError("Failed to update AlertOnDown monitor", err.Error())
		return
	}

	mon, found, err := r.client.GetMonitor(ctx, state.ID.ValueInt64())
	if err != nil || !found {
		plan.ID = state.ID
		plan.Status = state.Status
	} else {
		applyMonitorToState(&plan, mon)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *MonitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state MonitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteMonitor(ctx, state.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Failed to delete AlertOnDown monitor", err.Error())
	}
}

func (r *MonitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || id <= 0 {
		resp.Diagnostics.AddError("Invalid monitor ID", "Import ID must be a positive numeric AlertOnDown monitor ID.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func applyMonitorToState(model *MonitorResourceModel, mon *client.Monitor) {
	model.ID = types.Int64Value(mon.ID)
	model.FriendlyName = types.StringValue(mon.FriendlyName)
	model.TargetURL = types.StringValue(mon.TargetURL)
	if mon.MonitorType != "" {
		model.MonitorType = types.StringValue(mon.MonitorType)
	}
	if mon.IntervalSec > 0 {
		model.IntervalSec = types.Int64Value(mon.IntervalSec)
	}
	if mon.TimeoutMs > 0 {
		model.TimeoutMs = types.Int64Value(mon.TimeoutMs)
	}
	if mon.HTTPMethod != "" {
		model.HTTPMethod = types.StringValue(mon.HTTPMethod)
	}
	if mon.ExpectedStatusCodes != "" {
		model.ExpectedStatusCodes = types.StringValue(mon.ExpectedStatusCodes)
	}
	model.CheckSSLErrors = types.BoolValue(mon.CheckSSLErrors)
	if mon.Status != "" {
		model.Status = types.StringValue(mon.Status)
	}
}
