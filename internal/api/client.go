// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"io"
	"net/http"
)

var httpClient = &http.Client{
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type Client struct {
	apiKey       string
	jwtToken     string
	apiUrl       string
	streamApiUrl string
	userAgent    string
}

func (c *Client) doRequest(ctx context.Context, method string, path string, body []byte) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		tflog.Debug(ctx, fmt.Sprintf("%s %s: %+v", method, c.apiUrl+path, body))
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(method, c.apiUrl+path, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", c.apiKey)
	req.Header.Add("User-Agent", c.userAgent)

	if body != nil {
		req.Header.Add("Content-Type", "application/json")
	}

	resp, err := httpClient.Do(req)

	if err != nil {
		tflog.Debug(ctx, fmt.Sprintf("%s %s: %s", method, path, err))
	} else {
		tflog.Debug(ctx, fmt.Sprintf("%s %s: %s", method, path, resp.Status))
	}

	return resp, err
}

func (c *Client) doStorageFilePut(ctx context.Context, zone StorageZone, path string, contentType string, body []byte) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodPut, fmt.Sprintf("https://%s/%s/%s", zone.StorageHostname, zone.Name, path), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", zone.Password)

	checksum, err := storageFileGenerateChecksum(body)
	if err != nil {
		return nil, err
	}
	req.Header.Add("Checksum", checksum)

	if len(contentType) > 0 {
		req.Header.Add("Override-Content-Type", contentType)
	}

	return httpClient.Do(req)
}

func (c *Client) doStorageFileRequest(ctx context.Context, zone StorageZone, method string, path string) (*http.Response, error) {
	req, err := http.NewRequest(method, fmt.Sprintf("https://%s/%s/%s", zone.StorageHostname, zone.Name, path), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", zone.Password)

	return httpClient.Do(req)
}

func (c *Client) doStreamRequest(ctx context.Context, library StreamLibrary, method string, suffixUrl string, body []byte) (*http.Response, error) {
	url := fmt.Sprintf("%s/library/%d/%s", c.streamApiUrl, library.Id, suffixUrl)

	var bodyReader io.Reader
	if body != nil {
		tflog.Debug(ctx, fmt.Sprintf("%s %s: %+v", method, url, body))
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", library.ApiKey)
	req.Header.Add("User-Agent", c.userAgent)

	if body != nil {
		req.Header.Add("Content-Type", "application/json")
	}

	resp, err := httpClient.Do(req)

	if err != nil {
		tflog.Debug(ctx, fmt.Sprintf("%s %s: %s", method, url, err))
	} else {
		tflog.Debug(ctx, fmt.Sprintf("%s %s: %s", method, url, resp.Status))
	}

	return resp, err
}

func (c *Client) doJWTRequest(ctx context.Context, method string, path string, body []byte) (*http.Response, error) {
	jwtToken, err := c.getJWTToken(ctx)
	if err != nil {
		return nil, err
	}

	var bodyReader io.Reader
	if body != nil {
		tflog.Debug(ctx, fmt.Sprintf("%s %s: %+v", method, c.apiUrl+path, body))
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(method, c.apiUrl+path, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", jwtToken)
	req.Header.Add("User-Agent", c.userAgent)

	if body != nil {
		req.Header.Add("Content-Type", "application/json")
	}

	resp, err := httpClient.Do(req)

	if err != nil {
		tflog.Debug(ctx, fmt.Sprintf("%s %s: %s", method, path, err))
	} else {
		tflog.Debug(ctx, fmt.Sprintf("%s %s: %s", method, path, resp.Status))
	}

	return resp, err
}

func (c *Client) getJWTToken(ctx context.Context) (string, error) {
	if len(c.jwtToken) > 0 {
		return c.jwtToken, nil
	}

	body, err := json.Marshal(map[string]string{
		"AccessKey": c.apiKey,
	})

	if err != nil {
		return "", err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, "/apikey/exchange", body)
	if err != nil {
		return "", err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", errors.New(resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var obj struct {
		Token string `json:"Token"`
	}

	err = json.Unmarshal(bodyResp, &obj)
	if err != nil {
		return "", err
	}

	if len(obj.Token) > 0 {
		c.jwtToken = obj.Token
		return c.jwtToken, nil
	}

	return "", errors.New("Invalid JWT token received")
}

func NewClient(apiKey string, apiUrl string, streamApiUrl string, userAgent string) *Client {
	return &Client{
		apiKey:       apiKey,
		apiUrl:       apiUrl,
		streamApiUrl: streamApiUrl,
		userAgent:    userAgent,
		jwtToken:     "",
	}
}
