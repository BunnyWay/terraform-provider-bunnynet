// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package pullzoneresourcevalidator

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"testing"
)

var testIpFamilyRoutingType = tftypes.Object{
	AttributeTypes: map[string]tftypes.Type{
		"ip_family": tftypes.String,
	},
}

func TestIpFamily(t *testing.T) {
	type testCase struct {
		ExpectedError         bool
		IpFamily              string
		TokenAuthIpValidation bool
	}

	testCases := []testCase{
		{
			ExpectedError:         false,
			IpFamily:              "DualStack",
			TokenAuthIpValidation: false,
		},
		{
			ExpectedError:         true,
			IpFamily:              "DualStack",
			TokenAuthIpValidation: true,
		},
		{
			ExpectedError:         false,
			IpFamily:              "DualStackPreferIPv6",
			TokenAuthIpValidation: false,
		},
		{
			ExpectedError:         true,
			IpFamily:              "DualStackPreferIPv6",
			TokenAuthIpValidation: true,
		},
		{
			ExpectedError:         false,
			IpFamily:              "IPv4Only",
			TokenAuthIpValidation: false,
		},
		{
			ExpectedError:         false,
			IpFamily:              "IPv4Only",
			TokenAuthIpValidation: true,
		},
		{
			ExpectedError:         false,
			IpFamily:              "IPv6Only",
			TokenAuthIpValidation: false,
		},
		{
			ExpectedError:         false,
			IpFamily:              "IPv6Only",
			TokenAuthIpValidation: true,
		},
	}

	configSchema := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"token_auth_ip_validation": schema.BoolAttribute{},
		},
		Blocks: map[string]schema.Block{
			"routing": schema.SingleNestedBlock{
				Attributes: map[string]schema.Attribute{
					"ip_family": schema.StringAttribute{},
				},
			},
		},
	}

	configTypes := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"token_auth_ip_validation": tftypes.Bool,
			"routing":                  testIpFamilyRoutingType,
		},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("%s-%t", tc.IpFamily, tc.TokenAuthIpValidation), func(t *testing.T) {
			request := resource.ValidateConfigRequest{
				Config: tfsdk.Config{
					Schema: configSchema,
					Raw: tftypes.NewValue(configTypes, map[string]tftypes.Value{
						"token_auth_ip_validation": tftypes.NewValue(tftypes.Bool, tc.TokenAuthIpValidation),
						"routing": tftypes.NewValue(testIpFamilyRoutingType, map[string]tftypes.Value{
							"ip_family": tftypes.NewValue(tftypes.String, tc.IpFamily),
						}),
					}),
				},
			}

			response := resource.ValidateConfigResponse{}
			ipFamilyValidator{}.ValidateResource(context.Background(), request, &response)

			if tc.ExpectedError && !response.Diagnostics.HasError() {
				t.Error("expected error, got none")
			}

			if !tc.ExpectedError && response.Diagnostics.HasError() {
				t.Errorf("expected no errors, got %s: %+v", response.Diagnostics.Errors(), tc)
			}
		})
	}
}
