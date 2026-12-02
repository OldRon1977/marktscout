# Requirements

Feature set. Fully implemented.

Deutsch: [../de/ANFORDERUNGEN.md](../de/ANFORDERUNGEN.md)

## Platform and operation

- Runs on Linux and Windows directly from a USB stick, without installation.
- One executable per operating system, both buildable on Linux.
- Graphical user interface (mouse and keyboard), served locally in a browser window.
- Data (search profiles, listings, cache) is stored in a file next to the program.
- All sites are fetched via plain HTTP requests, without a bundled browser (see [SITES.md](SITES.md)).
- On the first start with an extended data format, the data file is first copied to `marktscout.db.vor-0.2.sicherung`. Changes to the data format only add; older program versions keep reading the file.

## Technology

- Programming language Go, one executable each for Linux and Windows, built on Linux.
- UI in HTML/CSS/JavaScript, embedded in the program.
- SQLite as database via a pure Go library.

## Tests

- Automatically via GitHub Actions on every push and once daily: Go tests on Linux and Windows, UI tests on Linux.
- UI tests with Playwright in a real browser against the running program.
- Live tests also run on GitHub servers; all sites respond there.
- Live tests of the language models run only when a key is set as environment variable (in GitHub Actions as repository secret).

## Sources

- kleinanzeigen.de: search within a radius around German places.
- marktplaats.nl: search within a radius around Dutch postcodes.
- AutoScout24 (car profiles only): one search in Germany and the Netherlands around the home location, radius = maximum distance.
- mobile.de is not connected (see [OBSTACLES.md](OBSTACLES.md)).
- kleinanzeigen.de: input of place name or postcode; the place is selected from the site's suggestions.
- marktplaats.nl: input of a four-digit postcode. If the search returns no distances (invalid postcode), the tool reports an error.
- Wanted listings on marktplaats.nl are recognised by the title ("Gezocht", "Gevraagd", "Zoek") and hidden.
- Offers only, no "wanted" listings.
- The search itself runs without login. Login is used only for the site analysis.

## Search profile

- Can be saved and edited later.
- Type: general or car.
- Search terms, separated by commas; each runs as its own search. For car profiles as "make model"; empty = all makes, filters only.
- Place list DE and place list NL, each place with its own radius (default 10 km). Both lists run in one search run.
- Required words and excluded words.
- Default exclusion list, can be disabled and extended per profile:
  - DE: defekt, Bastler, für Bastler, Tausch, tausche, nur OVP, leere Verpackung, Ersatzteile, kaputt
  - NL: defect, kapot, ruilen, onderdelen, voor onderdelen, alleen doos
- Price:
  - Target price as upper limit.
  - Tolerance either in % or €; effective upper limit = target price + tolerance.
  - Optional minimum price (default empty).
  - "VB" (negotiable) with an amount counts as that amount and is labelled as negotiable.
  - Option "negotiation margin" (checkbox, with X %): for negotiable listings, the amount minus X % is additionally checked against the upper limit. Example: upper limit 550 €, margin 10 %, listing "600 € VB" → 540 € → shown, labelled "via negotiation margin". Sorting uses the stated amount.
- Interval for scheduled runs.

## Car search

- Home location: country and postcode (DE or NL); coordinates determined via AutoScout24.
- Maximum distance in km as the crow flies from home. Listings further away are hidden; listings without coordinates are not hidden.
- Vehicle filters: fuel, gearbox, first registration from–to, maximum mileage, body type. The filters are passed to each site as far as they can be expressed there, then checked in the program against the listing's vehicle data. Unknown values count as matching.
- Vehicle data per listing: make, model, engine designation, first registration, mileage, fuel, gearbox, body type, power, displacement, kerb weight, NAP, features (e.g. service book, MOT, timing belt change).
- Engine rules:
  - Preferred engines as rules made of parts (word, displacement "1.6", power "125ps", years "2010-2014", alternatives with "/"). Label "Motor bevorzugt".
  - Engine exclusion words: in the title or engine designation they hide, in the text they mark. Negated occurrences do not count.
  - Option "only show preferred engines".
  - Plus points: words in title, text or features are marked green and shown as a label; NAP counts as a plus point.
- Re-check: listings a search run no longer finds and whose status is older than 6 hours are checked via the detail page (at most 40 per run).

## Template

- A search profile can be imported and exported as a text template.
- Empty template with explanations; instructions for a chat language model (template and rules) to copy.
- Pasted template: the content of a code block counts, text around it is ignored. Errors are reported with line numbers.
- German places as postcode or exact place name; ambiguous names are an error.
- An existing profile can be exported as a template, edited and replaced.

## Language model (optional)

- Provider selectable: Google Gemini, Anthropic Claude, OpenAI.
- Key in the settings (data file) or as environment variable (`GEMINI_API_KEY`/`GOOGLE_API_KEY`, `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`). The key is never displayed and never logged. Changing the provider discards the stored key.
- Model freely selectable, list retrievable from the provider. Without a choice: Anthropic `claude-opus-5-5`, Google the newest "gemini-X-flash", OpenAI the newest "gpt-X-mini".
- Fill in the template: from a search description; if the check reports errors, the model gets them once for correction.
- Rate a listing: engine (with engine code if determinable), reliability, risks, maintenance, price, conclusion; based on the profile's search description. Individually via button or after every run for new visible listings (at most 20 per run). Phone numbers and e-mail addresses are removed from the text before sending.
- Without a key the program works fully without a language model.

## Text check

- The listing text is fetched and checked for required and excluded words.
- Effect of excluded words, configurable per profile, separately for the default exclusion list and custom excluded words:
  - **mark**: listing stays visible, matches highlighted in title and text.
  - **filter title** (default): match in title hides the listing, match in text marks it.
  - **hard filter**: match in title or text hides the listing.
- Matches recognised by the rule set as negated ("kein Tausch", "nicht defekt") never count as a match in any mode, but are marked subtly.
- Hidden listings remain viewable via a "show hidden" switch, together with the reason.
- Evaluation by a rule set (exchangeable component, interface `textpruefung.Bewerter`). Recognises comparison patterns ("wie eine", "fast wie", "vergleichbar mit", "besser als", "statt") and negations ("kein Tausch", "nicht defekt"). Classification: genuine / doubtful / comparison.
- Requests are throttled; already checked listings are cached.

## Result list

- Duplicates from overlapping radii are merged.
- Sorting: location stated in the listing, then price within each location.
- Listings without a fixed price (negotiable without amount, on request, free) at the end of each location group.
- Price labels: "in budget" up to the target price, "in tolerance" above it, with the deviation (e.g. "+8 %").
- Label "new since last search".
- With a home location: groups sorted by smallest distance, distance as the crow flies from home.
- Listings that are no longer available (deleted) are hidden, reason "nicht mehr online".

## Saved listings

- Re-check: status active / reserved / deleted. "Reserved" exists only on marktplaats.nl.
- Reserved listings appear normally in the result list, labelled "reserved".
- Manual deletion. Deleted listings do not reappear in later search runs of this profile.

## Scheduling and notification

- Runs while the program is open; can be minimised to the system tray.
- Interval per search profile.
- New visible results after a search run (manual or scheduled): sound and desktop notification. Master switches for scheduling, desktop notification and sound.

## Log file

- The program writes a log file next to its data (requests, errors, result per search run).
- Button "Save log file": saves a copy to a location of choice, for attaching to an issue.
- The log file contains no contact data from listings.
- Older log files are rotated by size.
