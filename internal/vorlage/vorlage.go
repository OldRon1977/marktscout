// Package vorlage liest und schreibt Suchaufträge als ausfüllbare Textvorlage.
//
// Die Vorlage kann von Hand, von einem Chat-Sprachmodell (über die Anleitung) oder vom
// eingebauten Sprachmodell ausgefüllt werden. Lies prüft jede Zeile und meldet Fehler
// mit Zeilennummer. Orte werden hier nur gelesen; Koordinaten der Heimat und
// Ort-Kennungen von kleinanzeigen.de ermittelt der Aufrufer.
package vorlage

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/OldRon1977/marktscout/internal/auftrag"
	"github.com/OldRon1977/marktscout/internal/preis"
	"github.com/OldRon1977/marktscout/internal/textpruefung"
)

// Kopf ist die erste Zeile jeder Vorlage.
const Kopf = "# Marktscout-Suchvorlage, Version 1"

// Leer liefert die leere Vorlage mit Erklärungen.
func Leer() string {
	return Kopf + `
# Zeilen mit # sind Erklärungen. Leere Felder schränken nicht ein.
# Listen: durch Komma getrennt oder als Zeilen mit „- “ unter dem Feld.

art: auto                      # auto | allgemein
name:                          # Name des Suchauftrags
beschreibung:                  # Suchbeschreibung in eigenen Worten (für die KI-Bewertung); weitere Zeilen eingerückt
suchbegriffe:                  # Komma-Liste; bei auto als „Marke Modell“ (ford focus, toyota avensis); leer = alle Marken
heimat:                        # Land und Postleitzahl, z. B. NL 6049 oder DE 41372
max_entfernung_km:             # Luftlinie ab Heimat, z. B. 100; Anzeigen weiter weg werden ausgeblendet
autoscout24: ja                # ja | nein; sucht um die Heimat im Umkreis max_entfernung_km (Deutschland und Niederlande)
orte_de:                       # kleinanzeigen.de: Postleitzahl und Umkreis km, z. B. 41372 80
orte_nl:                       # marktplaats.nl: vierstellige Postleitzahl und Umkreis km, z. B. 6049 100
preis_max:                     # Euro
preis_min:                     # Euro
preis_toleranz:                # z. B. 10 % oder 300 €

## Nur bei art: auto
kraftstoff:                    # benzin, diesel, hybrid, elektro, lpg, cng, sonstige
getriebe:                      # schaltung | automatik | egal
erstzulassung:                 # von-bis, z. B. 2010-2016
km_max:                        # höchster Kilometerstand
aufbau:                        # kombi, suv, fliessheck, kleinwagen, limousine, van, cabrio, coupe, sonstige
motor_bevorzugt:               # je Zeile eine Regel: alle Bausteine müssen passen, „/“ trennt Alternativen
#  - Ford Focus 1.6 Ti-VCT 105ps/125ps      („1.6“ = Hubraum, „125ps“ = Leistung)
#  - Toyota 1.6/1.8 Valvematic/VVT-i 2009-2018   („2009-2018“ = Baujahre)
nur_bevorzugte_motoren: nein   # ja = Anzeigen ohne passende Regel ausblenden
motor_ausschliessen:           # Wörter, z. B. EcoBoost, PureTech, THP, PowerShift, DSG
pluspunkte:                    # Wörter, die positiv markiert werden, deutsch und niederländisch

## Allgemein
pflichtwoerter:                # müssen in Titel oder Text stehen
ausschlusswoerter:             # blenden Anzeigen mit dem Wort im Titel aus
intervall_min: 0               # 0 = keine Zeitsteuerung, sonst mindestens 10
seiten_je_ort: 4               # Ergebnisseiten je Ort, Suchbegriff und Seite
ki_bewertung: nein             # ja = neue Anzeigen nach jedem Lauf vom Sprachmodell bewerten lassen
`
}

