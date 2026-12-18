package influxdb

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/FreifunkBremen/yanic/data"
	"github.com/FreifunkBremen/yanic/lib/jsontime"
	"github.com/FreifunkBremen/yanic/runtime"
)

// statistics.time: Abweichung der Knotenuhr als time.offset, nur wenn gemeldet
// und eine Zahl
func TestUhrAbweichung(t *testing.T) {
	assert := assert.New(t)
	jetzt := jsontime.Now()
	knotenzeit := fmt.Sprintf("%.3f", float64(jetzt.GetTime().UnixMilli())/1000+400)
	knoten := func(id, roh string) *runtime.Node {
		var s data.Statistics
		assert.NoError(json.Unmarshal([]byte(`{"node_id":"`+id+`"`+roh+`}`), &s))
		return &runtime.Node{Online: true, Lastseen: jetzt,
			Statistics: &s, Nodeinfo: &data.Nodeinfo{NodeID: id}}
	}
	points := testPoints(
		knoten("aaaaaaaaaaa1", `,"time":`+knotenzeit),
		knoten("aaaaaaaaaaa2", `,"time":"kaputt","uptime":5`),
		knoten("aaaaaaaaaaa3", ``))
	gesehen := 0
	for _, p := range points {
		if p.Name() != MeasurementNode {
			continue
		}
		fields, _ := p.Fields()
		v, da := fields["time.offset"]
		switch p.Tags()["nodeid"] {
		case "aaaaaaaaaaa1":
			assert.True(da)
			assert.InDelta(400.0, v, 0.001)
			gesehen++
		case "aaaaaaaaaaa2":
			assert.False(da)
			assert.EqualValues(5, fields["time.up"])
			gesehen++
		case "aaaaaaaaaaa3":
			assert.False(da)
			gesehen++
		}
	}
	assert.Equal(3, gesehen)
}
