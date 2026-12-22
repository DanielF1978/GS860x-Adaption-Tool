# GS860x Adaption Tool

**DE** · [EN](#english)

Liest und löscht die **Getriebe-Adaptionen** (INPA „Adaptionswerte Byte 80–87“) der BMW-Getriebesteuergeräte **GS8.60.x** (ZF 5HP18 / 5HP19 / 5HP24) per DS2 – **ohne TunerPro, ohne Python**. Doppelklick auf die EXE, Auslesung ansehen im mitgelieferten Viewer (HTML, öffnet sich im Browser).

[**⬇ Download (neueste Version)**](../../releases/latest) · [Changelog](CHANGELOG.md) · [Adressen & Protokoll](docs/PROFILES.md)

## Unterstützte Steuergeräte

| Steuergerät | Getriebe | Lesen | Löschen | Status |
|---|---|---|---|---|
| BMW GS8.60.4 | ZF 5HP19 | ✔ | ✔ | am Fahrzeug getestet |
| BMW GS8.60.0 | ZF 5HP18 | ✔ | ✔ | am Fahrzeug getestet |
| BMW GS8.60.2 | ZF 5HP24 | (✔) | (✔) | **experimentell**, Adressen vom GS8.60.0 abgeleitet, am Fahrzeug nicht getestet |
| Audi 5HP-TCU | 5HP19/24 | – | – | nur im Viewer, experimentell |

Das Tool erkennt das Steuergerät selbst. Wer ein GS8.60.2 hat, kann helfen: [Auslesung einschicken](../../issues/new?template=auslesung.md).

## Benutzung
1. FTDI-K-Line-Kabel anschließen, **Zündung ein, Motor aus**.
2. `GS860x_Adaption_Tool_v1.5_DE.exe` (deutsch) oder `_EN.exe` (englisch) starten.
3. Menü: **1** auslesen · **2** löschen · **3** Ende. Das Ergebnis liegt als `.json` und `.html` neben der EXE, der Viewer öffnet sich selbst.
4. **Löschen** legt vorher eine Sicherung an, prüft die Kennungen im Steuergerät (Abbruch bei Abweichung) und fragt nach (`JA`/`YES`).

Optionen für Fortgeschrittene: `-read`, `-reset [-yes]`, `-port COMx`, `-out ORDNER`, `-raw`, `-noopen`.

> Windows meldet bei unsignierten EXEs eventuell SmartScreen oder ein Virenscanner schlägt an. Der Quellcode liegt hier, die Prüfsummen stehen als `SHA256SUMS.txt` am Release.

## Selbst bauen
Go ≥ 1.24: `cd src && GOOS=windows GOARCH=amd64 go build -o GS860x_Adaption_Tool.exe .`
Mit Icon/Dateiobjekt: `./build.sh` (braucht zusätzlich Python 3 mit Pillow).

## Lizenz
**PolyForm Noncommercial 1.0.0** (siehe [LICENSE](LICENSE)). Kostenlos für private Nutzung, Hobby, Forschung und gemeinnützige Zwecke, die Weitergabe ist erlaubt, **der Copyright-Hinweis muss erhalten bleiben**. **Kommerzielle Nutzung** (auch das Einsetzen im Geschäftsbetrieb oder der Verkauf/Umlabeln) ist ohne Zustimmung des Autors nicht erlaubt. Anfragen für Ausnahmen bitte über ein Issue.

## Haftung
Benutzung auf eigene Verantwortung, keine Gewähr. Das Löschen der Adaptionen setzt gelernte Werte zurück; das Getriebe lernt sie in den nächsten Fahrzyklen neu. Das Tool ist ein unabhängiges Projekt und steht in keiner Verbindung zu BMW, ZF oder Audi.

© 2026 @Daniel_F.

---

## English
Reads and deletes the **transmission adaptions** (INPA "adaption values byte 80–87") of BMW **GS8.60.x** controllers (ZF 5HP18 / 5HP19 / 5HP24) via DS2 – **no TunerPro, no Python**. Double-click the EXE, inspect the reading in the bundled HTML viewer.

[**⬇ Download (latest)**](../../releases/latest) · [Changelog](CHANGELOG.md) · [Addresses & protocol](docs/PROFILES.md)

**Supported:** GS8.60.4 (5HP19) and GS8.60.0 (5HP18) – read + delete tested on cars. GS8.60.2 (5HP24) – **experimental**, addresses derived from the GS8.60.0, not tested on a car; please [submit a reading](../../issues/new?template=auslesung.md). Audi 5HP TCU – viewer only, experimental.

**Use:** connect an FTDI K-line cable, ignition ON, engine OFF; run the `_EN.exe`; menu 1 read / 2 delete / 3 exit. Delete makes a backup, checks the controller signatures (aborts on mismatch) and asks for confirmation.

**Build:** Go ≥ 1.24, `cd src && GOOS=windows GOARCH=amd64 go build .` – or `./build.sh` (icon and file properties, needs Python 3 + Pillow).

**License:** PolyForm Noncommercial 1.0.0 – free for personal, hobby, research and non-profit use; the copyright notice must be kept; commercial use (including use in a business, reselling or relabeling) needs the author's permission. **Use at your own risk, no warranty.** Independent project, not affiliated with BMW, ZF or Audi.
