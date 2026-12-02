// Package auftrag beschreibt einen gespeicherten Suchauftrag.
package auftrag

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/OldRon1977/marktscout/internal/fahrzeug"
	"github.com/OldRon1977/marktscout/internal/marktplaats"
	"github.com/OldRon1977/marktscout/internal/preis"
	"github.com/OldRon1977/marktscout/internal/textpruefung"
)

// OrtDE ist ein Suchort bei kleinanzeigen.de.
type OrtDE struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	RadiusKm int    `json:"radiusKm"`
}

// OrtNL ist ein Suchort bei marktplaats.nl.
type OrtNL struct {
	Postleitzahl string `json:"postleitzahl"`
	RadiusKm     int    `json:"radiusKm"`
}

// Arten eines Suchauftrags.
const (
	ArtAllgemein = "allgemein"
	ArtAuto      = "auto"
)

// Heimat ist der Ort, von dem aus Entfernungen als Luftlinie berechnet werden.
type Heimat struct {
	Land string  `json:"land"` // DE | NL
	PLZ  string  `json:"plz"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

// Gesetzt meldet, ob Koordinaten vorliegen.
func (h *Heimat) Gesetzt() bool { return h != nil && (h.Lat != 0 || h.Lon != 0) }

// Auftrag ist ein Suchauftrag.
type Auftrag struct {
	ID              int64              `json:"id"`
	Name            string             `json:"name"`
	Suchbegriff     string             `json:"suchbegriff"`
	OrteDE          []OrtDE            `json:"orteDE"`
	OrteNL          []OrtNL            `json:"orteNL"`
	Pflicht         []string           `json:"pflicht"`
	Ausschluss      []string           `json:"ausschluss"`
	AusschlussModus textpruefung.Modus `json:"ausschlussModus"`
	StandardAktiv   bool               `json:"standardAktiv"`
	StandardModus   textpruefung.Modus `json:"standardModus"`
	Preis           preis.Regel        `json:"preis"`
	IntervallMin    int                `json:"intervallMin"` // 0 = keine Zeitsteuerung
	MaxSeiten       int                `json:"maxSeiten"`    // je Ort und Seite

	Art             string               `json:"art"` // allgemein | auto
	Heimat          *Heimat              `json:"heimat,omitempty"`
	MaxEntfernungKm int                  `json:"maxEntfernungKm"` // Luftlinie ab Heimat, 0 = ohne Grenze
	AutoScout24     bool                 `json:"autoscout24"`     // Suche um die Heimat, Umkreis = MaxEntfernungKm
	Fahrzeug        fahrzeug.Filter      `json:"fahrzeug"`
	Motor           fahrzeug.MotorRegeln `json:"motor"`
	Beschreibung    string               `json:"beschreibung"` // Suchbeschreibung in eigenen Worten (für die KI-Bewertung)
	KIBewertung     bool                 `json:"kiBewertung"`  // neue sichtbare Anzeigen nach dem Lauf vom Sprachmodell bewerten
	LetzterLauf     *time.Time           `json:"letzterLauf"`
	LetzterFehler   string               `json:"letzterFehler"`
}

// Grenzen für Eingaben.
const (
	MaxRadiusKm       = 200
	MinIntervallMin   = 10
	StandardMaxSeiten = 4
)

// Neu liefert einen Auftrag mit Standardwerten.
func Neu() Auftrag {
	return Auftrag{
		AusschlussModus: textpruefung.Titel,
		StandardAktiv:   true,
		StandardModus:   textpruefung.Titel,
		Preis:           preis.Regel{ToleranzArt: preis.Prozent},
		MaxSeiten:       StandardMaxSeiten,
		Art:             ArtAllgemein,
	}
}

// IstAuto meldet, ob der Auftrag Autos sucht.
func (a Auftrag) IstAuto() bool { return a.Art == ArtAuto }

// Suchbegriffe liefert die durch Komma getrennten Suchbegriffe. Bei Autoaufträgen
// ohne Suchbegriff ist das Ergebnis ein leerer Begriff (Suche nur über die Filter).
func (a Auftrag) Suchbegriffe() []string {
	var aus []string
	for _, t := range strings.Split(a.Suchbegriff, ",") {
		if t = strings.Join(strings.Fields(t), " "); t != "" {
			aus = append(aus, t)
		}
	}
	if len(aus) == 0 && a.IstAuto() {
		return []string{""}
	}
	return aus
}

// Regeln liefert die Regeln für die Textprüfung.
func (a Auftrag) Regeln() textpruefung.Regeln {
	sb := ""
	if t := a.Suchbegriffe(); len(t) == 1 && !a.IstAuto() {
		sb = t[0]
	}
	return textpruefung.Regeln{
		Suchbegriff:     sb,
		Pflicht:         a.Pflicht,
		Ausschluss:      a.Ausschluss,
		AusschlussModus: a.AusschlussModus,
		StandardAktiv:   a.StandardAktiv,
		StandardModus:   a.StandardModus,
	}
}

func modusGueltig(m textpruefung.Modus) bool {
	return m == textpruefung.Markieren || m == textpruefung.Titel || m == textpruefung.Hart
}

func liste(ws []string) []string {
	var aus []string
	gesehen := map[string]bool{}
	for _, w := range ws {
		w = strings.TrimSpace(w)
		if w != "" && !gesehen[strings.ToLower(w)] {
			gesehen[strings.ToLower(w)] = true
			aus = append(aus, w)
		}
	}
	return aus
}

// Pruefe bereinigt Eingaben und meldet ungültige Angaben.
func (a *Auftrag) Pruefe() error {
	var fehler []string
	a.Name = strings.TrimSpace(a.Name)
	a.Suchbegriff = strings.Join(a.Suchbegriffe(), ", ")
	a.Pflicht, a.Ausschluss = liste(a.Pflicht), liste(a.Ausschluss)
	a.Beschreibung = strings.TrimSpace(a.Beschreibung)
	if a.Art == "" {
		a.Art = ArtAllgemein
	}
	if a.Art != ArtAllgemein && a.Art != ArtAuto {
		fehler = append(fehler, "Art: allgemein oder auto")
	}
	if a.Name == "" {
		a.Name = a.Suchbegriff
	}
	if a.Name == "" && a.IstAuto() {
		a.Name = "Autosuche"
	}
	if a.Suchbegriff == "" && !a.IstAuto() {
		fehler = append(fehler, "Suchbegriff fehlt")
	}
	if !a.IstAuto() {
		a.AutoScout24 = false
		a.Fahrzeug = fahrzeug.Filter{}
		a.Motor = fahrzeug.MotorRegeln{}
	}
	fehler = append(fehler, a.Fahrzeug.Pruefe()...)
	a.Motor.Bevorzugt = liste(a.Motor.Bevorzugt)
	a.Motor.Ausschluss = liste(a.Motor.Ausschluss)
	a.Motor.Pluspunkte = liste(a.Motor.Pluspunkte)
	for _, r := range a.Motor.Bevorzugt {
		if err := fahrzeug.PruefeRegel(r); err != nil {
			fehler = append(fehler, err.Error())
		}
	}
	if a.Heimat != nil && !a.Heimat.Gesetzt() {
		a.Heimat = nil
	}
	if a.MaxEntfernungKm < 0 || a.MaxEntfernungKm > 1000 {
		fehler = append(fehler, "Entfernung höchstens 1000 km")
	}
	if a.MaxEntfernungKm > 0 && a.Heimat == nil {
		fehler = append(fehler, "Entfernungsgrenze braucht einen Heimatort")
	}
	if a.AutoScout24 && (a.Heimat == nil || a.MaxEntfernungKm <= 0 || a.MaxEntfernungKm > MaxRadiusKm) {
		fehler = append(fehler, fmt.Sprintf("AutoScout24 braucht Heimatort und Entfernung 1–%d km", MaxRadiusKm))
	}
	if len(a.OrteDE) == 0 && len(a.OrteNL) == 0 && !a.AutoScout24 {
		fehler = append(fehler, "mindestens ein Ort nötig")
	}
	for i, o := range a.OrteDE {
		if o.ID == "" {
			fehler = append(fehler, fmt.Sprintf("Ort %q: nicht aus den Vorschlägen gewählt", o.Name))
		}
		if o.RadiusKm < 1 || o.RadiusKm > MaxRadiusKm {
			fehler = append(fehler, fmt.Sprintf("Ort %q: Umkreis 1–%d km", o.Name, MaxRadiusKm))
		}
		a.OrteDE[i].Name = strings.TrimSpace(o.Name)
	}
	for i, o := range a.OrteNL {
		p, err := marktplaats.NormalisierePostleitzahl(o.Postleitzahl)
		if err != nil {
			fehler = append(fehler, fmt.Sprintf("Postleitzahl %q ungültig", o.Postleitzahl))
		}
		a.OrteNL[i].Postleitzahl = p
		if o.RadiusKm < 1 || o.RadiusKm > MaxRadiusKm {
			fehler = append(fehler, fmt.Sprintf("Postleitzahl %s: Umkreis 1–%d km", o.Postleitzahl, MaxRadiusKm))
		}
	}
	if !modusGueltig(a.AusschlussModus) || !modusGueltig(a.StandardModus) {
		fehler = append(fehler, "Modus für Ausschlusswörter ungültig")
	}
	p := a.Preis
	if p.SuchpreisCent < 0 || p.MindestpreisCent < 0 || p.ToleranzWert < 0 || p.VBProzent < 0 || p.VBProzent >= 100 {
		fehler = append(fehler, "Preisangaben ungültig")
	}
	if p.ToleranzArt != preis.Prozent && p.ToleranzArt != preis.Euro {
		fehler = append(fehler, "Toleranz: Prozent oder Euro")
	}
	if p.SuchpreisCent > 0 && p.MindestpreisCent > p.SuchpreisCent {
		fehler = append(fehler, "Mindestpreis über Suchpreis")
	}
	if a.IntervallMin != 0 && a.IntervallMin < MinIntervallMin {
		fehler = append(fehler, fmt.Sprintf("Intervall mindestens %d Minuten", MinIntervallMin))
	}
	if a.MaxSeiten < 1 || a.MaxSeiten > 20 {
		fehler = append(fehler, "Seiten je Ort: 1–20")
	}
	if len(fehler) > 0 {
		return errors.New(strings.Join(fehler, "; "))
	}
	return nil
}
