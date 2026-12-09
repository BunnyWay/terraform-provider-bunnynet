// Copyright (c) BunnyWay d.o.o.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/memorycache"
	"github.com/bunnyway/terraform-provider-bunnynet/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

const PullzoneOriginTypeOriginUrl = 0
const PullzoneOriginTypeDnsAccelerate = 1
const PullzoneOriginTypeStorageZone = 2
const PullzoneOriginTypeLoadBalancer = 3
const PullzoneOriginTypeComputeScript = 4
const PullzoneOriginTypeComputeContainer = 5

const PullzoneOriginUrlForComputeScript = "https://bunnycdn.com"
const PullzoneOriginUrlForComputeContainer = "https://bunny.net"

type Pullzone struct {
	Id                  int64  `json:"Id,omitempty"`
	Name                string `json:"Name,omitempty"`
	CnameDomain         string `json:"CnameDomain,omitempty"`
	DisableLetsEncrypt  bool   `json:"DisableLetsEncrypt"`
	UseBackgroundUpdate bool   `json:"UseBackgroundUpdate"`

	// headers
	EnableAccessControlOriginHeader     bool     `json:"EnableAccessControlOriginHeader"`
	AccessControlOriginHeaderExtensions []string `json:"AccessControlOriginHeaderExtensions"`
	AddCanonicalHeader                  bool     `json:"AddCanonicalHeader"`

	// caching
	EnableSmartCache                   bool     `json:"EnableSmartCache"`
	CacheControlMaxAgeOverride         int64    `json:"CacheControlMaxAgeOverride"`
	CacheControlPublicMaxAgeOverride   int64    `json:"CacheControlPublicMaxAgeOverride"`
	EnableQueryStringOrdering          bool     `json:"EnableQueryStringOrdering"`
	CacheErrorResponses                bool     `json:"CacheErrorResponses"`
	IgnoreQueryStrings                 bool     `json:"IgnoreQueryStrings"`
	EnableWebPVary                     bool     `json:"EnableWebPVary"`
	EnableCountryCodeVary              bool     `json:"EnableCountryCodeVary"`
	EnableCountryStateCodeVary         bool     `json:"EnableCountryStateCodeVary"`
	EnableHostnameVary                 bool     `json:"EnableHostnameVary"`
	EnableMobileVary                   bool     `json:"EnableMobileVary"`
	EnableAvifVary                     bool     `json:"EnableAvifVary"`
	EnableCookieVary                   bool     `json:"EnableCookieVary"`
	QueryStringVaryParameters          []string `json:"QueryStringVaryParameters"`
	CookieVaryParameters               []string `json:"CookieVaryParameters"`
	CacheKeyHeaders                    string   `json:"CacheKeyHeaders"`
	DisableCookies                     bool     `json:"DisableCookies"`
	EnableCacheSlice                   bool     `json:"EnableCacheSlice"`
	UseStaleWhileUpdating              bool     `json:"UseStaleWhileUpdating"`
	UseStaleWhileOffline               bool     `json:"UseStaleWhileOffline"`
	PermaCacheStorageZoneId            uint64   `json:"PermaCacheStorageZoneId"`
	EnableOriginShield                 bool     `json:"EnableOriginShield"`
	OriginShieldEnableConcurrencyLimit bool     `json:"OriginShieldEnableConcurrencyLimit"`
	OriginShieldMaxConcurrentRequests  uint64   `json:"OriginShieldMaxConcurrentRequests"`
	OriginShieldMaxQueuedRequests      uint64   `json:"OriginShieldMaxQueuedRequests"`
	OriginShieldQueueMaxWaitTime       uint64   `json:"OriginShieldQueueMaxWaitTime"`
	OriginShieldZoneCode               string   `json:"OriginShieldZoneCode,omitempty"`
	EnableRequestCoalescing            bool     `json:"EnableRequestCoalescing"`
	RequestCoalescingTimeout           uint64   `json:"RequestCoalescingTimeout"`

	// security
	BlockRootPathAccess             bool     `json:"BlockRootPathAccess"`
	BlockPostRequests               bool     `json:"BlockPostRequests"`
	AllowedReferrers                []string `json:"AllowedReferrers"`
	BlockedReferrers                []string `json:"BlockedReferrers"`
	BlockNoneReferrer               bool     `json:"BlockNoneReferrer"`
	BlockedIps                      []string `json:"BlockedIps"`
	EnableLogging                   bool     `json:"EnableLogging"`
	LoggingIPAnonymizationEnabled   bool     `json:"LoggingIPAnonymizationEnabled"`
	LogAnonymizationType            uint8    `json:"LogAnonymizationType"`
	LogForwardingEnabled            bool     `json:"LogForwardingEnabled"`
	LogForwardingHostname           string   `json:"LogForwardingHostname"`
	LogForwardingPort               uint16   `json:"LogForwardingPort"`
	LogForwardingToken              string   `json:"LogForwardingToken"`
	LogForwardingProtocol           uint8    `json:"LogForwardingProtocol"`
	LogForwardingFormat             uint8    `json:"LogForwardingFormat"`
	LoggingSaveToStorage            bool     `json:"LoggingSaveToStorage"`
	LoggingStorageZoneId            uint64   `json:"LoggingStorageZoneId"`
	EnableTLS1                      bool     `json:"EnableTLS1"`
	EnableTLS11                     bool     `json:"EnableTLS1_1"`
	TlsSecurityLevel                uint8    `json:"TlsSecurityLevel"`
	ErrorPageWhitelabel             bool     `json:"ErrorPageWhitelabel"`
	ErrorPageEnableStatuspageWidget bool     `json:"ErrorPageEnableStatuspageWidget"`
	ErrorPageStatuspageCode         string   `json:"ErrorPageStatuspageCode"`
	ErrorPageEnableCustomCode       bool     `json:"ErrorPageEnableCustomCode"`
	ErrorPageCustomCode             string   `json:"ErrorPageCustomCode"`
	AWSSigningEnabled               bool     `json:"AWSSigningEnabled"`
	AWSSigningKey                   string   `json:"AWSSigningKey"`
	AWSSigningSecret                string   `json:"AWSSigningSecret"`
	AWSSigningRegionName            string   `json:"AWSSigningRegionName"`
	ZoneSecurityEnabled             bool     `json:"ZoneSecurityEnabled"`
	ZoneSecurityIncludeHashRemoteIP bool     `json:"ZoneSecurityIncludeHashRemoteIp"`
	ZoneSecurityKey                 string   `json:"ZoneSecurityKey"`

	// safe hop
	EnableSafeHop                bool   `json:"EnableSafeHop"`
	OriginRetries                uint8  `json:"OriginRetries"`
	OriginRetryDelay             uint64 `json:"OriginRetryDelay"`
	OriginRetryConnectionTimeout bool   `json:"OriginRetryConnectionTimeout"`
	OriginRetry5XXResponses      bool   `json:"OriginRetry5XXResponses"`
	OriginRetryResponseTimeout   bool   `json:"OriginRetryResponseTimeout"`
	OriginConnectTimeout         uint64 `json:"OriginConnectTimeout"`
	OriginResponseTimeout        uint64 `json:"OriginResponseTimeout"`

	// sub-resources
	Edgerules        []PullzoneEdgerule       `json:"Edgerules"`
	Hostnames        []PullzoneHostname       `json:"Hostnames"`
	OptimizerClasses []PullzoneOptimizerClass `json:"OptimizerClasses"`

	// origin
	OriginType                uint8  `json:"OriginType"`
	OriginUrl                 string `json:"OriginUrl,omitempty"`
	StorageZoneId             int64  `json:"StorageZoneId,omitempty"`
	LoadBalancerId            int64  `json:"LoadBalancerId,omitempty"`
	OriginHostHeader          string `json:"OriginHostHeader"`
	AddHostHeader             bool   `json:"AddHostHeader"`
	VerifyOriginSSL           bool   `json:"VerifyOriginSSL"`
	FollowRedirects           bool   `json:"FollowRedirects"`
	EdgeScriptId              int64  `json:"EdgeScriptId,omitempty"`
	MiddlewareScriptId        int64  `json:"MiddlewareScriptId"`
	EdgeScriptExecutionPhase  uint8  `json:"EdgeScriptExecutionPhase"`
	MagicContainersAppId      string `json:"MagicContainersAppId,omitempty"`
	MagicContainersEndpointId string `json:"MagicContainersEndpointId,omitempty"`
	DnsOriginPort             uint16 `json:"DnsOriginPort,omitempty"`
	DnsOriginScheme           string `json:"DnsOriginScheme,omitempty"`

	// websockets
	EnableWebSockets        bool   `json:"EnableWebSockets"`
	MaxWebSocketConnections uint64 `json:"MaxWebSocketConnections"`

	// routing
	Type                      uint8    `json:"Type"`
	IpFamilyPolicy            uint8    `json:"IpFamilyPolicy"`
	EnableGeoZoneAF           bool     `json:"EnableGeoZoneAF"`
	EnableGeoZoneASIA         bool     `json:"EnableGeoZoneASIA"`
	EnableGeoZoneEU           bool     `json:"EnableGeoZoneEU"`
	EnableGeoZoneSA           bool     `json:"EnableGeoZoneSA"`
	EnableGeoZoneUS           bool     `json:"EnableGeoZoneUS"`
	RoutingFilters            []string `json:"RoutingFilters"`
	BudgetRedirectedCountries []string `json:"BudgetRedirectedCountries"`
	BlockedCountries          []string `json:"BlockedCountries"`

	// optimizer
	OptimizerEnabled                      bool    `json:"OptimizerEnabled"`
	OptimizerMinifyCss                    bool    `json:"OptimizerMinifyCSS"`
	OptimizerMinifyJs                     bool    `json:"OptimizerMinifyJavaScript"`
	OptimizerPrerenderHtml                bool    `json:"OptimizerPrerenderHtml"`
	OptimizerHtmlToMarkdown               uint8   `json:"OptimizerHtmlToMarkdown"`
	OptimizerEnableWebP                   bool    `json:"OptimizerEnableWebP"`
	OptimizerForceClasses                 bool    `json:"OptimizerForceClasses"`
	OptimizerEnableManipulationEngine     bool    `json:"OptimizerEnableManipulationEngine"`
	OptimizerAutomaticOptimizationEnabled bool    `json:"OptimizerAutomaticOptimizationEnabled"`
	OptimizerDesktopMaxWidth              uint64  `json:"OptimizerDesktopMaxWidth"`
	OptimizerMobileMaxWidth               uint64  `json:"OptimizerMobileMaxWidth"`
	OptimizerImageQuality                 uint8   `json:"OptimizerImageQuality"`
	OptimizerMobileImageQuality           uint8   `json:"OptimizerMobileImageQuality"`
	OptimizerWatermarkEnabled             bool    `json:"OptimizerWatermarkEnabled"`
	OptimizerWatermarkUrl                 string  `json:"OptimizerWatermarkUrl"`
	OptimizerWatermarkPosition            uint8   `json:"OptimizerWatermarkPosition"`
	OptimizerWatermarkOffset              float64 `json:"OptimizerWatermarkOffset"`
	OptimizerWatermarkMinImageSize        uint64  `json:"OptimizerWatermarkMinImageSize"`
	OptimizerTunnelEnabled                bool    `json:"OptimizerTunnelEnabled"`

	// limits
	LimitRatePerSecond        float64 `json:"LimitRatePerSecond"`
	RequestLimit              uint64  `json:"RequestLimit"`
	LimitRateAfter            float64 `json:"LimitRateAfter"`
	BurstSize                 uint64  `json:"BurstSize"`
	ConnectionLimitPerIPCount uint64  `json:"ConnectionLimitPerIPCount"`
	MonthlyBandwidthLimit     uint64  `json:"MonthlyBandwidthLimit"`
}

