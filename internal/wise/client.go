package wise

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

type StatementFormat string

const (
	FormatJSON StatementFormat = "json"
	FormatCSV  StatementFormat = "csv"
	FormatPDF  StatementFormat = "pdf"
)

type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
	token      string
}

func NewClient(baseURL, token string, httpClient *http.Client) (*Client, error) {
	parsedURL, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("invalid Wise base URL: %w", err)
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{baseURL: parsedURL, httpClient: httpClient, token: token}, nil
}

func (c *Client) GetProfiles() ([]byte, int, error) {
	return c.doGet("/v2/profiles", nil)
}

func (c *Client) GetBalances(profileID int64) ([]byte, int, error) {
	return c.doGet(fmt.Sprintf("/v4/profiles/%d/balances", profileID), url.Values{"types": {"STANDARD"}})
}

func (c *Client) GetStatement(profileID, accountID int64, currency string, intervalStart, intervalEnd time.Time, format StatementFormat) ([]byte, int, error) {
	query := url.Values{}
	query.Set("currency", strings.ToUpper(currency))
	query.Set("intervalStart", intervalStart.UTC().Format(time.RFC3339Nano))
	query.Set("intervalEnd", intervalEnd.UTC().Format(time.RFC3339Nano))
	query.Set("type", "COMPACT")

	statementPath := fmt.Sprintf("/v1/profiles/%d/balance-statements/%d/statement.%s", profileID, accountID, format)
	return c.doGet(statementPath, query)
}

func (c *Client) doGet(endpoint string, query url.Values) ([]byte, int, error) {
	reqURL := *c.baseURL
	reqURL.Path = path.Join(c.baseURL.Path, endpoint)
	reqURL.RawQuery = query.Encode()

	req, err := http.NewRequest(http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if resp.StatusCode >= 400 {
		return body, resp.StatusCode, fmt.Errorf("wise API error: %s", resp.Status)
	}
	return body, resp.StatusCode, nil
}
