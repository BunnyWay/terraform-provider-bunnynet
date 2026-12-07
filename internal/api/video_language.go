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
)

type VideoLanguage struct {
	ShortCode                string `json:"ShortCode"`
	Name                     string `json:"Name"`
	SupportPlayerTranslation bool   `json:"SupportPlayerTranslation"`
	SupportTranscribing      bool   `json:"SupportTranscribing"`
	TranscribingAccuracy     int64  `json:"TranscribingAccuracy"`
}

func (c *Client) GetVideoLanguage(ctx context.Context, code string) (VideoLanguage, error) {
	languages, err := c.GetVideoLanguages(ctx)
	if err != nil {
		return VideoLanguage{}, err
	}

	for _, language := range languages {
		if language.ShortCode == code {
			return language, nil
		}
	}

	return VideoLanguage{}, errors.New("language not found")
}

func (c *Client) GetVideoLanguages(ctx context.Context) ([]VideoLanguage, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, "/videolibrary/languages", nil)
	if err != nil {
		return []VideoLanguage{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return []VideoLanguage{}, err
		}

		return []VideoLanguage{}, errors.New("get videolibrary languages failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return []VideoLanguage{}, err
	}

	var languages []VideoLanguage

	err = json.Unmarshal(bodyResp, &languages)
	if err != nil {
		return []VideoLanguage{}, err
	}

	return languages, nil
}
