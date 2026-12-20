package respond

import (
	"bytes"
	"compress/flate"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Neanderfunk: Antworten, die yanic frueher beendet haben (Pruefung
// 20.12.2026), werden jetzt verworfen oder bereinigt, ohne Absturz.

func packe(t *testing.T, s string) *Response {
	var b bytes.Buffer
	w, err := flate.NewWriter(&b, flate.BestCompression)
	assert.NoError(t, err)
	_, err = w.Write([]byte(s))
	assert.NoError(t, err)
	assert.NoError(t, w.Close())
	return &Response{Raw: b.Bytes()}
}

func TestZuGrossVerworfen(t *testing.T) {
	r := packe(t, `{"nodeinfo":{"node_id":"aabbccddeeff","hostname":"`+strings.Repeat("a", MaxEntpackt)+`"}}`)
	assert.Less(t, len(r.Raw), 8192, "passt in ein UDP-Paket")
	_, err := r.parse(nil)
	assert.ErrorIs(t, err, errZuGross)
}

func TestTiefGeschachteltKeinAbsturz(t *testing.T) {
	// frueher: gjson.Valid mit Stack-Ueberlauf (fatal, nicht abfangbar)
	r := packe(t, strings.Repeat("[", 900000))
	assert.NotPanics(t, func() { _, _ = r.parse(nil) })
}
