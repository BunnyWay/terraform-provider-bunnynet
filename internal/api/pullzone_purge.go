// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"net/http"
)

func (c *Client) PullzonePurgeCache(ctx context.Context, id int64, tag string) error {
	var body []byte
	var err error

	if tag != "" {
		body, err = json.Marshal(map[string]string{
			"CacheTag": tag,
		})

		if err != nil {
			return err
		}
	}

	tflog.Info(ctx, fmt.Sprintf("POST /pullzone/%d/purgeCache: %s", id, string(body)))

	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d/purgeCache", id), body)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNoContent {
		return nil
	}

	err = extractErrorMessage(resp)
	if err != nil {
		return err
	}

	return fmt.Errorf("PurgeCache failed with %s", resp.Status)
}
