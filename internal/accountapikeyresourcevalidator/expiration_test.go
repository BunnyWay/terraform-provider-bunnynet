// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package accountapikeyresourcevalidator

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
	"time"
)

func TestExpiration(t *testing.T) {
	type testCase struct {
		ExpectError bool
		Now         string
		Expiration  string
	}

	testCases := []testCase{
		{false, "2026-12-25", "2026-12-26"},
		{false, "2026-12-25", "2027-12-25"},
		{true, "2026-12-25", "2026-12-25"},
		{true, "2026-12-31", "2026-12-25"},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			response := validator.StringResponse{}
			request := validator.StringRequest{
				Path:        path.Root("expiration"),
				ConfigValue: types.StringValue(tc.Expiration),
			}

			now, err := time.Parse("2006-01-02", tc.Now)
			if err != nil {
				t.Error(err)
				return
			}

			v := expirationValidator{
				nowFunc: func() time.Time {
					return now
				},
			}

			v.ValidateString(context.Background(), request, &response)

			if tc.ExpectError && !response.Diagnostics.HasError() {
				t.Error("expected error, got none")
			}

			if !tc.ExpectError && response.Diagnostics.HasError() {
				t.Errorf("expected no errors, got %s", response.Diagnostics.Errors())
			}
		})
	}
}
