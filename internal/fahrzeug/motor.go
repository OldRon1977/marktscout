package fahrzeug

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/OldRon1977/marktscout/internal/anzeige"
	"github.com/OldRon1977/marktscout/internal/textpruefung"
)

// MotorRegeln eines Suchauftrags.
//
// Eine bevorzugte Regel ist eine Folge von Bausteinen, getrennt durch Leerzeichen; alle
// Bausteine müssen passen. Ein Baustein darf Alternativen mit „/“ enthalten.
//   - Hubraum „1.6“: Angabe „1.6“/„1,6“ in Titel oder Text, oder Hubraum der Seite 1550–1649 ccm.
//   - Leistung „125ps“ (auch „125pk“): Leistung der Seite ±3 PS oder Angabe im Text.
//   - Baujahre „2010-2014“: Erstzulassung im Bereich (unbekannt zählt als passend).
//   - sonst ein Wort, gesucht in Marke, Modell, Motorbezeichnung, Titel und Text.
//
// Beispiel: „Ford Focus 1.6 Ti-VCT 105ps/125ps“, „Toyota 1.6/1.8 Valvematic/VVT-i“.
type MotorRegeln struct {
	Bevorzugt     []string `json:"bevorzugt"`
	Ausschluss    []string `json:"ausschluss"`    // Wörter, z. B. EcoBoost, PureTech, PowerShift
	NurBevorzugte bool     `json:"nurBevorzugte"` // Anzeigen ohne passende Regel ausblenden
	Pluspunkte    []string `json:"pluspunkte"`    // Wörter, die positiv markiert werden
}

// Leer meldet, ob keine Motorregel gesetzt ist.
func (m MotorRegeln) Leer() bool {
	return len(m.Bevorzugt) == 0 && len(m.Ausschluss) == 0 && len(m.Pluspunkte) == 0
}

// Stufe der Motorbewertung.
type Stufe string

const (
	Bevorzugt      Stufe = "bevorzugt"
	Ausgeschlossen Stufe = "ausgeschlossen"
	Unbekannt      Stufe = "unbekannt"
)

// Fundstelle für die Hervorhebung, Start/Ende als Byte-Position im Feld.
type Fundstelle struct {
	Wort  string            `json:"wort"`
	Feld  textpruefung.Feld `json:"feld"`
	Start int               `json:"start"`
	Ende  int               `json:"ende"`
	Art   textpruefung.Art  `json:"art"`
}

// Arten der Fundstellen für die Oberfläche.
const (
	ArtMotorAusschluss textpruefung.Art = "motor_ausschluss"
	ArtPlus            textpruefung.Art = "plus"
)

// MotorErgebnis der Bewertung.
type MotorErgebnis struct {
	Stufe       Stufe        `json:"stufe"`
	Regel       string       `json:"regel,omitempty"`      // passende bevorzugte Regel
	Ausschluss  []string     `json:"ausschluss,omitempty"` // gefundene Ausschlusswörter
	Ausblenden  bool         `json:"-"`
	Grund       string       `json:"-"`
	Plus        []string     `json:"plus,omitempty"`
	Fundstellen []Fundstelle `json:"-"`
}

var (
	hubraumBaustein  = regexp.MustCompile(`^(\d)[.,](\d)$`)
	leistungBaustein = regexp.MustCompile(`(?i)^(\d{2,3})(ps|pk)$`)
	jahreBaustein    = regexp.MustCompile(`^((?:19|20)\d{2})-((?:19|20)\d{2})$`)
)

func hubraumImText(text, ganz, nachkomma string) bool {
	m := regexp.MustCompile(`(?:^|[^\d.,])` + ganz + `[.,]` + nachkomma + `(?:[^\d]|$)`)
	return m.MatchString(text)
}

func leistungImText(text string, ps int) bool {
	m := regexp.MustCompile(`(?i)(?:^|\D)` + strconv.Itoa(ps) + `\s*(?:ps|pk)(?:[^\pL]|$)`)
	return m.MatchString(text)
}

// passtBaustein prüft eine Alternative eines Bausteins.
func passtBaustein(b, text string, fz *anzeige.Fahrzeug) bool {
	if m := hubraumBaustein.FindStringSubmatch(b); m != nil {
		liter, _ := strconv.ParseFloat(m[1]+"."+m[2], 64)
		if fz != nil && fz.HubraumCcm > 0 && math.Abs(float64(fz.HubraumCcm)/1000-liter) < 0.05 {
			return true
		}
		return hubraumImText(text, m[1], m[2])
	}
	if m := leistungBaustein.FindStringSubmatch(b); m != nil {
		ps, _ := strconv.Atoi(m[1])
		if fz != nil && fz.LeistungPS > 0 {
			d := fz.LeistungPS - ps
			if d >= -3 && d <= 3 {
				return true
			}
		}
		return leistungImText(text, ps)
	}
	if m := jahreBaustein.FindStringSubmatch(b); m != nil {
		von, _ := strconv.Atoi(m[1])
		bis, _ := strconv.Atoi(m[2])
		if fz == nil || fz.ErstzulassungJahr == 0 {
			return true
		}
		return fz.ErstzulassungJahr >= von && fz.ErstzulassungJahr <= bis
	}
	bereiche, verneint := textpruefung.Finde(text, b)
	for i := range bereiche {
		if !verneint[i] {
			return true
		}
	}
	return false
}

