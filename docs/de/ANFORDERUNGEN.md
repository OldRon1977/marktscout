# Anforderungen

Funktionsumfang. Vollständig umgesetzt.

English: [../en/REQUIREMENTS.md](../en/REQUIREMENTS.md)

## Plattform und Betrieb

- Läuft unter Linux und Windows direkt vom USB-Stick, ohne Installation.
- Je Betriebssystem eine ausführbare Datei, beide aus Linux heraus baubar.
- Bedienung über eine grafische Oberfläche (Maus und Tastatur), lokal im Browserfenster ausgeliefert.
- Daten (Suchaufträge, Anzeigen, Cache) liegen in einer Datei neben dem Programm.
- Abruf aller Seiten über einfache HTTP-Abrufe, ohne mitgelieferten Browser (siehe [SEITEN.md](SEITEN.md)).
- Beim ersten Start mit erweitertem Datenformat wird die Datendatei vorher als `marktscout.db.vor-0.2.sicherung` kopiert. Ergänzungen am Datenformat fügen nur hinzu; ältere Programmversionen lesen die Datei weiter.

## Technik

- Programmiersprache Go, je eine ausführbare Datei für Linux und Windows, gebaut unter Linux.
- Oberfläche in HTML/CSS/JavaScript, ins Programm eingebettet.
- SQLite als Datenbank über eine reine Go-Bibliothek.

## Tests

- Automatisch über GitHub Actions bei jedem Push und einmal täglich: Go-Tests unter Linux und Windows, Oberflächentests unter Linux.
- Oberflächentests mit Playwright im echten Browser gegen das laufende Programm.
- Live-Tests laufen auch auf den GitHub-Servern; alle Seiten antworten dort.
- Live-Tests der Sprachmodelle laufen nur, wenn ein Schlüssel als Umgebungsvariable gesetzt ist (in GitHub Actions als Repository-Secret).

## Quellen

- kleinanzeigen.de: Suche im Umkreis deutscher Orte.
- marktplaats.nl: Suche im Umkreis niederländischer Postleitzahlen.
- AutoScout24 (nur Autoaufträge): eine Suche in Deutschland und den Niederlanden um die Heimat, Umkreis = Höchstentfernung.
- mobile.de ist nicht angebunden (siehe [HUERDEN.md](HUERDEN.md)).
- kleinanzeigen.de: Eingabe von Ortsname oder Postleitzahl; der Ort wird aus den Vorschlägen der Seite ausgewählt.
- marktplaats.nl: Eingabe einer vierstelligen Postleitzahl. Liefert die Suche keine Entfernungsangaben (ungültige Postleitzahl), meldet das Tool einen Fehler.
- Gesuche bei marktplaats.nl werden über den Titel erkannt („Gezocht“, „Gevraagd“, „Zoek“) und ausgeblendet.
- Nur Angebote, keine Gesuche.
- Die Suche selbst läuft ohne Login. Der Login wird nur für die Seitenanalyse genutzt.

## Suchauftrag

- Speicherbar, nachträglich änderbar.
- Art: allgemein oder Auto.
- Suchbegriffe, durch Komma getrennt; jeder läuft als eigene Suche. Bei Autoaufträgen als „Marke Modell“; leer = alle Marken, nur über die Filter.
- Ortsliste DE und Ortsliste NL, jeder Ort mit eigenem Umkreis (Standard 10 km). Beide Listen laufen in einem Suchlauf.
- Pflichtwörter und Ausschlusswörter.
- Standard-Ausschlussliste, pro Auftrag abschaltbar und ergänzbar:
  - DE: defekt, Bastler, für Bastler, Tausch, tausche, nur OVP, leere Verpackung, Ersatzteile, kaputt
  - NL: defect, kapot, ruilen, onderdelen, voor onderdelen, alleen doos
