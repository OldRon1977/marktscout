package autoscout24

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/OldRon1977/marktscout/internal/abruf"
	"github.com/OldRon1977/marktscout/internal/anzeige"
	"github.com/OldRon1977/marktscout/internal/fahrzeug"
)

// Live-Tests gegen autoscout24.de/.nl. Geprüft werden Struktur und Plausibilität.

func anbindung() *Anbindung { return Neu(abruf.Standard(nil)) }

func ctx(t *testing.T) context.Context {
	c, abbruch := context.WithTimeout(context.Background(), 4*time.Minute)
	t.Cleanup(abbruch)
	return c
}

// Roermond/Herten liegt bei 51,18° N, 5,96° O.
const heimatLat, heimatLon = 51.18, 5.96

func TestOrtung(t *testing.T) {
	a := anbindung()
	nl, err := a.Ortung(ctx(t), "NL", "6049")
	if err != nil {
		t.Fatal(err)
	}
	if fahrzeug.LuftlinieKm(nl.Lat, nl.Lon, heimatLat, heimatLon) > 5 {
		t.Errorf("NL 6049 liegt bei %.4f, %.4f", nl.Lat, nl.Lon)
	}
	de, err := a.Ortung(ctx(t), "DE", "41372")
	if err != nil {
		t.Fatal(err)
	}
	// Niederkrüchten liegt etwa 12 km östlich von Roermond.
	if d := fahrzeug.LuftlinieKm(de.Lat, de.Lon, heimatLat, heimatLon); d < 5 || d > 25 {
		t.Errorf("DE 41372 liegt %.1f km von Roermond (%.4f, %.4f)", d, de.Lat, de.Lon)
	}
	if _, err := a.Ortung(ctx(t), "NL", "60"); !errors.Is(err, ErrOrt) {
		t.Errorf("ungültige Postleitzahl: %v", err)
	}
}