// Anleitung liefert den Text für ein Chat-Sprachmodell: Auftrag und leere Vorlage.
// Die eigene Suchbeschreibung wird darunter eingefügt.
func Anleitung() string {
	return `Fülle die folgende Marktscout-Suchvorlage anhand meiner Suchbeschreibung (unten) aus.

Regeln:
- Antworte ausschließlich mit der ausgefüllten Vorlage in einem einzigen Codeblock.
- Verwende nur die Felder der Vorlage und nur die dort genannten Werte; erfinde keine Felder.
- Erklärungen hinter # dürfen entfallen.
- Übernimm meine Suchbeschreibung sinngemäß in das Feld „beschreibung“.
- suchbegriffe: bei Autos „Marke Modell“ in Kleinbuchstaben, ein Eintrag je Modell, z. B. „ford focus, toyota avensis“.
- motor_bevorzugt: je bevorzugtem Motor eine Regel mit Marke, Hubraum und Motorkennung, z. B. „Ford 1.6 Ti-VCT“, „Mazda 2.0 Skyactiv“.
- motor_ausschliessen: Motor- und Getriebebezeichnungen, die gemieden werden sollen (z. B. EcoBoost, PureTech, THP, PowerShift).
- pluspunkte: Formulierungen in Anzeigen, die für gute Wartung sprechen, deutsch und niederländisch (z. B. Zahnriemen neu, distributieriem vervangen, Scheckheft, onderhoudshistorie, NAP).
- orte_nl nur mit niederländischen Postleitzahlen, orte_de nur mit deutschen.

Vorlage:

` + "```\n" + Leer() + "```\n\nMeine Suchbeschreibung:\n\n"
}

// Fehler in einer Zeile der Vorlage.
type Fehler struct {
	Zeile int    `json:"zeile"`
	Text  string `json:"text"`
}

func (f Fehler) Error() string { return fmt.Sprintf("Zeile %d: %s", f.Zeile, f.Text) }

// OrtDE ist ein Ort für kleinanzeigen.de, wie er in der Vorlage steht (PLZ oder Name).
type OrtDE struct {
	Text     string `json:"text"`
	RadiusKm int    `json:"radiusKm"`
	Zeile    int    `json:"zeile"`
}

// Ergebnis des Lesens. Auftrag.OrteDE und Auftrag.Heimat sind noch leer; die Angaben
// stehen in OrteDE und HeimatLand/HeimatPLZ.
type Ergebnis struct {
	Auftrag     auftrag.Auftrag
	OrteDE      []OrtDE
	HeimatLand  string
	HeimatPLZ   string
	HeimatZeile int
}

type wert struct {
	zeile int
	text  string   // Text hinter dem Doppelpunkt
	liste []string // eingerückte Zeilen bzw. „- “-Einträge
}

var (
	feldMuster      = regexp.MustCompile(`^([a-z_0-9]+)\s*:(.*)$`)
	kommentarMuster = regexp.MustCompile(`\s+#.*$`)
)

// codeblock: Steht die Vorlage in einem Codeblock (Antwort eines Chat-Modells), zählt
// nur dessen Inhalt. Zeilennummern bleiben die des ganzen Textes.
func codeblock(zeilen []string) (von, bis int) {
	von, bis = 0, len(zeilen)
	for i, z := range zeilen {
		if strings.HasPrefix(strings.TrimSpace(z), "```") {
			for j := i + 1; j < len(zeilen); j++ {
				if strings.HasPrefix(strings.TrimSpace(zeilen[j]), "```") {
					return i + 1, j
				}
			}
			return i + 1, len(zeilen)
		}
	}
	return von, bis
}

func zerlege(text string) (map[string]wert, []Fehler) {
	zeilen := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	von, bis := codeblock(zeilen)
	felder := map[string]wert{}
	var fehler []Fehler
	aktuell := ""
	for i := von; i < bis; i++ {
		roh := zeilen[i]
		nr := i + 1
		t := strings.TrimSpace(roh)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		eingerueckt := roh != strings.TrimLeft(roh, " \t")
		if strings.HasPrefix(t, "- ") || t == "-" || (eingerueckt && aktuell != "") {
			if aktuell == "" {
				fehler = append(fehler, Fehler{nr, "Listeneintrag ohne Feld davor"})
				continue
			}
			eintrag := strings.TrimSpace(kommentarMuster.ReplaceAllString(strings.TrimPrefix(t, "-"), ""))
			if eintrag != "" {
				w := felder[aktuell]
				w.liste = append(w.liste, eintrag)
				felder[aktuell] = w
			}
			continue
		}
		m := feldMuster.FindStringSubmatch(t)
		if m == nil {
			fehler = append(fehler, Fehler{nr, fmt.Sprintf("„%s“ ist kein Feld (Form: name: wert)", kuerze(t))})
			aktuell = ""
			continue
		}
		name := m[1]
		if _, bekannt := felderListe[name]; !bekannt {
			fehler = append(fehler, Fehler{nr, fmt.Sprintf("Feld „%s“ unbekannt", name)})
			aktuell = ""
			continue
		}
		if _, doppelt := felder[name]; doppelt {
			fehler = append(fehler, Fehler{nr, fmt.Sprintf("Feld „%s“ doppelt", name)})
		}
		felder[name] = wert{zeile: nr, text: strings.TrimSpace(kommentarMuster.ReplaceAllString(" "+m[2], ""))}
		aktuell = name
	}
	return felder, fehler
}

