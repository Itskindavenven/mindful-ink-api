package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// EmailService handles transactional emails using Resend or SendGrid
type EmailService struct {
	APIKey   string
	BaseURL  string
	Sender   string
	Provider string // "resend" or "sendgrid"
}

func NewEmailService() *EmailService {
	return &EmailService{
		APIKey:   os.Getenv("EMAIL_API_KEY"),
		BaseURL:  os.Getenv("EMAIL_API_URL"),
		Sender:   os.Getenv("EMAIL_SENDER"),
		Provider: os.Getenv("EMAIL_PROVIDER"), // e.g., "resend"
	}
}

type EmailPayload struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Html    string `json:"html"`
}

// SendPurchaseEmail sends an order confirmation email to the buyer
func (s *EmailService) SendPurchaseEmail(to string, productTitle string, amount float64, downloadURL string) error {
	subject := fmt.Sprintf("Your Mindful Ink Purchase: %s", productTitle)
	body := fmt.Sprintf(`
		<h2>Thank you for your purchase!</h2>
		<p>Hi,</p>
		<p>We appreciate your support for <b>Mindful Ink</b>.</p>
		<p>You purchased: <b>%s</b></p>
		<p>Amount: <b>$%.2f</b></p>
		<br/>
		<p>You can download your product using the link below:</p>
		<p><a href="%s" style="background-color:#6366f1;color:white;padding:10px 16px;text-decoration:none;border-radius:6px;">Download Now</a></p>
		<br/>
		<p>Happy creating,</p>
		<p><b>Mindful Ink Team</b></p>
	`, productTitle, amount, downloadURL)

	payload := EmailPayload{
		From:    s.Sender,
		To:      to,
		Subject: subject,
		Html:    body,
	}

	payloadBytes, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", s.BaseURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to send email: %v", resp.Status)
	}

	return nil
}
