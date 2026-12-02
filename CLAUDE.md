# Marktscout – Arbeitsgrundlage

## Stand

Wird bei jedem Arbeitsschritt überschrieben, nicht ergänzt.

- Version 0.1.0 ist das aktuelle Release (Tag `v0.1.0`). Branch `auto-suche`: Autosuche (Fahrzeugfilter, Heimat/Entfernung, AutoScout24, Motorregeln), Textvorlage (Anleitung für ChatGPT); Changelog-Abschnitt „Unveröffentlicht“.
- Alle Go- und Playwright-Tests grün; Gegenprobe der neuen Tests (gezielte Verfälschung) rot.
- `main` geschützt: Änderungen nur per Branch und PR, Prüfungen test (ubuntu/windows), ui, build müssen grün sein.
- Release-Job in der CI: Tag `v*` → Tests, Build, GitHub-Release mit Notiz aus beiden Changelogs (`scripts/release-notes.sh`). Ablauf in `CONTRIBUTING.de.md`.
- Kein eingebautes Sprachmodell: Der Nutzer hat die Anbindung (Vorlage ausfüllen, Anzeigen bewerten) wieder ausbauen lassen; nur auf ausdrücklichen Auftrag erneut einbauen.
- Programmordner des Nutzers: `~/Dokumente/Projekte/Marktscout` (außerhalb des Repos, per Syncthing abgeglichen); nach jedem Build beide Programmdateien dorthin kopieren, Instanz vorher sauber beenden.
- Datenformat nur ergänzen (Spalten/Tabellen hinzufügen), damit 0.1.0 die Datei weiter liest; vor der Ergänzung Sicherungskopie.
- Nicht von Hand geprüft: Tray/Meldung/Ton unter Windows, Start von FAT32/exFAT-Stick.
- Aufbau: `docs/de/AUFBAU.md`; Seiten: `docs/de/SEITEN.md`; Hürden: `docs/de/HUERDEN.md`.

## Dokumentation

- Jede Doku gibt es in Deutsch und Englisch, in getrennten Dateien mit gegenseitigem Link:
  - `README.md` (en) / `README.de.md` (de)
  - `CHANGELOG.md` (en) / `CHANGELOG.de.md` (de)
  - `docs/en/…` / `docs/de/…`
- Beide Sprachfassungen werden im selben Commit geändert und haben denselben Inhalt.
- Dokumentiert wird nur der aktuelle Stand. Weicht die Doku vom Code ab, wird die Doku korrigiert.
- Keine Historie: nichts darüber, was es früher gab, was verworfen oder entfernt wurde und warum.
- Ausnahme: Was nachweislich nicht funktioniert (live gesehen oder per Test belegt), wird mit Grund dokumentiert, damit derselbe Weg nicht erneut versucht wird. Ablage: `docs/de/HUERDEN.md` / `docs/en/OBSTACLES.md`.
- Versionsgeschichte nur im Changelog: je Version ein Stichpunkt pro Änderung, ohne Begründung.
- Anforderungen: `docs/de/ANFORDERUNGEN.md` / `docs/en/REQUIREMENTS.md`. Änderungen am Funktionsumfang dort nachziehen.

## Tests

- Keine Mocks: keine nachgebauten Server, vorgetäuschten Antworten oder ersetzten Funktionen. Echter Code, echte Eingaben, Seitenanbindung gegen die echten Seiten.
- Echte, abgespeicherte Antworten der Seiten sind erlaubt (Quelle, Abrufdatum, ohne Namen/Kontaktdaten). Ein Live-Test prüft, dass sie noch zur Seite passen.
- Jeder Test wird einmal gegen absichtlich kaputten Code laufen gelassen und muss fehlschlagen.
- Regeln für Mitwirkende: `CONTRIBUTING.md` / `CONTRIBUTING.de.md`.

## Persönliche Daten

- Öffentliches Repository: nichts committen oder im Chat ausgeben, was einen Nutzer verrät (E-Mail, Passwort, Cookies, Browserprofile, Schlüssel); Plattformen sperren identifizierte Konten.
- `scripts/datenschutz.sh`: Hooks (`git config core.hooksPath .githooks`) und CI-Schritt über Dateien und alle Commits. Commits nur mit der GitHub-noreply-Adresse (`git config user.email`).
