// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package accountapikeyplanmodifier

import (
	"context"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/customtype"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"slices"
	"strings"
)

func CaseInsensitiveStringSet() planmodifier.Set {
	return caseInsensitiveStringSetPlanModifier{}
}

var _ planmodifier.Set = caseInsensitiveStringSetPlanModifier{}

type caseInsensitiveStringSetPlanModifier struct{}

func (p caseInsensitiveStringSetPlanModifier) Description(ctx context.Context) string {
	return "Compares set string elements in their case-insensitive form"
}

func (p caseInsensitiveStringSetPlanModifier) MarkdownDescription(ctx context.Context) string {
	return p.Description(ctx)
}

func (p caseInsensitiveStringSetPlanModifier) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}

	if req.PlanValue.Equal(req.StateValue) {
		return
	}

	planElements := req.PlanValue.Elements()
	stateElements := req.StateValue.Elements()

	if len(planElements) != len(stateElements) {
		resp.RequiresReplace = true
		return
	}

	slices.SortFunc(planElements, compareStringCaseInsensitive)
	slices.SortFunc(stateElements, compareStringCaseInsensitive)

	for i, t := range planElements {
		result, diags := t.(customtype.StringCaseInsensitiveValue).StringSemanticEquals(ctx, stateElements[i].(customtype.StringCaseInsensitiveValue))
		if diags.HasError() {
			resp.Diagnostics.Append(diags...)
			return
		}

		if !result {
			resp.RequiresReplace = true
			return
		}
	}

	resp.PlanValue = req.StateValue
}

func compareStringCaseInsensitive(a, b attr.Value) int {
	return strings.Compare(strings.ToLower(a.(customtype.StringCaseInsensitiveValue).ValueString()), strings.ToLower(b.(customtype.StringCaseInsensitiveValue).ValueString()))
}
