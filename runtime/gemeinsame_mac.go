package runtime

// Lokaler Zusatz (Neanderfunk): mehrere Knoten mit derselben MAC.
//
// Die Domaininstanzen der Supernodes melden seit 04.11.2026 alle dieselbe
// Mesh-MAC 02:ca:ff:ee:<NN>:00, auf jedem Supernode gleich. Im Netz ist je
// Domain nur die aktive Instanz, die frueheren stehen offline im Zustand,
// bis prune_after sie entfernt. Die Gluon-Knoten nennen als Gateway und als
// Nachbarn nur diese gemeinsame MAC.
//
// Die Zuordnung MAC -> node_id wird beim Start (load) und fuer jede Ausgabe
// (filter.Set, AddNode) neu aufgebaut, in der Reihenfolge einer Go-Map, also
// zufaellig. Bei einer gemeinsamen MAC gewann so eine zufaellige Instanz: am
// 01.12.2026 zeigten 251 Knoten in 8 Domains als Gateway eine Instanz, die
// seit Tagen offline war, und dorthin auch ihre Verbindung (rot).
//
// Beim Neuaufbau behaelt deshalb der aktuellere Knoten die MAC: online vor
// offline, dann der zuletzt gesehene, bei Gleichstand die groessere node_id
// (nur damit das Ergebnis nicht von der Reihenfolge abhaengt). Eine frische
// Antwort (Update) setzt die MAC weiterhin immer: wer gerade antwortet, ist
// der aktuellste.

// macBehalten meldet, ob addr beim Neuaufbau bei ihrem bisherigen Knoten
// bleibt, statt an nodeID zu gehen.
func (nodes *Nodes) macBehalten(addr, nodeID string) bool {
	bisher := nodes.ifaceToNodeID[addr]
	if bisher == "" || bisher == nodeID {
		return false
	}
	a, b := nodes.List[bisher], nodes.List[nodeID]
	if a == nil || b == nil {
		return false
	}
	return aktueller(a, b, bisher, nodeID)
}

// aktueller meldet, ob Knoten a (node_id aID) aktueller ist als b (bID).
func aktueller(a, b *Node, aID, bID string) bool {
	if a.Online != b.Online {
		return a.Online
	}
	if a.Lastseen.After(b.Lastseen) {
		return true
	}
	if b.Lastseen.After(a.Lastseen) {
		return false
	}
	return aID > bID
}
