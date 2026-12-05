// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/api"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/computecontainerimageresourcevalidator"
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
)

var _ resource.Resource = &ComputeContainerImageregistryResource{}
var _ resource.ResourceWithConfigure = &ComputeContainerImageregistryResource{}
var _ resource.ResourceWithImportState = &ComputeContainerImageregistryResource{}

func NewComputeContainerImageregistryResource() resource.Resource {
	return &ComputeContainerImageregistryResource{}
}

type ComputeContainerImageregistryResource struct {
	client *api.Client
}

type ComputeContainerImageregistryResourceModel struct {
	Id             types.Int64  `tfsdk:"id"`
	Registry       types.String `tfsdk:"registry"`
	Username       types.String `tfsdk:"username"`
	Token          types.String `tfsdk:"token"`
	TokenWo        types.String `tfsdk:"token_wo"`
	TokenWoVersion types.Int64  `tfsdk:"token_wo_version"`
}

func (r *ComputeContainerImageregistryResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_compute_container_imageregistry"
}

func (r *ComputeContainerImageregistryResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This resource manages an Image Registry connection for Magic Containers in bunny.net.",

		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Description: "The unique identifier for the image registry.",
			},
			"registry": schema.StringAttribute{
				Required:    true,
				Description: "The registry type. Use `DockerHub`, `GitHub`, or a hostname (with optional port) for OCI-compliant registries.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					computecontainerimageresourcevalidator.Registry(),
				},
			},
			"username": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The username used to authenticate to the registry.",
			},
			"token": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("token"), path.MatchRoot("token_wo")),
				},
				Description: "The token used to authenticate to the registry. It is stored in the Terraform state; use `token_wo` to keep it out. Exactly one of `token` and `token_wo` must be set. If you are importing a resource, declare the token as an empty string.",
			},
			"token_wo": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				WriteOnly:   true,
				Description: "The token used to authenticate to the registry, as a write-only argument: it is sent to bunny.net but never stored in the Terraform plan or state. Terraform cannot detect a change to it, so change `token_wo_version` as well to have a new token sent. Exactly one of `token` and `token_wo` must be set.",
			},
			"token_wo_version": schema.Int64Attribute{
				Optional: true,
				Validators: []validator.Int64{
					int64validator.AlsoRequires(path.MatchRoot("token_wo")),
				},
				Description: "An arbitrary number stored in the state in place of `token_wo`. Change it to have the current `token_wo` sent to bunny.net.",
			},
		},
	}
}

func (r *ComputeContainerImageregistryResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ComputeContainerImageregistryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var dataTf ComputeContainerImageregistryResourceModel
	var diags diag.Diagnostics
	resp.Diagnostics.Append(req.Plan.Get(ctx, &dataTf)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi := r.convertModelToApi(ctx, dataTf)

	token, diags := r.token(ctx, req.Config, dataTf)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi.Token = token

	dataApi, err := r.client.CreateComputeContainerImageregistry(ctx, dataApi)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create container image registry", err.Error())
		return
	}

	tflog.Info(ctx, "created container image registry "+dataApi.DisplayName+"/"+dataApi.UserName)
	dataTf, diags = r.convertApiToModel(dataApi, dataTf)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *ComputeContainerImageregistryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ComputeContainerImageregistryResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi, err := r.client.GetComputeContainerImageregistry(ctx, data.Id.ValueInt64())
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error fetching container image registry", err.Error()))
		return
	}

	dataTf, diags := r.convertApiToModel(dataApi, data)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *ComputeContainerImageregistryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data ComputeContainerImageregistryResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi := r.convertModelToApi(ctx, data)

	token, diags := r.token(ctx, req.Config, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi.Token = token

	dataApi, err := r.client.UpdateComputeContainerImageregistry(ctx, dataApi)

	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error updating container image registry", err.Error()))
		return
	}

	dataTf, diags := r.convertApiToModel(dataApi, data)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *ComputeContainerImageregistryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ComputeContainerImageregistryResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteComputeContainerImageregistry(ctx, data.Id.ValueInt64())
	if err != nil && !errors.Is(err, api.ErrNotFound) {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error deleting container image registry", err.Error()))
	}
}

func (r *ComputeContainerImageregistryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error converting ID to integer", err.Error()))
		return
	}

	dataApi, err := r.client.GetComputeContainerImageregistry(ctx, id)
	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error fetching container image registry", err.Error()))
		return
	}

	dataTf, diags := r.convertApiToModel(dataApi, ComputeContainerImageregistryResourceModel{Token: types.StringValue("")})
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

// token returns the token to send to the API: token_wo when it is set,
// otherwise token. Write-only attributes are only present in the config.
func (r *ComputeContainerImageregistryResource) token(ctx context.Context, config tfsdk.Config, dataTf ComputeContainerImageregistryResourceModel) (string, diag.Diagnostics) {
	var tokenWo types.String
	diags := config.GetAttribute(ctx, path.Root("token_wo"), &tokenWo)
	if diags.HasError() {
		return "", diags
	}

	if !tokenWo.IsNull() {
		return tokenWo.ValueString(), diags
	}

	return dataTf.Token.ValueString(), diags
}

func (r *ComputeContainerImageregistryResource) convertModelToApi(ctx context.Context, dataTf ComputeContainerImageregistryResourceModel) api.ComputeContainerImageregistry {
	dataApi := api.ComputeContainerImageregistry{}
	dataApi.Id = dataTf.Id.ValueInt64()
	dataApi.DisplayName = dataTf.Registry.ValueString()
	dataApi.UserName = dataTf.Username.ValueString()
	dataApi.Token = dataTf.Token.ValueString()

	// registry
	{
		tfRegistry := dataTf.Registry.ValueString()
		if v, ok := computeContainerImageRegistryHostnameMap[tfRegistry]; ok {
			dataApi.Type = tfRegistry
			dataApi.HostName = v
		} else {
			dataApi.Type = "OCI"
			dataApi.HostName = tfRegistry
		}
	}

	return dataApi
}

// The API never returns the token, so token and token_wo_version are carried
// over from the plan or the prior state. token_wo is never stored.
func (r *ComputeContainerImageregistryResource) convertApiToModel(dataApi api.ComputeContainerImageregistry, prior ComputeContainerImageregistryResourceModel) (ComputeContainerImageregistryResourceModel, diag.Diagnostics) {
	dataTf := ComputeContainerImageregistryResourceModel{}
	dataTf.Id = types.Int64Value(dataApi.Id)
	dataTf.Username = types.StringValue(dataApi.UserName)
	dataTf.Token = prior.Token
	dataTf.TokenWo = types.StringNull()
	dataTf.TokenWoVersion = prior.TokenWoVersion

	// registry
	{
		var tfRegistry string
		for k, hostname := range computeContainerImageRegistryHostnameMap {
			if dataApi.HostName == hostname {
				tfRegistry = k
				break
			}
		}

		if tfRegistry == "" {
			tfRegistry = dataApi.HostName
		}

		dataTf.Registry = types.StringValue(tfRegistry)
	}

	return dataTf, nil
}
