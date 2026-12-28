// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package accountapikeyresourcevalidator

import (
	"context"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/customtype"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"testing"
)

func TestResources(t *testing.T) {
	tfTypeSetString := tftypes.Set{ElementType: tftypes.String}
	tfTypeSetNumber := tftypes.Set{ElementType: tftypes.Number}

	type testCase struct {
		ExpectError bool
		Values      map[string]tftypes.Value
	}

	testCases := []testCase{
		{
			ExpectError: false,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, nil),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "PullZone.Read"),
				}),
				"dnszones": tftypes.NewValue(tfTypeSetNumber, nil),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{
					tftypes.NewValue(tftypes.Number, 1234),
				}),
			},
		},
		{
			ExpectError: false,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, nil),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "PullZone.Read"),
				}),
				"dnszones":  tftypes.NewValue(tfTypeSetNumber, nil),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{}),
			},
		},
		{
			ExpectError: false,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, nil),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "PullZone.Read"),
				}),
				"dnszones":  tftypes.NewValue(tfTypeSetNumber, nil),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, nil),
			},
		},
		{
			ExpectError: true,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, nil),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "DnsZone.Read"),
				}),
				"dnszones": tftypes.NewValue(tfTypeSetNumber, nil),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{
					tftypes.NewValue(tftypes.Number, 1234),
				}),
			},
		},
		{
			ExpectError: true,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, nil),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "Shield.Read"),
				}),
				"dnszones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{
					tftypes.NewValue(tftypes.Number, 1234),
				}),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{
					tftypes.NewValue(tftypes.Number, 1234),
				}),
			},
		},
		{
			ExpectError: false,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, true),
				"permissions":      tftypes.NewValue(tfTypeSetString, nil),
				"dnszones":         tftypes.NewValue(tfTypeSetNumber, nil),
				"pullzones":        tftypes.NewValue(tfTypeSetNumber, nil),
			},
		},
		{
			ExpectError: true,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, true),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "PullZone.Read"),
				}),
				"dnszones": tftypes.NewValue(tfTypeSetNumber, nil),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{
					tftypes.NewValue(tftypes.Number, 1234),
				}),
			},
		},
		{
			ExpectError: true,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, true),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "PullZone.Read"),
				}),
				"dnszones":  tftypes.NewValue(tfTypeSetNumber, nil),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{}),
			},
		},
		{
			ExpectError: true,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, true),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "PullZone.Read"),
				}),
				"dnszones":  tftypes.NewValue(tfTypeSetNumber, nil),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, nil),
			},
		},
		{
			ExpectError: true,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, true),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "DnsZone.Read"),
				}),
				"dnszones": tftypes.NewValue(tfTypeSetNumber, nil),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{
					tftypes.NewValue(tftypes.Number, 1234),
				}),
			},
		},
		{
			ExpectError: true,
			Values: map[string]tftypes.Value{
				"allow_everything": tftypes.NewValue(tftypes.Bool, true),
				"permissions": tftypes.NewValue(tfTypeSetString, []tftypes.Value{
					tftypes.NewValue(tftypes.String, "Shield.Read"),
				}),
				"dnszones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{
					tftypes.NewValue(tftypes.Number, 1234),
				}),
				"pullzones": tftypes.NewValue(tfTypeSetNumber, []tftypes.Value{
					tftypes.NewValue(tftypes.Number, 1234),
				}),
			},
		},
	}

	configSchema := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"allow_everything": schema.BoolAttribute{},
			"permissions": schema.SetAttribute{
				ElementType: customtype.StringCaseInsensitiveType{},
			},
			"dnszones": schema.SetAttribute{
				ElementType: types.Int64Type,
			},
			"pullzones": schema.SetAttribute{
				ElementType: types.Int64Type,
			},
		},
	}

	configTypes := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"allow_everything": tftypes.Bool,
			"permissions":      tfTypeSetString,
			"dnszones":         tfTypeSetNumber,
			"pullzones":        tfTypeSetNumber,
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			request := resource.ValidateConfigRequest{
				Config: tfsdk.Config{
					Schema: configSchema,
					Raw:    tftypes.NewValue(configTypes, tc.Values),
				},
			}

			response := resource.ValidateConfigResponse{}
			resourceValidator{}.ValidateResource(context.Background(), request, &response)

			if tc.ExpectError && !response.Diagnostics.HasError() {
				t.Error("expected error, got none")
			}

			if !tc.ExpectError && response.Diagnostics.HasError() {
				t.Errorf("expected no errors, got %s: %+v", response.Diagnostics.Errors(), tc)
			}
		})
	}
}
