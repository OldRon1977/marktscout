package sprachmodell

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/OldRon1977/marktscout/internal/anzeige"
	"github.com/OldRon1977/marktscout/internal/vorlage"
)

// --- Vorlage ausfüllen ---

const systemVorlage = `Du füllst die Marktscout-Suchvorlage aus. Der Nutzer beschreibt, was er sucht.
Antworte ausschließlich mit der ausgefüllten Vorlage in einem einzigen Codeblock, ohne Text davor oder danach.`

// FuelleVorlage lässt das Modell die Vorlage aus einer Suchbeschreibung ausfüllen.
// Meldet die Prüfung Fehler, bekommt das Modell sie einmal zur Korrektur zurück.
// Das Ergebnis ist der Text der Vorlage und die verbliebenen Fehler.
func FuelleVorlage(ctx context.Context, m Modell, beschreibung string) (string, []vorlage.Fehler, error) {
	beschreibung = strings.TrimSpace(beschreibung)
	if beschreibung == "" {
		return "", nil, fmt.Errorf("Suchbeschreibung fehlt")
	}
	antwort, err := m.Frage(ctx, systemVorlage, vorlage.Anleitung()+beschreibung)
	if err != nil {
		return "", nil, err
	}
	text := NurVorlage(antwort)
	_, fehler := vorlage.Lies(text)
	if len(fehler) == 0 {
		return text, nil, nil
	}
	var liste []string
	for _, f := range fehler {
		liste = append(liste, f.Error())
	}
	korrektur := "Die Vorlage enthält Fehler:\n" + strings.Join(liste, "\n") +
		"\n\nKorrigiere nur diese Stellen und gib die vollständige Vorlage erneut in einem Codeblock aus.\n\n```\n" + text + "```"
	antwort, err = m.Frage(ctx, systemVorlage, korrektur)
	if err != nil {
		return text, fehler, nil
	}
	text2 := NurVorlage(antwort)
	_, fehler2 := vorlage.Lies(text2)
	return text2, fehler2, nil
}

// NurVorlage schneidet den Inhalt des ersten Codeblocks aus; ohne Codeblock bleibt der
// Text unverändert.
func NurVorlage(antwort string) string {
	zeilen := strings.Split(antwort, "\n")
	start := -1
	for i, z := range zeilen {
		if strings.HasPrefix(strings.TrimSpace(z), "```") {
			if start < 0 {
				start = i
				continue
			}
			return strings.Join(zeilen[start+1:i], "\n") + "\n"
		}
	}
	if start >= 0 {
		return strings.Join(zeilen[start+1:], "\n") + "\n"
	}
	return strings.TrimSpace(antwort) + "\n"
}

// --- Anzeige bewerten ---

const systemBewertung = `Du bewertest Gebrauchtwagen-Inserate für einen Käufer. Seine Suchbeschreibung steht unten.
Antworte auf Deutsch, sachlich, ohne Ausrufezeichen, in genau diesen sechs Zeilen:
Motor: Bezeichnung und Motorcode, falls aus den Angaben sicher bestimmbar, sonst „Motorcode nicht bestimmbar“
Zuverlässigkeit: gut, mittel oder schlecht, mit kurzem Grund
Risiken: bekannte Schwachstellen dieses Motors/Getriebes/Modells
Wartung: was ansteht oder fehlt (Zahnriemen, Steuerkette, Nachweise), soweit aus der Anzeige erkennbar
Preis: günstig, angemessen oder teuer, mit kurzem Grund
Fazit: ein Satz, ob sich eine Besichtigung lohnt
Erfinde keine Angaben. Was die Anzeige nicht nennt, bezeichne als unbekannt.`

var (
	emailMuster   = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
	telefonMuster = regexp.MustCompile(`(?:\+|00)?\d[\d\s/().-]{7,}\d`)
)

