package data

import "encoding/json"

// Neanderfunk-Erweiterung: statistics.neanderfunk.interventions, die Eingriffe
// der Checks aus neanderfunk-hotfix, -linkcheck und -wifi-blackout
// (neanderfunk-respondd ab Version 4, Feed v2026.1.x).

// maxEingriffe: mehr kann ein echter Knoten nicht melden (reboots hoechstens
// 999, wifi_restarts seit dem Boot), groessere Werte fallen weg.
const maxEingriffe = 100000

// checkNamen: nur diese Checks kommen in die Zeitreihen. respondd ist nicht
// authentifiziert und Grafana oeffentlich, deshalb eine feste Liste und kein
// Muster. Neue Checks meldet das Paket-Repo, dann hier ergaenzen.
var checkNamen = map[string]bool{
	// neanderfunk-hotfix
	"ath_malloc": true, "ksoftirqd_malloc": true, "hostapd_pids": true,
	"dfs_failcheck": true, "tunneldigger": true, "load": true, "respondd": true,
	"dropbear": true, "watchdog": true, "br_client_ipv6": true,
	"wifi_firmware": true, "eth_tx_stall": true, "logremote": true,
	"ath10k_rxhang": true, "tmp_full": true, "psgmii": true, "mt76_restart": true,
	// neanderfunk-linkcheck
	"batadv_neighbours": true, "bsses": true, "batinterfaces": true,
	"batman_originators": true, "bridges": true, "bridge_ports": true,
	"mesh_neighbours": true, "mesh_unicast": true, "mesh_peer_unicast": true,
	"no_gateway": true, "ipv6_anycast": true, "public_prefix": true,
	"mesh_vpn": true, "mesh_batman": true,
	// weitere; other = Meldung ohne gueltigen Namen
	"wifi_blackout": true, "weeklyreboot": true, "other": true,
}

// NeanderfunkInterventions: Eingriffe je Check, Knoten melden nur Werte ab 1. WifiRestarts
// zaehlt seit dem Boot, Reboots seit dem letzten Firmware-Update. Der Block
// ist ab neanderfunk-respondd 4 immer da, {} heisst kein Eingriff; fehlt er,
// kann die Firmware es nicht.
//
// "last" (die letzten Eingriffe mit Stufe und Uptime) wird bewusst nicht
// gelesen, die Liste ist fuer die direkte Abfrage am Knoten.
type NeanderfunkInterventions struct {
	WifiRestarts map[string]float64 `json:"wifi_restarts,omitempty"`
	Reboots      map[string]float64 `json:"reboots,omitempty"`
	// Ungueltig: Block oder Zaehler hatten den falschen Typ. Bereinigen
	// entfernt den Block dann, sonst saehe er aus wie "kein Eingriff".
	Ungueltig bool `json:"-"`
}

// UnmarshalJSON liest tolerant: unbekannte Checks und unbrauchbare Werte
// fallen einzeln weg, die uebrige Statistik bleibt in jedem Fall erhalten.
func (i *NeanderfunkInterventions) UnmarshalJSON(b []byte) error {
	*i = NeanderfunkInterventions{}
	var roh map[string]json.RawMessage
	if json.Unmarshal(b, &roh) != nil {
		i.Ungueltig = true
		return nil
	}
	lies := func(name string) map[string]float64 {
		teil, da := roh[name]
		if !da {
			return nil
		}
		var werte map[string]json.RawMessage
		if json.Unmarshal(teil, &werte) != nil {
			i.Ungueltig = true
			return nil
		}
		m := map[string]float64{}
		for check, w := range werte {
			var n *float64 // Zeiger: null ist keine 0
			if checkNamen[check] && json.Unmarshal(w, &n) == nil && n != nil && *n >= 0 && *n <= maxEingriffe {
				m[check] = *n
			}
		}
		return m
	}
	i.WifiRestarts = lies("wifi_restarts")
	i.Reboots = lies("reboots")
	return nil
}

// NullenNach ergaenzt Checks, die alt noch kannte und die jetzt fehlen, mit 0.
// Ein Knoten laesst einen zurueckgesetzten Zaehler weg. Ohne die 0 saehe ein
// Zaehler, der danach wieder denselben Wert erreicht, in den Zeitreihen
// unveraendert aus, und der Eingriff ginge verloren.
func (i *NeanderfunkInterventions) NullenNach(alt *NeanderfunkInterventions) {
	if i == nil || alt == nil || i.Ungueltig || alt.Ungueltig {
		return
	}
	nullen := func(neu, alt map[string]float64) map[string]float64 {
		for check := range alt {
			if _, da := neu[check]; !da {
				if neu == nil {
					neu = map[string]float64{}
				}
				neu[check] = 0
			}
		}
		return neu
	}
	i.WifiRestarts = nullen(i.WifiRestarts, alt.WifiRestarts)
	i.Reboots = nullen(i.Reboots, alt.Reboots)
}
