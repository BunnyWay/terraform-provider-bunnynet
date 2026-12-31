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
	"time"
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

var retryDelays = []time.Duration{
	1 * time.Second,
	3 * time.Second,
	15 * time.Second,
}

var ErrTooManyRequests = errors.New("The request failed with 429 Too Many Requests")

func (c *Client) doRequest(ctx context.Context, method string, path string, body []byte) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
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

	return httpDoWithRetry(ctx, req)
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

	return httpDoWithRetry(ctx, req)
}

func (c *Client) doStorageFileRequest(ctx context.Context, zone StorageZone, method string, path string) (*http.Response, error) {
	req, err := http.NewRequest(method, fmt.Sprintf("https://%s/%s/%s", zone.StorageHostname, zone.Name, path), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("AccessKey", zone.Password)

	return httpDoWithRetry(ctx, req)
}

func (c *Client) doStreamRequest(ctx context.Context, library StreamLibrary, method string, suffixUrl string, body []byte) (*http.Response, error) {
	url := fmt.Sprintf("%s/library/%d/%s", c.streamApiUrl, library.Id, suffixUrl)

	var bodyReader io.Reader
	if body != nil {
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

	return httpDoWithRetry(ctx, req)
}

func (c *Client) doJWTRequest(ctx context.Context, method string, path string, body []byte) (*http.Response, error) {
	jwtToken, err := c.getJWTToken(ctx)
	if err != nil {
		return nil, err
	}

	var bodyReader io.Reader
	if body != nil {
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

	return httpDoWithRetry(ctx, req)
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
		err := extractErrorMessage(resp)
		if err != nil {
			return "", err
		}

		return "", errors.New("JWT exchange failed with " + resp.Status)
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

func httpDoWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
	urlStr := fmt.Sprintf("%s://%s%s", req.URL.Scheme, req.URL.Host, req.URL.Path)

	for attempt, delay := range retryDelays {
		if attempt > 0 && req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = body
		}

		resp, err := httpClient.Do(req)

		if err != nil {
			tflog.Debug(ctx, fmt.Sprintf("%s %s: %s", req.Method, urlStr, err))
			return resp, err
		}

		tflog.Debug(ctx, fmt.Sprintf("%s %s: %s", req.Method, urlStr, resp.Status))

		if resp.StatusCode != http.StatusTooManyRequests {
			return resp, nil
		}

		utils.Drain(resp.Body) // force drain before the next request

		tflog.Warn(ctx, fmt.Sprintf("%s %s: 429 Too Many Requests, retrying in %s (attempt %d)", req.Method, urlStr, delay.String(), attempt))
		time.Sleep(delay)
	}

	return nil, ErrTooManyRequests
}