// Entschaerfe entfernt E-Mail-Adressen und Telefonnummern aus einem Anzeigentext,
// bevor er an einen Anbieter geht.
func Entschaerfe(s string) string {
	s = emailMuster.ReplaceAllString(s, "[E-Mail entfernt]")
	return telefonMuster.ReplaceAllStringFunc(s, func(t string) string {
		ziffern := 0
		for _, r := range t {
			if r >= '0' && r <= '9' {
				ziffern++
			}
		}
		// Preise, Kilometerstände und Jahreszahlen haben weniger Ziffern als Telefonnummern.
		if ziffern < 9 {
			return t
		}
		return "[Telefon entfernt]"
	})
}

// MaxBeschreibung begrenzt den Anzeigentext je Bewertung.
const MaxBeschreibung = 6000

// AnzeigeText stellt die Angaben einer Anzeige für das Modell zusammen.
func AnzeigeText(an anzeige.Anzeige, heimatKm float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Titel: %s\n", an.Titel)
	switch {
	case an.PreisTyp.HatBetrag():
		fmt.Fprintf(&b, "Preis: %d €", an.PreisCent/100)
		if an.PreisTyp == anzeige.PreisVB {
			b.WriteString(" VB")
		}
		b.WriteString("\n")
	default:
		fmt.Fprintf(&b, "Preis: ohne Betrag (%s)\n", an.PreisTyp)
	}
	fmt.Fprintf(&b, "Ort: %s %s (%s)\n", an.PLZ, an.Ort, an.Land)
	if heimatKm >= 0 {
		fmt.Fprintf(&b, "Entfernung zum Käufer: %.0f km Luftlinie\n", heimatKm)
	}
	fmt.Fprintf(&b, "Quelle: %s\n", an.Quelle)
	if f := an.Fahrzeug; f != nil {
		zeile := func(name string, wert any, gesetzt bool) {
			if gesetzt {
				fmt.Fprintf(&b, "%s: %v\n", name, wert)
			}
		}
		zeile("Marke", f.Marke, f.Marke != "")
		zeile("Modell", f.Modell, f.Modell != "")
		zeile("Motorbezeichnung", f.Motor, f.Motor != "")
		if f.ErstzulassungJahr > 0 {
			if f.ErstzulassungMonat > 0 {
				fmt.Fprintf(&b, "Erstzulassung: %02d/%d\n", f.ErstzulassungMonat, f.ErstzulassungJahr)
			} else {
				fmt.Fprintf(&b, "Baujahr: %d\n", f.ErstzulassungJahr)
			}
		}
		zeile("Kilometerstand", f.KmStand, f.KmStand > 0)
		zeile("Kraftstoff", f.Kraftstoff, f.Kraftstoff != "")
		zeile("Getriebe", f.Getriebe, f.Getriebe != "")
		zeile("Aufbau", f.Aufbau, f.Aufbau != "")
		zeile("Leistung PS", f.LeistungPS, f.LeistungPS > 0)
		zeile("Hubraum ccm", f.HubraumCcm, f.HubraumCcm > 0)
		zeile("Leergewicht kg", f.LeergewichtKg, f.LeergewichtKg > 0)
		zeile("NAP (Kilometernachweis NL)", "ja", f.NAP)
		for _, m := range f.Merkmale {
			fmt.Fprintf(&b, "Merkmal: %s\n", m)
		}
	}
	text := Entschaerfe(an.Beschreibung)
	if r := []rune(text); len(r) > MaxBeschreibung {
		text = string(r[:MaxBeschreibung]) + " …"
	}
	fmt.Fprintf(&b, "\nAnzeigentext:\n%s\n", text)
	return b.String()
}

// BewerteAnzeige lässt das Modell eine Anzeige vor dem Hintergrund der Suchbeschreibung bewerten.
func BewerteAnzeige(ctx context.Context, m Modell, suchbeschreibung string, an anzeige.Anzeige, heimatKm float64) (string, error) {
	system := systemBewertung + "\n\nSuchbeschreibung des Käufers:\n" + strings.TrimSpace(suchbeschreibung)
	return m.Frage(ctx, system, AnzeigeText(an, heimatKm))
}
