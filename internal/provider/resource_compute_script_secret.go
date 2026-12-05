// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/api"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"strconv"
	"strings"
)

var _ resource.Resource = &ComputeScriptSecretResource{}
var _ resource.ResourceWithConfigure = &ComputeScriptSecretResource{}
var _ resource.ResourceWithImportState = &ComputeScriptSecretResource{}

func NewComputeScriptSecretResource() resource.Resource {
	return &ComputeScriptSecretResource{}
}

type ComputeScriptSecretResource struct {
	client *api.Client
}

type ComputeScriptSecretResourceModel struct {
	Id             types.Int64  `tfsdk:"id"`
	Script         types.Int64  `tfsdk:"script"`
	Name           types.String `tfsdk:"name"`
	Value          types.String `tfsdk:"value"`
	ValueWo        types.String `tfsdk:"value_wo"`
	ValueWoVersion types.Int64  `tfsdk:"value_wo_version"`
}

func (r *ComputeScriptSecretResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_compute_script_secret"
}

func (r *ComputeScriptSecretResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This resource manages a secret for a Compute Script in bunny.net.",

		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the secret.",
			},
			"script": schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
				Description: "The ID of the associated compute script.",
			},
			"name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the secret.",
			},
			"value": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("value"), path.MatchRoot("value_wo")),
				},
				Description: "The value of the secret. It is stored in the Terraform state; use `value_wo` to keep it out. Exactly one of `value` and `value_wo` must be set.",
			},
			"value_wo": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				WriteOnly:   true,
				Description: "The value of the secret, as a write-only argument: it is sent to bunny.net but never stored in the Terraform plan or state. Terraform cannot detect a change to it, so change `value_wo_version` as well to have a new value sent. Exactly one of `value` and `value_wo` must be set.",
			},
			"value_wo_version": schema.Int64Attribute{
				Optional: true,
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("value_wo")),
				},
				Description: "An arbitrary number stored in the state in place of `value_wo`. Change it to have the current `value_wo` sent to bunny.net.",
			},
		},
	}
}

func (r *ComputeScriptSecretResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *api.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *ComputeScriptSecretResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var dataTf ComputeScriptSecretResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &dataTf)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi := r.convertModelToApi(ctx, dataTf)

	value, diags := r.secretValue(ctx, req.Config, dataTf)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi.Value = value

	script, err := r.client.GetComputeScript(ctx, dataApi.ScriptId)
	if err != nil {
		resp.Diagnostics.AddError("Error finding compute script secret", err.Error())
		return
	}

	if script.ScriptType == api.ScriptTypeDns {
		resp.Diagnostics.AddError("Error finding compute script secret", "404 Not Found")
		return
	}

	dataApi, err = r.client.CreateComputeScriptSecret(ctx, dataApi)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create compute script secret", err.Error())
		return
	}

	tflog.Info(ctx, fmt.Sprintf("created compute script secret %d", dataApi.Id))

	dataTf, diags = r.convertApiToModel(dataApi, dataTf)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *ComputeScriptSecretResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ComputeScriptSecretResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi, err := r.client.GetComputeScriptSecretByName(ctx, data.Script.ValueInt64(), data.Name.ValueString())
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error fetching compute script secret", err.Error()))
		return
	}

	dataTf, diags := r.convertApiToModel(dataApi, data)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *ComputeScriptSecretResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data ComputeScriptSecretResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi := r.convertModelToApi(ctx, data)

	value, diags := r.secretValue(ctx, req.Config, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi.Value = value

	dataApi, err := r.client.UpdateComputeScriptSecret(ctx, dataApi)
	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error updating compute script secret", err.Error()))
		return
	}

	tflog.Info(ctx, fmt.Sprintf("updated compute script secret %d", dataApi.Id))

	dataTf, diags := r.convertApiToModel(dataApi, data)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *ComputeScriptSecretResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ComputeScriptSecretResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteComputeScriptSecret(ctx, data.Script.ValueInt64(), data.Id.ValueInt64())
	if err != nil && !errors.Is(err, api.ErrNotFound) {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error deleting compute script secret", err.Error()))
	}
}

func (r *ComputeScriptSecretResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	scriptIdStr, name, ok := strings.Cut(req.ID, "|")
	if !ok {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error finding compute script secret", "Use \"<scriptId>|<secretName>\" as ID on terraform import command"))
		return
	}

	scriptId, err := strconv.ParseInt(scriptIdStr, 10, 64)
	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error finding compute script secret", "Invalid compute script ID: "+err.Error()))
		return
	}

	script, err := r.client.GetComputeScript(ctx, scriptId)
	if err != nil {
		resp.Diagnostics.AddError("Error finding compute script secret", err.Error())
		return
	}

	if script.ScriptType == api.ScriptTypeDns {
		resp.Diagnostics.AddError("Error finding compute script secret", "404 Not Found")
		return
	}

	dataApi, err := r.client.GetComputeScriptSecretByName(ctx, scriptId, name)

	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error fetching compute script secret", err.Error()))
		return
	}

	dataTf, diags := r.convertApiToModel(dataApi, ComputeScriptSecretResourceModel{
		Value: types.StringValue(dataApi.Value),
	})
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

// secretValue returns the value to send to the API: value_wo when it is
// configured, value otherwise. A write-only attribute is only present in the
// configuration, never in the plan or the state.
func (r *ComputeScriptSecretResource) secretValue(ctx context.Context, config tfsdk.Config, dataTf ComputeScriptSecretResourceModel) (string, diag.Diagnostics) {
	var valueWo types.String
	diags := config.GetAttribute(ctx, path.Root("value_wo"), &valueWo)
	if diags.HasError() {
		return "", diags
	}

	if !valueWo.IsNull() {
		return valueWo.ValueString(), diags
	}

	return dataTf.Value.ValueString(), diags
}

func (r *ComputeScriptSecretResource) convertModelToApi(ctx context.Context, dataTf ComputeScriptSecretResourceModel) api.ComputeScriptSecret {
	dataApi := api.ComputeScriptSecret{}
	dataApi.Id = dataTf.Id.ValueInt64()
	dataApi.ScriptId = dataTf.Script.ValueInt64()
	dataApi.Name = dataTf.Name.ValueString()
	dataApi.Value = dataTf.Value.ValueString()

	return dataApi
}

// convertApiToModel takes the secret's value from the plan or the prior state,
// as the API never returns it. value stays null when value_wo is in use, and
// value_wo itself is never written to the state.
func (r *ComputeScriptSecretResource) convertApiToModel(dataApi api.ComputeScriptSecret, prior ComputeScriptSecretResourceModel) (ComputeScriptSecretResourceModel, diag.Diagnostics) {
	dataTf := ComputeScriptSecretResourceModel{}
	dataTf.Id = types.Int64Value(dataApi.Id)
	dataTf.Script = types.Int64Value(dataApi.ScriptId)
	dataTf.Name = types.StringValue(dataApi.Name)
	dataTf.Value = prior.Value
	dataTf.ValueWo = types.StringNull()
	dataTf.ValueWoVersion = prior.ValueWoVersion

	return dataTf, nil
}
