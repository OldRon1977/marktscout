// Package autoscout24 bindet autoscout24.de an: Suche um einen Punkt in Deutschland
// und den Niederlanden, Detailseite, Status, Ortung von Postleitzahlen.
package autoscout24

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/OldRon1977/marktscout/internal/abruf"
	"github.com/OldRon1977/marktscout/internal/anzeige"
	"github.com/OldRon1977/marktscout/internal/fahrzeug"
	"github.com/OldRon1977/marktscout/internal/marktplaats"
	"github.com/PuerkitoBio/goquery"
)

// Basis ist die Adresse der Seite.
const Basis = "https://www.autoscout24.de"

// BasisNL wird nur zur Ortung niederländischer Postleitzahlen verwendet.
const BasisNL = "https://www.autoscout24.nl"

// Laender, in denen gesucht wird.
const Laender = "D,NL"

// SeitenGroesse: Treffer je Ergebnisseite.
const SeitenGroesse = 20

// Fehler.
var (
	ErrAufbau = errors.New("autoscout24: Seitenaufbau unbekannt")
	ErrModell = errors.New("autoscout24: Marke/Modell unbekannt")
	ErrOrt    = errors.New("autoscout24: Postleitzahl nicht erkannt")
)

// Anbindung an autoscout24.de.
type Anbindung struct {
	c *abruf.Client
}

// Neu erzeugt eine Anbindung.
func Neu(c *abruf.Client) *Anbindung { return &Anbindung{c: c} }

var nextData = regexp.MustCompile(`(?s)<script id="__NEXT_DATA__"[^>]*>(.*?)</script>`)

func leseNextData(body []byte, ziel any) error {
	m := nextData.FindSubmatch(body)
	if m == nil {
		return fmt.Errorf("%w: __NEXT_DATA__ fehlt", ErrAufbau)
	}
	if err := json.Unmarshal(m[1], ziel); err != nil {
		return fmt.Errorf("%w: __NEXT_DATA__ nicht lesbar: %v", ErrAufbau, err)
	}
	return nil
}

// Ort ist das Ergebnis der Ortung.
type Ort struct {
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

type seitenAbfrage struct {
	Props struct {
		PageProps struct {
			PageQuery map[string]any `json:"pageQuery"`
		} `json:"pageProps"`
	} `json:"props"`
}

func zahlAus(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	}
	return 0
}

// Ortung liefert Koordinaten einer Postleitzahl (land DE oder NL). Niederländische
// Postleitzahlen werden über autoscout24.nl aufgelöst; autoscout24.de deutet „6049“
// als deutsche Postleitzahl 46049.
func (a *Anbindung) Ortung(ctx context.Context, land, plz string) (Ort, error) {
	plz = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(plz), " ", ""))
	basis := Basis
	switch land {
	case "DE":
		if !regexp.MustCompile(`^\d{5}$`).MatchString(plz) {
			return Ort{}, fmt.Errorf("%w: %q ist keine deutsche Postleitzahl", ErrOrt, plz)
		}
	case "NL":
		p, err := marktplaats.NormalisierePostleitzahl(plz)
		if err != nil {
			return Ort{}, fmt.Errorf("%w: %v", ErrOrt, err)
		}
		plz = p[:4]
		basis = BasisNL
	default:
		return Ort{}, fmt.Errorf("%w: Land %q (DE oder NL)", ErrOrt, land)
	}
	r, err := a.c.Hole(ctx, basis+"/lst?atype=C&zipr=10&zip="+url.QueryEscape(plz), true)
	if err != nil {
		return Ort{}, err
	}
	if r.Status != http.StatusOK {
		return Ort{}, fmt.Errorf("autoscout24: Ortung liefert HTTP %d", r.Status)
	}
	var d seitenAbfrage
	if err := leseNextData(r.Body, &d); err != nil {
		return Ort{}, err
	}
	pq := d.Props.PageProps.PageQuery
	name, _ := pq["zip"].(string)
	o := Ort{Name: name, Lat: zahlAus(pq["lat"]), Lon: zahlAus(pq["lon"])}
	if o.Lat == 0 || o.Lon == 0 || !strings.HasPrefix(strings.ReplaceAll(name, " ", ""), plz) {
		return Ort{}, fmt.Errorf("%w: %s %s (Seite meldet %q)", ErrOrt, land, plz, name)
	}
	if o.Name == plz {
		o.Name = land + " " + plz
	}
	return o, nil
}

