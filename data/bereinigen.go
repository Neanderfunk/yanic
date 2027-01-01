package data

import (
	"math"
	"regexp"
	"unicode/utf8"
)

// Lokaler Zusatz (Neanderfunk): Grenzen fuer respondd-Antworten.
//
// respondd ist nicht authentifiziert, jeder im Mesh kann beliebige Antworten
// schicken. Ohne Grenzen landete ein Hostname von mehreren MB in
// meshviewer.json bei jedem Besucher, nil-Eintraege liessen yanic abstuerzen,
// beliebig viele Interfaces fuellten den Speicher (Pruefung 20.12.2026).
//
// Die Grenzen liegen weit ueber dem, was echte Knoten melden (gemessen am
// 20.12.2026 ueber alle Instanzen auf map6: Hostname hoechstens 57 Zeichen,
// Kontakt 68, Modell 63, 5 Adressen, 62 Clients). Gekuerzt wird, nicht
// verworfen: ein Knoten mit zu langem Namen bleibt auf der Karte.
const (
	maxKurz    = 64   // Codes, Zweige, MACs, Adressen
	maxMittel  = 128  // Hostname, Modell, Firmware
	maxLang    = 256  // Kontakt
	maxListe   = 32   // Adressen, Interfaces je Typ
	maxBruecke = 16   // Mesh-Bruecken (bat0, ...)
	maxEintrag = 64   // Eintraege in Maps (Ports, Radios, Sensoren, ...)
	maxFunk    = 8    // statistics.wireless
	maxNachbar = 4096 // Nachbarn je Interface (Supernodes haben Hunderte)
	maxClients = 10000
)

var schluesselOK = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

// kuerze schneidet s auf hoechstens n Byte, ohne ein UTF-8-Zeichen zu teilen.
func kuerze(s *string, n int) {
	if len(*s) <= n {
		return
	}
	t := (*s)[:n]
	for len(t) > 0 && !utf8.ValidString(t) {
		t = t[:len(t)-1]
	}
	*s = t
}

func kuerzeListe(l []string, n, laenge int) []string {
	if len(l) > n {
		l = l[:n]
	}
	for i := range l {
		kuerze(&l[i], laenge)
	}
	return l
}

func deckel(v *uint32) {
	if *v > maxClients {
		*v = maxClients
	}
}

