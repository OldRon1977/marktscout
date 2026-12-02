package suchlauf

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/OldRon1977/marktscout/internal/anzeige"
	"github.com/OldRon1977/marktscout/internal/auftrag"
	"github.com/OldRon1977/marktscout/internal/fahrzeug"
	"github.com/OldRon1977/marktscout/internal/preis"
	"github.com/OldRon1977/marktscout/internal/speicher"
	"github.com/OldRon1977/marktscout/internal/textpruefung"
)

// Teil eines Textes für die Anzeige; Art leer = normaler Text.
type Teil struct {
	T   string           `json:"t"`
	Art textpruefung.Art `json:"art,omitempty"`
}

// Eintrag ist ein bewerteter Treffer.
type Eintrag struct {
	speicher.Treffer
	Preis      preis.Ergebnis          `json:"preis"`
	Einstufung textpruefung.Einstufung `json:"einstufung,omitempty"`
	Sichtbar   bool                    `json:"sichtbar"`
	Gruende    []string                `json:"gruende,omitempty"`
	TitelTeile []Teil                  `json:"titelTeile"`
	TextTeile  []Teil                  `json:"textTeile"`
	Markiert   bool                    `json:"markiert"` // enthält Ausschlusswort (nicht ausgeblendet)

	// HeimatKm: Luftlinie ab Heimat, -1 = unbekannt
	HeimatKm  float64                 `json:"heimatKm"`
	Motor     *fahrzeug.MotorErgebnis `json:"motor,omitempty"`
	Bewertung *speicher.Bewertung     `json:"bewertung,omitempty"`
}

// HeimatKm liefert die Luftlinie einer Anzeige ab der Heimat des Auftrags (-1 = unbekannt).
// AutoScout24 misst die Entfernung selbst ab der Heimat.
func HeimatKm(a auftrag.Auftrag, t speicher.Treffer) float64 {
	if !a.Heimat.Gesetzt() {
		return -1
	}
	if t.Lat != 0 || t.Lon != 0 {
		return math.Round(fahrzeug.LuftlinieKm(a.Heimat.Lat, a.Heimat.Lon, t.Lat, t.Lon)*10) / 10
	}
	if t.Quelle == anzeige.AutoScout24 && t.Suchort == "Heimat" && t.EntfernungKm >= 0 {
		return t.EntfernungKm
	}
	return -1
}

// pruefeAuto wendet Fahrzeugfilter, Entfernungsgrenze und Motorregeln an.
func pruefeAuto(a auftrag.Auftrag, t speicher.Treffer, text string) (km float64, motor *fahrzeug.MotorErgebnis, gruende []string) {
	km = HeimatKm(a, t)
	if a.MaxEntfernungKm > 0 && km > float64(a.MaxEntfernungKm) {
		gruende = append(gruende, fmt.Sprintf("Entfernung %.0f km über %d km", km, a.MaxEntfernungKm))
	}
	if !a.IstAuto() {
		return km, nil, gruende
	}
	if ok, g := a.Fahrzeug.Passt(t.Fahrzeug); !ok {
		gruende = append(gruende, "Fahrzeug: "+strings.Join(g, ", "))
	}
	if !a.Motor.Leer() {
		m := a.Motor.Bewerte(t.Titel, text, t.Fahrzeug)
		motor = &m
		if m.Ausblenden {
			gruende = append(gruende, m.Grund)
		}
	}
	return km, motor, gruende
}

// Vorpruefung entscheidet vor dem Laden der Detailseite, ob eine Anzeige in Frage
// kommt: Preis, Titel, Fahrzeugdaten der Suche, Entfernung, Motor im Titel.
func Vorpruefung(a auftrag.Auftrag, t speicher.Treffer, b textpruefung.Bewerter) bool {
	if !a.Preis.Bewerte(t.PreisTyp, t.PreisCent).Sichtbar || !b.Bewerte(t.Titel, "", a.Regeln()).Sichtbar {
		return false
	}
	// Ohne Text kann eine bevorzugte Regel noch nicht passen; erst die Detailseite entscheidet.
	a.Motor.NurBevorzugte = false
	_, _, gruende := pruefeAuto(a, t, "")
	return len(gruende) == 0
}

// Gruppe fasst die Einträge eines Orts zusammen.
type Gruppe struct {
	Land      string    `json:"land"`
	Ort       string    `json:"ort"`
	Eintraege []Eintrag `json:"eintraege"`
}

// Liste ist die Ergebnisliste eines Auftrags.
type Liste struct {
	Gruppen      []Gruppe `json:"gruppen"`
	Sichtbar     int      `json:"sichtbar"`
	Ausgeblendet int      `json:"ausgeblendet"`
	Neu          int      `json:"neu"`
}

