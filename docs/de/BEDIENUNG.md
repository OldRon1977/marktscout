# Bedienung

English: [../en/USAGE.md](../en/USAGE.md)

## Start

| System | Datei | Start |
|---|---|---|
| Linux | `marktscout-linux-amd64` | Doppelklick oder `./marktscout-linux-amd64` (vorher einmal `chmod +x`) |
| Windows | `marktscout-windows-amd64.exe` | Doppelklick |

- Das Programm öffnet die Oberfläche im Standardbrowser unter `http://127.0.0.1:47811`.
- Im Infobereich (Tray) erscheint eine Lupe mit „Öffnen“ und „Beenden“.
- Ein zweiter Start öffnet nur die Oberfläche der laufenden Instanz.
- Daten liegen im Ordner `daten` neben der Programmdatei: `marktscout.db` (Suchaufträge, Anzeigen, Einstellungen, ggf. API-Schlüssel) und `logs/`. Auf dem USB-Stick bleiben sie beim Programm.
- Version 0.2 legt beim ersten Start `marktscout.db.vor-0.2.sicherung` an. Rückkehr zu 0.1.0: Programmdatei 0.1.0 starten; sie liest die Datei weiter. Für den exakten alten Stand die Sicherung in `marktscout.db` umbenennen.
- Beenden: Tray → „Beenden“ oder in der Oberfläche „Programm beenden“. Das Schließen des Browserfensters beendet das Programm nicht.

Startoptionen:

| Option | Wirkung |
|---|---|
| `-daten <ordner>` | anderes Datenverzeichnis |
| `-port <n>` | anderer Port (Standard 47811) |
| `-kein-browser` | Browser nicht öffnen |
| `-kein-tray` | kein Tray-Symbol |
| `-version` | Version ausgeben |

## Suchauftrag

„+ Neuer Suchauftrag“ öffnet das Formular.

- **Art des Auftrags:** Allgemein oder Auto. Bei Auto erscheint der Abschnitt „Auto“.
- **Suchbegriff:** wird an die Seiten übergeben und für die Einstufung im Anzeigentext gesucht. Mehrere Suchbegriffe durch Komma trennen; jeder läuft als eigene Suche. Bei Autos als „Marke Modell“ (z. B. `ford focus, toyota avensis`); leer = alle Marken, nur über die Filter.
- **Orte Deutschland:** Ortsname oder Postleitzahl eingeben, Vorschlag mit Maus oder Pfeiltasten + Enter wählen. Umkreis je Ort änderbar.
- **Orte Niederlande:** vierstellige Postleitzahl (z. B. 5911 Venlo, 6041 Roermond), „Hinzufügen“ oder Enter.
- **Preis:**
  - Suchpreis = Obergrenze für „im Budget“.
  - Toleranz in % oder €: Anzeigen bis Suchpreis + Toleranz erscheinen als „in Toleranz“.
  - Mindestpreis: blendet billigere Anzeigen aus, auch „zu verschenken“.
  - VB-Spielraum: VB-Anzeigen, deren Betrag abzüglich X % unter der Obergrenze liegt, erscheinen als „über VB-Spielraum“.
  - Unter den Feldern steht die berechnete Obergrenze.
- **Pflichtwörter:** müssen unverneint in Titel oder Text stehen, sonst wird die Anzeige ausgeblendet.
- **Ausschlusswörter** (eigene und Standardliste), Wirkung jeweils wählbar:
  - *markieren:* nur hervorheben
  - *Titel filtern, Text markieren:* Treffer im Titel blendet aus
  - *hart filtern:* Treffer in Titel oder Text blendet aus
  - Verneinte Stellen („kein Tausch“, „nicht defekt“, „Tausch nicht möglich“) zählen nicht.
- **Sprachmodell:** Suchbeschreibung in eigenen Worten (Grundlage der KI-Bewertung); Haken „Neue Anzeigen nach jedem Lauf vom Sprachmodell bewerten“.
- **Intervall:** Minuten zwischen zwei automatischen Suchen (0 = aus, sonst ab 10).
- **Seiten je Ort:** Höchstzahl gelesener Ergebnisseiten je Ort (kleinanzeigen.de 25, marktplaats.nl 100 Treffer je Seite).

### Auto

- **Heimat:** Land und Postleitzahl, „Heimat ermitteln“. Setzt die Höchstentfernung auf 100 km, wenn keine eingetragen ist.
- **Höchstentfernung km (Luftlinie):** Anzeigen weiter weg werden ausgeblendet. Straßenentfernung ist meist 20–30 % länger.
- **AutoScout24:** sucht in Deutschland und den Niederlanden um die Heimat, Umkreis = Höchstentfernung. Suchbegriffe müssen dafür „Marke Modell“ sein.
- **Kraftstoff, Getriebe, Erstzulassung, Kilometer, Aufbau:** werden an die Seiten übergeben und danach an den Fahrzeugdaten geprüft. Fließheck: Seiten ohne eigene Angabe führen Fließhecks als Kleinwagen (kleinanzeigen.de auch als Limousine).
- **Bevorzugte Motoren:** eine Regel je Zeile, alle Bausteine müssen passen, „/“ trennt Alternativen:
  - Wort (`Ti-VCT`, `Valvematic`, `Ford`) – gesucht in Marke, Modell, Motorbezeichnung, Titel und Text
  - Hubraum `1.6` – Angabe „1.6“/„1,6“ oder Hubraum der Seite
  - Leistung `125ps` – Leistung der Seite ±3 PS oder Angabe im Text
  - Baujahre `2010-2014`
  - Beispiel: `Ford Focus 1.6 Ti-VCT 105ps/125ps`
