// Package api menghubungkan aplikasi Fyne Android/Desktop ke Datacenter Server Go
// untuk pengiriman & verifikasi OTP WhatsApp secara real-time.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client adalah HTTP client menuju Datacenter SIKLUS
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient membuat API client dengan fallback URL otomatis (tunnel -> localhost)
func NewClient() *Client {
	return &Client{
		BaseURL: "https://code.indodev.de",
		HTTPClient: &http.Client{
			Timeout: 6 * time.Second,
		},
	}
}

type SendOTPResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	Phone     string `json:"phone"`
	DevCode   string `json:"dev_code"`
	WaURL     string `json:"wa_url"`
	ExpiresIn int    `json:"expires_in"`
	Error     string `json:"error"`
}

type VerifyOTPResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Token   string `json:"token"`
	Error   string `json:"error"`
}

// SendOTP meminta Datacenter mengirim OTP ke WhatsApp pengguna
func (c *Client) SendOTP(phone, name string) (*SendOTPResponse, error) {
	payload, _ := json.Marshal(map[string]string{
		"phone": phone,
		"name":  name,
	})

	endpoints := []string{
		"http://localhost:3000/api/auth/send-otp",
		c.BaseURL + "/api/auth/send-otp",
	}

	var lastErr error
	for _, url := range endpoints {
		resp, err := c.HTTPClient.Post(url, "application/json", bytes.NewBuffer(payload))
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()
		var res SendOTPResponse
		if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
			lastErr = err
			continue
		}
		return &res, nil
	}
	return nil, fmt.Errorf("datacenter offline: %v", lastErr)
}

// VerifyOTP memvalidasi kode 6-digit ke Datacenter
func (c *Client) VerifyOTP(phone, code string) (*VerifyOTPResponse, error) {
	payload, _ := json.Marshal(map[string]string{
		"phone": phone,
		"code":  code,
	})

	endpoints := []string{
		"http://localhost:3000/api/auth/verify-otp",
		c.BaseURL + "/api/auth/verify-otp",
	}

	var lastErr error
	for _, url := range endpoints {
		resp, err := c.HTTPClient.Post(url, "application/json", bytes.NewBuffer(payload))
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()
		var res VerifyOTPResponse
		if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
			lastErr = err
			continue
		}
		return &res, nil
	}
	return nil, fmt.Errorf("datacenter offline: %v", lastErr)
}