- Preis:
  - Suchpreis als Obergrenze.
  - Toleranz wahlweise in % oder €; effektive Obergrenze = Suchpreis + Toleranz.
  - Optionaler Mindestpreis (Standard leer).
  - „VB“ mit Betrag zählt als Betrag, wird als VB gekennzeichnet.
  - Option „VB-Spielraum“ (ankreuzbar, mit X %): Bei VB-Anzeigen wird zusätzlich der Betrag abzüglich X % gegen die Obergrenze geprüft. Beispiel: Obergrenze 550 €, VB-Spielraum 10 %, Anzeige „600 € VB“ → 540 € → wird angezeigt, gekennzeichnet als „über VB-Spielraum“. Sortiert wird nach dem angegebenen Betrag.
- Intervall für zeitgesteuerte Ausführung.

## Autosuche

- Heimat: Land und Postleitzahl (DE oder NL); Koordinaten über AutoScout24 ermittelt.
- Höchstentfernung in km Luftlinie ab Heimat. Anzeigen weiter weg werden ausgeblendet; Anzeigen ohne Koordinaten werden nicht ausgeblendet.
- Fahrzeugfilter: Kraftstoff, Getriebe, Erstzulassung von–bis, höchster Kilometerstand, Aufbau. Die Filter werden an jede Seite übergeben, soweit sie dort abbildbar sind, und danach im Programm an den Fahrzeugdaten der Anzeige geprüft. Unbekannte Werte gelten als passend.
- Fahrzeugdaten je Anzeige: Marke, Modell, Motorbezeichnung, Erstzulassung, Kilometerstand, Kraftstoff, Getriebe, Aufbau, Leistung, Hubraum, Leergewicht, NAP, Merkmale (z. B. Scheckheft, HU, Zahnriemenwechsel).
- Motorregeln:
  - Bevorzugte Motoren als Regeln aus Bausteinen (Wort, Hubraum „1.6“, Leistung „125ps“, Baujahre „2010-2014“, Alternativen mit „/“). Kennzeichnung „Motor bevorzugt“.
  - Motor-Ausschlusswörter: in Titel oder Motorbezeichnung blenden aus, im Text markieren. Verneinte Stellen zählen nicht.
  - Option „Nur bevorzugte Motoren zeigen“.
  - Pluspunkte: Wörter in Titel, Text oder Merkmalen werden grün markiert und als Kennzeichnung gezeigt; NAP zählt als Pluspunkt.
- Nachprüfung: Anzeigen, die ein Suchlauf nicht mehr findet und deren Status älter als 6 Stunden ist, werden über die Detailseite geprüft (höchstens 40 je Lauf).

## Vorlage

- Ein Suchauftrag lässt sich als Textvorlage ein- und ausgeben.
- Leere Vorlage mit Erklärungen; Anleitung für ein Chat-Sprachmodell (Vorlage und Regeln) zum Kopieren.
- Eingefügte Vorlage: Inhalt eines Codeblocks zählt, Text darum wird ignoriert. Fehler werden mit Zeilennummer gemeldet.
- Deutsche Orte als Postleitzahl oder genauer Ortsname; nicht eindeutige Namen sind ein Fehler.
- Ein bestehender Auftrag kann als Vorlage ausgegeben, geändert und ersetzt werden.

## Sprachmodell (optional)

- Anbieter wählbar: Google Gemini, Anthropic Claude, OpenAI.
- Schlüssel in den Einstellungen (Datendatei) oder als Umgebungsvariable (`GEMINI_API_KEY`/`GOOGLE_API_KEY`, `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`). Der Schlüssel wird nie angezeigt und nie protokolliert. Ein Anbieterwechsel verwirft den gespeicherten Schlüssel.
- Modell frei wählbar, Liste vom Anbieter abrufbar. Ohne Angabe: Anthropic `claude-opus-5-5`, Google das neueste „gemini-X-flash“, OpenAI das neueste „gpt-X-mini“.
- Vorlage ausfüllen: aus einer Suchbeschreibung; meldet die Prüfung Fehler, bekommt das Modell sie einmal zur Korrektur.
- Anzeige bewerten: Motor (mit Motorcode, falls bestimmbar), Zuverlässigkeit, Risiken, Wartung, Preis, Fazit; Grundlage ist die Suchbeschreibung des Auftrags. Einzeln per Knopf oder nach jedem Lauf für neue sichtbare Anzeigen (höchstens 20 je Lauf). Telefonnummern und E-Mail-Adressen werden vor dem Senden aus dem Text entfernt.
- Ohne Schlüssel arbeitet das Programm vollständig ohne Sprachmodell.

