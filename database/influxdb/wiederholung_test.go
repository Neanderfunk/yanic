package influxdb

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	client "github.com/influxdata/influxdb1-client/v2"
	"github.com/stretchr/testify/assert"
)

// Neanderfunk: ein Batch, dessen Verbindung abreisst, geht einmal erneut raus
func batchAn(t *testing.T, h http.HandlerFunc) error {
	srv := httptest.NewServer(h)
	defer srv.Close()
	c, err := client.NewHTTPClient(client.HTTPConfig{Addr: srv.URL, Timeout: 300 * time.Millisecond})
	assert.NoError(t, err)
	bp, err := client.NewBatchPoints(client.BatchPointsConfig{Database: "x", Precision: "m"})
	assert.NoError(t, err)
	p, err := client.NewPoint("node", nil, map[string]interface{}{"load": 1.0}, time.Now())
	assert.NoError(t, err)
	bp.AddPoint(p)
	return (&Connection{client: c}).schreiben(bp)
}

func abreissen(w http.ResponseWriter) {
	c, _, _ := w.(http.Hijacker).Hijack()
	c.Close()
}

func TestBatchNachAbrissErneut(t *testing.T) {
	var n atomic.Int32
	err := batchAn(t, func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			abreissen(w)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	assert.NoError(t, err)
	assert.EqualValues(t, 2, n.Load())
}

func TestBatchNurEinmalErneut(t *testing.T) {
	var n atomic.Int32
	assert.Error(t, batchAn(t, func(w http.ResponseWriter, r *http.Request) { n.Add(1); abreissen(w) }))
	assert.EqualValues(t, 2, n.Load())
}

// Lehnt die Datenbank ab oder ist sie zu langsam, hilft keine Wiederholung
func TestBatchOhneWiederholung(t *testing.T) {
	var n atomic.Int32
	assert.Error(t, batchAn(t, func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	assert.EqualValues(t, 1, n.Load())
	n.Store(0)
	assert.Error(t, batchAn(t, func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		time.Sleep(600 * time.Millisecond)
	}))
	assert.EqualValues(t, 1, n.Load())
}
