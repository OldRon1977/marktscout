package vorlage

import (
	"reflect"
	"strings"
	"testing"

	"github.com/OldRon1977/marktscout/internal/auftrag"
	"github.com/OldRon1977/marktscout/internal/preis"
)

func TestLeereVorlageIstLesbar(t *testing.T) {
	erg, fehler := Lies(Leer())
	if len(fehler) > 0 {
		t.Fatalf("leere Vorlage: %v", fehler)
	}
	a := erg.Auftrag
	if a.Art != auftrag.ArtAuto || !a.AutoScout24 || a.MaxSeiten != 4 || a.Suchbegriff != "" || len(a.Motor.Bevorzugt) != 0 {
		t.Errorf("leere Vorlage: %+v", a)
	}
	if !strings.Contains(Anleitung(), Leer()) || !strings.HasSuffix(Anleitung(), "Meine Suchbeschreibung:\n\n") {
		t.Error("Anleitung enthält die Vorlage nicht")
	}
}

// Antwort, wie ein Chat-Modell sie liefert: Text davor und danach, Vorlage im Codeblock,
// Einträge mit Kommentaren, Listen als Zeilen und als Komma-Liste.
const chatAntwort = "Hier ist die ausgefüllte Vorlage:\n\n```\n" + Kopf + `
art: auto
name: Zuverlässiger Benziner NL/DE
beschreibung: Zuverlässiger gebrauchter Benziner, Kombi bevorzugt,
  Saugmotor ohne Turbo, Schaltgetriebe, maximal 6000 Euro.
suchbegriffe: ford focus, toyota avensis, mazda 6
heimat: NL 6049
max_entfernung_km: 100
autoscout24: ja
orte_de: 41372 +80
orte_nl:
  - 6049 100
preis_max: 6.000 €
preis_min:
preis_toleranz: 5 %
kraftstoff: benzin
getriebe: schaltung
erstzulassung: 2010-2016
km_max: 230000
aufbau: kombi, suv, fliessheck
motor_bevorzugt:
  - Ford 1.6 Ti-VCT        # kein EcoBoost
  - Toyota 1.6/1.8 Valvematic/VVT-i
  - Mazda 1.8/2.0 MZR/Skyactiv
nur_bevorzugte_motoren: nein
motor_ausschliessen: EcoBoost, PureTech, THP, TSI, PowerShift
pluspunkte: Zahnriemen neu, distributieriem vervangen, Scheckheft, NAP
pflichtwoerter:
ausschlusswoerter: Motorschaden, motorschade
intervall_min: 60
seiten_je_ort: 2
ki_bewertung: ja
` + "```\n\nViel Erfolg bei der Suche."

func TestChatAntwortLesen(t *testing.T) {
	erg, fehler := Lies(chatAntwort)
	if len(fehler) > 0 {
		t.Fatalf("Fehler: %v", fehler)
	}
	a := erg.Auftrag
	if a.Suchbegriff != "ford focus, toyota avensis, mazda 6" || len(a.Suchbegriffe()) != 3 {
		t.Errorf("Suchbegriffe %q", a.Suchbegriff)
	}
	if !strings.Contains(a.Beschreibung, "\nSaugmotor ohne Turbo") {
		t.Errorf("Beschreibung %q", a.Beschreibung)
	}
	if erg.HeimatLand != "NL" || erg.HeimatPLZ != "6049" || a.MaxEntfernungKm != 100 || !a.AutoScout24 {
		t.Errorf("Heimat %s %s, %d km, AS24 %v", erg.HeimatLand, erg.HeimatPLZ, a.MaxEntfernungKm, a.AutoScout24)
	}
	if len(erg.OrteDE) != 1 || erg.OrteDE[0].Text != "41372" || erg.OrteDE[0].RadiusKm != 80 {
		t.Errorf("orte_de %+v", erg.OrteDE)
	}
	if len(a.OrteNL) != 1 || a.OrteNL[0].Postleitzahl != "6049" || a.OrteNL[0].RadiusKm != 100 {
		t.Errorf("orte_nl %+v", a.OrteNL)
	}
	if a.Preis.SuchpreisCent != 600000 || a.Preis.ToleranzWert != 5 || a.Preis.ToleranzArt != preis.Prozent {
		t.Errorf("Preis %+v", a.Preis)
	}
	f := a.Fahrzeug
	if !reflect.DeepEqual(f.Kraftstoff, []string{"benzin"}) || f.Getriebe != "schaltung" || f.EZVon != 2010 || f.EZBis != 2016 ||
		f.KmMax != 230000 || len(f.Aufbau) != 3 {
		t.Errorf("Fahrzeug %+v", f)
	}
	if len(a.Motor.Bevorzugt) != 3 || a.Motor.Bevorzugt[0] != "Ford 1.6 Ti-VCT" || len(a.Motor.Ausschluss) != 5 || len(a.Motor.Pluspunkte) != 4 {
		t.Errorf("Motor %+v", a.Motor)
	}
	if a.IntervallMin != 60 || a.MaxSeiten != 2 || !a.KIBewertung || len(a.Ausschluss) != 2 {
		t.Errorf("Ausführung: %d min, %d Seiten, KI %v, Ausschluss %v", a.IntervallMin, a.MaxSeiten, a.KIBewertung, a.Ausschluss)
	}
}

func TestHinUndZurueck(t *testing.T) {
	erg, fehler := Lies(chatAntwort)
	if len(fehler) > 0 {
		t.Fatal(fehler)
	}
	a := erg.Auftrag
	a.Heimat = &auftrag.Heimat{Land: erg.HeimatLand, PLZ: erg.HeimatPLZ, Name: "6049", Lat: 51.18, Lon: 5.96}
	a.OrteDE = []auftrag.OrtDE{{ID: "1184", Name: "41372 Niederkrüchten", RadiusKm: 80}}
	if err := a.Pruefe(); err != nil {
		t.Fatal(err)
	}
	text := Schreibe(a)
	zurueck, fehler := Lies(text)
	if len(fehler) > 0 {
		t.Fatalf("eigene Ausgabe nicht lesbar: %v\n%s", fehler, text)
	}
	b := zurueck.Auftrag
	b.Heimat, b.OrteDE = a.Heimat, a.OrteDE
	if err := b.Pruefe(); err != nil {
		t.Fatal(err)
	}
	if zurueck.OrteDE[0].Text != "41372" || zurueck.HeimatPLZ != "6049" {
		t.Errorf("Orte: %+v, Heimat %s", zurueck.OrteDE, zurueck.HeimatPLZ)
	}
	if !reflect.DeepEqual(a, b) {
		t.Errorf("Hin und zurück verschieden:\n%+v\n%+v", a, b)
	}
}

func TestFehlerMitZeilennummer(t *testing.T) {
	text := Kopf + `
art: auto
getriebe: halbautomatisch
farbe: rot
erstzulassung: ab 2010
autoscout24: vielleicht
Das ist keine Zeile der Vorlage
km_max: viele
`
	_, fehler := Lies(text)
	erwartet := map[int]string{3: "Getriebe", 4: "unbekannt", 5: "erstzulassung", 6: "ja oder nein", 7: "kein Feld", 8: "keine Zahl"}
	gefunden := map[int]bool{}
	for _, f := range fehler {
		if teil, ok := erwartet[f.Zeile]; ok && strings.Contains(f.Text, teil) {
			gefunden[f.Zeile] = true
		}
	}
	if len(gefunden) != len(erwartet) {
		t.Errorf("Fehler %v, erwartet Zeilen %v", fehler, erwartet)
	}
}
