package respond

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Neanderfunk: nil-Eintraege und node_id-Format (Pruefung 20.12.2026)

func TestNullEintraegeBereinigt(t *testing.T) {
	r := packe(t, `{"nodeinfo":{"node_id":"aabbccddeeff","network":{"mesh":{"bat0":null}}},
		"statistics":{"node_id":"aabbccddeeff","wireless":[null,{"frequency":2412}]}}`)
	d, err := r.parse(nil)
	assert.NoError(t, err)
	assert.Empty(t, d.Nodeinfo.Network.Mesh)
	assert.Len(t, d.Statistics.Wireless, 1)
}

func TestNodeIDNurHex(t *testing.T) {
	assert.True(t, nodeIDOK("aabbccddeeff"))
	assert.False(t, nodeIDOK("AABBCCDDEEFF"))
	assert.False(t, nodeIDOK("aabbccddeef\n"))
	assert.False(t, nodeIDOK("!!!!!!!!!!!!"))
	assert.False(t, nodeIDOK("aabbccddee"))
}
