package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// EmailJSRequest sesuai format API EmailJS
type EmailJSRequest struct {
	ServiceID      string                 `json:"service_id"`
	TemplateID     string                 `json:"template_id"`
	UserID         string                 `json:"user_id"`
	TemplateParams map[string]interface{} `json:"template_params"`
}

// SendEmailJS mengirim email via EmailJS API
func SendEmailJS(serviceID, templateID, userID string, params map[string]interface{}) error {
	url := "https://api.emailjs.com/api/v1.0/email/send"

	requestBody := EmailJSRequest{
		ServiceID:      serviceID,
		TemplateID:     templateID,
		UserID:         userID,
		TemplateParams: params,
	}
	log.Println(requestBody)
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("gagal marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("gagal buat request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("gagal kirim request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("EmailJS API error: %s", resp.Status)
	}

	return nil
}
