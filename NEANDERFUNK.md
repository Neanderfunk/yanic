# Zweig `neanderfunk`

Dieser Fork von [FreifunkBremen/yanic](https://codeberg.org/FreifunkBremen/yanic)
sammelt die respondd-Daten für die Karte `neander.map.freifunk.space` von
Freifunk Neanderland. Der Zweig `main` folgt unverändert dem Original, unsere
Änderungen liegen im Zweig `neanderfunk`, je Funktion ein Commit, ursprünglich auf dem
Upstream-Stand `v1.9.0` (`91a8825`), seitdem per Merge nachgezogen (zuletzt
`89bd94c`, 04.05.2026). Jeder Commit besteht die Tests für sich,
sie lassen sich also einzeln übernehmen oder bei einem Upstream-Update einzeln
nachziehen.

| Commit | Was |
| --- | --- |
| Zusätzliche Zieladressen (seeds) | fragt Adressen aus einer Datei per Unicast, für Netze ohne Rundruf |
| statistics.neanderfunk | Werte des Gluon-Pakets neanderfunk-respondd in die Zeitreihen |
| Clients der Accesspoints beim Router abziehen | Clients hinter einem AP zählen einmal, nicht beim AP und beim Router |
| Links der Accesspoints von beiden Seiten | Linie zwischen AP und Router mit voller Qualität, als Kabel |
| Links zwischen zwei Accesspoints als Funk | AP-AP (UniFi-Mesh) bleibt Funk, nur AP-Router wird Kabel |
| Aliase wie bei hopglass-server | `nodes.aliases_path`: Ort, Name usw. je node_id überschreiben, `"location": null` nimmt von der Landkarte; rücknehmbar |
| Offline-Knoten entfernen | `nodes.remove_dir`: Löschaufträge aus dem Service-Menü, nur für Knoten, die offline sind |
| Frequenz der WLAN-Links | `neighbours.wifi[<mac>].frequency` (Gluon-Patch respondd-wifi-frequency, wie 4830.org) als `source_frequency`/`target_frequency` je Link in meshviewer.json; optional, ohne Angabe fehlt das Feld. `wifi` wird tolerant gelesen: was kein Objekt ist (aeltere Gluon-Versionen schicken Arrays), zaehlt als keine Angabe, statt die Antwort zu verwerfen |
| CPU-steal | `statistics.stat.cpu.steal` (Supernodes, mesh-announce) als `stat.cpu.steal`; fehlt es, wie bei Gluon, wird nichts geschrieben |
| domainhelper | `statistics.neanderfunk.domainhelper` (neanderfunk-domainhelper 0.12) als eigene Messungen `nf_domainhelper_last_switch` (Feld `time`, Tags `from`/`to`/`how`), `_bridge`, `_follow`, `_island`; nur geschrieben, solange der Knoten den Teil meldet. Tolerant gelesen: ein Teil mit falschem Typ faellt einzeln weg. Ab domainhelper 0.17 (Feed 2e79096) zusaetzlich Tag `via` am Wechsel und `own_vpn`/`peer_uplink` ("true"/"false") an der Bruecke |
| foreign_gateways | `statistics.neanderfunk.foreign_gateways` der Supernode-Instanzen (sn-ansible 31f285d: Gateways fremder Domains in `batctl gwl`, Schluessel Domainnummer) als `nf_foreign_gateways` (Tag `peer_domain`) und `nf_foreign_gateways_sum`; `{}` ergibt Summe 0, fehlt das Feld, wird nichts geschrieben (Abfrage gescheitert, nicht 0) |
| interventions | `statistics.neanderfunk.interventions` (neanderfunk-respondd 4, Feed 9c8dc47): Eingriffe der Checks aus hotfix, linkcheck und wifi-blackout. Je Check als `nf_interventions` (Felder `wifi_restarts` seit dem Boot, `reboots` seit dem Firmware-Update, Tag `check`), die Summe je Knoten als `nf.interventions.*` in der Messung `node`, dort auch 0. Laesst ein Knoten einen Zaehler nach dem Ruecksetzen weg, fuehrt yanic ihn als 0 weiter. Nur Check-Namen aus der festen Liste in `data/interventions.go`, alles andere faellt weg, weil respondd nicht authentifiziert und Grafana oeffentlich ist. `last` wird nicht gelesen |
| nodeplacer | `nodeinfo.software.nodeplacer` (neanderfunk-nodeplacer: enabled, target, attempts, last_manifest_date) als Messung `nf_nodeplacer`, Tag `target`. Zeigt, ob ein Knoten in 25_hvb das Manifest gelesen hat und ob er im Wechsel feststeckt. Tolerant gelesen, nur gesetzte Felder |
| Absturzschutz | Eine einzelne respondd-Antwort aus dem Mesh konnte yanic beenden (Pruefung 20.12.2026). Jetzt: entpackt hoechstens 1 MiB (`MaxEntpackt`), das rekursive `gjson.Valid` laeuft nur noch mit custom_fields (sonst Stack-Ueberlauf bei tiefer Schachtelung), die Influx-Ausgabe verwirft Punkte statt `log.Panicf`, laesst NaN/Inf-Felder weg und kuerzt Tag-Werte auf 256 Byte. Ungueltiges JSON wird nur noch mit Groesse geloggt, nicht mit Inhalt |
| Grenzen | `data/bereinigen.go`: Texte gekuerzt (Hostname/Modell/Firmware 128 Byte, Kontakt 256, Codes 64), Listen und Maps gedeckelt (Adressen/Interfaces 32, Eintraege 64, Nachbarn 4096), Clients hoechstens 10000, ungueltige Orte verworfen, nil-Eintraege in `network.mesh` und `statistics.wireless` entfernt (Panic), ddhcpd-Schluessel nur `[a-z0-9_]`. node_id nur 12 Hexziffern klein. Zuordnung MAC -> Knoten stuendlich neu aus den bekannten Knoten (wuchs sonst bis zum Neustart). Grenzen weit ueber den echten Werten (gemessen 20.12.2026) |
| Sperren (Upstream 4bbe985, 421dfd0) | Antworten und Ausgaben liefen ohne gemeinsame Sperre nebeneinander; eine Ausgabe konnte einen Knoten ohne seinen Alias zeigen. `Update` haelt die Sperre jetzt durchgehend, Filter und Datenbank arbeiten auf Kopien. Einzeln uebernommen, weil der Upstream-Stand danach Go 1.26 braucht |
| Batch erneut senden | Reisst die Verbindung zur Zeitreihen-Datenbank beim Schreiben ab, geht der Batch einmal erneut raus. VictoriaMetrics schliesst unbenutzte Verbindungen nach einer Minute, genau im Takt von yanic; so fehlten etwa drei Batches am Tag |
| Uhr der Knoten | `statistics.time` (Unix-Zeit des Knotens, Gluon) als `time.offset` in der Messung `node`: Knotenuhr minus Empfangszeit in Sekunden, positiv = Knoten geht vor. Bis zu 10 s Verzoegerung der Antwort sind normal. Tolerant gelesen: keine Zahl, kein Wert |
| Filter site_or_domain | Liste von Codes: durch kommt, wessen site_code darin steht, oder wer einen site_code hat und dessen domain_code darin steht. Alte Single-Domain-Knoten (`nef-10_wlf`) und Multi-Domain-Knoten (`ffnef` + `10_wlf`) landen so in derselben Ortsausgabe, Supernodes (nur domain_code) nicht. Veraendert den Knoten nicht, anders als domain_as_site |
| Gemeinsame MAC | Melden mehrere Knoten dieselbe MAC (Domaininstanzen der Supernodes, seit 04.11.2026 `02:ca:ff:ee:<NN>:00` auf allen), behaelt sie beim Neuaufbau der Zuordnung (Start, jede Ausgabe) der aktuellere Knoten: online vor offline, dann zuletzt gesehen. Vorher gewann in Go-Map-Reihenfolge eine zufaellige Instanz, Gateway und Verbindung zeigten auf Instanzen, die seit Tagen offline waren. Eine frische Antwort setzt die MAC weiter sofort |

Die drei Commits zu den Accesspoints gehören zu
[Neanderfunk/unifi_respondd](https://github.com/Neanderfunk/unifi_respondd):
Accesspoints, die ein Stellvertreter meldet, hängen als LAN-Geräte hinter
einem Freifunk-Router. Erkannt werden sie an `software.firmware.base`:

```toml
[nodes]
# Vorgabe, wenn nicht gesetzt: ["UniFi"]; [] schaltet beides ab
accesspoint_firmware = ["UniFi"]
```

Alle neuen Konfigurationsschlüssel sind optional. Ohne Accesspoints im Netz
verhält sich der Zweig wie das Original.

Lizenz wie das Original: AGPL-3.0.

Aktualisieren auf einen neuen Upstream-Stand, per Merge, nicht per Rebase:
auf die Commits dieses Zweigs verweisen veröffentlichte Links (etwa aus
Forenbeiträgen), ein Rebase würde ihre IDs ändern und einen Force-Push
brauchen. Seit 28.09.2026 (Upstream `89bd94c`) wird zusammengeführt.

```bash
git fetch upstream
git merge upstream/main
go test ./...
```

Beim naechsten Merge (Upstream ab `4bbe985`) achten auf:

- `Nodes.Update` in `runtime/nodes.go`: genau eine Sperre, `defer nodes.Unlock()`
  am Anfang. Ein zweites `nodes.Lock()` um Aliase und Accesspoints blockiert
  yanic bei der ersten Antwort, auch wenn git keinen Konflikt meldet.
- Upstream heisst als Modul jetzt `codeberg.org/FreifunkBremen/yanic`; die
  Importe in unseren eigenen Dateien muessen mit.
- Upstream braucht Go 1.26 und protokolliert mit `slog` statt `bdlm/log`.

Welche Commits unsere sind, zeigt dann
`git log --no-merges --first-parent v1.9.0..neanderfunk`.