- **Nur bevorzugte Motoren zeigen:** blendet Anzeigen ohne passende Regel aus.
- **Motor-Ausschlusswörter** (`EcoBoost, PureTech, PowerShift`): im Titel oder in der Motorbezeichnung blenden sie aus, im Text werden sie markiert.
- **Pluspunkte** (`Zahnriemen neu, distributieriem vervangen, Scheckheft`): grün markiert und als Kennzeichnung gezeigt.

### Vorlage

„Auftrag aus Vorlage …“ in der Seitenleiste, „Als Vorlage“ beim gewählten Auftrag.

1. „Leere Vorlage“ setzt die Vorlage mit Erklärungen ein.
2. Mit ChatGPT o. Ä.: „Anleitung für ChatGPT kopieren“, im Chat einfügen, die eigene Suchbeschreibung darunter schreiben, die Antwort komplett in das Feld „Vorlage“ einfügen. Text vor und nach dem Codeblock wird ignoriert.
3. Mit eingerichtetem Sprachmodell: Suchbeschreibung eintragen, „Mit Sprachmodell ausfüllen“.
4. „Als neuen Auftrag anlegen“ bzw. „Diesen Auftrag ersetzen“. Fehler erscheinen mit Zeilennummer. Deutsche Orte als Postleitzahl angeben.

## Ergebnisliste

- „Jetzt suchen“ startet die Suche, Fortschritt oben in der Kopfzeile. Danach werden die Anzeigentexte der Treffer geladen, die Preis- und Titelprüfung bestehen.
- Gruppiert nach Ort der Anzeige (Deutschland, dann Niederlande, alphabetisch; mit Heimat nach Entfernung), innerhalb nach Preis; Anzeigen ohne Betrag am Ende.
- Autos: Zeile mit Fahrzeugdaten, Entfernung als Luftlinie ab Heimat, Kennzeichnungen „Motor bevorzugt“ / „Motor ausgeschlossen“ / „Motor nicht bewertet“ und „+ Pluspunkt“.
- „KI-Bewertung“ an der Karte (mit eingerichtetem Sprachmodell): sechs Zeilen zu Motor, Zuverlässigkeit, Risiken, Wartung, Preis und Fazit unter der Karte.
- Anzeigen, die nicht mehr online sind, werden ausgeblendet (Grund „nicht mehr online“). Ein Suchlauf prüft Anzeigen, die er nicht mehr findet, automatisch nach.
- Kennzeichnungen: Quelle, neu, reserviert (nur marktplaats.nl), gelöscht, Preiseinordnung, „nur Vergleich“ (Suchbegriff nur verglichen, z. B. „fast wie eine RTX 2080“), „zweifelhaft“, „Ausschlusswort“.
- Hervorhebungen im Text: rot Ausschlusswort und Motor-Ausschlusswort, grün Pluspunkt, grau verneintes Ausschlusswort, blau Suchbegriff/Pflichtwort, gelb Suchbegriff als Vergleich.
- „Ausgeblendete zeigen“: zeigt ausgeblendete Anzeigen mit Grund.
- „Status prüfen“ (oben für alle, an der Karte für eine): ruft die Anzeige erneut ab und hält aktiv / reserviert / gelöscht fest.
- „Löschen“ an der Karte: entfernt die Anzeige aus dem Suchauftrag; sie erscheint bei späteren Suchen nicht wieder.

## Einstellungen

- Zeitsteuerung, Desktopmeldung, Ton: Hauptschalter. Meldung und Ton kommen nach jedem Suchlauf mit neuen sichtbaren Anzeigen.
- „Meldung testen“ gibt Desktopmeldung und Ton einmal aus.
- **Sprachmodell (optional):** Anbieter (Google Gemini, Anthropic Claude, OpenAI), API-Schlüssel, Modell (leer = Standard). „Modelle laden“ zeigt die Modelle des Schlüssels, „Verbindung testen“ stellt eine kurze Anfrage. Der Schlüssel wird in der Datendatei gespeichert und nicht mehr angezeigt; leer lassen behält ihn, „Schlüssel löschen“ entfernt ihn. Ohne gespeicherten Schlüssel gilt die Umgebungsvariable des Anbieters (`GEMINI_API_KEY`, `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`). Google-Schlüssel: aistudio.google.com → „Get API key“. Im kostenlosen Kontingent von Google darf Google gesendete Inhalte zur Verbesserung seiner Dienste nutzen.
- „Logdatei speichern“ lädt alle Logdateien als eine Textdatei herunter (zum Anhängen an ein Issue). Die Logdatei enthält Abruf-Adressen, Trefferzahlen und Fehler, keine Verkäuferdaten.

## Ton unter Linux

Der Ton wird mit `pw-play`, `paplay` oder `aplay` abgespielt (der erste vorhandene).
