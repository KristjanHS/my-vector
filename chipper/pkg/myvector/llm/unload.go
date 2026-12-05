package llm

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// Unload asks the Ollama at base to drop model from memory now (native /api/generate, keep_alive 0).
func Unload(base, model string) error {
	body, _ := json.Marshal(map[string]any{"model": model, "keep_alive": 0})
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Post(base+"/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New(resp.Status)
	}
	return nil
}
