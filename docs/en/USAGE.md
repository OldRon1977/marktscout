# Usage

Deutsch: [../de/BEDIENUNG.md](../de/BEDIENUNG.md)

## Start

| System | File | Start |
|---|---|---|
| Linux | `marktscout-linux-amd64` | double-click or `./marktscout-linux-amd64` (run `chmod +x` once first) |
| Windows | `marktscout-windows-amd64.exe` | double-click |

- The program opens the UI in the default browser at `http://127.0.0.1:47811`.
- A magnifier icon with "Öffnen" (open) and "Beenden" (quit) appears in the system tray.
- Starting a second time only opens the UI of the running instance.
- Data is stored in the folder `daten` next to the executable: `marktscout.db` (search profiles, listings, settings, API key if set) and `logs/`. On a USB stick it stays with the program.
- Version 0.2 creates `marktscout.db.vor-0.2.sicherung` on the first start. Going back to 0.1.0: start the 0.1.0 executable; it keeps reading the file. For the exact old state, rename the backup to `marktscout.db`.
- Quit: tray → "Beenden" or "Programm beenden" in the UI. Closing the browser window does not stop the program.

Command line options:

| Option | Effect |
|---|---|
| `-daten <folder>` | different data folder |
| `-port <n>` | different port (default 47811) |
| `-kein-browser` | do not open the browser |
| `-kein-tray` | no tray icon |
| `-version` | print version |

## Search profile

"+ Neuer Suchauftrag" opens the form.

- **Art des Auftrags (type):** Allgemein (general) or Auto (car). For Auto, the section "Auto" appears.
- **Search term:** passed to the sites and searched in the listing text for the classification. Separate several search terms with commas; each runs as its own search. For cars as "make model" (e.g. `ford focus, toyota avensis`); empty = all makes, filters only.
- **Places Germany:** enter place name or postcode, choose a suggestion with the mouse or arrow keys + Enter. Radius editable per place.
- **Places Netherlands:** four-digit postcode (e.g. 5911 Venlo, 6041 Roermond), "Hinzufügen" (add) or Enter.
- **Price:**
  - Target price = upper limit for "in budget".
  - Tolerance in % or €: listings up to target price + tolerance appear as "in tolerance".
  - Minimum price: hides cheaper listings, including "free".
  - Negotiation margin: negotiable ("VB") listings whose amount minus X % is below the upper limit appear as "via negotiation margin".
  - The computed upper limit is shown below the fields.
- **Required words:** must appear non-negated in title or text, otherwise the listing is hidden.
- **Excluded words** (custom and default list), effect selectable for each:
  - *mark:* highlight only
  - *filter title, mark text:* match in title hides the listing
  - *hard filter:* match in title or text hides the listing
  - Negated mentions ("kein Tausch", "nicht defekt", "Tausch nicht möglich") do not count.
- **Sprachmodell (language model):** search description in your own words (basis of the AI rating); checkbox "rate new listings after every run with the language model".
- **Interval:** minutes between automatic searches (0 = off, otherwise at least 10).
- **Pages per place:** maximum number of result pages read per place (kleinanzeigen.de 25, marktplaats.nl 100 results per page).

### Auto

- **Heimat (home):** country and postcode, "Heimat ermitteln" (determine home). Sets the maximum distance to 100 km if none is entered.
- **Höchstentfernung km (Luftlinie) (maximum distance as the crow flies):** listings further away are hidden. Road distance is usually 20–30 % longer.
- **AutoScout24:** searches Germany and the Netherlands around the home location, radius = maximum distance. Search terms must be "make model" for this.
- **Fuel, gearbox, first registration, mileage, body type:** passed to the sites, then checked against the vehicle data. Hatchback: sites without their own value list hatchbacks as small cars (kleinanzeigen.de also as saloon).
- **Bevorzugte Motoren (preferred engines):** one rule per line, all parts must match, "/" separates alternatives:
  - word (`Ti-VCT`, `Valvematic`, `Ford`) – searched in make, model, engine designation, title and text
  - displacement `1.6` – "1.6"/"1,6" in the text or the site's displacement
  - power `125ps` – the site's power ±3 hp or the value in the text
  - years `2010-2014`
  - example: `Ford Focus 1.6 Ti-VCT 105ps/125ps`
