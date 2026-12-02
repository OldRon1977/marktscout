// Package fahrzeug vereinheitlicht Fahrzeugdaten der Seiten, prüft sie gegen die
// Fahrzeugfilter eines Suchauftrags und bewertet den Motor nach Regeln.
package fahrzeug

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/OldRon1977/marktscout/internal/anzeige"
)

// Einheitliche Werte.
var (
	Kraftstoffe = []string{"benzin", "diesel", "hybrid", "elektro", "lpg", "cng", "sonstige"}
	Getriebe    = []string{"schaltung", "automatik"}
	Aufbauten   = []string{"kleinwagen", "fliessheck", "kombi", "limousine", "suv", "van", "cabrio", "coupe", "sonstige"}
)

func enthaelt(liste []string, w string) bool {
	for _, x := range liste {
		if x == w {
			return true
		}
	}
	return false
}

func klein(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// Kraftstoff ordnet eine Angabe der Seite einem einheitlichen Wert zu ("" = unbekannt).
func Kraftstoff(s string) string {
	s = klein(s)
	switch {
	case s == "":
		return ""
	case strings.Contains(s, "hybrid") || strings.Contains(s, "elektro/") || strings.Contains(s, "elektrisch/"):
		return "hybrid"
	case strings.Contains(s, "benzin"): // Benzin, Benzine
		return "benzin"
	case strings.Contains(s, "diesel"):
		return "diesel"
	case strings.Contains(s, "elektr"):
		return "elektro"
	case strings.Contains(s, "lpg") || strings.Contains(s, "autogas"):
		return "lpg"
	case strings.Contains(s, "cng") || strings.Contains(s, "erdgas") || strings.Contains(s, "aardgas"):
		return "cng"
	}
	return "sonstige"
}

// GetriebeArt ordnet eine Getriebeangabe zu ("" = unbekannt).
func GetriebeArt(s string) string {
	s = klein(s)
	switch {
	case s == "":
		return ""
	case strings.Contains(s, "halbautomat") || strings.Contains(s, "semi"):
		return "automatik"
	case strings.Contains(s, "automa"): // Automatik, Automaat
		return "automatik"
	case strings.Contains(s, "schalt") || strings.Contains(s, "manuell") || strings.Contains(s, "handgeschakeld"):
		return "schaltung"
	}
	return ""
}

// AufbauArt ordnet eine Karosserieangabe zu ("" = unbekannt).
func AufbauArt(s string) string {
	s = klein(s)
	switch {
	case s == "":
		return ""
	case strings.Contains(s, "kombi") || strings.Contains(s, "stationwagon") || strings.Contains(s, "estate"):
		return "kombi"
	case strings.Contains(s, "suv") || strings.Contains(s, "gelände") || strings.Contains(s, "terrein") || strings.Contains(s, "pickup"):
		return "suv"
	case strings.Contains(s, "hatchback") || strings.Contains(s, "fließheck") || strings.Contains(s, "fliessheck"):
		return "fliessheck"
	case strings.Contains(s, "kleinwagen"):
		return "kleinwagen"
	case strings.Contains(s, "limousine") || strings.Contains(s, "sedan"):
		return "limousine"
	case strings.Contains(s, "van") || strings.Contains(s, "mpv") || strings.Contains(s, "bus"):
		return "van"
	case strings.Contains(s, "cabrio") || strings.Contains(s, "roadster"):
		return "cabrio"
	case strings.Contains(s, "coup"):
		return "coupe"
	}
	return "sonstige"
}

// Zahl liest die erste Zahl mit Tausenderpunkten aus einem Text („107.071 km“ → 107071).
func Zahl(s string) int {
	var b strings.Builder
	begonnen := false
	for _, r := range s {
		switch {
		case unicode.IsDigit(r):
			b.WriteRune(r)
			begonnen = true
		case begonnen && r == '.':
		case begonnen:
			n, _ := strconv.Atoi(b.String())
			return n
		}
	}
	n, _ := strconv.Atoi(b.String())
	return n
}

var monate = map[string]int{
	"januar": 1, "februar": 2, "märz": 3, "april": 4, "mai": 5, "juni": 6, "juli": 7,
	"august": 8, "september": 9, "oktober": 10, "november": 11, "dezember": 12,
}

var (
	ezMonatJahr = regexp.MustCompile(`(\d{1,2})\s*[/.\-]\s*(\d{4})`)
	ezJahr      = regexp.MustCompile(`(?:^|\D)((?:19|20)\d{2})(?:\D|$)`)
)

// Erstzulassung liest Jahr und Monat aus „03/2013“, „06-2011“, „November 2014“ oder „2012“.
func Erstzulassung(s string) (jahr, monat int) {
	s = klein(s)
	if m := ezMonatJahr.FindStringSubmatch(s); m != nil {
		monat, _ = strconv.Atoi(m[1])
		jahr, _ = strconv.Atoi(m[2])
		if monat < 1 || monat > 12 {
			monat = 0
		}
		return jahr, monat
	}
	if m := ezJahr.FindStringSubmatch(s); m != nil {
		jahr, _ = strconv.Atoi(m[1])
	}
	for name, nr := range monate {
		if strings.Contains(s, name) {
			monat = nr
		}
	}
	return jahr, monat
}

// Filter sind die Fahrzeugvorgaben eines Suchauftrags. Leere Felder schränken nicht ein.
type Filter struct {
	Kraftstoff []string `json:"kraftstoff"`
	Getriebe   string   `json:"getriebe"` // "" | schaltung | automatik
	EZVon      int      `json:"ezVon"`
	EZBis      int      `json:"ezBis"`
	KmMax      int      `json:"kmMax"`
	Aufbau     []string `json:"aufbau"`
}

// Pruefe bereinigt den Filter und meldet ungültige Angaben.
func (f *Filter) Pruefe() []string {
	var fehler []string
	bereinige := func(ws []string, erlaubt []string, name string) []string {
		var aus []string
		for _, w := range ws {
			w = klein(w)
			if w == "" || enthaelt(aus, w) {
				continue
			}
			if !enthaelt(erlaubt, w) {
				fehler = append(fehler, fmt.Sprintf("%s „%s“ unbekannt, erlaubt: %s", name, w, strings.Join(erlaubt, ", ")))
				continue
			}
			aus = append(aus, w)
		}
		return aus
	}
	f.Kraftstoff = bereinige(f.Kraftstoff, Kraftstoffe, "Kraftstoff")
	f.Aufbau = bereinige(f.Aufbau, Aufbauten, "Aufbau")
	f.Getriebe = klein(f.Getriebe)
	if f.Getriebe == "egal" {
		f.Getriebe = ""
	}
	if f.Getriebe != "" && !enthaelt(Getriebe, f.Getriebe) {
		fehler = append(fehler, fmt.Sprintf("Getriebe „%s“ unbekannt, erlaubt: schaltung, automatik, egal", f.Getriebe))
	}
	for _, j := range []int{f.EZVon, f.EZBis} {
		if j != 0 && (j < 1900 || j > 2100) {
			fehler = append(fehler, fmt.Sprintf("Erstzulassung %d ungültig", j))
		}
	}
	if f.EZVon > 0 && f.EZBis > 0 && f.EZVon > f.EZBis {
		fehler = append(fehler, "Erstzulassung: von nach bis")
	}
	if f.KmMax < 0 {
		fehler = append(fehler, "Kilometerstand ungültig")
	}
	return fehler
}

// Leer meldet, ob der Filter nichts einschränkt.
func (f Filter) Leer() bool {
	return len(f.Kraftstoff) == 0 && f.Getriebe == "" && f.EZVon == 0 && f.EZBis == 0 && f.KmMax == 0 && len(f.Aufbau) == 0
}

// aufbauPasst: Seiten ohne eigene Fließheck-Angabe führen Fließhecks als Kleinwagen.
func aufbauPasst(gewuenscht []string, ist string) bool {
	for _, g := range gewuenscht {
		if g == ist || (g == "fliessheck" && ist == "kleinwagen") || (g == "kleinwagen" && ist == "fliessheck") {
			return true
		}
	}
	return false
}

// Passt prüft ein Fahrzeug gegen den Filter. Unbekannte Werte gelten als passend.
// gruende nennt jede verletzte Vorgabe.
func (f Filter) Passt(fz *anzeige.Fahrzeug) (passt bool, gruende []string) {
	if fz == nil {
		return true, nil
	}
	if len(f.Kraftstoff) > 0 && fz.Kraftstoff != "" && !enthaelt(f.Kraftstoff, fz.Kraftstoff) {
		gruende = append(gruende, "Kraftstoff "+fz.Kraftstoff)
	}
	if f.Getriebe != "" && fz.Getriebe != "" && fz.Getriebe != f.Getriebe {
		gruende = append(gruende, "Getriebe "+fz.Getriebe)
	}
	if j := fz.ErstzulassungJahr; j > 0 {
		if f.EZVon > 0 && j < f.EZVon || f.EZBis > 0 && j > f.EZBis {
			gruende = append(gruende, fmt.Sprintf("Erstzulassung %d", j))
		}
	}
	if f.KmMax > 0 && fz.KmStand > f.KmMax {
		gruende = append(gruende, fmt.Sprintf("%d km", fz.KmStand))
	}
	if len(f.Aufbau) > 0 && fz.Aufbau != "" && !aufbauPasst(f.Aufbau, fz.Aufbau) {
		gruende = append(gruende, "Aufbau "+fz.Aufbau)
	}
	return len(gruende) == 0, gruende
}

// LuftlinieKm liefert die Entfernung zweier Punkte auf der Erdkugel.
func LuftlinieKm(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371.0
	rad := math.Pi / 180
	dLat, dLon := (lat2-lat1)*rad, (lon2-lon1)*rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * r * math.Asin(math.Sqrt(a))
}
