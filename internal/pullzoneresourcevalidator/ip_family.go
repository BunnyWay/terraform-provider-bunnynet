// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package pullzoneresourcevalidator

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func IpFamily() resource.ConfigValidator {
	return ipFamilyValidator{}
}

type ipFamilyValidator struct{}

func (v ipFamilyValidator) Description(ctx context.Context) string {
	return "When using token_auth_ip_validation, routing.ip_family must be either IPv4Only or IPv6Only"
}

func (v ipFamilyValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v ipFamilyValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	tokenAuthIpValidationAttr := path.Root("token_auth_ip_validation")

	var tokenAuthIpValidation types.Bool
	req.Config.GetAttribute(ctx, tokenAuthIpValidationAttr, &tokenAuthIpValidation)

	if tokenAuthIpValidation.IsNull() || tokenAuthIpValidation.IsUnknown() {
		return
	}

	if !tokenAuthIpValidation.ValueBool() {
		return
	}

	routingPath := path.Root("routing")

	var routing attr.Value
	req.Config.GetAttribute(ctx, routingPath, &routing)

	if routing.IsUnknown() {
		return
	}

	routingAttr := routing.(types.Object).Attributes()
	routingIpFamily := routingAttr["ip_family"].(types.String)
	if routingIpFamily.IsUnknown() {
		return
	}

	if routingIpFamily.ValueString() == "IPv4Only" || routingIpFamily.ValueString() == "IPv6Only" {
		return
	}

	resp.Diagnostics.AddAttributeError(tokenAuthIpValidationAttr, "Invalid attribute combination", v.Description(ctx))
}
