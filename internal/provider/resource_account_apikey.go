// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/accountapikeyplanmodifier"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/accountapikeyresourcevalidator"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/api"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/customtype"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"strconv"
	"time"
)

var _ resource.Resource = &AccountApikeyResource{}
var _ resource.ResourceWithConfigure = &AccountApikeyResource{}
var _ resource.ResourceWithConfigValidators = &AccountApikeyResource{}
var _ resource.ResourceWithImportState = &AccountApikeyResource{}

func NewAccountApikeyResource() resource.Resource {
	return &AccountApikeyResource{}
}

type AccountApikeyResource struct {
	client *api.Client
}

type AccountApikeyResourceModel struct {
	Id              types.String `tfsdk:"id"`
	Apikey          types.String `tfsdk:"apikey"`
	Name            types.String `tfsdk:"name"`
	Expiration      types.String `tfsdk:"expiration"`
	Ips             types.Set    `tfsdk:"ips"`
	AllowEverything types.Bool   `tfsdk:"allow_everything"`
	Permissions     types.Set    `tfsdk:"permissions"`

	// resources
	Database       types.Set `tfsdk:"databases"`
	DnsZone        types.Set `tfsdk:"dnszones"`
	EdgeScript     types.Set `tfsdk:"edgescripts"`
	Loadbalancer   types.Set `tfsdk:"loadbalancers"`
	MagicContainer types.Set `tfsdk:"magiccontainers"`
	Pullzone       types.Set `tfsdk:"pullzones"`
	Shield         types.Set `tfsdk:"shieldzones"`
	StorageZone    types.Set `tfsdk:"storagezones"`
	VideoLibrary   types.Set `tfsdk:"videolibraries"`
}

func (r *AccountApikeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_account_apikey"
}

func (r *AccountApikeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This resource manages an account API key in bunny.net.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the API key.",
			},
			"apikey": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The API key.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the API key.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"expiration": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The expiration date of the API key.",
				Default:     stringdefault.StaticString(""),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					accountapikeyresourcevalidator.Expiration(),
				},
			},
			"ips": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
				Description: "The list of IP address restrictions.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(
						accountapikeyresourcevalidator.IpCidr(),
					),
				},
			},
			"allow_everything": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Indicates whether all permissions to all resources are granted.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Bool{
					boolvalidator.Equals(true),
				},
			},
			"permissions": schema.SetAttribute{
				ElementType: customtype.StringCaseInsensitiveType{},
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(customtype.StringCaseInsensitiveType{}, []attr.Value{})),
				Description: "The list of permissions granted to the API key.",
				PlanModifiers: []planmodifier.Set{
					accountapikeyplanmodifier.CaseInsensitiveStringSet(),
				},
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(
						stringvalidator.OneOfCaseInsensitive(accountApikeyPermissionsOptions...),
					),
				},
			},
			"databases": schema.SetAttribute{
				ElementType: customtype.StringCaseInsensitiveType{},
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(customtype.StringCaseInsensitiveType{}, []attr.Value{})),
				Description: "The list of Database IDs accessible via the API key. To grant access to all databases, use an empty list.",
				PlanModifiers: []planmodifier.Set{
					accountapikeyplanmodifier.CaseInsensitiveStringSet(),
				},
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("allow_everything")),
					setvalidator.AlsoRequires(path.MatchRoot("permissions")),
					setvalidator.NoNullValues(),
				},
			},
			"dnszones": schema.SetAttribute{
				ElementType: types.Int64Type,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
				Description: "The list of DNS Zone IDs accessible via the API key. To grant access to all DNS zones, use an empty list.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("allow_everything")),
					setvalidator.AlsoRequires(path.MatchRoot("permissions")),
					setvalidator.NoNullValues(),
				},
			},
			"edgescripts": schema.SetAttribute{
				ElementType: types.Int64Type,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
				Description: "The list of Compute Script IDs accessible via the API key. To grant access to all Compute Scripts, use an empty list.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("allow_everything")),
					setvalidator.AlsoRequires(path.MatchRoot("permissions")),
					setvalidator.NoNullValues(),
				},
			},
			"loadbalancers": schema.SetAttribute{
				ElementType: types.Int64Type,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
				Description: "The list of Loadbalancer IDs accessible via the API key. To grant access to all Loadbalancers, use an empty list.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("allow_everything")),
					setvalidator.AlsoRequires(path.MatchRoot("permissions")),
					setvalidator.NoNullValues(),
				},
			},
			"magiccontainers": schema.SetAttribute{
				ElementType: customtype.StringCaseInsensitiveType{},
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(customtype.StringCaseInsensitiveType{}, []attr.Value{})),
				Description: "The list of Compute Container App IDs accessible via the API key. To grant access to all Compute Container Apps, use an empty list.",
				PlanModifiers: []planmodifier.Set{
					accountapikeyplanmodifier.CaseInsensitiveStringSet(),
				},
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("allow_everything")),
					setvalidator.AlsoRequires(path.MatchRoot("permissions")),
					setvalidator.NoNullValues(),
				},
			},
			"pullzones": schema.SetAttribute{
				ElementType: types.Int64Type,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
				Description: "The list of Pullzone IDs accessible via the API key. To grant access to all Pullzones, use an empty list.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("allow_everything")),
					setvalidator.AlsoRequires(path.MatchRoot("permissions")),
					setvalidator.NoNullValues(),
				},
			},
			"shieldzones": schema.SetAttribute{
				ElementType: types.Int64Type,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
				Description: "The list of Shield Zone IDs accessible via the API key. To grant access to all Shield Zones, use an empty list.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("allow_everything")),
					setvalidator.AlsoRequires(path.MatchRoot("permissions")),
					setvalidator.NoNullValues(),
				},
			},
			"storagezones": schema.SetAttribute{
				ElementType: types.Int64Type,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
				Description: "The list of Storage Zone IDs accessible via the API key. To grant access to all Storage Zones, use an empty list.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("allow_everything")),
					setvalidator.AlsoRequires(path.MatchRoot("permissions")),
					setvalidator.NoNullValues(),
				},
			},
			"videolibraries": schema.SetAttribute{
				ElementType: types.Int64Type,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
				Description: "The list of Video Library IDs accessible via the API key. To grant access to all Video Libraries, use an empty list.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
				Validators: []validator.Set{
					setvalidator.ConflictsWith(path.MatchRoot("allow_everything")),
					setvalidator.AlsoRequires(path.MatchRoot("permissions")),
					setvalidator.NoNullValues(),
				},
			},
		},
	}
}

