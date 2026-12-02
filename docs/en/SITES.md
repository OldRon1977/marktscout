# Site structure

How kleinanzeigen.de, marktplaats.nl and AutoScout24 respond to plain HTTP requests. Basis for the site connectors.

Deutsch: [../de/SEITEN.md](../de/SEITEN.md)

All three sites serve their content to plain HTTP requests (Firefox user agent, no cookies, no login), also from GitHub Actions servers. A bundled browser is not needed.

## kleinanzeigen.de

### Place lookup

`GET /s-ort-empfehlungen.json?query={text}`

Response: JSON object `{"_{placeId}": "{display name}", …}`; `_0` is always "Deutschland".

- Examples: Köln `945`, Düsseldorf `2068`, Mönchengladbach `1957`, Heinsberg `1208`, postcode `41372` → `1184` "41372 Niederkrüchten".
- The lookup is fuzzy: places unknown to Kleinanzeigen return unrelated places (see [OBSTACLES.md](OBSTACLES.md)).

### Search

`GET /s-[{placeSlug}/]anzeige:angebote/[preis:{min}:{max}/][seite:{n}/]{keyword}/k0l{placeId}r{radiusKm}`

- `{placeSlug}` (e.g. `koeln`) is optional; `l{placeId}` is what counts.
- `anzeige:angebote`: offers only, no "wanted" listings.
- `preis:{min}:{max}`: whole euros, one side may be empty (`preis::500`).
- `seite:{n}`: page number from 2, before the keyword.
- `{keyword}`: spaces as `-`.
- `l{placeId}r{radiusKm}`: place and radius.
- `{radiusKm}` can be any value (e.g. 7, 15, 25).
- 25 results per page. Counter in the text "1 - 25 von 1.616".
- Without results `#srchrslt-adtable` is missing; the page contains "Es wurden keine Ergebnisse … gefunden".

Result page structure (HTML):

| Content | Location |
|---|---|
| Results | `ul#srchrslt-adtable > li > article[data-adid]` |
| Results outside the radius | `ul#srchrslt-adtable-altads` (do not use) |
| Listing ID | `article@data-adid` |
| Link | `article@data-href` |
| Title | `article h3 a` |
| Location | `span` "{postcode} {place}"; the distance "({n} km)" or "(ca. {n} km)" is in the adjacent `span` of the same parent |
| Price | `p` with "{amount} €", "{amount} € VB", "VB", "Zu verschenken"; a second `p` with `line-through` is the old price |
| Text excerpt | `article p` after the title, truncated |
| Date | "Heute, 12:24", "Gestern, 23:28" or a date; missing on highlighted listings |
| Features | `span[data-dhl-promotion]`: "Direkt kaufen", "Versand möglich" |

CSS classes are utility classes (Tailwind) and are unsuitable as anchors. `id` and `data-` attributes are stable.

### Category cars

`GET /s-autos/anzeige:angebote/[preis:{min}:{max}/][seite:{n}/]{keyword}/k0c216l{placeId}r{radiusKm}{filters}`

Without keyword: `…/[seite:{n}/]c216l{placeId}r{radiusKm}{filters}` (without `k0`).

| Filter (suffix `+autos.…`) | Values |
|---|---|
| `fuel_s:` | `benzin`, `diesel`, `hybrid`, `elektro`, `lpg`, `cng` |
| `shift_s:` | `manuell`, `automatik` |
| `ez_i:{from}%2C{to}` | first registration, one side may be empty |
| `km_i:%2C{max}` | mileage |
| `typ_s:` | `kleinwagen`, `kombi`, `limousine`, `suv`, `bus` (van), `cabrio`, `coupe`, `andere` |

