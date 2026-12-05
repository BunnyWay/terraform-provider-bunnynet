// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const configComputeScriptSecretTest = `
resource "bunnynet_compute_script" "test" {
  type    = "standalone"
  name    = "test-acceptance-%s"
  content = <<-CODE
	import * as BunnySDK from "https://esm.sh/@bunny.net/edgescript-sdk@0.10.0";
    import process from "node:process"

    BunnySDK.net.http.serve(async (request: Request): Response | Promise<Response> => {
        return new Response('<p>APP_SECRET: ' + process.env.SECRET_%s + '</p>', {headers: {"Content-Type": "text/html"}});
    });
  CODE
}

resource "bunnynet_compute_script_secret" "test" {
  script = bunnynet_compute_script.test.id
  name   = "SECRET_%s"
  value  = "%s"
}
`

func TestAccComputeScriptSecretResource(t *testing.T) {
	scriptResource := "bunnynet_compute_script.test"
	secretResource := "bunnynet_compute_script_secret.test"

	scriptName := generateRandomString(12)
	secretName := generateRandomString(4)
	secretValue := generateRandomString(12)
	config := fmt.Sprintf(configComputeScriptSecretTest, scriptName, secretName, secretName, secretValue)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(scriptResource, "name", fmt.Sprintf("test-acceptance-%s", scriptName)),
					resource.TestCheckResourceAttr(secretResource, "name", fmt.Sprintf("SECRET_%s", secretName)),
					resource.TestCheckResourceAttr(secretResource, "value", secretValue),
				),
			},
			{
				ResourceName:            secretResource,
				ImportState:             true,
				ImportStateIdFunc:       testAccComputeScriptSecretImportStateIdFunc(secretResource),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value"},
			},
		},
	})
}

const configComputeScriptSecretWriteOnlyTest = `
resource "bunnynet_compute_script" "test" {
  type    = "standalone"
  name    = "test-acceptance-%s"
  content = <<-CODE
	import * as BunnySDK from "https://esm.sh/@bunny.net/edgescript-sdk@0.10.0";

    BunnySDK.net.http.serve(async (request: Request): Response | Promise<Response> => {
        return new Response('<p>hello</p>', {headers: {"Content-Type": "text/html"}});
    });
  CODE
}

resource "bunnynet_compute_script_secret" "test" {
  script = bunnynet_compute_script.test.id
  name   = "SECRET_%s"
  %s
}
`

func TestAccComputeScriptSecretResourceWriteOnly(t *testing.T) {
	secretResource := "bunnynet_compute_script_secret.test"

	scriptName := generateRandomString(12)
	secretName := generateRandomString(4)
	secretValue := generateRandomString(12)

	config := func(attributes string) string {
		return fmt.Sprintf(configComputeScriptSecretWriteOnlyTest, scriptName, secretName, attributes)
	}

	writeOnly := func(version int) string {
		return fmt.Sprintf("value_wo = %q\n  value_wo_version = %d", secretValue, version)
	}

	expectUpdate := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(secretResource, plancheck.ResourceActionUpdate),
		},
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_11_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      config(fmt.Sprintf("value = %q\n  value_wo = %q", secretValue, secretValue)),
				ExpectError: regexp.MustCompile(`Invalid Attribute Combination`),
			},
			{
				Config:      config(""),
				ExpectError: regexp.MustCompile(`Invalid Attribute Combination`),
			},
			{
				Config:      config(fmt.Sprintf("value = %q\n  value_wo_version = 1", secretValue)),
				ExpectError: regexp.MustCompile(`Attribute "value_wo" must be specified when "value_wo_version" is\s+specified`),
			},
			{
				Config: config(writeOnly(1)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(secretResource, "name", fmt.Sprintf("SECRET_%s", secretName)),
					resource.TestCheckResourceAttr(secretResource, "value_wo_version", "1"),
					resource.TestCheckNoResourceAttr(secretResource, "value"),
					resource.TestCheckNoResourceAttr(secretResource, "value_wo"),
				),
			},
			{
				// changing the version is what sends a new value
				Config:           config(writeOnly(2)),
				ConfigPlanChecks: expectUpdate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(secretResource, "value_wo_version", "2"),
					resource.TestCheckNoResourceAttr(secretResource, "value"),
					resource.TestCheckNoResourceAttr(secretResource, "value_wo"),
				),
			},
			{
				Config:           config(fmt.Sprintf("value = %q", secretValue)),
				ConfigPlanChecks: expectUpdate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(secretResource, "value", secretValue),
					resource.TestCheckNoResourceAttr(secretResource, "value_wo_version"),
				),
			},
			{
				// moving an existing secret out of the state
				Config:           config(writeOnly(1)),
				ConfigPlanChecks: expectUpdate,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(secretResource, "value_wo_version", "1"),
					resource.TestCheckNoResourceAttr(secretResource, "value"),
					resource.TestCheckNoResourceAttr(secretResource, "value_wo"),
				),
			},
		},
	})
}

func testAccComputeScriptSecretImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return fmt.Sprintf("%s|%s", rs.Primary.Attributes["script"], rs.Primary.Attributes["name"]), nil
	}
}