// Suche beschreibt eine Suchanfrage um einen Punkt.
type Suche struct {
	Suchbegriff string // „Marke Modell“, z. B. „ford focus“; leer = alle Marken
	Lat, Lon    float64
	RadiusKm    int
	PreisMin    int64 // ganze Euro, 0 = ohne
	PreisMax    int64
	Filter      fahrzeug.Filter
	MaxSeiten   int // 0 = alle Seiten
}

// Ergebnis einer Suche.
type Ergebnis struct {
	Anzeigen []anzeige.Anzeige
	Gesamt   int
}

var (
	asKraftstoff = map[string][]string{"benzin": {"B"}, "diesel": {"D"}, "hybrid": {"2", "3"}, "elektro": {"E"}, "lpg": {"L"}, "cng": {"C"}}
	asGetriebe   = map[string]string{"schaltung": "M", "automatik": "A"}
	asAufbau     = map[string][]string{"kleinwagen": {"1"}, "fliessheck": {"1", "6"}, "cabrio": {"2"}, "coupe": {"3"}, "suv": {"4"},
		"kombi": {"5"}, "limousine": {"6"}, "van": {"7"}}
)

// codes übersetzt Werte; ist einer nicht übersetzbar, wird auf der Seite nicht gefiltert.
func codes(werte []string, tabelle map[string][]string) string {
	var aus []string
	for _, w := range werte {
		t, ok := tabelle[w]
		if !ok {
			return ""
		}
		for _, c := range t {
			if !slices.Contains(aus, c) {
				aus = append(aus, c)
			}
		}
	}
	return strings.Join(aus, ",")
}

// Pfad bildet „Marke Modell“ auf den Suchpfad ab: „ford focus“ → /ford/focus,
// „mazda 6“ → /mazda/mazda6, „land rover freelander“ ist nicht abbildbar (Marke mit Leerzeichen
// als „land-rover freelander“ angeben).
func Pfad(suchbegriff string) string {
	w := strings.Fields(strings.ToLower(suchbegriff))
	switch len(w) {
	case 0:
		return ""
	case 1:
		return "/" + url.PathEscape(w[0])
	}
	modell := strings.Join(w[1:], "-")
	// Mazda-Modelle mit Nummer heißen im Pfad „mazda6“, „mazda3“; „/mazda/6“ ist unbekannt.
	if w[0] == "mazda" && nurZiffern.MatchString(modell) {
		modell = "mazda" + modell
	}
	return "/" + url.PathEscape(w[0]) + "/" + url.PathEscape(modell)
}

var nurZiffern = regexp.MustCompile(`^\d+$`)

// SuchURL baut die Adresse einer Ergebnisseite (seite ab 1).
func SuchURL(s Suche, seite int) string {
	q := url.Values{}
	q.Set("atype", "C")
	q.Set("cy", Laender)
	q.Set("lat", strconv.FormatFloat(s.Lat, 'f', 5, 64))
	q.Set("lon", strconv.FormatFloat(s.Lon, 'f', 5, 64))
	q.Set("zipr", strconv.Itoa(s.RadiusKm))
	q.Set("sort", "age")
	q.Set("desc", "1")
	q.Set("ustate", "N,U")
	if s.PreisMin > 0 {
		q.Set("pricefrom", strconv.FormatInt(s.PreisMin, 10))
	}
	if s.PreisMax > 0 {
		q.Set("priceto", strconv.FormatInt(s.PreisMax, 10))
	}
	f := s.Filter
	if c := codes(f.Kraftstoff, asKraftstoff); c != "" {
		q.Set("fuel", c)
	}
	if g, ok := asGetriebe[f.Getriebe]; ok {
		q.Set("gear", g)
	}
	if c := codes(f.Aufbau, asAufbau); c != "" {
		q.Set("body", c)
	}
	if f.EZVon > 0 {
		q.Set("fregfrom", strconv.Itoa(f.EZVon))
	}
	if f.EZBis > 0 {
		q.Set("fregto", strconv.Itoa(f.EZBis))
	}
	if f.KmMax > 0 {
		q.Set("kmto", strconv.Itoa(f.KmMax))
	}
	if seite > 1 {
		q.Set("page", strconv.Itoa(seite))
	}
	return Basis + "/lst" + Pfad(s.Suchbegriff) + "?" + q.Encode()
}

