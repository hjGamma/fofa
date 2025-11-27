package fofa

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type FofaResponse struct {
	Error   bool       `json:"error"`
	ErrMsg  string     `json:"errmsg"`
	Query   string     `json:"query"`
	Size    int        `json:"size"`
	Results [][]string `json:"results"`
}

type Result struct {
	Host string // host:port or url

	IP   string
	Port string
}

type Client struct {
	APIKey string
	//	Email      string
	BaseURL    string
	HTTPClient *http.Client
}

func NewClient(apiKey, proxy string) *Client {

	//const FofaEmail = "343932102@qq.com"

	tr := &http.Transport{}

	if proxy != "" {
		proxyURL, err := url.Parse(proxy)
		if err != nil {
			log.Fatalf("Invalid proxy URL: %v", err)
		}
		tr.Proxy = http.ProxyURL(proxyURL)
	}

	return &Client{
		APIKey: apiKey,
		//Email:   FofaEmail,
		BaseURL: "https://fofa.info/api/v1/search/all",
		HTTPClient: &http.Client{
			Transport: tr,
			Timeout:   30 * time.Second,
		},
	}
}

// Search 执行 FOFA 查询
func (c *Client) Search(query string, size int) ([]Result, error) {
	// if c.Email == "" {
	// 	return nil, fmt.Errorf("FOFA client email not set. Please replace 'YOUR_FOFA_EMAIL' in fofa/client.go")
	// }

	qbase64 := base64.StdEncoding.EncodeToString([]byte(query))

	// 构建查询参数
	params := url.Values{}
	//params.Add("email", c.Email)
	params.Add("key", c.APIKey)
	params.Add("qbase64", qbase64)
	params.Add("size", strconv.Itoa(size))
	params.Add("fields", "host,title,ip,port")

	fullURL := fmt.Sprintf("%s?%s", c.BaseURL, params.Encode())

	log.Printf("Searching FOFA for: %s (Limit: %d). Full URL: %s", query, size, fullURL)

	req, err := http.NewRequestWithContext(context.Background(), "GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("FOFA API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("FOFA API returned non-200 status code: %d", resp.StatusCode)
	}

	var fofaResp FofaResponse
	if err := json.NewDecoder(resp.Body).Decode(&fofaResp); err != nil {
		return nil, fmt.Errorf("failed to decode FOFA API response: %w", err)
	}

	if fofaResp.Error {
		return nil, fmt.Errorf("FOFA API error: %s", fofaResp.ErrMsg)
	}

	results := make([]Result, 0, len(fofaResp.Results))
	for _, item := range fofaResp.Results {
		if len(item) >= 4 {
			results = append(results, Result{
				Host: item[0],
				IP:   item[1],
				Port: item[2],
			})
		}
	}

	log.Printf("Successfully retrieved %d results from FOFA.", len(results))

	return results, nil
}
