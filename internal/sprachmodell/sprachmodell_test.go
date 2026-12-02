package sprachmodell

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/OldRon1977/marktscout/internal/anzeige"
	"github.com/OldRon1977/marktscout/internal/auftrag"
	"github.com/OldRon1977/marktscout/internal/vorlage"
)

func TestWaehleStandard(t *testing.T) {
	// Namen wie in den Modelllisten der Anbieter
	google := []string{"gemini-1.5-flash", "gemini-2.0-flash-lite", "gemini-2.5-flash", "gemini-2.5-flash-image", "gemini-2.5-pro", "gemini-embedding-001"}
	if m := WaehleStandard(Google, google); m != "gemini-2.5-flash" {
		t.Errorf("Google: %q", m)
	}
	openai := []string{"gpt-4o", "gpt-4.1-mini", "gpt-5-mini", "gpt-5-mini-2025-08-07", "gpt-5"}
	if m := WaehleStandard(OpenAI, openai); m != "gpt-5-mini" {
		t.Errorf("OpenAI: %q", m)
	}
	if m := WaehleStandard(Google, []string{"gemini-2.5-pro"}); m != "" {
		t.Errorf("ohne passendes Modell: %q", m)
	}
	if m := WaehleStandard(Anthropic, nil); m != "claude-opus-5-5" {
		t.Errorf("Anthropic: %q", m)
	}
}

func TestNurVorlage(t *testing.T) {
	antwort := "Gern, hier die Vorlage:\n\n```text\nart: auto\nname: Test\n```\nViel Erfolg."
	if v := NurVorlage(antwort); v != "art: auto\nname: Test\n" {
		t.Errorf("%q", v)
	}
	if v := NurVorlage("art: auto"); v != "art: auto\n" {
		t.Errorf("ohne Codeblock: %q", v)
	}
}

func TestEntschaerfe(t *testing.T) {
	// Kontaktangaben in der Form, wie sie in Anzeigentexten stehen; Beispieldaten
	text := "Bel 06-12345678 of mail info@example.com. Tel. +49 2431 123456. Zahnriemen bij 141.805 km, prijs 5.995 euro, bouwjaar 2012."
	e := Entschaerfe(text)
	for _, weg := range []string{"12345678", "info@example.com", "2431 123456"} {
		if strings.Contains(e, weg) {
			t.Errorf("%q nicht entfernt: %s", weg, e)
		}
	}
	for _, bleibt := range []string{"141.805 km", "5.995 euro", "2012"} {
		if !strings.Contains(e, bleibt) {
			t.Errorf("%q entfernt: %s", bleibt, e)
		}
	}
}

func TestAnzeigeText(t *testing.T) {
	an := anzeige.Anzeige{Titel: "Ford Focus Wagon 1.6 Ti-VCT", PreisCent: 599500, PreisTyp: anzeige.PreisFest, PLZ: "6361", Ort: "Nuth", Land: "NL",
		Quelle: anzeige.Marktplaats, Beschreibung: "Distributieriem vervangen. Bel 06-12345678.",
		Fahrzeug: &anzeige.Fahrzeug{Marke: "Ford", ErstzulassungJahr: 2012, ErstzulassungMonat: 5, KmStand: 141802, NAP: true}}
	s := AnzeigeText(an, 31.4)
	for _, teil := range []string{"Preis: 5995 €", "Erstzulassung: 05/2012", "Kilometerstand: 141802", "31 km Luftlinie", "NAP", "[Telefon entfernt]"} {
		if !strings.Contains(s, teil) {
			t.Errorf("%q fehlt:\n%s", teil, s)
		}
	}
}

// Live-Tests: laufen nur mit Schlüssel in der Umgebung (GEMINI_API_KEY, ANTHROPIC_API_KEY,
// OPENAI_API_KEY), z. B. als Repository-Secret in GitHub Actions.
func TestLive(t *testing.T) {
	for _, a := range Anbieterliste {
		t.Run(string(a), func(t *testing.T) {
			sch, _ := SchluesselAusUmgebung(a)
			if sch == "" {
				t.Skipf("kein Schlüssel für %s in der Umgebung", a)
			}
			ctx, abbruch := context.WithTimeout(context.Background(), 8*time.Minute)
			defer abbruch()
			e := Einstellung{Anbieter: a, Schluessel: sch}
			liste, err := Modelle(ctx, e)
			if err != nil || len(liste) == 0 {
				t.Fatalf("Modelle: %v, %v", liste, err)
			}
			m, err := Neu(ctx, e)
			if err != nil {
				t.Fatal(err)
			}
			text, fehler, err := FuelleVorlage(ctx, m, "Ich suche einen Ford Focus Kombi, Benziner 1.6 Ti-VCT, Schaltgetriebe, "+
				"Baujahr 2010 bis 2016, höchstens 6000 Euro, bis 100 km um 6049 in den Niederlanden. Kein EcoBoost, kein PowerShift.")
			if err != nil {
				t.Fatal(err)
			}
			if len(fehler) > 0 {
				t.Fatalf("Vorlage mit Fehlern: %v\n%s", fehler, text)
			}
			erg, _ := vorlage.Lies(text)
			if erg.Auftrag.Art != auftrag.ArtAuto || erg.HeimatPLZ != "6049" || erg.Auftrag.Preis.SuchpreisCent != 600000 ||
				erg.Auftrag.Fahrzeug.Getriebe != "schaltung" || len(erg.Auftrag.Motor.Ausschluss) == 0 {
				t.Errorf("Vorlage unplausibel:\n%s", text)
			}
			b, err := BewerteAnzeige(ctx, m, "Zuverlässiger Benziner", anzeige.Anzeige{Titel: "Ford Focus Wagon 1.6 Ti-VCT Trend",
				PreisCent: 395000, PreisTyp: anzeige.PreisFest, Ort: "Gouderak", Land: "NL", Beschreibung: "NAP, 178.121 km, handgeschakeld.",
				Fahrzeug: &anzeige.Fahrzeug{Marke: "Ford", Modell: "Focus", ErstzulassungJahr: 2012, KmStand: 178121, Kraftstoff: "benzin"}}, 140)
			if err != nil {
				t.Fatal(err)
			}
			for _, zeile := range []string{"Motor:", "Zuverlässigkeit:", "Preis:", "Fazit:"} {
				if !strings.Contains(b, zeile) {
					t.Errorf("Bewertung ohne %q:\n%s", zeile, b)
				}
			}
		})
	}
}

func TestOhneSchluessel(t *testing.T) {
	if _, err := Neu(context.Background(), Einstellung{Anbieter: Google}); err != ErrKeinSchluessel {
		t.Errorf("ohne Schlüssel: %v", err)
	}
	if _, err := Neu(context.Background(), Einstellung{Anbieter: "x", Schluessel: "y"}); err == nil {
		t.Error("unbekannter Anbieter angenommen")
	}
}