type listeAntwort struct {
	Props struct {
		PageProps struct {
			NumberOfResults int       `json:"numberOfResults"`
			NumberOfPages   int       `json:"numberOfPages"`
			Listings        []eintrag `json:"listings"`
		} `json:"pageProps"`
	} `json:"props"`
}

type eintrag struct {
	ID     string   `json:"id"`
	URL    string   `json:"url"`
	Images []string `json:"images"`
	Price  struct {
		PriceRaw int64 `json:"priceRaw"`
	} `json:"price"`
	Vehicle struct {
		Make               string `json:"make"`
		Model              string `json:"model"`
		ModelVersionInput  string `json:"modelVersionInput"`
		MotorTypeName      string `json:"motorTypeName"`
		Subtitle           string `json:"subtitle"`
		Fuel               string `json:"fuel"`
		Transmission       string `json:"transmission"`
		MileageInKm        string `json:"mileageInKm"`
		EngineDisplacement string `json:"engineDisplacementInCCM"`
	} `json:"vehicle"`
	Location struct {
		CountryCode string   `json:"countryCode"`
		Zip         string   `json:"zip"`
		City        string   `json:"city"`
		Distanz     *float64 `json:"distanceToSearchLocationInKm"`
	} `json:"location"`
	Tracking struct {
		FirstRegistration string `json:"firstRegistration"`
	} `json:"tracking"`
	VehicleDetails []struct {
		Data      string `json:"data"`
		AriaLabel string `json:"ariaLabel"`
	} `json:"vehicleDetails"`
}

var psMuster = regexp.MustCompile(`(\d+)\s*PS`)

func (e eintrag) anzeige() anzeige.Anzeige {
	v := e.Vehicle
	motor := strings.TrimSpace(v.ModelVersionInput)
	if motor == "" {
		motor = v.MotorTypeName
	}
	titel := strings.Join(strings.Fields(v.Make+" "+v.Model+" "+motor), " ")
	an := anzeige.Anzeige{
		Quelle:       anzeige.AutoScout24,
		ID:           e.ID,
		URL:          Basis + e.URL,
		Titel:        titel,
		Beschreibung: strings.TrimSpace(v.Subtitle),
		PreisCent:    e.Price.PriceRaw * 100,
		PreisTyp:     anzeige.PreisFest,
		Ort:          strings.TrimSpace(e.Location.City),
		PLZ:          strings.TrimSpace(e.Location.Zip),
		Land:         land(e.Location.CountryCode),
		EntfernungKm: -1,
		Status:       anzeige.StatusAktiv,
	}
	if e.Price.PriceRaw <= 0 {
		an.PreisTyp, an.PreisCent = anzeige.PreisOhne, 0
	}
	if e.Location.Distanz != nil {
		an.EntfernungKm = *e.Location.Distanz
	}
	if len(e.Images) > 0 {
		an.BildURL = e.Images[0]
	}
	fz := &anzeige.Fahrzeug{
		Marke:      v.Make,
		Modell:     v.Model,
		Motor:      strings.TrimSpace(v.MotorTypeName + " " + v.ModelVersionInput),
		Kraftstoff: fahrzeug.Kraftstoff(v.Fuel),
		Getriebe:   fahrzeug.GetriebeArt(v.Transmission),
		KmStand:    fahrzeug.Zahl(v.MileageInKm),
		HubraumCcm: fahrzeug.Zahl(v.EngineDisplacement),
	}
	fz.ErstzulassungJahr, fz.ErstzulassungMonat = fahrzeug.Erstzulassung(e.Tracking.FirstRegistration)
	for _, d := range e.VehicleDetails {
		if d.AriaLabel == "Leistung" {
			if m := psMuster.FindStringSubmatch(d.Data); m != nil {
				fz.LeistungPS, _ = strconv.Atoi(m[1])
			}
		}
	}
	an.Fahrzeug = fz
	return an
}