- Several values separated by `%2C` act as OR (`typ_s:kombi%2Csuv`).
- Counter: "1 - 25 von 77 Gebrauchtwagen (Benziner) für „ford focus“ …" in `#srp-breadcrumb-summary`.
- Result card: mileage "124.115 km" and "EZ 03/2013" each in its own `span`.
- Detail page: `#viewad-details li` = name + `span.addetailslist--detail--value` (Marke, Modell, Kilometerstand, Erstzulassung "November 2014", Kraftstoffart, Leistung "125 PS", Getriebe "Manuell", Fahrzeugtyp, HU bis); equipment as `#viewad-configuration .checktag` (e.g. "Scheckheftgepflegt").

### Detail page

`GET /s-anzeige/{ID}` is sufficient; the slug is not needed.

| Content | Location |
|---|---|
| Title | `#viewad-title` |
| Price | `#viewad-price` |
| Location | `#viewad-locality` ("53844 Nordrhein-Westfalen - Troisdorf") |
| Full description | `#viewad-description-text` |
| Posting date | `#viewad-extra-info` |
| Features | `#viewad-details` |
| Coordinates | `meta[property="og:latitude"]`, `meta[property="og:longitude"]` |

### Status

| Response to `GET /s-anzeige/{ID}` | Meaning |
|---|---|
| 200 | active |
| 301 to a category page (`/s-…/c{n}`) | deleted or never existed |

There is no "reserved" marker on the detail page or in search (without login). Sellers sometimes write "reserviert" in title or text.

## marktplaats.nl

### Search

`GET /lrp/api/search` → JSON

| Parameter | Meaning |
|---|---|
| `query` | keyword |
| `postcode` | four-digit Dutch postcode (`6041`) or full (`6041CA`) |
| `distanceMeters` | radius in metres |
| `attributeRanges[]=PriceCents:{min}:{max}` | price in cents; open side as `null` (`PriceCents:null:30000`) |
| `limit`, `offset` | page size (100 possible) and offset |

Response fields: `totalResultCount`, `maxAllowedPageNumber`, `listings[]`.

Fields per listing:

| Field | Content |
|---|---|
| `itemId` | `m{number}` (private) or `a{number}` (commercial, Admarkt) |
| `title` | title |
| `description` | first 200 characters only |
| `priceInfo.priceCents`, `priceInfo.priceType` | see price types |
| `location.cityName`, `.distanceMeters`, `.latitude`, `.longitude` | location; `distanceMeters` = `-1000` if no valid centre is set |
| `reserved` | `true`/`false` |
| `vipUrl` | path of the detail page |
| `date` | "Vandaag", "Gisteren" or a date |
| `priorityProduct` | e.g. `DAGTOPPER` (highlighted) |
| `sellerInformation` | name, ID (personal data, do not store) |

Price types:

| `priceType` | Meaning | Handling |
|---|---|---|
| `FIXED` | fixed price | amount |
| `MIN_BID` | "Bieden vanaf" (bids from amount) | like negotiable with amount; with `priceCents` = 0 like negotiable without amount |
| `FAST_BID` | "Bieden", `priceCents` = 0 | like negotiable without amount |
| `SEE_DESCRIPTION` | "Zie omschrijving" | no price |
| `FREE` | "Gratis" | free |

Wanted listings: there is no filter.

### Category Auto's

Additional parameters: `l1CategoryId=91`, `attributesById[]={id}` (repeated), `attributeRanges[]=constructionYear:{from}:{to}`, `attributeRanges[]=mileage:null:{max}`.

| Group | IDs |
|---|---|
| Fuel | Benzine 473, Diesel 474, Elektrisch 11756, Hybride Elektrisch/Benzine 13838, Hybride Elektrisch/Diesel 13839, LPG 475, CNG 13840, Overige 476, Waterstof 13841 |
| Gearbox | Automaat 534, Handgeschakeld 535 |
| Body | Cabriolet 485, Coupé 486, Hatchback 481, MPV 482, Sedan 483, Stationwagon 484, SUV of Terreinwagen 488, Overige 487 |

