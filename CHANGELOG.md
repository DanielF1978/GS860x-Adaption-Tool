# Changelog

## v1.5 (2026-12-22)
- Umbenannt in **GS860x Adaption Tool** (vorher GS8604 Adaption Tool) / renamed to **GS860x Adaption Tool**.
- Profile: BMW GS8.60.4 (5HP19) und GS8.60.0 (5HP18) am Fahrzeug getestet (Lesen + Löschen); GS8.60.2 (5HP24) experimentell.
- Viewer v1.7: Byte 86 für GS8.60.0/.2 (Wert 1 = N→D, Wert 2 = N→R, Grenzen ±1,0 bar), Wasserzeichen und Fußzeile.
- EXE: Icon und Dateiobjekt (Version, Copyright), Lizenzhinweis in der Konsole.
- Lizenz: PolyForm Noncommercial 1.0.0.

## v1.4
- GS8.60.0/.2: lesen die zweiten Felder (die Werte, die INPA anzeigt) plus Byte 82/86/87.

## v1.0 – v1.3
- Erstes Lesen/Löschen per DS2 ohne TunerPro, DE/EN-EXE, Auto-Erkennung des Steuergeräts, Sicherung und Signaturprüfung vor dem Löschen.
