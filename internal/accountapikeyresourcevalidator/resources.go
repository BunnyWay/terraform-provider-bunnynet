// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package accountapikeyresourcevalidator

import (
	"context"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/customtype"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strings"
)

func Resources() resource.ConfigValidator {
	return resourceValidator{}
}

type resourceValidator struct{}

func (r resourceValidator) Description(ctx context.Context) string {
	return "Makes sure there are permissions defined when defining a resources list."
}

func (r resourceValidator) MarkdownDescription(ctx context.Context) string {
	return r.Description(ctx)
}

var attributeToPermissionMap = map[string]string{
	"databases":       "Database",
	"dnszones":        "DnsZone",
	"edgescripts":     "EdgeScript",
	"loadbalancers":   "LoadBalancer",
	"magiccontainers": "MagicContainers",
	"pullzones":       "PullZone",
	"shieldzones":     "Shield",
	"storagezones":    "StorageZone",
	"videolibraries":  "VideoLibrary",
}

func (r resourceValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var permissionsSet types.Set
	var permissionsAttr = path.Root("permissions")
	req.Config.GetAttribute(ctx, permissionsAttr, &permissionsSet)

	if permissionsSet.IsUnknown() {
		return
	}

	var allowEverything types.Bool
	var allowEverythingAttr = path.Root("allow_everything")
	req.Config.GetAttribute(ctx, allowEverythingAttr, &allowEverything)

	if allowEverything.ValueBool() {
		if permissionsSet.IsNull() || len(permissionsSet.Elements()) == 0 {
			return
		}

		resp.Diagnostics.AddAttributeError(permissionsAttr, "Invalid Attribute Combination", fmt.Sprintf(`Attribute "%s" cannot be specified when "%s" is specified`, permissionsAttr, allowEverythingAttr))
		return
	}

	if permissionsSet.IsNull() || len(permissionsSet.Elements()) == 0 {
		resp.Diagnostics.AddAttributeError(permissionsAttr, "Invalid Attribute Combination", fmt.Sprintf(`Either "%s" must be defined or set "%s" to true`, permissionsAttr, allowEverythingAttr))
		return
	}

	// permissions must have values
	var resourcesAttr path.Path
	var existingPermissions = make(map[string]struct{}, 8)

	for _, el := range permissionsSet.Elements() {
		v := el.(customtype.StringCaseInsensitiveValue).ValueString()
		prefix, _, ok := strings.Cut(v, ".")
		if !ok {
			resp.Diagnostics.AddAttributeError(resourcesAttr, "Invalid attribute value", fmt.Sprintf(`Unexpected permission: "%s"`, v))
			continue
		}

		existingPermissions[strings.ToLower(prefix)] = struct{}{}
	}

	for attrName, permission := range attributeToPermissionMap {
		var resourcesSet types.Set
		resourcesAttr = path.Root(attrName)
		req.Config.GetAttribute(ctx, resourcesAttr, &resourcesSet)

		_, ok := existingPermissions[strings.ToLower(permission)]
		if !ok && len(resourcesSet.Elements()) > 0 {
			resp.Diagnostics.AddAttributeError(resourcesAttr, "Invalid attribute combination", fmt.Sprintf(`Attribute "%s" is specified, but there are no %s permissions.`, attrName, permission))
		}
	}
}
