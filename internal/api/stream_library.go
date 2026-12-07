// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"io"
	"net/http"
	"slices"
)

type StreamLibrary struct {
	Id                                      int64    `json:"Id,omitempty"`
	Name                                    string   `json:"Name"`
	PlayerVersion                           int64    `json:"PlayerVersion"`
	UILanguage                              string   `json:"UILanguage"`
	FontFamily                              string   `json:"FontFamily"`
	PlayerKeyColor                          string   `json:"PlayerKeyColor"`
	CaptionsFontColor                       string   `json:"CaptionsFontColor"`
	CaptionsFontSize                        uint16   `json:"CaptionsFontSize"`
	CaptionsBackground                      string   `json:"CaptionsBackground"`
	ShowHeatmap                             bool     `json:"ShowHeatmap"`
	Controls                                string   `json:"Controls"`
	CustomHTML                              *string  `json:"CustomHTML"`
	VastTagUrl                              string   `json:"VastTagUrl"`
	KeepOriginalFiles                       bool     `json:"KeepOriginalFiles"`
	AllowEarlyPlay                          bool     `json:"AllowEarlyPlay"`
	EnableContentTagging                    bool     `json:"EnableContentTagging"`
	EnableMP4Fallback                       bool     `json:"EnableMP4Fallback"`
	EnableMultiAudioTrackSupport            bool     `json:"EnableMultiAudioTrackSupport"`
	EnabledResolutions                      string   `json:"EnabledResolutions"`
	Bitrate240P                             uint32   `json:"Bitrate240p"`
	Bitrate360P                             uint32   `json:"Bitrate360p"`
	Bitrate480P                             uint32   `json:"Bitrate480p"`
	Bitrate720P                             uint32   `json:"Bitrate720p"`
	Bitrate1080P                            uint32   `json:"Bitrate1080p"`
	Bitrate1440P                            uint32   `json:"Bitrate1440p"`
	Bitrate2160P                            uint32   `json:"Bitrate2160p"`
	WatermarkPositionLeft                   uint8    `json:"WatermarkPositionLeft"`
	WatermarkPositionTop                    uint8    `json:"WatermarkPositionTop"`
	WatermarkWidth                          uint16   `json:"WatermarkWidth"`
	WatermarkHeight                         uint16   `json:"WatermarkHeight"`
	EnableTranscribing                      bool     `json:"EnableTranscribing"`
	EnableTranscribingTitleGeneration       bool     `json:"EnableTranscribingTitleGeneration"`
	EnableTranscribingDescriptionGeneration bool     `json:"EnableTranscribingDescriptionGeneration"`
	TranscribingCaptionLanguages            []string `json:"TranscribingCaptionLanguages"`
	AllowDirectPlay                         bool     `json:"AllowDirectPlay"`
	AllowedReferrers                        []string `json:"AllowedReferrers"`
	BlockedReferrers                        []string `json:"BlockedReferrers"`
	BlockNoneReferrer                       bool     `json:"BlockNoneReferrer"`
	PlayerTokenAuthenticationEnabled        bool     `json:"PlayerTokenAuthenticationEnabled"`
	EnableTokenAuthentication               bool     `json:"EnableTokenAuthentication"`
	EnableDRM                               bool     `json:"EnableDRM"`
	WebhookUrl                              *string  `json:"WebhookUrl"`
	PullZoneId                              int64    `json:"PullZoneId"`
	StorageZoneId                           int64    `json:"StorageZoneId"`
	ApiKey                                  string   `json:"ApiKey"`
	ReadOnlyApiKey                          string   `json:"ReadOnlyApiKey"`
	EncodingTier                            uint8    `json:"EncodingTier"`
	JitEncodingEnabled                      bool     `json:"JitEncodingEnabled"`
	OutputCodecs                            string   `json:"OutputCodecs"`
}