func land(code string) string {
	switch code {
	case "D", "DE":
		return "DE"
	case "NL":
		return "NL"
	case "B", "BE":
		return "BE"
	}
	return code
}

// Suche führt eine Suche aus und liest die Seiten bis MaxSeiten (neueste zuerst).
func (a *Anbindung) Suche(ctx context.Context, s Suche) (*Ergebnis, error) {
	if s.Lat == 0 || s.Lon == 0 {
		return nil, fmt.Errorf("autoscout24: Mittelpunkt fehlt")
	}
	if s.RadiusKm <= 0 {
		return nil, fmt.Errorf("autoscout24: Umkreis fehlt")
	}
	erg := &Ergebnis{}
	gesehen := map[string]bool{}
	for seite := 1; ; seite++ {
		r, err := a.c.Hole(ctx, SuchURL(s, seite), true)
		if err != nil {
			return nil, err
		}
		if r.Status == http.StatusNotFound {
			return nil, fmt.Errorf("%w: „%s“ (Suchbegriff als „Marke Modell“ angeben)", ErrModell, s.Suchbegriff)
		}
		if r.Status != http.StatusOK {
			return nil, fmt.Errorf("autoscout24: Suche liefert HTTP %d", r.Status)
		}
		var d listeAntwort
		if err := leseNextData(r.Body, &d); err != nil {
			if seite == 1 && s.Suchbegriff != "" {
				return nil, fmt.Errorf("%w: „%s“ (Suchbegriff als „Marke Modell“ angeben)", ErrModell, s.Suchbegriff)
			}
			return nil, err
		}
		pp := d.Props.PageProps
		if seite == 1 {
			erg.Gesamt = pp.NumberOfResults
		}
		for _, e := range pp.Listings {
			if e.ID == "" || e.URL == "" || gesehen[e.ID] {
				continue
			}
			gesehen[e.ID] = true
			erg.Anzeigen = append(erg.Anzeigen, e.anzeige())
		}
		if len(pp.Listings) == 0 || seite >= pp.NumberOfPages || (s.MaxSeiten > 0 && seite >= s.MaxSeiten) {
			break
		}
	}
	return erg, nil
}

type detailAntwort struct {
	Props struct {
		PageProps struct {
			ListingDetails *struct {
				ID          string `json:"id"`
				Description string `json:"description"`
				Status      string `json:"status"`
				Price       struct {
					PriceFormatted string `json:"priceFormatted"`
				} `json:"price"`
				Location struct {
					CountryCode string  `json:"countryCode"`
					Zip         string  `json:"zip"`
					City        string  `json:"city"`
					Latitude    float64 `json:"latitude"`
					Longitude   float64 `json:"longitude"`
				} `json:"location"`
				Vehicle struct {
					Make                        string `json:"make"`
					Model                       string `json:"model"`
					MotorTypeName               string `json:"motorTypeName"`
					ModelVersionInput           string `json:"modelVersionInput"`
					MileageInKmRaw              int    `json:"mileageInKmRaw"`
					FirstRegistrationDate       string `json:"firstRegistrationDate"`
					BodyType                    string `json:"bodyType"`
					TransmissionType            string `json:"transmissionType"`
					RawPowerInHp                int    `json:"rawPowerInHp"`
					RawDisplacementInCCM        int    `json:"rawDisplacementInCCM"`
					Weight                      string `json:"weight"`
					LastBeltServiceDate         string `json:"lastBeltServiceDate"`
					LastTechnicalServiceDate    string `json:"lastTechnicalServiceDate"`
					HasFullServiceHistory       bool   `json:"hasFullServiceHistory"`
					NextVehicleSafetyInspection string `json:"nextVehicleSafetyInspection"`
					FuelCategory                struct {
						Formatted string `json:"formatted"`
					} `json:"fuelCategory"`
				} `json:"vehicle"`
				CreatedTimestampWithOffset string `json:"createdTimestampWithOffset"`
			} `json:"listingDetails"`
		} `json:"pageProps"`
	} `json:"props"`
}

