// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"net/http"
	"net/url"
	"strconv"
)

func (c *Client) UrlPurgeCache(ctx context.Context, urlToPurge string, exactPath bool) error {
	query := url.Values{
		"url":       []string{urlToPurge},
		"async":     []string{"true"},
		"exactPath": []string{strconv.FormatBool(exactPath)},
	}

	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/purge?%s", query.Encode()), nil)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusOK {
		return nil
	}

	err = extractErrorMessage(resp)
	if err != nil {
		return err
	}

	return fmt.Errorf("Purge URL failed with %s", resp.Status)
}
