package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type PayPalClient struct {
	ClientID string
	Secret   string
	BaseURL  string
}

func NewPayPalClient() *PayPalClient {
	log.Println("🔍 PayPal URL:", os.Getenv("PAYPAL_API_URL"))
	return &PayPalClient{
		ClientID: os.Getenv("PAYPAL_CLIENT_ID"),
		Secret:   os.Getenv("PAYPAL_SECRET"),
		BaseURL:  os.Getenv("PAYPAL_API_URL"),
	}
}

func (c *PayPalClient) getAccessToken() (string, error) {
	req, _ := http.NewRequest("POST", c.BaseURL+"/v1/oauth2/token", bytes.NewBufferString("grant_type=client_credentials"))
	req.SetBasicAuth(c.ClientID, c.Secret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("PayPal auth failed: %s", string(body))
	}

	var res map[string]interface{}
	_ = json.Unmarshal(body, &res)
	token := res["access_token"].(string)
	return token, nil
}

func (c *PayPalClient) GetAccessToken() (string, error) {
	return c.getAccessToken()
}

// CreateOrder = buat order PayPal
func (c *PayPalClient) CreateOrder(amount float64, returnURL, cancelURL string) (map[string]interface{}, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"intent": "CAPTURE",
		"purchase_units": []map[string]interface{}{
			{
				"amount": map[string]string{
					"currency_code": "USD",
					"value":         fmt.Sprintf("%.2f", amount),
				},
			},
		},
		"application_context": map[string]string{
			"return_url": returnURL,
			"cancel_url": cancelURL,
		},
	}

	data, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", c.BaseURL+"/v2/checkout/orders", bytes.NewBuffer(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	_ = json.Unmarshal(body, &result)

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("PayPal CreateOrder failed: %v", result)
	}

	return result, nil
}
