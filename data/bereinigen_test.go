package data

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestBereinigenGrenzen(t *testing.T) {
	assert := assert.New(t)
	var r ResponseData
	lang := strings.Repeat("ä", 500) // 1000 Byte
	adressen := make([]string, 100)
	for i := range adressen {
		adressen[i] = "2001:db8::1"
	}
	a, _ := json.Marshal(adressen)
	roh := `{"nodeinfo":{"node_id":"aabbccddeeff","hostname":"` + lang + `","owner":{"contact":"` + lang + `"},
		"hardware":{"model":"` + lang + `"},"location":{"latitude":1e300,"longitude":7},
		"network":{"addresses":` + string(a) + `}},
		"statistics":{"node_id":"aabbccddeeff","clients":{"total":4294967295,"wifi":7},
		"neanderfunk":{"foreign_gateways":{"12":1},
		"ddhcpd":{"dhcp":{"ack":1,"bad\nkey":2},"x y":{"a":1}}}}}`
	assert.NoError(json.Unmarshal([]byte(roh), &r))
	r.Bereinigen()
	ni := r.Nodeinfo
	assert.LessOrEqual(len(ni.Hostname), maxMittel)
	assert.True(utf8.ValidString(ni.Hostname))
	assert.LessOrEqual(len(ni.Owner.Contact), maxLang)
	assert.LessOrEqual(len(ni.Hardware.Model), maxMittel)
	assert.Nil(ni.Location)
	assert.Len(ni.Network.Addresses, maxListe)
	st := r.Statistics
	assert.EqualValues(maxClients, st.Clients.Total)
	assert.EqualValues(7, st.Clients.Wifi)
	assert.Equal(map[string]float64{"ack": 1}, st.Neanderfunk.DDHCPD.Gruppen["dhcp"])
	_, da := st.Neanderfunk.DDHCPD.Gruppen["x y"]
	assert.False(da)

	// echte Werte bleiben unveraendert
	var echt ResponseData
	assert.NoError(json.Unmarshal([]byte(`{"nodeinfo":{"node_id":"aabbccddeeff","hostname":"FF-ME-MON-Kreativcafe",
		"location":{"latitude":51.1,"longitude":6.9}}}`), &echt))
	echt.Bereinigen()
	assert.Equal("FF-ME-MON-Kreativcafe", echt.Nodeinfo.Hostname)
	assert.InDelta(51.1, echt.Nodeinfo.Location.Latitude, 1e-9)
	assert.False(math.IsNaN(echt.Nodeinfo.Location.Longitude))
}
