package runtime

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/FreifunkBremen/yanic/data"
	"github.com/FreifunkBremen/yanic/lib/jsontime"
)

// Drei Domaininstanzen mit derselben Mesh-MAC wie bei den Supernodes:
// zwei fruehere (offline, vor 9 und vor 2 Tagen gesehen), eine aktive.
const gemeinsameMAC = "02:ca:ff:ee:05:00"

func instanz(id, mac string, online bool, vor time.Duration) *Node {
	mesh := &data.NetworkInterface{}
	mesh.Interfaces.Tunnel = []string{gemeinsameMAC}
	return &Node{
		Online:   online,
		Lastseen: jsontime.Now().Add(-vor),
		Nodeinfo: &data.Nodeinfo{
			NodeID: id,
			Network: data.Network{
				Mac:  mac,
				Mesh: map[string]*data.NetworkInterface{"bat05": mesh},
			},
		},
	}
}

func instanzen() []*Node {
	return []*Node{
		instanz("f2beef000507", "f2:be:ef:00:05:07", false, 9*24*time.Hour),
		instanz("f2beef000501", "f2:be:ef:00:05:01", false, 2*24*time.Hour),
		instanz("f2beef000503", "f2:be:ef:00:05:03", true, time.Minute),
	}
}

func TestGemeinsameMACJedeReihenfolge(t *testing.T) {
	assert := assert.New(t)
	reihenfolgen := [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	for _, r := range reihenfolgen {
		alle := instanzen()
		nodes := NewNodes(&NodesConfig{})
		for _, i := range r {
			nodes.AddNode(alle[i])
		}
		assert.Equal("f2beef000503", nodes.GetNodeIDbyAddress(gemeinsameMAC), "Reihenfolge %v", r)
		// die eigene MAC bleibt bei jedem Knoten
		assert.Equal("f2beef000507", nodes.GetNodeIDbyAddress("f2:be:ef:00:05:07"))
		assert.Equal("f2beef000501", nodes.GetNodeIDbyAddress("f2:be:ef:00:05:01"))
	}
}

func TestGemeinsameMACOhneAktive(t *testing.T) {
	// alle offline: der zuletzt gesehene gewinnt
	assert := assert.New(t)
	alle := instanzen()[:2]
	for _, r := range [][]int{{0, 1}, {1, 0}} {
		nodes := NewNodes(&NodesConfig{})
		for _, i := range r {
			nodes.AddNode(alle[i])
		}
		assert.Equal("f2beef000501", nodes.GetNodeIDbyAddress(gemeinsameMAC), "Reihenfolge %v", r)
	}
}

func TestGemeinsameMACGleichstand(t *testing.T) {
	// gleich aktuell: Ergebnis haengt nicht von der Reihenfolge ab
	assert := assert.New(t)
	jetzt := jsontime.Now()
	for _, r := range [][]int{{0, 1}, {1, 0}} {
		alle := instanzen()[:2]
		alle[0].Lastseen, alle[1].Lastseen = jetzt, jetzt
		nodes := NewNodes(&NodesConfig{})
		for _, i := range r {
			nodes.AddNode(alle[i])
		}
		assert.Equal("f2beef000507", nodes.GetNodeIDbyAddress(gemeinsameMAC), "Reihenfolge %v", r)
	}
}

func TestGemeinsameMACAntwortGewinnt(t *testing.T) {
	// Eine frische Antwort setzt die MAC immer, auch gegen einen Knoten,
	// der bisher aktueller war: so wandert sie beim Rollenwechsel sofort.
	assert := assert.New(t)
	nodes := NewNodes(&NodesConfig{})
	for _, n := range instanzen() {
		nodes.AddNode(n)
	}
	nodes.Update("f2beef000507", &data.ResponseData{Nodeinfo: instanzen()[0].Nodeinfo})
	assert.Equal("f2beef000507", nodes.GetNodeIDbyAddress(gemeinsameMAC))
}

func TestGemeinsameMACNachLaden(t *testing.T) {
	// load() baut die Zuordnung aus dem Zustand neu auf, ebenfalls in der
	// Reihenfolge einer Go-Map
	assert := assert.New(t)
	pfad := filepath.Join(t.TempDir(), "state.json")
	for i := 0; i < 20; i++ {
		vorher := NewNodes(&NodesConfig{StatePath: pfad})
		for _, n := range instanzen() {
			vorher.AddNode(n)
		}
		vorher.save()
		nachher := NewNodes(&NodesConfig{StatePath: pfad})
		assert.Equal("f2beef000503", nachher.GetNodeIDbyAddress(gemeinsameMAC))
		assert.NoError(os.Remove(pfad))
	}
}