// Bewerte bewertet alle Treffer eines Auftrags.
func Bewerte(a auftrag.Auftrag, tr []speicher.Treffer, b textpruefung.Bewerter) []Eintrag {
	regeln := a.Regeln()
	aus := make([]Eintrag, 0, len(tr))
	for _, t := range tr {
		p := a.Preis.Bewerte(t.PreisTyp, t.PreisCent)
		tx := b.Bewerte(t.Titel, t.Beschreibung, regeln)
		e := Eintrag{Treffer: t, Preis: p, Einstufung: tx.Einstufung, Sichtbar: p.Sichtbar && tx.Sichtbar}
		if t.Status == anzeige.StatusGeloescht {
			e.Sichtbar = false
			e.Gruende = append(e.Gruende, "nicht mehr online")
		}
		if !p.Sichtbar {
			e.Gruende = append(e.Gruende, "Preis: "+p.Grund)
		}
		e.Gruende = append(e.Gruende, tx.Gruende...)
		km, motor, autoGruende := pruefeAuto(a, t, t.Beschreibung)
		e.HeimatKm, e.Motor = km, motor
		if len(autoGruende) > 0 {
			e.Sichtbar = false
			e.Gruende = append(e.Gruende, autoGruende...)
		}
		if motor != nil {
			for _, f := range motor.Fundstellen {
				tx.Fundstellen = append(tx.Fundstellen, textpruefung.Fundstelle{Wort: f.Wort, Feld: f.Feld, Start: f.Start, Ende: f.Ende, Art: f.Art})
			}
			sort.SliceStable(tx.Fundstellen, func(i, j int) bool { return tx.Fundstellen[i].Start < tx.Fundstellen[j].Start })
		}
		var ft, fx []textpruefung.Fundstelle
		for _, f := range tx.Fundstellen {
			if f.Art == textpruefung.ArtAusschluss {
				e.Markiert = true
			}
			if f.Feld == textpruefung.FeldTitel {
				ft = append(ft, f)
			} else {
				fx = append(fx, f)
			}
		}
		e.TitelTeile, e.TextTeile = zerteile(t.Titel, ft), zerteile(t.Beschreibung, fx)
		aus = append(aus, e)
	}
	return aus
}

// zerteile schneidet s an den Fundstellen (sortiert, überlappende werden ausgelassen).
func zerteile(s string, fs []textpruefung.Fundstelle) []Teil {
	var aus []Teil
	pos := 0
	for _, f := range fs {
		if f.Start < pos || f.Ende > len(s) {
			continue
		}
		if f.Start > pos {
			aus = append(aus, Teil{T: s[pos:f.Start]})
		}
		aus = append(aus, Teil{T: s[f.Start:f.Ende], Art: f.Art})
		pos = f.Ende
	}
	if pos < len(s) {
		aus = append(aus, Teil{T: s[pos:]})
	}
	return aus
}

var landFolge = map[string]int{"DE": 0, "NL": 1, "BE": 2}

// Ergebnisse baut die nach Ort gruppierte, nach Preis sortierte Liste.
// Anzeigen ohne Betrag stehen am Ende ihrer Ortsgruppe.
func Ergebnisse(a auftrag.Auftrag, tr []speicher.Treffer, b textpruefung.Bewerter, mitAusgeblendeten bool) Liste {
	var l Liste
	gruppen := map[string]*Gruppe{}
	for _, e := range Bewerte(a, tr, b) {
		if e.Sichtbar {
			l.Sichtbar++
			if e.Neu {
				l.Neu++
			}
		} else {
			l.Ausgeblendet++
			if !mitAusgeblendeten {
				continue
			}
		}
		ort := strings.TrimSpace(e.Ort)
		if ort == "" {
			ort = "ohne Ort"
		}
		k := e.Land + "\x00" + strings.ToLower(ort)
		g := gruppen[k]
		if g == nil {
			g = &Gruppe{Land: e.Land, Ort: ort}
			gruppen[k] = g
		}
		g.Eintraege = append(g.Eintraege, e)
	}
	for _, g := range gruppen {
		sort.SliceStable(g.Eintraege, func(i, j int) bool {
			x, y := g.Eintraege[i], g.Eintraege[j]
			bx, by := x.PreisTyp.HatBetrag(), y.PreisTyp.HatBetrag()
			if bx != by {
				return bx
			}
			if x.PreisCent != y.PreisCent {
				return x.PreisCent < y.PreisCent
			}
			return x.Erstmals.After(y.Erstmals)
		})
		l.Gruppen = append(l.Gruppen, *g)
	}
	naechste := func(g Gruppe) float64 {
		min := math.Inf(1)
		for _, e := range g.Eintraege {
			if e.HeimatKm >= 0 && e.HeimatKm < min {
				min = e.HeimatKm
			}
		}
		return min
	}
	sort.Slice(l.Gruppen, func(i, j int) bool {
		x, y := l.Gruppen[i], l.Gruppen[j]
		if a.Heimat.Gesetzt() {
			if dx, dy := naechste(x), naechste(y); dx != dy {
				return dx < dy
			}
		}
		if landFolge[x.Land] != landFolge[y.Land] {
			return landFolge[x.Land] < landFolge[y.Land]
		}
		return strings.ToLower(x.Ort) < strings.ToLower(y.Ort)
	})
	return l
}
