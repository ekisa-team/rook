package speech

// SpeechRequest contains parameters for text-to-speech synthesis.
type SpeechRequest struct {
	Input          string   `json:"input"`
	Model          string   `json:"model"`
	Voice          string   `json:"voice"`
	ResponseFormat string   `json:"response_format,omitempty"`
	Speed          *float64 `json:"speed,omitempty"`
}

// SpeechResponse contains the synthesized audio.
type SpeechResponse struct {
	Audio       []byte `json:"-"`
	ContentType string `json:"-"`
}