func (r *AccountApikeyResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		accountapikeyresourcevalidator.Resources(),
		resourcevalidator.ExactlyOneOf(
			path.MatchRoot("allow_everything"),
			path.MatchRoot("permissions"),
		),
	}
}

func (r *AccountApikeyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *AccountApikeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var dataTf AccountApikeyResourceModel
	var diags diag.Diagnostics

	resp.Diagnostics.Append(req.Plan.Get(ctx, &dataTf)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi, diags := r.convertModelToApi(ctx, dataTf)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	dataApi, err := r.client.CreateAccountApikey(ctx, dataApi)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create account API key", err.Error())
		return
	}

	tflog.Info(ctx, "created account api key "+dataApi.Id)

	dataTf, diags = r.convertApiToModel(dataApi)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *AccountApikeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data AccountApikeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataApi, err := r.client.GetAccountApikey(ctx, data.Id.ValueString())
	if err != nil {
		if errors.Is(err, api.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error fetching account API key", err.Error()))
		return
	}

	// read from state
	dataApi.Apikey = data.Apikey.ValueString()

	dataTf, diags := r.convertApiToModel(dataApi)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *AccountApikeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.Append(diag.NewErrorDiagnostic("Not supported", "Updating an API key is not supported."))
}

func (r *AccountApikeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data AccountApikeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteAccountApikey(ctx, data.Id.ValueString())
	if err != nil && !errors.Is(err, api.ErrNotFound) {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error deleting account API key", err.Error()))
	}
}

func (r *AccountApikeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	dataApi, err := r.client.GetAccountApikeyByName(ctx, req.ID)
	if err != nil {
		resp.Diagnostics.Append(diag.NewErrorDiagnostic("Error fetching account API key", err.Error()))
		return
	}

	dataTf, diags := r.convertApiToModel(dataApi)
	if diags != nil {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataTf)...)
}

