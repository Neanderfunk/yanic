package data

import "encoding/json"

// NeanderfunkNodeplacer ist nodeinfo.software.nodeplacer aus dem Gluon-Paket
// neanderfunk-nodeplacer (Feed Neanderfunk/packages): Umzug einzelner Knoten
// per signiertem Manifest, fuer 25_hvb vom Ortungsdienst des Kartenservers.
// Target, Attempts und LastManifestDate stehen nur da, wenn der Knoten schon
// ein Manifest gelesen hat (Zustand in /tmp, weg nach Neustart).
//
// Tolerant gelesen wie domainhelper: ein Feld mit falschem Typ faellt einzeln
// weg, statt die ganze nodeinfo scheitern zu lassen.
type NeanderfunkNodeplacer struct {
	Enabled          *bool    `json:"enabled,omitempty"`
	Target           string   `json:"target,omitempty"`
	Attempts         *float64 `json:"attempts,omitempty"`
	LastManifestDate *float64 `json:"last_manifest_date,omitempty"`
}

// UnmarshalJSON liest tolerant, siehe NeanderfunkNodeplacer
func (n *NeanderfunkNodeplacer) UnmarshalJSON(b []byte) error {
	var roh map[string]json.RawMessage
	if json.Unmarshal(b, &roh) != nil {
		return nil
	}
	var e bool
	if w, ok := roh["enabled"]; ok && json.Unmarshal(w, &e) == nil {
		n.Enabled = &e
	}
	var t string
	if w, ok := roh["target"]; ok && json.Unmarshal(w, &t) == nil {
		n.Target = t
	}
	var a float64
	if w, ok := roh["attempts"]; ok && json.Unmarshal(w, &a) == nil {
		n.Attempts = &a
	}
	var d float64
	if w, ok := roh["last_manifest_date"]; ok && json.Unmarshal(w, &d) == nil {
		n.LastManifestDate = &d
	}
	return nil
}
