package fahrzeug

import (
	"math"
	"strings"
	"testing"

	"github.com/OldRon1977/marktscout/internal/anzeige"
)

// Eingaben sind Werte, wie sie kleinanzeigen.de, marktplaats.nl und AutoScout24 liefern.

func TestVereinheitlichung(t *testing.T) {
	kraftstoff := map[string]string{
		"Benzin": "benzin", "Benzine": "benzin", "Diesel": "diesel", "Elektro/Benzin": "hybrid",
		"Hybride Elektrisch/Benzine": "hybrid", "Elektrisch": "elektro", "Elektro": "elektro",
		"Autogas (LPG)": "lpg", "LPG": "lpg", "CNG (Aardgas)": "cng", "Erdgas (CNG)": "cng", "Waterstof": "sonstige", "": "",
	}
	for in, soll := range kraftstoff {
		if ist := Kraftstoff(in); ist != soll {
			t.Errorf("Kraftstoff(%q) = %q, erwartet %q", in, ist, soll)
		}
	}
	getriebe := map[string]string{"Schaltgetriebe": "schaltung", "Manuell": "schaltung", "Handgeschakeld": "schaltung",
		"Automatik": "automatik", "Automaat": "automatik", "Halbautomatik": "automatik", "": ""}
	for in, soll := range getriebe {
		if ist := GetriebeArt(in); ist != soll {
			t.Errorf("GetriebeArt(%q) = %q, erwartet %q", in, ist, soll)
		}
	}
	aufbau := map[string]string{"Kombi": "kombi", "Stationwagon": "kombi", "SUV of Terreinwagen": "suv", "SUV/Geländewagen/Pickup": "suv",
		"Hatchback": "fliessheck", "Hatchback (3/5-deurs)": "fliessheck", "Kleinwagen": "kleinwagen", "Limousine": "limousine",
		"Sedan": "limousine", "MPV": "van", "Van/Kleinbus": "van", "Cabriolet": "cabrio", "Coupé": "coupe", "Overige carrosserieën": "sonstige"}
	for in, soll := range aufbau {
		if ist := AufbauArt(in); ist != soll {
			t.Errorf("AufbauArt(%q) = %q, erwartet %q", in, ist, soll)
		}
	}
	zahlen := map[string]int{"107.071 km": 107071, "1596 cc": 1596, "139 pk": 139, "1.765 kg": 1765, "1.596 cm³": 1596, "125 PS": 125, "": 0}
	for in, soll := range zahlen {
		if ist := Zahl(in); ist != soll {
			t.Errorf("Zahl(%q) = %d, erwartet %d", in, ist, soll)
		}
	}
	ez := map[string][2]int{"EZ 03/2013": {2013, 3}, "06-2011": {2011, 6}, "November 2014": {2014, 11}, "2012": {2012, 0}, "02/2015": {2015, 2}}
	for in, soll := range ez {
		j, m := Erstzulassung(in)
		if j != soll[0] || m != soll[1] {
			t.Errorf("Erstzulassung(%q) = %d/%d, erwartet %d/%d", in, m, j, soll[1], soll[0])
		}
	}
}

func TestFilter(t *testing.T) {
	f := Filter{Kraftstoff: []string{"Benzin"}, Getriebe: "schaltung", EZVon: 2010, EZBis: 2016, KmMax: 220000, Aufbau: []string{"kombi", "fliessheck"}}
	if fehler := f.Pruefe(); len(fehler) > 0 {
		t.Fatal(fehler)
	}
	if f.Kraftstoff[0] != "benzin" {
		t.Errorf("Kraftstoff nicht vereinheitlicht: %v", f.Kraftstoff)
	}
	passt := &anzeige.Fahrzeug{Kraftstoff: "benzin", Getriebe: "schaltung", ErstzulassungJahr: 2012, KmStand: 178121, Aufbau: "kombi"}
	if ok, g := f.Passt(passt); !ok {
		t.Errorf("passendes Fahrzeug abgelehnt: %v", g)
	}
	// Seiten ohne Fließheck-Angabe führen Fließhecks als Kleinwagen.
	if ok, _ := f.Passt(&anzeige.Fahrzeug{Aufbau: "kleinwagen"}); !ok {
		t.Error("Kleinwagen bei Filter Fließheck abgelehnt")
	}
	// Unbekannte Werte gelten als passend.
	if ok, _ := f.Passt(&anzeige.Fahrzeug{}); !ok {
		t.Error("Fahrzeug ohne Angaben abgelehnt")
	}
	falsch := []*anzeige.Fahrzeug{
		{Kraftstoff: "diesel"}, {Getriebe: "automatik"}, {ErstzulassungJahr: 2009}, {ErstzulassungJahr: 2017},
		{KmStand: 386854}, {Aufbau: "suv"},
	}
	for _, fz := range falsch {
		if ok, g := f.Passt(fz); ok || len(g) != 1 {
			t.Errorf("%+v: passt=%v, Gründe %v", *fz, ok, g)
		}
	}
	ungueltig := Filter{Kraftstoff: []string{"kerosin"}, Getriebe: "halbautomatisch", EZVon: 2016, EZBis: 2010, Aufbau: []string{"panzer"}}
	if fehler := ungueltig.Pruefe(); len(fehler) != 4 {
		t.Errorf("erwartet 4 Fehler, erhalten %v", fehler)
	}
	egal := Filter{Getriebe: "egal"}
	if fehler := egal.Pruefe(); len(fehler) > 0 || egal.Getriebe != "" || !egal.Leer() {
		t.Errorf("Getriebe „egal“: %v, %q", fehler, egal.Getriebe)
	}
}