- **Nur bevorzugte Motoren zeigen (only preferred engines):** hides listings without a matching rule.
- **Motor-Ausschlusswörter (engine exclusion words)** (`EcoBoost, PureTech, PowerShift`): in the title or engine designation they hide, in the text they mark.
- **Pluspunkte (plus points)** (`Zahnriemen neu, distributieriem vervangen, Scheckheft`): marked green and shown as a label.

### Template

"Auftrag aus Vorlage …" (profile from template) in the sidebar, "Als Vorlage" (as template) for the selected profile.

1. "Leere Vorlage" inserts the template with explanations.
2. With ChatGPT or similar: "Anleitung für ChatGPT kopieren" (copy instructions), paste into the chat, write your own search description below, paste the whole answer into the field "Vorlage". Text before and after the code block is ignored.
3. With a configured language model: enter a search description, "Mit Sprachmodell ausfüllen" (fill in with language model).
4. "Als neuen Auftrag anlegen" (create new profile) or "Diesen Auftrag ersetzen" (replace this profile). Errors appear with line numbers. Give German places as postcodes.

## Result list

- "Jetzt suchen" (search now) starts the search; progress is shown in the header. Afterwards the listing texts of results passing the price and title check are loaded.
- Grouped by the listing's location (Germany, then Netherlands, alphabetically; with a home location by distance), sorted by price within each group; listings without an amount at the end.
- Cars: line with vehicle data, distance as the crow flies from home, labels "Motor bevorzugt" / "Motor ausgeschlossen" / "Motor nicht bewertet" (engine preferred / excluded / not rated) and "+ plus point".
- "KI-Bewertung" (AI rating) on the card (with a configured language model): six lines on engine, reliability, risks, maintenance, price and conclusion below the card.
- Listings that are no longer online are hidden (reason "nicht mehr online"). A search run automatically re-checks listings it no longer finds.
- Labels: source, new, reserved (marktplaats.nl only), deleted, price classification, "nur Vergleich" (search term only used as comparison, e.g. "fast wie eine RTX 2080"), "zweifelhaft" (doubtful), "Ausschlusswort" (excluded word).
- Highlights in the text: red excluded word and engine exclusion word, green plus point, grey negated excluded word, blue search term/required word, yellow search term as comparison.
- "Ausgeblendete zeigen" (show hidden): shows hidden listings with the reason.
- "Status prüfen" (check status; at the top for all, on a card for one): fetches the listing again and records active / reserved / deleted.
- "Löschen" (delete) on a card: removes the listing from the search profile; it does not reappear in later searches.

## Settings

- Scheduling, desktop notification, sound: master switches. Notification and sound follow every search run with new visible listings.
- "Meldung testen" (test notification) outputs notification and sound once.
- **Sprachmodell (language model, optional):** provider (Google Gemini, Anthropic Claude, OpenAI), API key, model (empty = default). "Modelle laden" lists the models of the key, "Verbindung testen" sends a short request. The key is stored in the data file and no longer displayed; leaving the field empty keeps it, "Schlüssel löschen" removes it. Without a stored key, the provider's environment variable applies (`GEMINI_API_KEY`, `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`). Google key: aistudio.google.com → "Get API key". In Google's free tier, Google may use submitted content to improve its services.
- "Logdatei speichern" (save log file) downloads all log files as one text file (for attaching to an issue). The log contains request URLs, result counts and errors, no seller data.

## Sound on Linux

The sound is played with `pw-play`, `paplay` or `aplay` (the first one available).
