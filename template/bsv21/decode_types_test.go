package bsv21

import (
	"testing"

	"github.com/bitcoin-sv/go-templates/template/inscription"
	"github.com/bsv-blockchain/go-sdk/script"
	"github.com/stretchr/testify/require"
)

func lockJSON(t *testing.T, content string) *script.Script {
	t.Helper()
	insc := &inscription.Inscription{
		File: inscription.File{Type: "application/bsv-20", Content: []byte(content)},
	}
	s, err := insc.Lock()
	require.NoError(t, err)
	return s
}

// Non-string JSON values must be rejected, not panic.
func TestDecodeNonStringFields(t *testing.T) {
	const id = `"dfa24771dbd093efbddf19ec424eab60113e288672c23182be75ec3f5452ba8d_0"`
	cases := map[string]string{
		"numeric amt":  `{"p":"bsv-20","op":"transfer","id":` + id + `,"amt":100}`,
		"numeric dec":  `{"p":"bsv-20","op":"deploy+mint","amt":"1","dec":8}`,
		"numeric op":   `{"p":"bsv-20","op":1,"amt":"1"}`,
		"numeric sym":  `{"p":"bsv-20","op":"deploy+mint","amt":"1","sym":42}`,
		"numeric icon": `{"p":"bsv-20","op":"deploy+mint","amt":"1","icon":7}`,
		"numeric id":   `{"p":"bsv-20","op":"transfer","id":5,"amt":"1"}`,
		"null amt":     `{"p":"bsv-20","op":"transfer","id":` + id + `,"amt":null}`,
		"object id":    `{"p":"bsv-20","op":"burn","id":{},"amt":"1"}`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				require.Nil(t, Decode(lockJSON(t, content)))
			})
		})
	}

	// Valid string-typed payloads still decode.
	b := Decode(lockJSON(t, `{"p":"bsv-20","op":"deploy+mint","amt":"1000","dec":"8","sym":"TST","icon":"x"}`))
	require.NotNil(t, b)
	require.Equal(t, uint64(1000), b.Amt)
	require.Equal(t, uint8(8), *b.Decimals)
	require.Equal(t, "TST", *b.Symbol)
	b = Decode(lockJSON(t, `{"p":"bsv-20","op":"transfer","id":`+id+`,"amt":"5"}`))
	require.NotNil(t, b)
	require.Equal(t, uint64(5), b.Amt)
}
