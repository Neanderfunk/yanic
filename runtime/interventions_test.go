package runtime

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/FreifunkBremen/yanic/data"
)

// Ein zurueckgesetzter Zaehler fehlt in der Meldung und steht danach als 0 da
func TestInterventionsZurueckgesetzt(t *testing.T) {
	assert := assert.New(t)
	nodes := NewNodes(&NodesConfig{})
	melde := func(stat string) *data.NeanderfunkStatistics {
		res := &data.ResponseData{}
		assert.NoError(json.Unmarshal([]byte(`{"statistics":{"node_id":"aabbccddeeff"`+stat+`}}`), res))
		res.Bereinigen()
		return nodes.Update("aabbccddeeff", res).Statistics.Neanderfunk
	}
	iv := func(b string) string { return `,"neanderfunk":{"interventions":` + b + `}` }

	nf := melde(iv(`{}`))
	assert.Empty(nf.Interventions.Reboots, "ohne Vorgeschichte keine Nullen")
	melde(iv(`{"wifi_restarts":{"bsses":1},"reboots":{"mesh_vpn":2}}`))
	nf = melde(iv(`{"reboots":{"mesh_vpn":3}}`))
	assert.Equal(map[string]float64{"bsses": 0}, nf.Interventions.WifiRestarts)
	assert.Equal(map[string]float64{"mesh_vpn": 3}, nf.Interventions.Reboots)
	nf = melde(iv(`{"wifi_restarts":{"bsses":1}}`))
	assert.Equal(map[string]float64{"bsses": 1}, nf.Interventions.WifiRestarts)
	assert.Equal(map[string]float64{"mesh_vpn": 0}, nf.Interventions.Reboots)

	// falscher Typ, fehlender Block: kein Absturz, nichts erfunden
	assert.Nil(melde(iv(`[]`)).Interventions)
	assert.Nil(melde(``))
	assert.Empty(melde(iv(`{}`)).Interventions.Reboots)
}