## Textprüfung

- Der Anzeigentext wird abgerufen und auf Pflicht- und Ausschlusswörter geprüft.
- Wirkung der Ausschlusswörter, pro Suchauftrag einstellbar, getrennt für Standard-Ausschlussliste und eigene Ausschlusswörter:
  - **markieren**: Anzeige bleibt sichtbar, Fundstelle in Titel und Text hervorgehoben.
  - **Titel filtern** (Standard): Treffer im Titel blendet aus, Treffer im Text markiert.
  - **hart filtern**: Treffer in Titel oder Text blendet aus.
- Vom Regelwerk als verneint erkannte Fundstellen („kein Tausch“, „nicht defekt“) zählen in keinem Modus als Treffer, werden aber dezent markiert.
- Ausgeblendete Anzeigen bleiben über einen Schalter „Ausgeblendete zeigen“ einsehbar, mit Grund.
- Bewertung durch ein Regelwerk (austauschbarer Baustein, Schnittstelle `textpruefung.Bewerter`). Erkennt Vergleichsmuster („wie eine“, „fast wie“, „vergleichbar mit“, „besser als“, „statt“) und Verneinungen („kein Tausch“, „nicht defekt“). Einstufung: echt / zweifelhaft / Vergleich.
- Abrufe gedrosselt; bereits geprüfte Anzeigen werden zwischengespeichert.

## Ergebnisliste

- Dubletten aus sich überschneidenden Umkreisen werden zusammengeführt.
- Sortierung: Standort aus der Anzeige, innerhalb des Orts nach Preis.
- Anzeigen ohne festen Preis (VB ohne Betrag, auf Anfrage, verschenken) am Ende der Ortsgruppe.
- Preiskennzeichnung: „im Budget“ bis Suchpreis, „in Toleranz“ darüber mit Abweichung (z. B. „+8 %“).
- Kennzeichnung „neu seit letzter Suche“.
- Mit Heimat: Gruppen nach kleinster Entfernung sortiert, Entfernung als Luftlinie ab Heimat.
- Nicht mehr verfügbare Anzeigen (gelöscht) sind ausgeblendet, Grund „nicht mehr online“.

## Gespeicherte Anzeigen

- Neu prüfen: Status aktiv / reserviert / gelöscht. „Reserviert“ gibt es nur bei marktplaats.nl.
- Reservierte Anzeigen erscheinen normal in der Ergebnisliste, gekennzeichnet als „reserviert“.
- Manuell löschen. Gelöschte Anzeigen erscheinen bei späteren Suchläufen dieses Auftrags nicht wieder.

## Zeitsteuerung und Benachrichtigung

- Läuft, solange das Programm geöffnet ist; minimierbar in den Infobereich (Tray).
- Intervall pro Suchauftrag.
- Neue sichtbare Treffer nach einem Suchlauf (manuell oder zeitgesteuert): Ton und Desktopmeldung. Hauptschalter für Zeitsteuerung, Desktopmeldung und Ton.

## Logdatei

- Das Programm schreibt eine Logdatei neben die Daten (Abrufe, Fehler, Ergebnis je Suchlauf).
- Schaltfläche „Logdatei speichern“: speichert eine Kopie an einen frei wählbaren Ort, zum Anhängen an ein Issue.
- Die Logdatei enthält keine Kontaktdaten aus Anzeigen.
- Ältere Logdateien werden nach Größe rotiert.
