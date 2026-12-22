// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Required Notice: Copyright 2026 @Daniel_F.
// GS860x Adaption Tool - https://github.com/DanielF1978/GS860x-Adaption-Tool

package main

import (
	"fmt"
	"time"
)

// Profile: "gs8604" (BMW GS8.60.4, ZF 5HP19, 20C0/22C0), "gs8602" (GS8.60.2, 5HP24), "gs8600" (GS8.60.0, 5HP18)
var prof = "gs8604"

var blocks8604 = []block{{"RA82", 0x9A02, 12}, {"RA81a", 0x9A3A, 22}, {"RA81b", 0x9A50, 22},
	{"RA85a", 0x9AA8, 30}, {"RA85b", 0x9AC6, 30}, {"RA84", 0x9B0A, 32},
	{"RA80a", 0x9B68, 28}, {"RA80b", 0x9B84, 27}, {"RA87a", 0x9BA6, 20},
	{"RA87b", 0x9BBA, 20}, {"RA87c", 0x9BCE, 20}, {"RA87d", 0x9BE2, 20}}

func chunkRange(start, end int) []block {
	var out []block
	for a := start; a < end; a += 32 {
		n := 32
		if a+n > end {
			n = end - a
		}
		out = append(out, block{fmt.Sprintf("R%04X", a), a, n})
	}
	return out
}

func setProfile(id string) {
	prof = id
	switch id {
	case "gs8600":
		blocks = append(chunkRange(0x9A36, 0x9BE0), block{"R9CA6", 0x9CA6, 12})
	case "gs8602":
		blocks = append(chunkRange(0x9A66, 0x9BE0), block{"R9CA6", 0x9CA6, 12})
	default:
		blocks = blocks8604
	}
}

func profLabel() string {
	switch prof {
	case "gs8600":
		return "BMW GS8.60.0 (ZF 5HP18)  [" + tr("am Fahrzeug bestätigt (Lesen, Adressen)", "confirmed on a car (reading, addresses)") + "]"
	case "gs8602":
		return "BMW GS8.60.2 (ZF 5HP24)  [" + tr("aus Code abgeleitet, nicht am Fahrzeug getestet", "derived from code, not tested on a car") + "]"
	}
	return "BMW GS8.60.4 (ZF 5HP19, 20C0/22C0)"
}

func word(p port, ecu byte, echo *int, addr int) (int, bool) {
	for t := 0; t < 2; t++ {
		d, err := transact(p, ecu, addr, 2, echo, 700*time.Millisecond)
		if err == nil {
			return int(d[0])<<8 | int(d[1]), true
		}
	}
	return 0, false
}

// detect erkennt die Software an den Speicher-Kennungen im RAM und stellt das Profil ein.
func detect(p port, ecu byte, echo *int) bool {
	setProfile("gs8604")
	d, err := transact(p, ecu, 0x9A02, 12, echo, 1000*time.Millisecond)
	if err == nil && int(d[2])<<8|int(d[3]) == 0x1234 && int(d[8])<<8|int(d[9]) == 0xDEAD && int(d[10])<<8|int(d[11]) == 0x1235 {
		return true
	}
	if v, ok := word(p, ecu, echo, 0x9A36); ok && v == 0xA11A {
		setProfile("gs8600")
		return true
	}
	if v, ok := word(p, ecu, echo, 0x9A66); ok && v == 0xA11A {
		setProfile("gs8602")
		return true
	}
	return false
}

func memAt(ram map[string][]byte, addr int) (byte, bool) {
	for _, b := range blocks {
		if addr >= b.Addr && addr < b.Addr+b.Len {
			if d, ok := ram[b.Name]; ok {
				return d[addr-b.Addr], true
			}
		}
	}
	return 0, false
}

type rng struct{ a, n int }

// Adaptionswerte (so wie INPA sie anzeigt), GS8.60.0 / .2. INPA liest das zweite Feld jedes Blocks
// (9A68, 9AD2, 9B34, 9B96); das erste Feld ist der Sammler mit Zwischenwerten. GS8.60.0 am Fahrzeug
// bestaetigt, GS8.60.2 uebernommen [?].
func learnRanges() []rng {
	fl := rng{0x9A68, 44}
	if prof == "gs8602" {
		fl = rng{0x9A80, 20}
	}
	return []rng{fl, {0x9AD2, 60}, {0x9B34, 32}, {0x9B96, 55}, {0x9BD0, 16}, {0x9CA8, 2}, {0x9CAA, 4}}
}

// Anzahl gelernter (nicht-0) Adaptionsbytes, ohne Kennungen
func learned(ram map[string][]byte) int {
	n := 0
	if prof == "gs8604" {
		for name, d := range ram {
			for i, v := range d {
				if name == "RA82" && ((i >= 2 && i <= 3) || (i >= 8 && i <= 11)) {
					continue
				}
				if v != 0 {
					n++
				}
			}
		}
		return n
	}
	for _, r := range learnRanges() {
		for a := r.a; a < r.a+r.n; a++ {
			if v, ok := memAt(ram, a); ok && v != 0 {
				n++
			}
		}
	}
	return n
}

func signatures(ram map[string][]byte) bool {
	if prof == "gs8604" {
		r := ram["RA82"]
		m := [3]int{int(r[2])<<8 | int(r[3]), int(r[8])<<8 | int(r[9]), int(r[10])<<8 | int(r[11])}
		if m == [3]int{0x1234, 0xDEAD, 0x1235} {
			fmt.Println(tr("Speicher-Kennungen 1234/DEAD/1235: ok", "Memory signatures 1234/DEAD/1235: ok"))
			return true
		}
		fmt.Printf(tr("Speicher-Kennungen ABWEICHEND: %04X/%04X/%04X (andere Software?)\n", "Memory signatures DIFFER: %04X/%04X/%04X (other software?)\n"), m[0], m[1], m[2])
		return false
	}
	flm := 0x9A36
	if prof == "gs8602" {
		flm = 0x9A66
	}
	want := []struct{ a, v int }{{flm, 0xA11A}, {0x9A94, 0xACDC}, {0x9B12, 0xA33A}, {0x9B58, 0xA44A}, {0x9BCE, 0xA55A}, {0x9CA6, 0x1234}}
	ok := true
	for _, w := range want {
		h, ok1 := memAt(ram, w.a)
		l, ok2 := memAt(ram, w.a+1)
		if !ok1 || !ok2 || int(h)<<8|int(l) != w.v {
			ok = false
			fmt.Printf(tr("Kennung bei FFFF%04X weicht ab (erwartet %04X)\n", "Signature at FFFF%04X differs (expected %04X)\n"), w.a, w.v)
		}
	}
	if ok {
		fmt.Println(tr("Speicher-Kennungen (A11A/ACDC/A33A/A44A/A55A/1234): ok", "Memory signatures (A11A/ACDC/A33A/A44A/A55A/1234): ok"))
	}
	return ok
}
