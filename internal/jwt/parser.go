package jwt

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/helderfarias/jt/internal/data"
)

func Parse(raw string) (*data.Token, error) {
	raw = strings.TrimSpace(raw)

	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidFormat
	}

	headerRaw, err := decode(parts[0])
	if err != nil {
		return nil, fmt.Errorf("header: %w", err)
	}

	payloadRaw, err := decode(parts[1])
	if err != nil {
		return nil, fmt.Errorf("payload: %w", err)
	}

	signatureRaw, err := decode(parts[2])
	if err != nil {
		return nil, fmt.Errorf("signature: %w", err)
	}

	var header map[string]any
	if err := json.Unmarshal(headerRaw, &header); err != nil {
		return nil, fmt.Errorf("header: %w", ErrInvalidJSON)
	}

	var payload map[string]any
	if err := json.Unmarshal(payloadRaw, &payload); err != nil {
		return nil, fmt.Errorf("payload: %w", ErrInvalidJSON)
	}

	return &data.Token{
		Raw:          raw,
		Header:       header,
		Payload:      payload,
		Signature:    signatureRaw,
		HeaderRaw:    headerRaw,
		PayloadRaw:   payloadRaw,
		SignatureRaw: signatureRaw,
	}, nil
}

func decode(s string) ([]byte, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, ErrInvalidBase64
	}
	return b, nil
}