func endlich(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// Bereinigen kuerzt Texte, deckelt Listen und Maps und entfernt
// nil-Eintraege, an denen yanic sonst abstuerzt.
func (r *ResponseData) Bereinigen() {
	if r == nil {
		return
	}
	if n := r.Nodeinfo; n != nil {
		n.bereinigen()
	}
	if s := r.Statistics; s != nil {
		s.bereinigen()
	}
	if nb := r.Neighbours; nb != nil {
		nb.bereinigen()
	}
}

func (n *Nodeinfo) bereinigen() {
	kuerze(&n.Hostname, maxMittel)
	if n.Owner != nil {
		kuerze(&n.Owner.Contact, maxLang)
	}
	kuerze(&n.System.SiteCode, maxKurz)
	kuerze(&n.System.DomainCode, maxKurz)
	kuerze(&n.System.PrimaryDomainCode, maxKurz)
	kuerze(&n.Hardware.Model, maxMittel)
	if l := n.Location; l != nil {
		if !endlich(l.Latitude) || !endlich(l.Longitude) || !endlich(l.Altitude) ||
			math.Abs(l.Latitude) > 90 || math.Abs(l.Longitude) > 180 {
			n.Location = nil
		}
	}
	sw := &n.Software
	if a := sw.Autoupdater; a != nil {
		kuerze(&a.Branch, maxKurz)
	}
	if f := sw.Firmware; f != nil {
		kuerze(&f.Base, maxMittel)
		kuerze(&f.Release, maxMittel)
		kuerze(&f.Target, maxKurz)
		kuerze(&f.Subtarget, maxKurz)
		kuerze(&f.ImageName, maxMittel)
	}
	if np := sw.Nodeplacer; np != nil {
		kuerze(&np.Target, maxKurz)
	}
	net := &n.Network
	kuerze(&net.Mac, maxKurz)
	net.Addresses = kuerzeListe(net.Addresses, maxListe, maxKurz)
	net.MeshInterfaces = kuerzeListe(net.MeshInterfaces, maxListe, maxKurz)
	for name, m := range net.Mesh {
		if m == nil || len(net.Mesh) > maxBruecke {
			delete(net.Mesh, name)
			continue
		}
		m.Interfaces.Wireless = kuerzeListe(m.Interfaces.Wireless, maxListe, maxKurz)
		m.Interfaces.Other = kuerzeListe(m.Interfaces.Other, maxListe, maxKurz)
		m.Interfaces.Tunnel = kuerzeListe(m.Interfaces.Tunnel, maxListe, maxKurz)
	}
}

func (s *Statistics) bereinigen() {
	c := &s.Clients
	for _, v := range []*uint32{&c.Wifi, &c.Wifi24, &c.Wifi5, &c.OWE, &c.OWE24, &c.OWE5, &c.Total} {
		deckel(v)
	}
	w := s.Wireless[:0]
	for _, a := range s.Wireless {
		if a != nil && len(w) < maxFunk {
			w = append(w, a)
		}
	}
	s.Wireless = w
	for k, p := range s.Switch {
		if p == nil || len(s.Switch) > maxEintrag {
			delete(s.Switch, k)
		}
	}
	if nf := s.Neanderfunk; nf != nil {
		nf.bereinigen()
	}
}

func (nf *NeanderfunkStatistics) bereinigen() {
	if iv := nf.Interventions; iv != nil && iv.Ungueltig {
		nf.Interventions = nil
	}
	for k := range nf.Ethernet {
		if len(nf.Ethernet) > maxEintrag {
			delete(nf.Ethernet, k)
		}
	}
	for k := range nf.Wireless {
		if len(nf.Wireless) > maxEintrag {
			delete(nf.Wireless, k)
		}
	}
	for k := range nf.Temperature {
		if len(nf.Temperature) > maxEintrag {
			delete(nf.Temperature, k)
		}
	}
	if fg := nf.ForeignGateways; fg != nil {
		for k, v := range *fg {
			if !endlich(v) || len(*fg) > maxEintrag || len(k) > maxKurz {
				delete(*fg, k)
			}
		}
	}
	// ddhcpd: Gruppen und Schluessel werden zu Feldnamen in den Zeitreihen;
	// nur kurze Namen aus [a-z0-9_], sonst Muellreihen oder Zeilenumbrueche
	// im Line-Protokoll.
	if d := nf.DDHCPD; d != nil {
		for g, werte := range d.Gruppen {
			if !schluesselOK.MatchString(g) || len(d.Gruppen) > maxEintrag {
				delete(d.Gruppen, g)
				continue
			}
			for k := range werte {
				if !schluesselOK.MatchString(k) || len(werte) > maxEintrag {
					delete(werte, k)
				}
			}
		}
	}
}

func (nb *Neighbours) bereinigen() {
	for k, b := range nb.Batadv {
		if len(nb.Batadv) > maxEintrag {
			delete(nb.Batadv, k)
			continue
		}
		for m := range b.Neighbours {
			if len(b.Neighbours) > maxNachbar {
				delete(b.Neighbours, m)
			}
		}
	}
	for k, b := range nb.Babel {
		if len(nb.Babel) > maxEintrag {
			delete(nb.Babel, k)
			continue
		}
		for m := range b.Neighbours {
			if len(b.Neighbours) > maxNachbar {
				delete(b.Neighbours, m)
			}
		}
	}
	for k, l := range nb.LLDP {
		if len(nb.LLDP) > maxEintrag {
			delete(nb.LLDP, k)
			continue
		}
		nb.LLDP[k] = kuerzeListe(l, maxEintrag, maxKurz)
	}
	for k := range nb.Wifi {
		if len(nb.Wifi) > maxEintrag {
			delete(nb.Wifi, k)
		}
	}
}
