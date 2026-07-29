package jwt

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestParseshouldBeValidToken(t *testing.T) {
	header := encode(map[string]any{
		"alg": "HS256",
		"typ": "JWT",
	})

	payload := encode(map[string]any{
		"sub":  "1234567890",
		"name": "Helder",
	})

	signature := base64.RawURLEncoding.EncodeToString([]byte("signature"))

	token, err := Parse(header + "." + payload + "." + signature)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if token.Raw != header+"."+payload+"."+signature {
		t.Fatal("unexpected raw token")
	}

	if token.Header["alg"] != "HS256" {
		t.Fatal("unexpected header")
	}

	if token.Payload["sub"] != "1234567890" {
		t.Fatal("unexpected payload")
	}

	if string(token.Signature) != "signature" {
		t.Fatal("unexpected signature")
	}

	if string(token.HeaderRaw) != `{"alg":"HS256","typ":"JWT"}` {
		t.Fatal("unexpected header raw")
	}

	if string(token.PayloadRaw) != `{"name":"Helder","sub":"1234567890"}` {
		t.Fatal("unexpected payload raw")
	}

	if string(token.SignatureRaw) != "signature" {
		t.Fatal("unexpected signature raw")
	}
}

func TestParseshouldBeInvalidFormat(t *testing.T) {
	_, err := Parse("invalid")

	if err != ErrInvalidFormat {
		t.Fatalf("expected %v, got %v", ErrInvalidFormat, err)
	}
}

func TestParseshouldBeInvalidHeaderBase64(t *testing.T) {
	_, err := Parse("###.e30.e30")

	expected := "header: " + ErrInvalidBase64.Error()
	if err == nil || err.Error() != expected {
		t.Fatalf("expected %q, got %v", expected, err)
	}
}

func TestParseshouldBeInvalidPayloadBase64(t *testing.T) {
	header := encode(map[string]any{})
	signature := base64.RawURLEncoding.EncodeToString([]byte("signature"))

	_, err := Parse(header + ".###." + signature)

	expected := "payload: " + ErrInvalidBase64.Error()
	if err == nil || err.Error() != expected {
		t.Fatalf("expected %q, got %v", expected, err)
	}
}

func TestParseshouldBeInvalidSignatureBase64(t *testing.T) {
	header := encode(map[string]any{})
	payload := encode(map[string]any{})

	_, err := Parse(header + "." + payload + ".###")

	expected := "signature: " + ErrInvalidBase64.Error()
	if err == nil || err.Error() != expected {
		t.Fatalf("expected %q, got %v", expected, err)
	}
}

func TestParseshouldBeInvalidHeaderJSON(t *testing.T) {
	header := base64.RawURLEncoding.EncodeToString([]byte("invalid"))
	payload := encode(map[string]any{})
	signature := base64.RawURLEncoding.EncodeToString([]byte("signature"))

	_, err := Parse(header + "." + payload + "." + signature)

	expected := "header: " + ErrInvalidJSON.Error()
	if err == nil || err.Error() != expected {
		t.Fatalf("expected %q, got %v", expected, err)
	}
}

func TestParseshouldBeInvalidPayloadJSON(t *testing.T) {
	header := encode(map[string]any{})
	payload := base64.RawURLEncoding.EncodeToString([]byte("invalid"))
	signature := base64.RawURLEncoding.EncodeToString([]byte("signature"))

	_, err := Parse(header + "." + payload + "." + signature)

	expected := "payload: " + ErrInvalidJSON.Error()
	if err == nil || err.Error() != expected {
		t.Fatalf("expected %q, got %v", expected, err)
	}
}

func encode(v any) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}
