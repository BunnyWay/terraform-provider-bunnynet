// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

const configComputeContainerImageregistryTokenTest = `
resource "bunnynet_compute_container_imageregistry" "test" {
  registry = "GitHub"
  username = "test-acceptance"
  %s
}
`

func TestAccComputeContainerImageregistryResourceTokenValidation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_11_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      fmt.Sprintf(configComputeContainerImageregistryTokenTest, "token = \"a\"\n  token_wo = \"b\""),
				ExpectError: regexp.MustCompile(`Invalid Attribute Combination`),
			},
			{
				Config:      fmt.Sprintf(configComputeContainerImageregistryTokenTest, ""),
				ExpectError: regexp.MustCompile(`Invalid Attribute Combination`),
			},
			{
				Config:      fmt.Sprintf(configComputeContainerImageregistryTokenTest, "token = \"a\"\n  token_wo_version = 1"),
				ExpectError: regexp.MustCompile(`Attribute "token_wo" must be specified when "token_wo_version" is\s+specified`),
			},
		},
	})
}
