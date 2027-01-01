package influxdb

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/FreifunkBremen/yanic/data"
)

func ivPunkte(t *testing.T, block string) map[string]map[string]interface{} {
	z := punkte(t, `{"node_id":"deadbeef","loadavg":0.5,"neanderfunk":{"interventions":`+block+`}}`)
	erg := map[string]map[string]interface{}{}
	f, _ := z["node"][0].Fields()
	assert.EqualValues(t, 0.5, f["load"], "uebrige Statistik: %s", block)
	erg["node"] = f
	for _, p := range z["nf_interventions"] {
		f, _ := p.Fields()
		erg[p.Tags()["check"]] = f
	}
	return erg
}

// Beispiel aus neanderfunk-respondd/README.md (Feed 9c8dc47)
func TestInterventions(t *testing.T) {
	assert := assert.New(t)
	e := ivPunkte(t, `{"wifi_restarts":{"bsses":2},"reboots":{"ipv6_anycast":1,"mesh_vpn":3,"bsses":1},
 "last":[{"check":"mesh_vpn","stage":"reboot","uptime":86400,"earlier_boot":true}]}`)
	assert.Len(e, 4)
	assert.EqualValues(2, e["node"]["nf.interventions.wifi_restarts"])
	assert.EqualValues(5, e["node"]["nf.interventions.reboots"])
	assert.EqualValues(2, e["bsses"]["wifi_restarts"])
	assert.EqualValues(1, e["bsses"]["reboots"])
	assert.EqualValues(3, e["mesh_vpn"]["reboots"])
	assert.NotContains(e["mesh_vpn"], "wifi_restarts")
}

// {} ist "kein Eingriff", also 0; ohne Block (alte Firmware) steht nichts da
func TestInterventionsLeer(t *testing.T) {
	e := ivPunkte(t, `{}`)
	assert.Len(t, e, 1)
	assert.EqualValues(t, 0, e["node"]["nf.interventions.wifi_restarts"])
	assert.EqualValues(t, 0, e["node"]["nf.interventions.reboots"])

	z := punkte(t, nfSample)
	f, _ := z["node"][0].Fields()
	assert.NotContains(t, f, "nf.interventions.reboots")
	assert.Empty(t, z["nf_interventions"])
}

// Fremde Namen und unbrauchbare Werte fallen weg, der Rest bleibt
func TestInterventionsFremd(t *testing.T) {
	e := ivPunkte(t, `{"reboots":{"mesh_vpn":3,"02:00:00:00:00:01":1,"Mein WLAN":1,"MESH_VPN":1,
 "load":"5","bsses":-1,"bridges":0,"tmp_full":1e9,"psgmii":null,"watchdog":[1]}}`)
	assert.Len(t, e, 2)
	assert.EqualValues(t, 3, e["mesh_vpn"]["reboots"])
	assert.EqualValues(t, 3, e["node"]["nf.interventions.reboots"])
}

// Falscher Typ ist nicht "kein Eingriff": keine 0 schreiben
func TestInterventionsFalscherTyp(t *testing.T) {
	for _, b := range []string{`[]`, `"x"`, `5`, `null`, `{"reboots":[1]}`, `{"wifi_restarts":"x"}`} {
		e := ivPunkte(t, b)
		assert.Len(t, e, 1, b)
		assert.NotContains(t, e["node"], "nf.interventions.reboots", b)
	}
}

// Zustandsdatei: schreiben und wieder lesen aendert nichts
func TestInterventionsZustand(t *testing.T) {
	for _, b := range []string{`{}`, `{"wifi_restarts":{"bsses":2},"reboots":{"mesh_vpn":3}}`} {
		var iv data.NeanderfunkInterventions
		assert.NoError(t, json.Unmarshal([]byte(b), &iv))
		aus, err := json.Marshal(&iv)
		assert.NoError(t, err)
		assert.JSONEq(t, b, string(aus))
	}
}
