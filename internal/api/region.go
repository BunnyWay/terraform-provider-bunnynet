// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"io"
	"net/http"
	"slices"
)

type Region struct {
	Id                  int64   `json:"Id"`
	Name                string  `json:"Name"`
	PricePerGigabyte    float64 `json:"PricePerGigabyte"`
	RegionCode          string  `json:"RegionCode"`
	ContinentCode       string  `json:"ContinentCode"`
	CountryCode         string  `json:"CountryCode"`
	Latitude            float64 `json:"Latitude"`
	Longitude           float64 `json:"Longitude"`
	AllowLatencyRouting bool    `json:"AllowLatencyRouting"`
}

func (c *Client) GetRegions(ctx context.Context) ([]Region, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/region", nil)
	if err != nil {
		return []Region{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return []Region{}, err
		}

		return []Region{}, errors.New(resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return []Region{}, err
	}

	var regions []Region

	err = json.Unmarshal(bodyResp, &regions)
	if err != nil {
		return []Region{}, err
	}

	slices.SortStableFunc(regions, func(a, b Region) int {
		return int(a.Id - b.Id)
	})

	return regions, nil
}

func (c *Client) GetRegion(ctx context.Context, regionCode string) (Region, error) {
	regions, err := c.GetRegions(ctx)
	if err != nil {
		return Region{}, err
	}

	for _, region := range regions {
		if region.RegionCode == regionCode {
			return region, nil
		}
	}

	return Region{}, errors.New("region not found")
}