func kuerze(s string) string {
	if r := []rune(s); len(r) > 40 {
		return string(r[:40]) + "…"
	}
	return s
}

// felderListe: alle bekannten Felder.
var felderListe = map[string]bool{
	"art": true, "name": true, "beschreibung": true, "suchbegriffe": true, "heimat": true, "max_entfernung_km": true,
	"autoscout24": true, "orte_de": true, "orte_nl": true, "preis_max": true, "preis_min": true, "preis_toleranz": true,
	"kraftstoff": true, "getriebe": true, "erstzulassung": true, "km_max": true, "aufbau": true, "motor_bevorzugt": true,
	"nur_bevorzugte_motoren": true, "motor_ausschliessen": true, "pluspunkte": true, "pflichtwoerter": true,
	"ausschlusswoerter": true, "intervall_min": true, "seiten_je_ort": true, "ki_bewertung": true,
}

// eintraege: Komma-Liste hinter dem Feld und eingerückte Zeilen.
func (w wert) eintraege() []string {
	var aus []string
	for _, t := range append(strings.Split(w.text, ","), w.liste...) {
		if t = strings.TrimSpace(t); t != "" {
			aus = append(aus, t)
		}
	}
	return aus
}

// zeilenweise: Einträge je Zeile (Motorregeln enthalten keine Kommas, aber „/“).
func (w wert) zeilenweise() []string {
	var aus []string
	if t := strings.TrimSpace(w.text); t != "" {
		aus = append(aus, strings.Split(t, ",")...)
	}
	aus = append(aus, w.liste...)
	var rein []string
	for _, t := range aus {
		if t = strings.TrimSpace(t); t != "" {
			rein = append(rein, t)
		}
	}
	return rein
}

var (
	ortMuster  = regexp.MustCompile(`^(.+?)\s+\+?(\d{1,3})(?:\s*km)?$`)
	ezMuster   = regexp.MustCompile(`^(\d{4})?\s*-\s*(\d{4})?$`)
	tolMuster  = regexp.MustCompile(`^(\d+(?:[.,]\d+)?)\s*(%|€|eur|euro)?$`)
	zahlMuster = regexp.MustCompile(`^\d[\d.]*$`)
)

func janein(w wert, f *[]Fehler) bool {
	switch strings.ToLower(w.text) {
	case "ja", "yes", "true", "1":
		return true
	case "nein", "no", "false", "0", "":
		return false
	}
	*f = append(*f, Fehler{w.zeile, fmt.Sprintf("„%s“: ja oder nein", w.text)})
	return false
}

// zahl liest eine ganze Zahl; Tausenderpunkte sind erlaubt („6.000“).
func zahl(w wert, f *[]Fehler) int {
	t := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(w.text), "€"), "km"))
	t = strings.TrimSpace(t)
	if t == "" {
		return 0
	}
	if !zahlMuster.MatchString(t) {
		*f = append(*f, Fehler{w.zeile, fmt.Sprintf("„%s“ ist keine Zahl", w.text)})
		return 0
	}
	n, _ := strconv.Atoi(strings.ReplaceAll(t, ".", ""))
	return n
}

