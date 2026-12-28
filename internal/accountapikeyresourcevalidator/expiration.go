// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package accountapikeyresourcevalidator

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"time"
)

func Expiration() validator.String {
	return expirationValidator{
		nowFunc: func() time.Time {
			return time.Now()
		},
	}
}

type expirationValidator struct {
	nowFunc func() time.Time
}

func (v expirationValidator) Description(ctx context.Context) string {
	return "The expiration date must be in the future."
}

func (v expirationValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v expirationValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	expTime, err := time.Parse("2006-01-02", req.ConfigValue.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute value", "The expiration is in an invalid format. Use YYYY-MM-DD.")
		return
	}

	now := v.nowFunc()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	if expTime.Compare(today) < 1 {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute value", "The expiration date must be in the future.")
	}
}
