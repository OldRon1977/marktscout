// Package anzeige enthält die gemeinsamen Datentypen beider Seitenanbindungen.
package anzeige

// Quelle bezeichnet die Seite, von der eine Anzeige stammt.
type Quelle string

const (
	Kleinanzeigen Quelle = "kleinanzeigen"
	Marktplaats   Quelle = "marktplaats"
	AutoScout24   Quelle = "autoscout24"
)

// Gueltig meldet, ob q eine bekannte Quelle ist.
func (q Quelle) Gueltig() bool { return q == Kleinanzeigen || q == Marktplaats || q == AutoScout24 }

// PreisTyp beschreibt, wie der Preis einer Anzeige zu verstehen ist.
type PreisTyp string

const (
	PreisFest        PreisTyp = "fest"        // Festpreis
	PreisVB          PreisTyp = "vb"          // Verhandlungsbasis mit Betrag
	PreisVBOhne      PreisTyp = "vb_ohne"     // Verhandlungsbasis ohne Betrag
	PreisVerschenken PreisTyp = "verschenken" // zu verschenken
	PreisOhne        PreisTyp = "ohne"        // kein Preis (auf Anfrage, siehe Beschreibung)
)

// HatBetrag meldet, ob der Preistyp einen auswertbaren Betrag trägt.
func (p PreisTyp) HatBetrag() bool { return p == PreisFest || p == PreisVB }

// Status einer Anzeige auf der Seite.
type Status string

const (
	StatusAktiv      Status = "aktiv"
	StatusReserviert Status = "reserviert"
	StatusGeloescht  Status = "geloescht"
)

// Anzeige ist eine Anzeige, wie sie aus Suche oder Detailseite gelesen wurde.
type Anzeige struct {
	Quelle                   Quelle    `json:"quelle"`
	ID                       string    `json:"id"`
	URL                      string    `json:"url"`
	Titel                    string    `json:"titel"`
	Beschreibung             string    `json:"beschreibung"`
	BeschreibungVollstaendig bool      `json:"beschreibungVollstaendig"`
	PreisCent                int64     `json:"preisCent"`
	PreisTyp                 PreisTyp  `json:"preisTyp"`
	Ort                      string    `json:"ort"`
	PLZ                      string    `json:"plz"`
	Land                     string    `json:"land"`
	Lat                      float64   `json:"lat"`
	Lon                      float64   `json:"lon"`
	EntfernungKm             float64   `json:"entfernungKm"` // -1 = unbekannt
	BildURL                  string    `json:"bildUrl"`
	Eingestellt              string    `json:"eingestellt"`
	Status                   Status    `json:"status"`
	Hervorgehoben            bool      `json:"hervorgehoben"`
	Fahrzeug                 *Fahrzeug `json:"fahrzeug,omitempty"`
}

// Fahrzeug enthält die Fahrzeugdaten einer Autoanzeige in einheitlicher Form.
// Leere Felder und 0 bedeuten „unbekannt“.
type Fahrzeug struct {
	Marke              string   `json:"marke,omitempty"`
	Modell             string   `json:"modell,omitempty"`
	Motor              string   `json:"motor,omitempty"` // Motor- oder Versionsbezeichnung der Seite
	ErstzulassungJahr  int      `json:"ezJahr,omitempty"`
	ErstzulassungMonat int      `json:"ezMonat,omitempty"`
	KmStand            int      `json:"km,omitempty"`
	Kraftstoff         string   `json:"kraftstoff,omitempty"` // siehe fahrzeug.Kraftstoffe
	Getriebe           string   `json:"getriebe,omitempty"`   // schaltung | automatik
	Aufbau             string   `json:"aufbau,omitempty"`     // siehe fahrzeug.Aufbauten
	LeistungPS         int      `json:"ps,omitempty"`
	HubraumCcm         int      `json:"ccm,omitempty"`
	LeergewichtKg      int      `json:"leergewicht,omitempty"`
	NAP                bool     `json:"nap,omitempty"`      // niederländischer Kilometernachweis
	Merkmale           []string `json:"merkmale,omitempty"` // z. B. „Scheckheftgepflegt“, „Zahnriemen gewechselt 03/2025“
}

// Ergaenze übernimmt Felder aus n, die gesetzt sind; Merkmale werden zusammengeführt.
func (f *Fahrzeug) Ergaenze(n *Fahrzeug) {
	if n == nil {
		return
	}
	setzeText := func(z *string, v string) {
		if v != "" {
			*z = v
		}
	}
	setzeZahl := func(z *int, v int) {
		if v > 0 {
			*z = v
		}
	}
	setzeText(&f.Marke, n.Marke)
	setzeText(&f.Modell, n.Modell)
	setzeText(&f.Motor, n.Motor)
	setzeText(&f.Kraftstoff, n.Kraftstoff)
	setzeText(&f.Getriebe, n.Getriebe)
	setzeText(&f.Aufbau, n.Aufbau)
	setzeZahl(&f.ErstzulassungJahr, n.ErstzulassungJahr)
	setzeZahl(&f.ErstzulassungMonat, n.ErstzulassungMonat)
	setzeZahl(&f.KmStand, n.KmStand)
	setzeZahl(&f.LeistungPS, n.LeistungPS)
	setzeZahl(&f.HubraumCcm, n.HubraumCcm)
	setzeZahl(&f.LeergewichtKg, n.LeergewichtKg)
	f.NAP = f.NAP || n.NAP
	for _, m := range n.Merkmale {
		neu := true
		for _, x := range f.Merkmale {
			if x == m {
				neu = false
				break
			}
		}
		if neu {
			f.Merkmale = append(f.Merkmale, m)
		}
	}
}