// Lies liest eine ausgefüllte Vorlage.
func Lies(text string) (Ergebnis, []Fehler) {
	felder, fehler := zerlege(text)
	a := auftrag.Neu()
	a.Art = ""
	erg := Ergebnis{}
	hole := func(n string) wert { return felder[n] }

	switch art := strings.ToLower(hole("art").text); art {
	case "", "auto":
		a.Art = auftrag.ArtAuto
	case "allgemein":
		a.Art = auftrag.ArtAllgemein
	default:
		fehler = append(fehler, Fehler{hole("art").zeile, "art: auto oder allgemein"})
	}
	a.Name = hole("name").text
	a.Beschreibung = strings.TrimSpace(strings.Join(append([]string{hole("beschreibung").text}, hole("beschreibung").liste...), "\n"))
	a.Suchbegriff = strings.Join(hole("suchbegriffe").eintraege(), ", ")

	if h := hole("heimat"); h.text != "" {
		teile := strings.Fields(h.text)
		if len(teile) < 2 || (strings.ToUpper(teile[0]) != "NL" && strings.ToUpper(teile[0]) != "DE") {
			fehler = append(fehler, Fehler{h.zeile, "heimat: Land und Postleitzahl, z. B. NL 6049"})
		} else {
			erg.HeimatLand, erg.HeimatPLZ, erg.HeimatZeile = strings.ToUpper(teile[0]), strings.Join(teile[1:], ""), h.zeile
		}
	}
	a.MaxEntfernungKm = zahl(hole("max_entfernung_km"), &fehler)
	a.AutoScout24 = janein(hole("autoscout24"), &fehler)

	for _, o := range hole("orte_de").eintraege() {
		m := ortMuster.FindStringSubmatch(o)
		if m == nil {
			fehler = append(fehler, Fehler{hole("orte_de").zeile, fmt.Sprintf("orte_de „%s“: Postleitzahl und Umkreis, z. B. 41372 80", o)})
			continue
		}
		r, _ := strconv.Atoi(m[2])
		erg.OrteDE = append(erg.OrteDE, OrtDE{Text: strings.TrimSpace(m[1]), RadiusKm: r, Zeile: hole("orte_de").zeile})
	}
	for _, o := range hole("orte_nl").eintraege() {
		m := ortMuster.FindStringSubmatch(o)
		if m == nil {
			fehler = append(fehler, Fehler{hole("orte_nl").zeile, fmt.Sprintf("orte_nl „%s“: Postleitzahl und Umkreis, z. B. 6049 100", o)})
			continue
		}
		r, _ := strconv.Atoi(m[2])
		a.OrteNL = append(a.OrteNL, auftrag.OrtNL{Postleitzahl: strings.TrimSpace(m[1]), RadiusKm: r})
	}

	a.Preis.SuchpreisCent = int64(zahl(hole("preis_max"), &fehler)) * 100
	a.Preis.MindestpreisCent = int64(zahl(hole("preis_min"), &fehler)) * 100
	if t := hole("preis_toleranz"); t.text != "" {
		m := tolMuster.FindStringSubmatch(strings.ToLower(t.text))
		if m == nil {
			fehler = append(fehler, Fehler{t.zeile, "preis_toleranz: z. B. 10 % oder 300 €"})
		} else {
			v, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
			a.Preis.ToleranzWert = v
			a.Preis.ToleranzArt = preis.Prozent
			if m[2] != "" && m[2] != "%" {
				a.Preis.ToleranzArt = preis.Euro
			}
		}
	}

	a.Fahrzeug.Kraftstoff = hole("kraftstoff").eintraege()
	a.Fahrzeug.Getriebe = hole("getriebe").text
	if t := hole("erstzulassung"); t.text != "" {
		m := ezMuster.FindStringSubmatch(t.text)
		switch {
		case m != nil:
			a.Fahrzeug.EZVon, _ = strconv.Atoi(m[1])
			a.Fahrzeug.EZBis, _ = strconv.Atoi(m[2])
		case regexp.MustCompile(`^\d{4}$`).MatchString(t.text):
			a.Fahrzeug.EZVon, _ = strconv.Atoi(t.text)
			a.Fahrzeug.EZBis = a.Fahrzeug.EZVon
		default:
			fehler = append(fehler, Fehler{t.zeile, "erstzulassung: von-bis, z. B. 2010-2016"})
		}
	}
	a.Fahrzeug.KmMax = zahl(hole("km_max"), &fehler)
	a.Fahrzeug.Aufbau = hole("aufbau").eintraege()
	for _, f := range a.Fahrzeug.Pruefe() {
		zeile := hole("kraftstoff").zeile
		switch {
		case strings.HasPrefix(f, "Getriebe"):
			zeile = hole("getriebe").zeile
		case strings.HasPrefix(f, "Aufbau"):
			zeile = hole("aufbau").zeile
		case strings.HasPrefix(f, "Erstzulassung"):
			zeile = hole("erstzulassung").zeile
		case strings.HasPrefix(f, "Kilometer"):
			zeile = hole("km_max").zeile
		}
		fehler = append(fehler, Fehler{zeile, f})
	}
	a.Motor.Bevorzugt = hole("motor_bevorzugt").zeilenweise()
	a.Motor.NurBevorzugte = janein(hole("nur_bevorzugte_motoren"), &fehler)
	a.Motor.Ausschluss = hole("motor_ausschliessen").eintraege()
	a.Motor.Pluspunkte = hole("pluspunkte").eintraege()

	a.Pflicht = hole("pflichtwoerter").eintraege()
	a.Ausschluss = hole("ausschlusswoerter").eintraege()
	a.IntervallMin = zahl(hole("intervall_min"), &fehler)
	if w := hole("seiten_je_ort"); w.text != "" {
		a.MaxSeiten = zahl(w, &fehler)
	}
	a.KIBewertung = janein(hole("ki_bewertung"), &fehler)
	a.AusschlussModus, a.StandardModus = textpruefung.Titel, textpruefung.Titel
	erg.Auftrag = a
	return erg, fehler
}

