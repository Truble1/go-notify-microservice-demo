package adapters

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// SendWhatsAppViaEvolution sends a WhatsApp message using Evolution API
func SendWhatsAppViaEvolution(to string, message string) error {
	apiKey := os.Getenv("EVOLUTION_API_KEY")
	instanceName := os.Getenv("EVOLUTION_INSTANCE_NAME")
	baseURL := os.Getenv("EVOLUTION_BASE_URL")

	if apiKey == "" || instanceName == "" {
		return fmt.Errorf("EVOLUTION_API_KEY ou EVOLUTION_INSTANCE_NAME não configurados")
	}

	if baseURL == "" {
		baseURL = "http://localhost:8021"
	}

	url := fmt.Sprintf("%s/message/sendText/%s", baseURL, instanceName)

	payload := map[string]interface{}{
		"number": to,
		"textMessage": map[string]interface{}{
			"text": message,
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("erro ao serializar payload: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("erro ao criar requisição: %w", err)
	}

	req.Header.Set("apikey", apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("erro ao enviar requisição: %w", err)
	}
	defer resp.Body.Close()

	var responseBody map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
		fmt.Printf("[EvolutionAPI] Erro ao decodificar resposta: %v\n", err)
	} else {
		responseJSON, _ := json.MarshalIndent(responseBody, "", "  ")
		fmt.Printf("[EvolutionAPI] Resposta:\n%s\n", string(responseJSON))
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("evolution API retornou status %d", resp.StatusCode)
	}

	fmt.Printf("[EvolutionAPI] Mensagem enviada para %s\n", to)
	return nil
}
