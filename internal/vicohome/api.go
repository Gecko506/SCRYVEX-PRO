package vicohome

import (
	"bytes"
	"crypto/rand"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	loginURL  = "https://api-us.vicohome.io/account/login"
	ticketURL = "https://api-us.vicoo.tech/device/getWebrtcTicket"
)

type loginRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	LoginType int    `json:"loginType"`
}

type loginResponse struct {
	Result int    `json:"result"`
	Msg    string `json:"msg"`
	Data   struct {
		Token struct {
			Token string `json:"token"`
		} `json:"token"`
	} `json:"data"`
}

type ticketRequest struct {
	SerialNumber              string      `json:"serialNumber"`
	CountryNo                 string      `json:"countryNo"`
	RequestID                 string      `json:"requestId"`
	Language                  string      `json:"language"`
	SupportUnlimitedWebsocket bool        `json:"supportUnlimitedWebsocket"`
	List                      []any       `json:"list"`
	App                       appMetadata `json:"app"`
}

type appMetadata struct {
	VersionName string `json:"versionName"`
	Bundle      string `json:"bundle"`
	TimeZone    string `json:"timeZone"`
	AppName     string `json:"appName"`
	TenantID    string `json:"tenantId"`
	Env         string `json:"env"`
	Version     int    `json:"version"`
	AppType     string `json:"appType"`
}

type ticketResponse struct {
	Result int    `json:"result"`
	Msg    string `json:"msg"`
	Data   Ticket `json:"data"`
}

// Client fetches WebRTC tickets from the VicoHome API.
type Client struct{}

// NewClient creates an API client.
func NewClient() *Client {
	return &Client{}
}

func generateRequestID() string {
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	h := sha1.Sum(buf)
	return fmt.Sprintf("%x", h)[:32]
}

// Login retrieves a JWT token using email and password.
func (c *Client) Login(email, password string) (string, error) {
	req := loginRequest{
		Email:     email,
		Password:  password,
		LoginType: 0,
	}
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("marshal login request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", loginURL, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create login request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("login http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read login response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("login http %d: %s", resp.StatusCode, string(respBody))
	}

	var loginResp loginResponse
	if err := json.Unmarshal(respBody, &loginResp); err != nil {
		return "", fmt.Errorf("unmarshal login response: %w", err)
	}

	if loginResp.Result != 0 {
		return "", fmt.Errorf("login API error (result=%d): %s", loginResp.Result, loginResp.Msg)
	}

	rawToken := loginResp.Data.Token.Token
	// Strip "Bearer " if present
	if len(rawToken) > 7 && rawToken[:7] == "Bearer " {
		rawToken = rawToken[7:]
	}

	return rawToken, nil
}

// FetchTicket calls the VicoHome API to obtain signaling credentials and ICE servers.
func (c *Client) FetchTicket(jwt, serialNumber string) (*Ticket, error) {
	req := ticketRequest{
		SerialNumber:              serialNumber,
		CountryNo:                 "US",
		RequestID:                 generateRequestID(),
		Language:                  "en",
		SupportUnlimitedWebsocket: true,
		List:                      []any{},
		App: appMetadata{
			VersionName: "3.50.0(2f68e2)",
			Bundle:      "addx.ai.vicoo",
			TimeZone:    "America/New_York",
			AppName:     "VicoHome",
			TenantID:    "vicoo",
			Env:         "prod-k8s",
			Version:     14148,
			AppType:     "iOS",
		},
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal ticket request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", ticketURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create http request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+jwt)

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, string(respBody))
	}

	var ticketResp ticketResponse
	if err := json.Unmarshal(respBody, &ticketResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if ticketResp.Result != 0 {
		return nil, fmt.Errorf("API error (result=%d): %s", ticketResp.Result, ticketResp.Msg)
	}

	return &ticketResp.Data, nil
}
