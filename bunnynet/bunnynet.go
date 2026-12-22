// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

// Package bunnynet exports the provider, so another Go program can serve it
// in-process, for instance through providerserver.NewProtocol6.
package bunnynet

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"

	internalprovider "github.com/bunnyway/terraform-provider-bunnynet/internal/provider"
)

// New returns a function that creates the provider. The provider reports the given version.
func New(version string) func() provider.Provider {
	return internalprovider.New(version)
}
