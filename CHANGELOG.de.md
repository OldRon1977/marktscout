# Changelog

English: [CHANGELOG.md](CHANGELOG.md)

## Unveröffentlicht

- Autosuche: Art „Auto“, Heimat mit Höchstentfernung (Luftlinie), Fahrzeugfilter Kraftstoff, Getriebe, Erstzulassung, Kilometer, Aufbau
- kleinanzeigen.de: Kategorie Autos mit Filtern, Fahrzeugdaten aus Trefferkarte und Detailseite; Zähler „… Gebrauchtwagen“ erkannt
- marktplaats.nl: Kategorie Auto's mit Filtern über Kennzahlen, Fahrzeugdaten aus der Suche
- Anbindung AutoScout24: Ortung von Postleitzahlen, Suche in Deutschland und den Niederlanden um die Heimat, Detailseite, Status
- Motorregeln (bevorzugt, Ausschlusswörter, nur bevorzugte) und Pluspunkte
- Mehrere Suchbegriffe je Auftrag, durch Komma getrennt
- Nachprüfung im Lauf nicht mehr gefundener Anzeigen; nicht mehr verfügbare Anzeigen ausgeblendet
- Suchauftrag als Textvorlage ein- und ausgeben, Anleitung für Chat-Sprachmodelle
- Optionale Sprachmodell-Anbindung (Google Gemini, Anthropic Claude, OpenAI): Vorlage ausfüllen, Anzeigen bewerten
- Datendatei: Fahrzeugdaten und Bewertungen; Sicherungskopie vor der Ergänzung
- AutoScout24: Mazda-Modelle mit Nummer im Pfad als „mazda6“
- Test der marktplaats.nl-Seitenfolge an kurze Ergebnisseiten angepasst

## 0.1.0 – 2026-11-14

- Anbindung kleinanzeigen.de: Ortsvorschläge, Suche, Detailseite, Status; Trefferzahl der Folgeseiten mit Toleranz geprüft (10 Treffer oder 5 %)
- Anbindung marktplaats.nl: Suche, Gesuch-Filter, Detailseite, Status; Blättern bis zu einer leeren Seite, der Gesamtzahl oder der Seitengrenze
- Mehrere Orte je Suchauftrag, Deutschland und Niederlande getrennt, je Ort eigener Umkreis
- Preisbewertung: Suchpreis, Toleranz, Mindestpreis, VB-Spielraum
- Textprüfung: Pflicht-/Ausschlusswörter mit drei Modi, Verneinung, Vergleichserkennung
- Ergebnisliste nach Ort und Preis, ohne Dubletten; Statusprüfung aktiv / reserviert / gelöscht; Löschen von Anzeigen
- SQLite-Speicher für Suchaufträge, Anzeigen, Treffer und Einstellungen
- Lokale Weboberfläche, bedienbar mit Maus und Tastatur
- Zeitsteuerung, Desktopmeldung, Ton, Tray-Symbol
- Logdatei mit Rotation und Export
- Programmdateien für Linux und Windows, portabel ohne Installation
- GitHub Actions: Tests unter Linux und Windows bei jedem Push und täglich, Oberflächentests mit Playwright, Build, Release bei Versions-Tags
- Pre-Commit- und Commit-Msg-Hook sowie CI-Prüfung gegen Daten, die einen Nutzer verraten (E-Mail-Adressen, Passwörter, Sitzungscookies, Schlüssel, Browserprofile, Autor-Adressen)
- Dokumentation in Deutsch und Englisch, Regeln für Mitwirkende, Issue-Formulare, Pull-Request-Vorlage