func (r *AccountApikeyResource) convertModelToApi(ctx context.Context, dataTf AccountApikeyResourceModel) (api.AccountApikey, diag.Diagnostics) {
	var dataApi api.AccountApikey
	var diags diag.Diagnostics

	dataApi.Id = dataTf.Id.ValueString()
	dataApi.Name = dataTf.Name.ValueString()

	// expiration
	{
		expiration := dataTf.Expiration.ValueString()
		if expiration != "" {
			t, err := time.Parse("2006-01-02", expiration)
			if err != nil {
				diags.AddAttributeError(path.Root("expiration"), "Invalid attribute value", err.Error())
				return dataApi, diags
			}
			dataApi.Expiry = t.Format("2006-01-02T15:04:05")
		}
	}

	// ips
	{
		elements := dataTf.Ips.Elements()
		values := make([]string, 0, len(elements))
		for _, e := range elements {
			values = append(values, e.(types.String).ValueString())
		}
		dataApi.ValidIps = values
	}

	// allow_everything
	dataApi.GlobalAllow = dataTf.AllowEverything.ValueBool()
	if dataApi.GlobalAllow {
		return dataApi, nil
	}

	// permissions
	{
		elements := dataTf.Permissions.Elements()
		values := make([]string, 0, len(elements))
		for _, e := range elements {
			values = append(values, e.(customtype.StringCaseInsensitiveValue).ValueString())
		}
		dataApi.Permissions = values
	}

	// resources
	{
		dataApi.Resources = &api.AccountApikeyResources{
			Database:       r.convertResourceStringModelToApi(dataTf.Database),
			DnsZone:        r.convertResourceInt64ModelToApi(dataTf.DnsZone),
			EdgeScript:     r.convertResourceInt64ModelToApi(dataTf.EdgeScript),
			Loadbalancer:   r.convertResourceInt64ModelToApi(dataTf.Loadbalancer),
			MagicContainer: r.convertResourceStringModelToApi(dataTf.MagicContainer),
			Pullzone:       r.convertResourceInt64ModelToApi(dataTf.Pullzone),
			Shield:         r.convertResourceInt64ModelToApi(dataTf.Shield),
			StorageZone:    r.convertResourceInt64ModelToApi(dataTf.StorageZone),
			VideoLibrary:   r.convertResourceInt64ModelToApi(dataTf.VideoLibrary),
		}
	}

	return dataApi, nil
}

func (r *AccountApikeyResource) convertResourceInt64ModelToApi(set types.Set) []api.AccountApikeyResourceItem {
	elements := set.Elements()
	values := make([]api.AccountApikeyResourceItem, 0, len(elements))
	for _, e := range elements {
		values = append(values, api.AccountApikeyResourceItem{
			Id: fmt.Sprintf("%d", e.(types.Int64).ValueInt64()),
		})
	}

	return values
}

func (r *AccountApikeyResource) convertResourceStringModelToApi(set types.Set) []api.AccountApikeyResourceItem {
	elements := set.Elements()
	values := make([]api.AccountApikeyResourceItem, 0, len(elements))
	for _, e := range elements {
		values = append(values, api.AccountApikeyResourceItem{
			Id: e.(customtype.StringCaseInsensitiveValue).ValueString(),
		})
	}

	return values
}

