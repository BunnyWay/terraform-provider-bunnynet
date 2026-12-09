// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/api"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/storagezoneresourcevalidator"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"golang.org/x/exp/maps"
	"os"
	"regexp"
	"strconv"
	"time"
)

var _ resource.Resource = &StorageZoneResource{}
var _ resource.ResourceWithConfigure = &StorageZoneResource{}
var _ resource.ResourceWithConfigValidators = &StorageZoneResource{}
var _ resource.ResourceWithImportState = &StorageZoneResource{}

func NewStorageZoneResource() resource.Resource {
	return &StorageZoneResource{}
}

type StorageZoneResource struct {
	client *api.Client
}

type StorageZoneResourceModel struct {
	Id                 types.Int64  `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Password           types.String `tfsdk:"password"`
	ReadOnlyPassword   types.String `tfsdk:"password_readonly"`
	Region             types.String `tfsdk:"region"`
	ReplicationRegions types.Set    `tfsdk:"replication_regions"`
	StorageHostname    types.String `tfsdk:"hostname"`
	S3Hostname         types.String `tfsdk:"hostname_s3"`
	Type               types.String `tfsdk:"type"`
	ZoneTier           types.String `tfsdk:"zone_tier"`
	Custom404FilePath  types.String `tfsdk:"custom_404_file_path"`
	Rewrite404To200    types.Bool   `tfsdk:"rewrite_404_to_200"`
	DateModified       types.String `tfsdk:"date_modified"`
	FtpEnabled         types.Bool   `tfsdk:"ftp_enabled"`
	SftpEnabled        types.Bool   `tfsdk:"sftp_enabled"`
}

func (r *StorageZoneResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_storage_zone"
}

func (r *StorageZoneResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This resource manages a bunny.net storage zone. It is used to create and manage storage zones.",

		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the storage zone.",
			},
			"name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(4, 64),
					stringvalidator.RegexMatches(regexp.MustCompile("^[a-z0-9-]+$"), "should only contain lowercase letters, numbers and dash"),
				},
				Description: "The name of the storage zone.",
			},
			"region": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The region where the storage zone is located.",
			},
			"replication_regions": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
				Description: "A set of regions for data replication.",
			},
			"type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("Standard"),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(maps.Values(storageZoneTypeMap)...),
				},
				MarkdownDescription: generateMarkdownMapOptions(storageZoneTypeMap),
			},
			"zone_tier": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(maps.Values(storageZoneTierMap)...),
				},
				MarkdownDescription: generateMarkdownMapOptions(storageZoneTierMap),
			},
			"hostname": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The hostname for accessing the storage zone over HTTP API.",
			},
			"hostname_s3": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The hostname for accessing the storage zone over S3.",
			},
			"password": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The password for accessing the storage zone.",
			},
			"password_readonly": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The read-only password for accessing the storage zone.",
			},
			"custom_404_file_path": schema.StringAttribute{
				Optional:    true,
				Description: "The file path for a custom 404 error page.",
			},
			"rewrite_404_to_200": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Indicates whether to rewrite 404 errors to 200 status.",
			},
			"date_modified": schema.StringAttribute{
				Computed:    true,
				Description: "The date when the zone was last modified.",
			},
			"ftp_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
				Description: "Indicates whether the storage zone can be accessed over FTP. When not set, new storage zones have FTP disabled and existing storage zones keep their current setting.",
			},
			"sftp_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
				Description: "Indicates whether the storage zone can be accessed over SFTP. When not set, new storage zones have SFTP disabled and existing storage zones keep their current setting.",
			},
		},
	}
}

func (r *StorageZoneResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		storagezoneresourcevalidator.Region(),
	}
}

func (r *StorageZoneResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *StorageZoneResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var dataTf StorageZoneResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &dataTf)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi := r.convertModelToApi(ctx, dataTf)
	dataResultApi, err := r.client.CreateStorageZone(ctx, dataApi)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create storage zone", err.Error())
		return
	}

	dataTf, diags := r.convertApiToModel(dataResultApi)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	// @TODO inject via r.Configure()
	if os.Getenv("TF_ACC") == "1" {
		tflog.Warn(ctx, "Added artificial delay to allow for backend processing")
		time.Sleep(5 * time.Second)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *StorageZoneResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data StorageZoneResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi, err := r.client.GetStorageZone(ctx, data.Id.ValueInt64())
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error fetching storage zone", err.Error()))
		return
	}

	dataTf, diags := r.convertApiToModel(dataApi)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *StorageZoneResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data StorageZoneResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// removing a region from replication_regions is not allowed
	{
		attrPath := path.Root("replication_regions")
		var originalValues []string
		req.State.GetAttribute(ctx, attrPath, &originalValues)

		var newValues []string
		req.Plan.GetAttribute(ctx, attrPath, &newValues)

		diff := utils.SliceDiff(originalValues, newValues)
		if len(diff) > 0 {
			resp.Diagnostics.Append(diag.NewAttributeErrorDiagnostic(attrPath, "Error updating storage zone", "Once set, a region cannot be removed from the replication_regions list."))
			return
		}
	}

	dataApi := r.convertModelToApi(ctx, data)
	dataApi, err := r.client.UpdateStorageZone(ctx, dataApi)
	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error updating storage zone", err.Error()))
		return
	}

	dataTf, diags := r.convertApiToModel(dataApi)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *StorageZoneResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data StorageZoneResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteStorageZone(ctx, data.Id.ValueInt64())
	if err != nil && !errors.Is(err, api.ErrNotFound) {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error deleting storage zone", err.Error()))
	}
}

func (r *StorageZoneResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error converting ID to integer", err.Error()))
		return
	}

	dataApi, err := r.client.GetStorageZone(ctx, id)
	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error fetching storage zone", err.Error()))
		return
	}

	dataTf, diags := r.convertApiToModel(dataApi)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	if len(dataApi.ReplicationRegions) == 0 {
		dataTf.ReplicationRegions = types.SetNull(types.StringType)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *StorageZoneResource) convertModelToApi(ctx context.Context, dataTf StorageZoneResourceModel) api.StorageZone {
	var dataApi api.StorageZone
	dataApi.Id = dataTf.Id.ValueInt64()
	dataApi.Name = dataTf.Name.ValueString()
	dataApi.Password = dataTf.Password.ValueString()
	dataApi.ReadOnlyPassword = dataTf.ReadOnlyPassword.ValueString()
	dataApi.StorageZoneType = mapValueToKey(storageZoneTypeMap, dataTf.Type.ValueString())
	dataApi.ZoneTier = mapValueToKey(storageZoneTierMap, dataTf.ZoneTier.ValueString())
	dataApi.Region = dataTf.Region.ValueString()
	dataApi.Rewrite404To200 = dataTf.Rewrite404To200.ValueBool()
	dataApi.Custom404FilePath = dataTf.Custom404FilePath.ValueString()
	dataApi.DateModified = dataTf.DateModified.ValueString()
	dataApi.FtpEnabled = dataTf.FtpEnabled.ValueBool()
	dataApi.SftpEnabled = dataTf.SftpEnabled.ValueBool()

	{
		replicationRegions := []string{}
		dataTf.ReplicationRegions.ElementsAs(ctx, &replicationRegions, false)
		dataApi.ReplicationRegions = replicationRegions
	}

	return dataApi
}

func (r *StorageZoneResource) convertApiToModel(dataApi api.StorageZone) (StorageZoneResourceModel, diag.Diagnostics) {
	var dataTf StorageZoneResourceModel
	dataTf.Id = types.Int64Value(dataApi.Id)
	dataTf.Name = types.StringValue(dataApi.Name)
	dataTf.Password = types.StringValue(dataApi.Password)
	dataTf.ReadOnlyPassword = types.StringValue(dataApi.ReadOnlyPassword)
	dataTf.Type = types.StringValue(mapKeyToValue(storageZoneTypeMap, dataApi.StorageZoneType))
	dataTf.ZoneTier = types.StringValue(mapKeyToValue(storageZoneTierMap, dataApi.ZoneTier))
	dataTf.Region = types.StringValue(dataApi.Region)
	dataTf.Rewrite404To200 = types.BoolValue(dataApi.Rewrite404To200)
	dataTf.StorageHostname = types.StringValue(dataApi.StorageHostname)
	dataTf.S3Hostname = types.StringValue(dataApi.S3Hostname)
	dataTf.DateModified = types.StringValue(dataApi.DateModified)
	dataTf.Custom404FilePath = typeStringOrNull(dataApi.Custom404FilePath)
	dataTf.FtpEnabled = types.BoolValue(dataApi.FtpEnabled)
	dataTf.SftpEnabled = types.BoolValue(dataApi.SftpEnabled)

	{
		replicationRegions, err := utils.ConvertStringSliceToSet(dataApi.ReplicationRegions)
		if err != nil {
			return dataTf, err
		}

		dataTf.ReplicationRegions = replicationRegions
	}

	return dataTf, nil
}
