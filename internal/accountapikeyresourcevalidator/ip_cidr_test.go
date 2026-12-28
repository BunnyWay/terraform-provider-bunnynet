// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package accountapikeyresourcevalidator

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
)

func TestIpCidr(t *testing.T) {
	type testCase struct {
		ExpectError bool
		Value       string
	}

	testCases := []testCase{
		// ipv4
		{false, "10.0.0.0/8"},
		{false, "10.0.0.3"},
		{false, "192.0.2.0/24"},
		{false, "192.0.2.1"},
		{false, "192.0.2.128/29"},
		{false, "192.0.2.130"},

		// ipv6
		{false, "2001:db8::/64"},
		{false, "2001:db8::1"},
		{false, "2001:db8:cafe::beef/128"},
		{false, "2001:db8:cafe::beef"},

		// invalid
		{true, "0xc0000201"},  // 192.0.2.1 hex notation
		{true, "3221225985"},  // 192.0.2.1 integer notation
		{true, "c0.00.02.01"}, // 192.0.2.1 hex dotted notation
		{true, "2001:db8:cafe::beef%eth0"},
		{true, "::1%eth0"},
		{true, "example.com"},
		{true, "localhost"},
		{true, "invalid"},
		{true, "123"},
	}

	for _, tc := range testCases {
		t.Run(tc.Value, func(t *testing.T) {
			response := validator.StringResponse{}
			request := validator.StringRequest{
				ConfigValue: types.StringValue(tc.Value),
			}

			ipCidrValidator{}.ValidateString(context.Background(), request, &response)

			if tc.ExpectError && !response.Diagnostics.HasError() {
				t.Error("expected error, got none")
			}

			if !tc.ExpectError && response.Diagnostics.HasError() {
				t.Errorf("expected no errors, got %s", response.Diagnostics.Errors())
			}
		})
	}
}
