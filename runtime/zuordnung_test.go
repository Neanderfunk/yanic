package runtime

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/FreifunkBremen/yanic/data"
)

// Neanderfunk: MACs, die kein Knoten mehr meldet, verschwinden beim
// stuendlichen Neuaufbau aus der Zuordnung
func TestZuordnungNeuAufbauen(t *testing.T) {
	assert := assert.New(t)
	config := &NodesConfig{}
	config.OfflineAfter.Duration = 10 * time.Minute
	nodes := &Nodes{
		config:              config,
		List:                make(map[string]*Node),
		ifaceToNodeID:       make(map[string]string),
		ifaceToLinkType:     make(map[string]LinkType),
		ifaceToLinkProtocol: make(map[string]LinkProtocol),
	}
	ni := func(macs ...string) *data.ResponseData {
		n := &data.Nodeinfo{NodeID: "aabbccddeeff"}
		n.Network.Mac = "aa:bb:cc:dd:ee:ff"
		n.Network.Mesh = map[string]*data.NetworkInterface{"bat0": {}}
		n.Network.Mesh["bat0"].Interfaces.Other = macs
		return &data.ResponseData{Nodeinfo: n}
	}
	nodes.Update("aabbccddeeff", ni("02:00:00:00:00:01", "02:00:00:00:00:02"))
	nodes.Update("aabbccddeeff", ni("02:00:00:00:00:03"))
	assert.Len(nodes.ifaceToNodeID, 4, "ohne Neuaufbau bleiben alte MACs")

	nodes.expire() // erster Lauf baut neu auf
	assert.Len(nodes.ifaceToNodeID, 2)
	assert.Equal("aabbccddeeff", nodes.ifaceToNodeID["02:00:00:00:00:03"])
	_, alt := nodes.ifaceToNodeID["02:00:00:00:00:01"]
	assert.False(alt)

	nodes.Update("aabbccddeeff", ni("02:00:00:00:00:04"))
	nodes.expire() // innerhalb der Stunde kein Neuaufbau
	assert.Len(nodes.ifaceToNodeID, 3)
}
