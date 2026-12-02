# Hürden

Was nachweislich nicht funktioniert, mit Grund.

English: [../en/OBSTACLES.md](../en/OBSTACLES.md)

## kleinanzeigen.de

- **Seitennummer hinter dem Suchwort** (`…/k0l945r10/seite:2`) wird nicht erkannt. Die Seite liefert dann ohne Fehlermeldung alle Anzeigen Deutschlands (Zähler im Millionenbereich). `seite:{n}` muss vor dem Suchwort stehen. Ein Zähler, der deutlich von der ersten Seite abweicht, zeigt einen falschen Pfad an. Exakte Gleichheit lässt sich nicht verlangen: Zwischen zwei Seitenabrufen ändert sich die Zahl durch neue oder gelöschte Anzeigen (in der CI gesehen: 811, dann 810); geduldet werden 10 Treffer oder 5 %.
- **Ortsname ohne Auswahl übernehmen:** Die Ortssuche ist unscharf. „Elmpt“ liefert Elmstein, Kempten, Belm. Orte, die Kleinanzeigen nicht als eigenen Ort führt, über die PLZ suchen (Elmpt: `41372` → Niederkrüchten). Den Ort vom Nutzer aus den Vorschlägen wählen lassen.
- **Status „reserviert“** lässt sich ohne Login nicht auslesen; es gibt kein Merkmal in Suche oder Detailseite.
- **Autosuche ohne Suchwort mit `k0`** (`/s-autos/anzeige:angebote/k0c216l…`) liefert „keine Ergebnisse“. Ohne Suchwort `c216l…` verwenden.
- **Zähler der Kategorie Autos** lautet „1 - 25 von 77 Gebrauchtwagen …“, nicht „… Ergebnissen“; ein Muster, das „Ergebnis“ verlangt, findet ihn nicht.
- **Getriebewert `halbautomatik` und Fahrzeugtyp `van`** werden nicht erkannt (Seite ohne Trefferliste); Vans heißen `bus`.
- **`<article>` der ganzen Seite zählen** liefert zu viele Treffer: Unter „Weitere Ergebnisse in anderen Orten“ (`#srchrslt-adtable-altads`) stehen Anzeigen außerhalb des Umkreises.

## marktplaats.nl

- **Seitenende an einer kurzen Seite erkennen:** Eine Ergebnisseite kann weniger als 100 Anzeigen enthalten, obwohl `totalResultCount` weitere meldet (gesehen: 84, auch 46 statt 100). Ein Test darf nicht annehmen, dass zwei Seiten mehr als 100 Anzeigen liefern. Geblättert wird bis zu einer leeren Seite, der Gesamtzahl oder `maxAllowedPageNumber`.
- **Ortsname oder deutsche PLZ als `postcode`** (`Venlo`, `41372`) wird ohne Fehlermeldung ignoriert; gesucht wird dann in den ganzen Niederlanden. Erkennbar an `distanceMeters: -1000` in jeder Anzeige. Nur NL-Postleitzahlen verwenden.
- **Detailseite nur über die ID** (`/v/a/b/{itemId}`, auch `/v/{kategorie}/{unterkategorie}/{itemId}` ohne Slug) liefert 404. Die `vipUrl` aus der Suche speichern.
- **Beschreibung aus der Suche** ist auf 200 Zeichen gekürzt und reicht für die Textprüfung nicht.
- **Formal gültige, nicht vergebene Postleitzahl** (z. B. `8888`) wird ebenso still ignoriert wie eine ungültige; `9999` und `9998` sind vergeben.
- **Mehrere Werte derselben Gruppe über `attributesByKey[]`** (`body:Stationwagon` und `body:Hatchback`): nur der erste wirkt. Für eine Oder-Verknüpfung `attributesById[]` mit Kennzahlen verwenden.
- **Deutsche Suchbegriffe** („Grafikkarte“) liefern bei marktplaats.nl kaum Treffer; die Suche dort braucht niederländische oder neutrale Begriffe („grafische kaart“, „rtx“).

## AutoScout24

- **Niederländische Postleitzahl bei autoscout24.de** (`zip=6049`, auch mit `zipc=NL`) wird als deutsche PLZ 46049 (Oberhausen) gedeutet. Ortung niederländischer Postleitzahlen über autoscout24.nl; gesucht wird mit `lat`/`lon`.
- **Mazda-Modelle mit Nummer** (`/lst/mazda/6`, `/lst/mazda/mazda-6`) sind unbekannt; der Pfad lautet `/lst/mazda/mazda6`.
- **Freitextsuche**: Die Suche kennt nur Marke/Modell im Pfad. Suchbegriffe wie „focus wagon“ ohne Marke liefern keine Ergebnisdaten.

## mobile.de

- **Einfacher HTTP-Abruf** von `suchen.mobile.de` antwortet mit 403 „Zugriff verweigert“. Ohne Umgehung der Zugangssperre nicht anbindbar.

## Oberfläche

- **`hidden`-Attribut mit eigener `display`-Regel:** Eine CSS-Regel wie `.beendet { display: flex }` überschreibt `hidden`; das Element bleibt sichtbar und verdeckt die Seite. Globale Regel `[hidden] { display: none !important; }` nötig.
