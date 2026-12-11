package nostrcomments

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/btcsuite/btcd/btcec/v2/schnorr"
)

const Kind = 1111
const MaxContentBytes = 8000

type Event struct {
	ID        string     `json:"id"`
	PubKey    string     `json:"pubkey"`
	CreatedAt int64      `json:"created_at"`
	Kind      int        `json:"kind"`
	Tags      [][]string `json:"tags"`
	Content   string     `json:"content"`
	Signature string     `json:"sig"`
}

// EventHash returns the NIP-01 event ID bytes. JSON.stringify emits literal
// U+2028 and U+2029. The encoder escapes them, so normalize the actual escapes
// while preserving pairs of backslashes in a user's text.
func (e Event) EventHash() [32]byte {
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode([]any{0, e.PubKey, e.CreatedAt, e.Kind, e.Tags, e.Content})
	wire := bytes.TrimSuffix(encoded.Bytes(), []byte("\n"))
	if !bytes.Contains(wire, []byte(`\u202`)) {
		return sha256.Sum256(wire)
	}
	normalized := make([]byte, 0, len(wire))
	for i := 0; i < len(wire); i++ {
		if wire[i] == '\\' {
			switch {
			case bytes.HasPrefix(wire[i:], []byte(`\u2028`)):
				normalized = append(normalized, "\u2028"...)
				i += 5
				continue
			case bytes.HasPrefix(wire[i:], []byte(`\u2029`)):
				normalized = append(normalized, "\u2029"...)
				i += 5
				continue
			default:
				normalized = append(normalized, wire[i], wire[i+1])
				i++
				continue
			}
		}
		normalized = append(normalized, wire[i])
	}
	return sha256.Sum256(normalized)
}

func isHex(value string, size int) bool {
	if len(value) != size || strings.ToLower(value) != value {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func (e Event) ValidSignature() bool {
	if !isHex(e.ID, 64) || !isHex(e.PubKey, 64) || !isHex(e.Signature, 128) || e.CreatedAt <= 0 ||
		len(e.Tags) > 32 || len(e.Content) > MaxContentBytes {
		return false
	}
	for _, tag := range e.Tags {
		if len(tag) == 0 || len(tag) > 6 {
			return false
		}
		for _, field := range tag {
			if len(field) > 1024 {
				return false
			}
		}
	}
	hash := e.EventHash()
	if e.ID != hex.EncodeToString(hash[:]) {
		return false
	}
	keyBytes, _ := hex.DecodeString(e.PubKey)
	key, err := schnorr.ParsePubKey(keyBytes)
	if err != nil {
		return false
	}
	sigBytes, _ := hex.DecodeString(e.Signature)
	sig, err := schnorr.ParseSignature(sigBytes)
	return err == nil && sig.Verify(hash[:], key)
}

func (e Event) Tag(name string) string {
	for _, tag := range e.Tags {
		if len(tag) >= 2 && tag[0] == name {
			return tag[1]
		}
	}
	return ""
}

func (e Event) InThread(topic string) bool {
	if e.Kind != Kind || topic == "" || e.Tag("I") != topic || e.Tag("K") != "web" || strings.TrimSpace(e.Content) == "" {
		return false
	}
	switch e.Tag("k") {
	case "web":
		return e.Tag("i") == topic && e.Tag("e") == ""
	case "1111":
		return isHex(e.Tag("e"), 64) && isHex(e.Tag("p"), 64) && e.Tag("i") == ""
	default:
		return false
	}
}

func (e Event) RepliesTo(parent Event) bool {
	return e.Tag("e") == parent.ID && e.Tag("I") == parent.Tag("I") && e.Tag("p") == parent.PubKey
}
