package influxdb

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/FreifunkBremen/yanic/data"
	"github.com/FreifunkBremen/yanic/runtime"
)

// nodeinfo.software.nodeplacer als nf_nodeplacer; falsche Typen fallen
// einzeln weg, ohne die nodeinfo zu verwerfen
func TestNodeplacer(t *testing.T) {
	assert := assert.New(t)
	knoten := func(id, np string) *runtime.Node {
		var ni data.Nodeinfo
		assert.NoError(json.Unmarshal([]byte(`{"node_id":"`+id+`","hostname":"h-`+id+`",
			"software":{"nodeplacer":`+np+`}}`), &ni))
		return &runtime.Node{Online: true,
			Statistics: &data.Statistics{NodeID: id}, Nodeinfo: &ni}
	}
	points := testPoints(
		knoten("aaaaaaaaaaa1", `{"enabled":true,"target":"21_dias","attempts":2,"last_manifest_date":1797000000}`),
		knoten("aaaaaaaaaaa2", `{"enabled":true}`),
		knoten("aaaaaaaaaaa3", `{"enabled":"ja","attempts":"x","target":"05_mon"}`))
	gesehen := map[string]bool{}
	for _, p := range points {
		if p.Name() == MeasurementNode {
			assert.Equal("h-"+p.Tags()["nodeid"], p.Tags()["hostname"])
		}
		if p.Name() != MeasurementNFNodeplacer {
			continue
		}
		fields, _ := p.Fields()
		id := p.Tags()["nodeid"]
		gesehen[id] = true
		switch id {
		case "aaaaaaaaaaa1":
			assert.Equal("21_dias", p.Tags()["target"])
			assert.EqualValues(1, fields["enabled"])
			assert.EqualValues(2, fields["attempts"])
			assert.EqualValues(1797000000, fields["last_manifest_date"])
		case "aaaaaaaaaaa2":
			assert.Equal("", p.Tags()["target"])
			assert.EqualValues(1, fields["enabled"])
			_, da := fields["attempts"]
			assert.False(da)
		}
	}
	// aaaaaaaaaaa3: nur target gueltig, keine Zahl -> kein Punkt
	assert.Equal(map[string]bool{"aaaaaaaaaaa1": true, "aaaaaaaaaaa2": true}, gesehen)
}