func TestLuftlinie(t *testing.T) {
	// Roermond (51.194, 5.987) – Venlo (51.370, 6.172): rund 23 km
	km := LuftlinieKm(51.194, 5.987, 51.370, 6.172)
	if math.Abs(km-23.3) > 1 {
		t.Errorf("Roermond–Venlo %.1f km", km)
	}
	if LuftlinieKm(51, 6, 51, 6) != 0 {
		t.Error("gleicher Punkt nicht 0 km")
	}
}

func TestMotorRegeln(t *testing.T) {
	m := MotorRegeln{
		Bevorzugt:  []string{"Ford Focus 1.6 Ti-VCT/TIVCT 105ps/125ps", "Toyota 1.6/1.8 Valvematic/VVT-i 2009-2018"},
		Ausschluss: []string{"EcoBoost", "PowerShift", "PureTech"},
		Pluspunkte: []string{"Zahnriemen neu", "distributieriem vervangen", "Scheckheftgepflegt"},
	}
	// Titel und Text wie in Anzeigen von marktplaats.nl und kleinanzeigen.de
	focus := m.Bewerte("Ford Focus Wagon 1.6 Ti-VCT Trend", "Distributieriem vervangen bij 141.805 km. Geen PowerShift, handgeschakeld.",
		&anzeige.Fahrzeug{Marke: "Ford", Modell: "Focus", LeistungPS: 105, HubraumCcm: 1596})
	if focus.Stufe != Bevorzugt || focus.Ausblenden {
		t.Errorf("Focus Ti-VCT: %+v", focus)
	}
	if len(focus.Plus) != 1 || focus.Plus[0] != "distributieriem vervangen" {
		t.Errorf("Pluspunkte %v", focus.Plus)
	}
	// Hubraum aus den Fahrzeugdaten, Leistung im Text als „pk“
	avensis := m.Bewerte("Toyota Avensis Wagon VVT-i 147pk", "", &anzeige.Fahrzeug{Marke: "Toyota", HubraumCcm: 1798, ErstzulassungJahr: 2012})
	if avensis.Stufe != Bevorzugt {
		t.Errorf("Avensis: %+v", avensis)
	}
	// Baujahr außerhalb der Regel
	alt := m.Bewerte("Toyota Corolla 1.6 VVT-i", "", &anzeige.Fahrzeug{ErstzulassungJahr: 2004})
	if alt.Stufe != Unbekannt {
		t.Errorf("Corolla 2004: %+v", alt)
	}
	// Ausschlusswort im Titel blendet aus
	eco := m.Bewerte("Ford Focus 1.0 EcoBoost Titanium", "", &anzeige.Fahrzeug{Marke: "Ford"})
	if eco.Stufe != Ausgeschlossen || !eco.Ausblenden || len(eco.Fundstellen) != 1 {
		t.Errorf("EcoBoost im Titel: %+v", eco)
	}
	// Ausschlusswort in der Motorbezeichnung der Seite blendet aus
	tourneo := m.Bewerte("Ford Tourneo", "", &anzeige.Fahrzeug{Marke: "Ford", Motor: "1.0 EcoBoost Trend"})
	if !tourneo.Ausblenden {
		t.Errorf("EcoBoost in Motorbezeichnung: %+v", tourneo)
	}
	// Ausschlusswort nur im Text: markiert, nicht ausgeblendet
	text := m.Bewerte("Peugeot 308 SW", "Motor: 1.2 PureTech, Zahnriemen neu.", nil)
	if text.Ausblenden || len(text.Ausschluss) != 1 || len(text.Plus) != 1 {
		t.Errorf("PureTech im Text: %+v", text)
	}
	// Nur bevorzugte Motoren
	m.NurBevorzugte = true
	if e := m.Bewerte("Opel Astra 1.4", "", nil); !e.Ausblenden || !strings.Contains(e.Grund, "nicht in der bevorzugten") {
		t.Errorf("NurBevorzugte: %+v", e)
	}
	if err := PruefeRegel("Ford 2016-2010"); err == nil {
		t.Error("Baujahre rückwärts nicht erkannt")
	}
}