// Detail ruft die Detailseite ab. Gelöschte Anzeigen leitet die Seite auf eine
// Ergebnisliste (/lst…) um; dann ist nur Status gesetzt (StatusGeloescht).
func (a *Anbindung) Detail(ctx context.Context, adresse string) (*anzeige.Anzeige, error) {
	if !strings.HasPrefix(adresse, Basis+"/angebote/") {
		return nil, fmt.Errorf("autoscout24: keine Detailadresse: %s", adresse)
	}
	r, err := a.c.Hole(ctx, adresse, true)
	if err != nil {
		return nil, err
	}
	geloescht := &anzeige.Anzeige{Quelle: anzeige.AutoScout24, URL: adresse, Status: anzeige.StatusGeloescht}
	switch r.Status {
	case http.StatusOK:
	case http.StatusNotFound, http.StatusGone:
		return geloescht, nil
	default:
		return nil, fmt.Errorf("autoscout24: Detailseite liefert HTTP %d", r.Status)
	}
	if u, err := url.Parse(r.URL); err == nil && strings.HasPrefix(u.Path, "/lst") {
		return geloescht, nil
	}
	var d detailAntwort
	if err := leseNextData(r.Body, &d); err != nil {
		return nil, err
	}
	ld := d.Props.PageProps.ListingDetails
	if ld == nil || ld.ID == "" {
		return nil, fmt.Errorf("%w: Detailseite ohne listingDetails", ErrAufbau)
	}
	if ld.Status != "" && ld.Status != "Active" {
		return geloescht, nil
	}
	v := ld.Vehicle
	beschr := ""
	if doc, err := goquery.NewDocumentFromReader(bytes.NewReader([]byte("<div>" + ld.Description + "</div>"))); err == nil {
		beschr = marktplaats.TextMitUmbruechen(doc.Find("div").First())
	}
	an := &anzeige.Anzeige{
		Quelle:                   anzeige.AutoScout24,
		ID:                       ld.ID,
		URL:                      r.URL,
		Titel:                    strings.Join(strings.Fields(v.Make+" "+v.Model+" "+v.ModelVersionInput), " "),
		Beschreibung:             beschr,
		BeschreibungVollstaendig: true,
		Ort:                      ld.Location.City,
		PLZ:                      ld.Location.Zip,
		Land:                     land(ld.Location.CountryCode),
		Lat:                      ld.Location.Latitude,
		Lon:                      ld.Location.Longitude,
		EntfernungKm:             -1,
		Eingestellt:              ld.CreatedTimestampWithOffset,
		Status:                   anzeige.StatusAktiv,
		PreisTyp:                 anzeige.PreisOhne,
	}
	if p := fahrzeug.Zahl(ld.Price.PriceFormatted); p > 0 {
		an.PreisTyp, an.PreisCent = anzeige.PreisFest, int64(p)*100
	}
	fz := &anzeige.Fahrzeug{
		Marke:         v.Make,
		Modell:        v.Model,
		Motor:         strings.TrimSpace(v.MotorTypeName + " " + v.ModelVersionInput),
		KmStand:       v.MileageInKmRaw,
		Kraftstoff:    fahrzeug.Kraftstoff(v.FuelCategory.Formatted),
		Getriebe:      fahrzeug.GetriebeArt(v.TransmissionType),
		Aufbau:        fahrzeug.AufbauArt(v.BodyType),
		LeistungPS:    v.RawPowerInHp,
		HubraumCcm:    v.RawDisplacementInCCM,
		LeergewichtKg: fahrzeug.Zahl(v.Weight),
	}
	fz.ErstzulassungJahr, fz.ErstzulassungMonat = fahrzeug.Erstzulassung(v.FirstRegistrationDate)
	if v.LastBeltServiceDate != "" {
		fz.Merkmale = append(fz.Merkmale, "Zahnriemenwechsel "+v.LastBeltServiceDate)
	}
	if v.LastTechnicalServiceDate != "" {
		fz.Merkmale = append(fz.Merkmale, "Letzte Wartung "+v.LastTechnicalServiceDate)
	}
	if v.HasFullServiceHistory {
		fz.Merkmale = append(fz.Merkmale, "Scheckheftgepflegt")
	}
	if v.NextVehicleSafetyInspection != "" {
		fz.Merkmale = append(fz.Merkmale, "HU bis "+v.NextVehicleSafetyInspection)
	}
	an.Fahrzeug = fz
	return an, nil
}