var pullzoneCache = memorycache.New[int64, Pullzone]()
var pullzoneSearchDelay time.Duration
var pullzoneSearchMutex sync.Mutex

func init() {
	var err error
	pullzoneSearchDelay, err = time.ParseDuration(os.Getenv("TF_BUNNYNET_PULLZONE_SEARCH_DELAY"))
	if err != nil {
		tflog.Warn(context.Background(), "Invalid TF_BUNNYNET_PULLZONE_SEARCH_DELAY, using default value")
		pullzoneSearchDelay = time.Millisecond * 500
	}
}

func (c *Client) GetPullzone(ctx context.Context, id int64) (Pullzone, error) {
	if v, ok := pullzoneCache.Get(id); ok {
		tflog.Debug(ctx, fmt.Sprintf("pullzoneCache.Get(%d)", id))
		return *v, nil
	}

	var data Pullzone

	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/pullzone/%d", id), nil)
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

		return data, errors.New("get pullzone failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(bodyResp, &data)
	if err != nil {
		return data, err
	}

	pullzoneCache.Set(id, data)

	return data, nil
}

func (c *Client) GetPullzoneIdByName(ctx context.Context, name string) (int64, error) {
	// only sleep if there are concurrent requests
	isUnlocked := pullzoneSearchMutex.TryLock()
	if !isUnlocked {
		pullzoneSearchMutex.Lock()
		time.Sleep(pullzoneSearchDelay) // artificial delay to avoid 429 responses
	}

	defer pullzoneSearchMutex.Unlock()

	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/pullzone?search=%s", name), nil)
	if err != nil {
		return 0, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return 0, err
		}

		return 0, errors.New("search pullzone failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	var result struct {
		Items []Pullzone `json:"Items"`
	}

	err = json.Unmarshal(bodyResp, &result)
	if err != nil {
		return 0, err
	}

	for _, pullzone := range result.Items {
		return pullzone.Id, nil
	}

	return 0, fmt.Errorf(`Pullzone with name "%s" not found`, name)
}

func (c *Client) CreatePullzone(ctx context.Context, data Pullzone) (Pullzone, error) {
	var dataApiResult Pullzone

	switch data.OriginType {
	case PullzoneOriginTypeComputeScript:
		data.OriginUrl = PullzoneOriginUrlForComputeScript
	case PullzoneOriginTypeComputeContainer:
		data.OriginUrl = PullzoneOriginUrlForComputeContainer
	}

	body, err := json.Marshal(data)
	if err != nil {
		return dataApiResult, err
	}

	resp, err := c.doRequest(ctx, http.MethodPost, "/pullzone", body)
	if err != nil {
		return dataApiResult, err
	}

	defer utils.Drain(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		err := extractErrorMessage(resp)
		if err != nil {
			return dataApiResult, err
		}

		return dataApiResult, errors.New("create pullzone failed with " + resp.Status)
	}

	bodyResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return dataApiResult, err
	}

	err = json.Unmarshal(bodyResp, &dataApiResult)
	if err != nil {
		return dataApiResult, err
	}

	return dataApiResult, nil
}

