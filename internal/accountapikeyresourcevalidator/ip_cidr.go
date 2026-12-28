// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package accountapikeyresourcevalidator

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"net"
)

func IpCidr() validator.String {
	return ipCidrValidator{}
}

type ipCidrValidator struct{}

func (v ipCidrValidator) Description(ctx context.Context) string {
	return "Value must be a valid CIDR or IP address."
}

func (v ipCidrValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v ipCidrValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	ipStr := req.ConfigValue.ValueString()

	_, _, err := net.ParseCIDR(ipStr)
	if err == nil {
		// valid CIDR
		return
	}

	ip := net.ParseIP(ipStr)
	if ip != nil {
		// valid IP
		return
	}

	resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute value", fmt.Sprintf(`"%s" is not a valid CIDR or IP address.`, ipStr))
}
