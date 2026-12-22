// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package bunnynet_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/bunnyway/terraform-provider-bunnynet/bunnynet"
)

func TestNewServesTheProvider(t *testing.T) {
	server := providerserver.NewProtocol6(bunnynet.New("test")())()

	resp, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}

	for _, d := range resp.Diagnostics {
		t.Errorf("unexpected diagnostic: %s: %s", d.Summary, d.Detail)
	}

	if _, ok := resp.ResourceSchemas["bunnynet_dns_record"]; !ok {
		t.Error("resource bunnynet_dns_record not found in the provider schema")
	}
}