func TestSucheMitFiltern(t *testing.T) {
	a := anbindung()
	f := fahrzeug.Filter{Kraftstoff: []string{"benzin"}, Getriebe: "schaltung", EZVon: 2010, EZBis: 2016, Aufbau: []string{"kombi", "fliessheck"}}
	erg, err := a.Suche(ctx(t), Suche{Suchbegriff: "ford focus", Lat: heimatLat, Lon: heimatLon, RadiusKm: 100,
		PreisMax: 8000, Filter: f, MaxSeiten: 2})
	if err != nil {
		t.Fatal(err)
	}
	if erg.Gesamt < 10 || len(erg.Anzeigen) < 10 {
		t.Fatalf("zu wenige Treffer: gesamt %d, gelesen %d", erg.Gesamt, len(erg.Anzeigen))
	}
	laender := map[string]int{}
	for _, an := range erg.Anzeigen {
		fz := an.Fahrzeug
		if an.ID == "" || !strings.HasPrefix(an.URL, Basis+"/angebote/") || an.Ort == "" || fz == nil {
			t.Fatalf("Anzeige unvollständig: %+v", an)
		}
		laender[an.Land]++
		if fz.Marke != "Ford" || fz.Modell != "Focus" {
			t.Errorf("%s: %s %s", an.ID, fz.Marke, fz.Modell)
		}
		if fz.Kraftstoff != "benzin" || fz.Getriebe != "schaltung" {
			t.Errorf("%s: %s, %s", an.ID, fz.Kraftstoff, fz.Getriebe)
		}
		if fz.ErstzulassungJahr < 2010 || fz.ErstzulassungJahr > 2016 {
			t.Errorf("%s: Erstzulassung %d", an.ID, fz.ErstzulassungJahr)
		}
		if an.PreisTyp == anzeige.PreisFest && an.PreisCent > 800000 {
			t.Errorf("%s: Preis %d Cent", an.ID, an.PreisCent)
		}
		if an.EntfernungKm < 0 || an.EntfernungKm > 105 {
			t.Errorf("%s: Entfernung %.0f km", an.ID, an.EntfernungKm)
		}
		if fz.KmStand <= 0 {
			t.Errorf("%s: Kilometerstand fehlt", an.ID)
		}
	}
	if laender["DE"] == 0 || laender["NL"] == 0 {
		t.Errorf("Treffer je Land: %v", laender)
	}

	// Getriebefilter in die Gegenrichtung: In dieser Preisklasse überwiegen Schaltwagen,
	// ohne wirksamen Filter wären welche dabei.
	auto, err := a.Suche(ctx(t), Suche{Lat: heimatLat, Lon: heimatLon, RadiusKm: 50, PreisMax: 6000,
		Filter: fahrzeug.Filter{Getriebe: "automatik"}, MaxSeiten: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(auto.Anzeigen) < 10 {
		t.Fatalf("Automatik: %d Treffer", len(auto.Anzeigen))
	}
	for _, an := range auto.Anzeigen {
		if an.Fahrzeug.Getriebe != "automatik" {
			t.Errorf("%s: Getriebe %q bei Filter Automatik", an.ID, an.Fahrzeug.Getriebe)
		}
	}

	// Detailseite der ersten Anzeige
	d, err := a.Detail(ctx(t), erg.Anzeigen[0].URL)
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != anzeige.StatusAktiv || !d.BeschreibungVollstaendig || d.Lat == 0 || d.Lon == 0 || d.Fahrzeug == nil {
		t.Fatalf("Detailseite: %+v", d)
	}
	if d.Fahrzeug.HubraumCcm < 800 || d.Fahrzeug.LeistungPS < 60 || d.Fahrzeug.Aufbau == "" {
		t.Errorf("Detail-Fahrzeugdaten: %+v", *d.Fahrzeug)
	}
	if km := fahrzeug.LuftlinieKm(heimatLat, heimatLon, d.Lat, d.Lon); km > 105 {
		t.Errorf("Koordinaten der Detailseite %.0f km entfernt", km)
	}
}

func TestUnbekanntesModellUndGeloeschteAnzeige(t *testing.T) {
	a := anbindung()
	_, err := a.Suche(ctx(t), Suche{Suchbegriff: "gibtsnicht keinmodell", Lat: heimatLat, Lon: heimatLon, RadiusKm: 50, MaxSeiten: 1})
	if !errors.Is(err, ErrModell) {
		t.Errorf("unbekanntes Modell: %v", err)
	}
	// Nicht vorhandene Kennung: Die Seite leitet auf eine Ergebnisliste um.
	d, err := a.Detail(ctx(t), Basis+"/angebote/ford-focus-benzin-00000000-0000-0000-0000-000000000000")
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != anzeige.StatusGeloescht {
		t.Errorf("Status %q, erwartet gelöscht", d.Status)
	}
}

func TestSuchURL(t *testing.T) {
	u := SuchURL(Suche{Suchbegriff: "Mazda 6", Lat: 51.18, Lon: 5.96, RadiusKm: 80, PreisMax: 6000,
		Filter: fahrzeug.Filter{Kraftstoff: []string{"benzin", "hybrid"}, Getriebe: "schaltung", Aufbau: []string{"kombi", "suv"}, KmMax: 200000}}, 2)
	for _, teil := range []string{"/lst/mazda/mazda6?", "fuel=B%2C2%2C3", "gear=M", "body=5%2C4", "kmto=200000", "priceto=6000", "zipr=80", "page=2", "cy=D%2CNL"} {
		if !strings.Contains(u, teil) {
			t.Errorf("%s fehlt in %s", teil, u)
		}
	}
	// „sonstige“ ist nicht abbildbar: kein Filter auf der Seite, Prüfung danach im Programm.
	u = SuchURL(Suche{Lat: 51, Lon: 6, RadiusKm: 10, Filter: fahrzeug.Filter{Kraftstoff: []string{"benzin", "sonstige"}}}, 1)
	if strings.Contains(u, "fuel=") || strings.Contains(u, "page=") || !strings.HasPrefix(u, Basis+"/lst?") {
		t.Errorf("URL %s", u)
	}
}