func (c *Client) UpdatePullzone(ctx context.Context, dataApi Pullzone) (Pullzone, error) {
	id := dataApi.Id

	switch dataApi.OriginType {
	case PullzoneOriginTypeComputeScript:
		dataApi.OriginUrl = PullzoneOriginUrlForComputeScript
	case PullzoneOriginTypeComputeContainer:
		dataApi.OriginUrl = PullzoneOriginUrlForComputeContainer
	}

	body, err := json.Marshal(dataApi)
	if err != nil {
		return Pullzone{}, err
	}

	return c.UpdatePullzoneWithBody(ctx, id, body)
}

func (c *Client) UpdatePullzoneWithBody(ctx context.Context, id int64, body []byte) (Pullzone, error) {
	resp, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/pullzone/%d", id), body)
	if err != nil {
		return Pullzone{}, err
	}

	defer utils.Drain(resp.Body)
	pullzoneCache.Delete(id)

	if resp.StatusCode != http.StatusOK {
		err := extractErrorMessage(resp)
		if err != nil {
			return Pullzone{}, err
		}

		return Pullzone{}, errors.New("update pullzone failed with " + resp.Status)
	}

	utils.Drain(resp.Body) // force drain before the next request

	dataApiResult, err := c.GetPullzone(ctx, id)
	if err != nil {
		return dataApiResult, err
	}

	return dataApiResult, nil
}

func (c *Client) DeletePullzone(ctx context.Context, id int64) error {
	pullzoneCache.Delete(id)

	resp, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/pullzone/%d", id), nil)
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

		return errors.New("delete pullzone failed with " + resp.Status)
	}

	return nil
}