func ja(b bool) string {
	if b {
		return "ja"
	}
	return "nein"
}

func zahlText(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// Schreibe gibt einen Auftrag als ausgefüllte Vorlage aus.
func Schreibe(a auftrag.Auftrag) string {
	var b strings.Builder
	feld := func(name, wert string) {
		if wert == "" {
			fmt.Fprintf(&b, "%s:\n", name)
			return
		}
		fmt.Fprintf(&b, "%s: %s\n", name, wert)
	}
	art := a.Art
	if art == "" {
		art = auftrag.ArtAllgemein
	}
	b.WriteString(Kopf + "\n\n")
	feld("art", art)
	feld("name", a.Name)
	zeilen := strings.Split(a.Beschreibung, "\n")
	feld("beschreibung", strings.TrimSpace(zeilen[0]))
	for _, z := range zeilen[1:] {
		if z = strings.TrimSpace(z); z != "" {
			b.WriteString("  " + z + "\n")
		}
	}
	feld("suchbegriffe", a.Suchbegriff)
	if a.Heimat != nil {
		feld("heimat", a.Heimat.Land+" "+a.Heimat.PLZ)
	} else {
		feld("heimat", "")
	}
	feld("max_entfernung_km", zahlText(a.MaxEntfernungKm))
	feld("autoscout24", ja(a.AutoScout24))
	var de []string
	for _, o := range a.OrteDE {
		t := o.Name
		if m := regexp.MustCompile(`^\d{5}`).FindString(o.Name); m != "" {
			t = m
		}
		de = append(de, fmt.Sprintf("%s %d", t, o.RadiusKm))
	}
	feld("orte_de", strings.Join(de, ", "))
	var nl []string
	for _, o := range a.OrteNL {
		nl = append(nl, fmt.Sprintf("%s %d", o.Postleitzahl, o.RadiusKm))
	}
	feld("orte_nl", strings.Join(nl, ", "))
	feld("preis_max", zahlText(int(a.Preis.SuchpreisCent/100)))
	feld("preis_min", zahlText(int(a.Preis.MindestpreisCent/100)))
	if a.Preis.ToleranzWert > 0 {
		einheit := "%"
		if a.Preis.ToleranzArt == preis.Euro {
			einheit = "€"
		}
		v := strconv.FormatFloat(a.Preis.ToleranzWert, 'f', -1, 64)
		if a.Preis.ToleranzWert == math.Trunc(a.Preis.ToleranzWert) {
			v = strconv.Itoa(int(a.Preis.ToleranzWert))
		}
		feld("preis_toleranz", v+" "+einheit)
	} else {
		feld("preis_toleranz", "")
	}
	f := a.Fahrzeug
	feld("kraftstoff", strings.Join(f.Kraftstoff, ", "))
	feld("getriebe", f.Getriebe)
	ez := ""
	if f.EZVon > 0 || f.EZBis > 0 {
		ez = zahlText(f.EZVon) + "-" + zahlText(f.EZBis)
	}
	feld("erstzulassung", ez)
	feld("km_max", zahlText(f.KmMax))
	feld("aufbau", strings.Join(f.Aufbau, ", "))
	feld("motor_bevorzugt", "")
	for _, r := range a.Motor.Bevorzugt {
		b.WriteString("  - " + r + "\n")
	}
	feld("nur_bevorzugte_motoren", ja(a.Motor.NurBevorzugte))
	feld("motor_ausschliessen", strings.Join(a.Motor.Ausschluss, ", "))
	feld("pluspunkte", strings.Join(a.Motor.Pluspunkte, ", "))
	feld("pflichtwoerter", strings.Join(a.Pflicht, ", "))
	feld("ausschlusswoerter", strings.Join(a.Ausschluss, ", "))
	feld("intervall_min", strconv.Itoa(a.IntervallMin))
	feld("seiten_je_ort", strconv.Itoa(a.MaxSeiten))
	feld("ki_bewertung", ja(a.KIBewertung))
	return b.String()
}