func (r *AccountApikeyResource) convertApiToModel(dataApi api.AccountApikey) (AccountApikeyResourceModel, diag.Diagnostics) {
	var dataTf AccountApikeyResourceModel
	dataTf.Id = types.StringValue(dataApi.Id)
	dataTf.Apikey = types.StringValue(dataApi.Apikey)
	dataTf.Name = types.StringValue(dataApi.Name)

	// expiration
	{
		if dataApi.Expiry == "" {
			dataTf.Expiration = types.StringValue("")
		} else {
			t, err := time.Parse("2006-01-02T03:04:05", dataApi.Expiry)
			if err != nil {
				var diags diag.Diagnostics
				diags.AddAttributeError(path.Root("expiration"), "Invalid attribute value", err.Error())
				return dataTf, diags
			}

			dataTf.Expiration = types.StringValue(t.Format("2006-01-02"))
		}
	}

	// ips
	{
		items, diags := utils.ConvertStringSliceToSet(dataApi.ValidIps)
		if diags.HasError() {
			return dataTf, diags
		}

		dataTf.Ips = items
	}

	// allow_everything
	dataTf.AllowEverything = types.BoolValue(dataApi.GlobalAllow)
	if dataApi.GlobalAllow {
		dataTf.Permissions = types.SetValueMust(types.StringType, []attr.Value{})

		dataTf.Database = types.SetValueMust(customtype.StringCaseInsensitiveType{}, []attr.Value{})
		dataTf.DnsZone = types.SetValueMust(types.Int64Type, []attr.Value{})
		dataTf.EdgeScript = types.SetValueMust(types.Int64Type, []attr.Value{})
		dataTf.Loadbalancer = types.SetValueMust(types.Int64Type, []attr.Value{})
		dataTf.MagicContainer = types.SetValueMust(customtype.StringCaseInsensitiveType{}, []attr.Value{})
		dataTf.Pullzone = types.SetValueMust(types.Int64Type, []attr.Value{})
		dataTf.Shield = types.SetValueMust(types.Int64Type, []attr.Value{})
		dataTf.StorageZone = types.SetValueMust(types.Int64Type, []attr.Value{})
		dataTf.VideoLibrary = types.SetValueMust(types.Int64Type, []attr.Value{})

		return dataTf, nil
	}

	// permissions
	{
		items, diags := utils.ConvertStringSliceToSet(dataApi.Permissions)
		if diags != nil {
			return dataTf, diags
		}

		dataTf.Permissions = items
	}

	// resources
	{
		if dataApi.Resources == nil {
			var diags diag.Diagnostics
			diags.AddAttributeError(path.Root("resources"), "Unexpected API result", "Unexpected empty resources with GlobalAllow=false")
			return dataTf, diags
		}

		// Database
		{
			setValue, diags := r.convertResourceStringApiToModel(dataApi.Resources.Database)
			if diags.HasError() {
				return dataTf, diags
			}

			dataTf.Database = setValue
		}

		// DnsZone
		{
			setValue, diags := r.convertResourceInt64ApiToModel(dataApi.Resources.DnsZone)
			if diags.HasError() {
				return dataTf, diags
			}

			dataTf.DnsZone = setValue
		}

		// EdgeScript
		{
			setValue, diags := r.convertResourceInt64ApiToModel(dataApi.Resources.EdgeScript)
			if diags.HasError() {
				return dataTf, diags
			}

			dataTf.EdgeScript = setValue
		}

		// Loadbalancer
		{
			setValue, diags := r.convertResourceInt64ApiToModel(dataApi.Resources.Loadbalancer)
			if diags.HasError() {
				return dataTf, diags
			}

			dataTf.Loadbalancer = setValue
		}

		// MagicContainer
		{
			setValue, diags := r.convertResourceStringApiToModel(dataApi.Resources.MagicContainer)
			if diags.HasError() {
				return dataTf, diags
			}

			dataTf.MagicContainer = setValue
		}

		// Pullzone
		{
			setValue, diags := r.convertResourceInt64ApiToModel(dataApi.Resources.Pullzone)
			if diags.HasError() {
				return dataTf, diags
			}

			dataTf.Pullzone = setValue
		}

		// Shield
		{
			setValue, diags := r.convertResourceInt64ApiToModel(dataApi.Resources.Shield)
			if diags.HasError() {
				return dataTf, diags
			}

			dataTf.Shield = setValue
		}

		// StorageZone
		{
			setValue, diags := r.convertResourceInt64ApiToModel(dataApi.Resources.StorageZone)
			if diags.HasError() {
				return dataTf, diags
			}

			dataTf.StorageZone = setValue
		}

		// VideoLibrary
		{
			setValue, diags := r.convertResourceInt64ApiToModel(dataApi.Resources.VideoLibrary)
			if diags.HasError() {
				return dataTf, diags
			}

			dataTf.VideoLibrary = setValue
		}
	}

	return dataTf, nil
}

func (r *AccountApikeyResource) convertResourceInt64ApiToModel(items []api.AccountApikeyResourceItem) (types.Set, diag.Diagnostics) {
	values := make([]attr.Value, 0, len(items))

	for _, item := range items {
		itemId, err := strconv.ParseInt(item.Id, 10, 64)
		if err != nil {
			var diags diag.Diagnostics
			diags.AddAttributeError(path.Root("expiration"), "Invalid attribute value", err.Error())
			return types.SetNull(types.Int64Type), diags
		}

		values = append(values, types.Int64Value(itemId))
	}

	return types.SetValue(types.Int64Type, values)
}

func (r *AccountApikeyResource) convertResourceStringApiToModel(items []api.AccountApikeyResourceItem) (types.Set, diag.Diagnostics) {
	values := make([]attr.Value, 0, len(items))

	for _, item := range items {
		values = append(values, customtype.StringCaseInsensitiveValue{StringValue: types.StringValue(item.Id)})
	}

	return types.SetValue(customtype.StringCaseInsensitiveType{}, values)
}
