package backend

// BackendType represents the supported backend types by rook.
type BackendType string

// Predefined backend types.
const (
	LlamaCpp   BackendType = "llama.cpp"
	WhisperCpp BackendType = "whisper.cpp"
	Piper      BackendType = "piper"
)