- IDs of the same group act as OR, different groups as AND.
- Per listing: `attributes[]`/`extendedAttributes[]` with `key`/`value`: `constructionYear`, `mileage`, `fuel`, `transmission`, `body`, `model`, `engineDisplacement` ("1596 cc"), `engineHorsepower` ("139 pk"), `emptyWeightCars`, `serviceHistory`; `napAvailable`; make in `verticals[1]` or in the path `/v/auto-s/{make}/…`. They usually have "Gezocht", "Gevraagd" or "Zoek" in the title and mostly `SEE_DESCRIPTION`.

### Detail page

`GET https://www.marktplaats.nl{vipUrl}`

- Embedded JSON `window.__CONFIG__ = {…}` → `listing` with `itemId`, `title`, `priceInfo`, `isReserved`, `adType`, `category`, `stats.since` (posting date).
- Full description: `[data-collapsable="description"]`.

### Status

| Response to `GET {vipUrl}` | Meaning |
|---|---|
| 200 | active; `listing.isReserved` indicates "reserved" |
| 410 | deleted |
| 404 | invalid path |
| 301 | slug differs, target is the valid URL |

The detail page needs category path and ID (`/v/{category}/{subcategory}/{itemId}-{slug}`). The slug may be wrong.

## AutoScout24

All data is in the embedded JSON `<script id="__NEXT_DATA__">` under `props.pageProps`.

### Postcode lookup

`GET https://www.autoscout24.nl/lst?atype=C&zipr=10&zip={postcode}` (Dutch postcode) or `https://www.autoscout24.de/lst?…` (German postcode) → `pageQuery.lat`, `pageQuery.lon`, `pageQuery.zip` (place name).

### Search

`GET https://www.autoscout24.de/lst[/{make}[/{model}]]?atype=C&cy=D,NL&lat={lat}&lon={lon}&zipr={km}&sort=age&desc=1&ustate=N,U&…`

| Parameter | Values |
|---|---|
| `pricefrom`, `priceto` | euro |
| `fuel` | B petrol, D diesel, 2 electric/petrol, 3 electric/diesel, E electric, L LPG, C CNG |
| `gear` | M manual, A automatic |
| `body` | 1 small car, 2 convertible, 3 coupé, 4 SUV/off-road, 5 estate, 6 saloon, 7 van/minibus |
| `fregfrom`, `fregto` | first registration (year) |
| `kmto` | mileage |
| `page` | page from 2 |

- Several values separated by commas act as OR (`body=4,5`).
- 20 results per page, at most 200 pages; `numberOfResults`, `numberOfPages`, `listings[]`.
- Per listing: `id`, `url` (path `/angebote/…`), `images[]`, `price.priceRaw`, `vehicle` (`make`, `model`, `modelVersionInput`, `motorTypeName`, `fuel`, `transmission`, `mileageInKm`, `engineDisplacementInCCM`, `subtitle`), `location` (`countryCode`, `zip`, `city`, `distanceToSearchLocationInKm`), `tracking.firstRegistration` ("06-2011"), `vehicleDetails[]` (`ariaLabel` "Leistung": "74 kW (101 PS)"). No coordinates.
- Unknown make/model in the path: response without `__NEXT_DATA__`.

### Detail page

`GET https://www.autoscout24.de/angebote/{slug}-{id}` → `pageProps.listingDetails`: `id`, `description` (HTML), `status` ("Active"), `location` (`latitude`, `longitude`), `vehicle` (`mileageInKmRaw`, `firstRegistrationDate` "02/2015", `bodyType`, `transmissionType`, `fuelCategory.formatted`, `rawPowerInHp`, `rawDisplacementInCCM`, `weight` "1.765 kg", `lastBeltServiceDate`, `lastTechnicalServiceDate`, `hasFullServiceHistory`, `nextVehicleSafetyInspection`), `createdTimestampWithOffset`.

### Status

| Response to the detail URL | Meaning |
|---|---|
| 200 with `status` "Active" | active |
| redirect to `/lst…` (301) | deleted or never existed |
| 404, 410 | deleted |

A URL with only the ID (`/angebote/{id}`) redirects with 308 to the full URL.
