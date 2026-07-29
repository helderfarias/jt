package data

type Token struct {
	Raw          string
	Header       map[string]any
	Payload      map[string]any
	Signature    []byte
	HeaderRaw    []byte
	PayloadRaw   []byte
	SignatureRaw []byte
}