// PasstRegel prüft eine bevorzugte Regel gegen den Gesamttext und die Fahrzeugdaten.
func PasstRegel(regel, text string, fz *anzeige.Fahrzeug) bool {
	bausteine := strings.Fields(regel)
	if len(bausteine) == 0 {
		return false
	}
	for _, b := range bausteine {
		ok := false
		for _, alt := range strings.Split(b, "/") {
			if alt != "" && passtBaustein(alt, text, fz) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// PruefeRegel meldet Bausteine, die nie passen können.
func PruefeRegel(regel string) error {
	if len(strings.Fields(regel)) == 0 {
		return fmt.Errorf("leere Motorregel")
	}
	for _, b := range strings.Fields(regel) {
		for _, alt := range strings.Split(b, "/") {
			if m := jahreBaustein.FindStringSubmatch(alt); m != nil && m[1] > m[2] {
				return fmt.Errorf("Motorregel „%s“: Baujahre %s", regel, alt)
			}
		}
	}
	return nil
}

func fahrzeugText(fz *anzeige.Fahrzeug) string {
	if fz == nil {
		return ""
	}
	return strings.Join([]string{fz.Marke, fz.Modell, fz.Motor}, " ")
}

// Bewerte bewertet den Motor einer Anzeige.
// Ausschlusswörter in Titel oder Motorbezeichnung blenden aus, im Text werden sie markiert.
func (m MotorRegeln) Bewerte(titel, text string, fz *anzeige.Fahrzeug) MotorErgebnis {
	erg := MotorErgebnis{Stufe: Unbekannt}
	kopf := fahrzeugText(fz)
	gesamt := kopf + "\n" + titel + "\n" + text

	for _, r := range m.Bevorzugt {
		if PasstRegel(r, gesamt, fz) {
			erg.Stufe, erg.Regel = Bevorzugt, r
			break
		}
	}

	for _, w := range m.Ausschluss {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		hart := false
		gefunden := false
		for _, f := range []struct {
			feld textpruefung.Feld
			s    string
		}{{"kopf", kopf}, {textpruefung.FeldTitel, titel}, {textpruefung.FeldText, text}} {
			bereiche, verneint := textpruefung.Finde(f.s, w)
			for i, b := range bereiche {
				if verneint[i] {
					continue
				}
				gefunden = true
				if f.feld != textpruefung.FeldText {
					hart = true
				}
				if f.feld != "kopf" {
					erg.Fundstellen = append(erg.Fundstellen, Fundstelle{Wort: w, Feld: f.feld, Start: b.Start, Ende: b.Ende, Art: ArtMotorAusschluss})
				}
			}
		}
		if gefunden {
			erg.Ausschluss = append(erg.Ausschluss, w)
		}
		if hart {
			erg.Stufe = Ausgeschlossen
			erg.Ausblenden = true
			erg.Grund = "Motor: „" + w + "“"
		}
	}

	if m.NurBevorzugte && len(m.Bevorzugt) > 0 && erg.Stufe == Unbekannt {
		erg.Ausblenden = true
		erg.Grund = "Motor nicht in der bevorzugten Liste"
	}

	merkmale := ""
	if fz != nil {
		merkmale = strings.Join(fz.Merkmale, "\n")
		if fz.NAP {
			erg.Plus = append(erg.Plus, "NAP")
		}
	}
	for _, w := range m.Pluspunkte {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		gefunden := false
		for _, f := range []struct {
			feld textpruefung.Feld
			s    string
		}{{textpruefung.FeldTitel, titel}, {textpruefung.FeldText, text}, {"merkmale", merkmale}} {
			bereiche, verneint := textpruefung.Finde(f.s, w)
			for i, b := range bereiche {
				if verneint[i] {
					continue
				}
				gefunden = true
				if f.feld != "merkmale" {
					erg.Fundstellen = append(erg.Fundstellen, Fundstelle{Wort: w, Feld: f.feld, Start: b.Start, Ende: b.Ende, Art: ArtPlus})
				}
			}
		}
		if gefunden && !enthaelt(erg.Plus, w) {
			erg.Plus = append(erg.Plus, w)
		}
	}
	return erg
}
