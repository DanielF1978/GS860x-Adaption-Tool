# Profile, Adressen, Protokoll / Profiles, addresses, protocol

Konfidenz / confidence: **[F]** am Fahrzeug bestätigt / confirmed on a car, **[G]** aus Steuergeräte-Code gelesen / read from ECU code, **[V]** abgeleitet / derived, **[?]** offen / open.

## Protokoll / Protocol
- K-Line über FTDI-Kabel, DS2, **9600 Baud, 8E1**, Steuergerät-Adresse `0x32`. Telegramm `[Adr][Länge inkl. Prüfsumme][Befehl][Daten][CS]`, CS = XOR aller Bytes. Das Kabel-Echo wird automatisch erkannt. **[F]**
- RAM lesen (Befehl `06`, Modus `04`): `32 09 06 04 FF AA AA NN CS`, Antwort `32 NN+4 A0 <Daten> CS`. **[F]**
- Adaptionen löschen (Auftrag `0x43`): `32 04 43 75`, Antwort `32 04 A0 96`. GS8.60.4 **[F]**, GS8.60.0 **[F]**, GS8.60.2 **[V]** (gleicher Handler im Code).

## Aufbau der Adaptionsblöcke / Block structure
Jeder Block hat eine Kennung (z. B. `A11A`), zwei Zähler, dann ein **erstes Feld = Sammler** (Zwischenwerte) und ein **zweites Feld = Adaptionswert**. INPA zeigt das **zweite** Feld. Skalierung der Druckwerte: **0,05 bar je Zähler**, vorzeichenbehaftet. / INPA shows the **second** field; pressure values are signed, 0.05 bar per count.

## GS8.60.4 (ZF 5HP19, SW 20C0/22C0) **[G]**
| INPA-Byte | Inhalt | RAM | Form |
|---|---|---|---|
| 80 | Schaltdruck | `9B68` | 55 B, 11×5, ×0,05 bar |
| 81 | Flare | `9A3A` | 22 Worte, 1/min |
| 82 | Wandlerkupplung (GWK) | `9A02` | 1 Wort, ‰ |
| 84 | Fülldruck | `9B0A` | 16 Worte, 4×4, ×0,05 bar |
| 85 | GLÜ (Überschneidung) | `9AA8` | 60 B, 2×10×3 |
| 86 | Gangeinlegen | `9A06` | 2 Worte, ×0,05 bar |
| 87 | Schubrückschaltung | `9BA6` / `9BCE` | je 20 Worte |
Kennungen: `1234` bei `9A04`, `DEAD` bei `9A0A`, `1235` bei `9A0C`. Lerngrenze Byte 86: −10 / +40 Zähler.

## GS8.60.0 (ZF 5HP18, `B22K4_0419D0`) **[F]**
| INPA-Byte | Kennung | Sammler | **Adaptionswert** | Form |
|---|---|---|---|---|
| 81 Flare | `A11A` bei `9A36` | `9A3C` | **`9A68`** | 22 Worte |
| 85 GLÜ | `ACDC` bei `9A94` | `9A96` | **`9AD2`** | 60 B, 2×10×3 (nur das mittlere Byte je Dreier belegt) |
| 84 Fülldruck | `A33A` bei `9B12` | `9B14` | **`9B34`** | 32 B |
| 80 Schaltdruck | `A44A` bei `9B58` | `9B5E` | **`9B96`** | 55 B, 11×5 |
| 87 Zusatzblock | `A55A` bei `9BCE` | `9BD8` | **`9BD0`** | 16 B, Bedeutung **[?]** |
| 82 GWK | `1234` bei `9CA6` | – | **`9CA8`** | 1 Wort, ‰ |
| 86 Gangeinlegen | | – | **`9CAA`** = N→D, **`9CAC`** = N→R | 2 Worte, ×0,05 bar **[F]** |
Lerngrenze Byte 86: −20 / +20 Zähler (−1,0 / +1,0 bar), Lernschritt ±2. Das Wort `9CB0` zählt im Betrieb, Bedeutung **[?]**.

## GS8.60.2 (ZF 5HP24, `B220W_0305D0`) – experimentell / experimental **[V]**
Erkennung über `A11A` bei `9A66`. Adressen der Adaptionswerte aus dem GS8.60.0 übernommen, Flare-Wert bei `9A80` mit 10 Worten. **Am Fahrzeug nicht getestet.** Das Tool prüft vor dem Löschen die Kennungen und bricht bei Abweichung ab. Auslesungen bitte als Issue einreichen („Auslesung einschicken“).