func (c *Client) GetStreamLibrary(ctx context.Context, id int64) (StreamLibrary, error) {
	var data StreamLibrary
	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/videolibrary/%d", id), nil)
	if err != nil {
		return data, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return data, ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return data, err
		}

		return data, errors.New("get stream library failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(bodyResp, &data)
	if err != nil {
		return data, err
	}

	utils.Drain(resp.Body) // force drain before the next request

	pullzone, err := c.GetPullzone(ctx, data.PullZoneId)
	if err != nil {
		return data, err
	}

	data.EnableTokenAuthentication = pullzone.ZoneSecurityEnabled

	return data, nil
}

func (c *Client) CreateStreamLibrary(ctx context.Context, data StreamLibrary) (StreamLibrary, error) {
	body, err := json.Marshal(map[string]string{
		"Name": data.Name,
	})

	if err != nil {
		return StreamLibrary{}, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, "/videolibrary", body)
	if err != nil {
		return StreamLibrary{}, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		err := extractErrorMessage(resp)
		if err != nil {
			return StreamLibrary{}, err
		}

		return StreamLibrary{}, errors.New("create stream library failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return StreamLibrary{}, err
	}

	dataApiResult := StreamLibrary{}
	err = json.Unmarshal(bodyResp, &dataApiResult)
	if err != nil {
		return dataApiResult, err
	}

	utils.Drain(resp.Body) // force drain before the next request

	data.Id = dataApiResult.Id
	return c.UpdateStreamLibrary(ctx, data)
}

func (c *Client) UpdateStreamLibrary(ctx context.Context, dataApi StreamLibrary) (StreamLibrary, error) {
	id := dataApi.Id

	{
		body, err := json.Marshal(dataApi)
		if err != nil {
			return StreamLibrary{}, err
		}

		resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/videolibrary/%d", id), body)
		if err != nil {
			return StreamLibrary{}, err
		}

		defer utils.Drain(resp.Body)

		if resp.StatusCode != http.StatusOK {
			err := extractErrorMessage(resp)
			if err != nil {
				return StreamLibrary{}, err
			}

			return StreamLibrary{}, errors.New("update stream library failed with " + resp.Status)
		}

		utils.Drain(resp.Body) // force drain before the next request
	}

	// update EnableTokenAuthentication
	{
		body, err := json.Marshal(map[string]bool{
			"EnableTokenAuthentication": dataApi.EnableTokenAuthentication,
		})

		if err != nil {
			return StreamLibrary{}, err
		}

		resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/videolibrary/%d", id), body)
		if err != nil {
			return StreamLibrary{}, err
		}

		defer utils.Drain(resp.Body)

		if resp.StatusCode != http.StatusOK {
			err := extractErrorMessage(resp)
			if err != nil {
				return StreamLibrary{}, err
			}

			return StreamLibrary{}, errors.New("update stream library failed with " + resp.Status)
		}

		utils.Drain(resp.Body) // force drain before the next request
	}

	dataApiResult, err := c.GetStreamLibrary(ctx, id)
	if err != nil {
		return dataApiResult, err
	}

	reloadResult := false
	if !slices.Equal(dataApi.AllowedReferrers, dataApiResult.AllowedReferrers) {
		diff := utils.SliceDiff(dataApi.AllowedReferrers, dataApiResult.AllowedReferrers)
		if len(diff) > 0 {
			for _, hostname := range diff {
				err = c.streamLibraryRefererAddRemove(ctx, id, hostname, "Allowed", "add")
				if err != nil {
					return dataApiResult, err
				}
			}

			reloadResult = true
		}

		diff = utils.SliceDiff(dataApiResult.AllowedReferrers, dataApi.AllowedReferrers)
		if len(diff) > 0 {
			for _, hostname := range diff {
				err = c.streamLibraryRefererAddRemove(ctx, id, hostname, "Allowed", "remove")
				if err != nil {
					return dataApiResult, err
				}
			}

			reloadResult = true
		}
	}

	if !slices.Equal(dataApi.BlockedReferrers, dataApiResult.BlockedReferrers) {
		diff := utils.SliceDiff(dataApi.BlockedReferrers, dataApiResult.BlockedReferrers)
		if len(diff) > 0 {
			for _, hostname := range diff {
				err = c.streamLibraryRefererAddRemove(ctx, id, hostname, "Blocked", "add")
				if err != nil {
					return dataApiResult, err
				}
			}

			reloadResult = true
		}

		diff = utils.SliceDiff(dataApiResult.BlockedReferrers, dataApi.BlockedReferrers)
		if len(diff) > 0 {
			for _, hostname := range diff {
				err = c.streamLibraryRefererAddRemove(ctx, id, hostname, "Blocked", "remove")
				if err != nil {
					return dataApiResult, err
				}
			}

			reloadResult = true
		}
	}

	if reloadResult {
		dataApiResult, err = c.GetStreamLibrary(ctx, id)
		if err != nil {
			return dataApiResult, err
		}
	}

	return dataApiResult, nil
}

func (c *Client) DeleteStreamLibrary(ctx context.Context, id int64) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/videolibrary/%d", id), nil)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}

	if resp.StatusCode != http.StatusNoContent {
		err := extractErrorMessage(resp)
		if err != nil {
			return err
		}

		return errors.New("delete stream library failed with " + resp.Status)
	}

	return nil
}

func (c *Client) streamLibraryRefererAddRemove(ctx context.Context, id int64, hostname string, refType string, method string) error {
	body, err := json.Marshal(map[string]string{
		"Hostname": hostname,
	})

	if err != nil {
		return err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/videolibrary/%d/%s%sReferrer", id, method, refType), body)
	if err != nil {
		return err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return err
		}

		return fmt.Errorf("StreamLibrary %d %s%sReferrer failed with %s", id, method, refType, resp.Status)
	}

	return nil
}
