// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Required Notice: Copyright 2026 @Daniel_F.
// GS860x Adaption Tool - https://github.com/DanielF1978/GS860x-Adaption-Tool

package main

import (
	"bufio"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed viewer.html
var viewerHTML string

const version = "1.5"
const toolName = "GS860x Adaption Tool"
const credit = "@Daniel_F."

type port interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Purge()
	Close()
}

type block struct {
	Name string
	Addr int
	Len  int
}

var blocks = blocks8604

var forcedLang = "" // per -ldflags "-X main.forcedLang=de|en"

var de = forcedLang == "de" || (forcedLang == "" && isGerman())

func tr(d, e string) string {
	if de {
		return d
	}
	return e
}

func xor(b []byte) byte {
	var c byte
	for _, x := range b {
		c ^= x
	}
	return c
}

func readN(p port, n int, to time.Duration) []byte {
	buf := make([]byte, 0, n)
	end := time.Now().Add(to)
	tmp := make([]byte, 64)
	for len(buf) < n && time.Now().Before(end) {
		want := n - len(buf)
		if want > len(tmp) {
			want = len(tmp)
		}
		k, _ := p.Read(tmp[:want])
		buf = append(buf, tmp[:k]...)
	}
	return buf
}

var rawOut bool

func hx(b []byte) string { return strings.ToUpper(hex.EncodeToString(b)) }

// exchange sendet ein Telegramm und liefert den kompletten Antwortframe (inkl. Header und Pruefsumme)
func exchange(p port, req []byte, echo *int, rto time.Duration) ([]byte, error) {
	ecu := req[0]
	p.Purge()
	if _, err := p.Write(req); err != nil {
		return nil, err
	}
	if rawOut {
		fmt.Println("TX", hx(req))
	}
	var pre []byte
	if *echo != 2 {
		e := readN(p, len(req), 500*time.Millisecond)
		if rawOut {
			fmt.Println("EC", hx(e))
		}
		if string(e) == string(req) {
			*echo = 1
		} else if *echo == 1 {
			return nil, errors.New("echo")
		} else {
			*echo = 2
			pre = e
		}
	}
	hdr := pre
	if len(hdr) > 3 {
		hdr = hdr[:3]
	}
	if len(hdr) < 3 {
		hdr = append(append([]byte{}, hdr...), readN(p, 3-len(hdr), rto)...)
	}
	if len(hdr) < 3 {
		return nil, errors.New("timeout")
	}
	if hdr[0] != ecu {
		return nil, fmt.Errorf("addr %02X", hdr[0])
	}
	length := int(hdr[1])
	var rest []byte
	if len(pre) > 3 {
		rest = append(rest, pre[3:]...)
	}
	if need := length - 3 - len(rest); need > 0 {
		rest = append(rest, readN(p, need, rto)...)
	}
	frame := append(append([]byte{}, hdr...), rest...)
	if rawOut {
		fmt.Println("RX", hx(frame))
	}
	if len(frame) != length || length < 4 {
		return nil, errors.New("incomplete")
	}
	if xor(frame[:len(frame)-1]) != frame[len(frame)-1] {
		return nil, errors.New("checksum")
	}
	if frame[2] != 0xA0 {
		return nil, fmt.Errorf("status %02X", frame[2])
	}
	return frame, nil
}

func transact(p port, ecu byte, addr, n int, echo *int, rto time.Duration) ([]byte, error) {
	req := []byte{ecu, 0x09, 0x06, 0x04, 0xFF, byte(addr >> 8), byte(addr), byte(n)}
	req = append(req, xor(req))
	f, err := exchange(p, req, echo, rto)
	if err != nil {
		return nil, err
	}
	d := f[3 : len(f)-1]
	if len(d) != n {
		return nil, errors.New("length")
	}
	return d, nil
}

// DS2 Auftrag 0x43 "Adaptionswerte selektiv zuruecksetzen" (GS8.60.4: Handler ignoriert Parameter, setzt alle 7 Bloecke zurueck)
func resetAdaptions(p port, ecu byte, echo *int) error {
	req := []byte{ecu, 0x04, 0x43}
	req = append(req, xor(req))
	_, err := exchange(p, req, echo, 2000*time.Millisecond)
	return err
}

type blk struct {
	Addr string `json:"addr"`
	Hex  string `json:"hex"`
}
type result struct {
	Format  string         `json:"format"`
	Version int            `json:"version"`
	Base    string         `json:"base"`
	Time    string         `json:"time"`
	Ecu     string         `json:"ecu"`
	Blocks  map[string]blk `json:"blocks"`
	Profile string         `json:"profile"`
	Tool    string         `json:"tool"`
}

func readAll(p port, ecu byte, echo *int, verbose bool) (*result, map[string][]byte, error) {
	res := &result{"5hp19-adaptions", 1, "FFFF9A00", time.Now().Format("2006-01-02T15:04:05"), fmt.Sprintf("0x%02X", ecu), map[string]blk{}, prof, fmt.Sprintf("%s v%s - %s", toolName, version, credit)}
	ram := map[string][]byte{}
	for _, b := range blocks {
		var d []byte
		var err error
		for t := 0; t < 4; t++ {
			d, err = transact(p, ecu, b.Addr, b.Len, echo, 1000*time.Millisecond)
			if err == nil {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		if err != nil {
			return nil, nil, fmt.Errorf("%s FFFF%04X: %v", b.Name, b.Addr, err)
		}
		res.Blocks[b.Name] = blk{fmt.Sprintf("FFFF%04X", b.Addr), hx(d)}
		ram[b.Name] = d
		if verbose {
			fmt.Printf("%-6s FFFF%04X  %2d Byte  ok\n", b.Name, b.Addr, b.Len)
		}
	}
	return res, ram, nil
}

func outputDir(want string) string {
	dir := want
	if dir == "" {
		if exe, err := os.Executable(); err == nil {
			dir = filepath.Dir(exe)
		}
	}
	test := filepath.Join(dir, ".w")
	if f, err := os.Create(test); err != nil {
		dir = os.TempDir()
	} else {
		f.Close()
		os.Remove(test)
	}
	return dir
}

func save(res *result, dir, prefix string, open bool) string {
	stamp := time.Now().Format("20060102_150405")
	js, _ := json.MarshalIndent(res, "", " ")
	jf := filepath.Join(dir, prefix+stamp+".json")
	hf := filepath.Join(dir, prefix+stamp+".html")
	os.WriteFile(jf, js, 0644)
	lang := "en"
	if de {
		lang = "de"
	}
	html := strings.Replace(viewerHTML, `<script id="preload" type="application/json"></script>`, `<script>window.FORCE_LANG='`+lang+`';</script><script id="preload" type="application/json">`+string(js)+`</script>`, 1)
	os.WriteFile(hf, []byte(html), 0644)
	fmt.Println(tr("Gespeichert:\n  ", "Saved:\n  ") + hf + "\n  " + jf)
	if open {
		openFile(hf)
	}
	return hf
}

func probe(name string, ecu byte, baud int) (port, int, bool) {
	p, err := openPort(name, baud)
	if err != nil {
		fmt.Printf("  %s: %s (%v)\n", name, tr("nicht nutzbar", "not usable"), err)
		return nil, 0, false
	}
	echo := 0
	for i := 0; i < 2; i++ {
		if _, err := transact(p, ecu, blocks[0].Addr, blocks[0].Len, &echo, 700*time.Millisecond); err == nil {
			return p, echo, true
		}
	}
	p.Close()
	fmt.Printf("  %s: %s\n", name, tr("keine Antwort", "no answer"))
	return nil, 0, false
}

func pause(noWait bool) {
	if noWait {
		return
	}
	fmt.Print(tr("\nEnter drücken zum Beenden ...", "\nPress Enter to exit ..."))
	stdin.ReadString('\n')
}

func openFile(path string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	case "darwin":
		c = exec.Command("open", path)
	default:
		c = exec.Command("xdg-open", path)
	}
	c.Start()
}

var stdin = bufio.NewReader(os.Stdin)

func ask(q string) string {
	fmt.Print(q)
	s, err := stdin.ReadString('\n')
	if err != nil && s == "" {
		fmt.Println()
		return "3" // Eingabe geschlossen: beenden
	}
	return strings.ToUpper(strings.TrimSpace(s))
}

func doReset(p port, ecu byte, echo *int, dir string, yes bool) bool {
	fmt.Println(tr("\n--- Adaptionen löschen ---", "\n--- Delete adaptions ---"))
	res, ram, err := readAll(p, ecu, echo, false)
	if err != nil {
		fmt.Println(tr("Sicherung nicht möglich, Abbruch: ", "Backup failed, aborting: ") + err.Error())
		return false
	}
	if !signatures(ram) {
		fmt.Println(tr("Abbruch: Das ist offenbar nicht die erwartete Software (GS8.60.4 20C0/22C0). Es wird nichts gelöscht.", "Aborted: this is not the expected software (GS8.60.4 20C0/22C0). Nothing will be deleted."))
		return false
	}
	fmt.Printf(tr("Aktuell gelernt: %d Werte (ungleich 0).\n", "Currently learned: %d values (non-zero).\n"), learned(ram))
	fmt.Print(tr("Sicherung vor dem Löschen: ", "Backup before deleting: "))
	save(res, dir, "Sicherung_vor_Loeschen_", false)
	if prof == "gs8604" {
		fmt.Println(tr("\nAlle sieben Adaptionen (Byte 80, 81, 82, 84, 85, 86, 87) werden auf 0 gesetzt, das Getriebe lernt danach neu.", "\nAll seven adaptions (bytes 80, 81, 82, 84, 85, 86, 87) will be set to 0; the transmission then learns again."))
	} else {
		fmt.Println(tr("\nAlle Adaptionen (Flare, GLÜ, Fülldruck, Schaltdruck, Zusatzblock) werden auf 0 gesetzt, das Getriebe lernt danach neu.", "\nAll adaptions (flare, GLÜ, fill pressure, shift pressure, extra block) will be set to 0; the transmission then learns again."))
	}
	fmt.Println(tr("Der Fehlerspeicher bleibt unberührt. Zündung muss an sein, Fahrzeug am besten stehend.", "The fault memory is not touched. Ignition must be on, vehicle preferably standing."))
	if !yes {
		if ask(tr("Zum Löschen JA eingeben: ", "Type YES to delete: ")) != tr("JA", "YES") {
			fmt.Println(tr("Abgebrochen, nichts gelöscht.", "Cancelled, nothing deleted."))
			return false
		}
	}
	if err := resetAdaptions(p, ecu, echo); err != nil {
		fmt.Println(tr("Steuergerät hat den Löschbefehl nicht bestätigt: ", "The controller did not acknowledge the delete command: ") + err.Error())
		return false
	}
	fmt.Println(tr("Löschbefehl bestätigt (Status A0). Prüfe nach ...", "Delete command acknowledged (status A0). Verifying ..."))
	time.Sleep(1500 * time.Millisecond)
	res2, ram2, err := readAll(p, ecu, echo, false)
	if err != nil {
		fmt.Println(tr("Kontroll-Lesen fehlgeschlagen: ", "Verification read failed: ") + err.Error())
		return false
	}
	n := learned(ram2)
	signatures(ram2)
	if n == 0 {
		fmt.Println(tr("ERFOLG: Alle Adaptionen sind jetzt 0.", "SUCCESS: all adaptions are now 0."))
	} else {
		fmt.Printf(tr("ACHTUNG: %d Werte sind noch ungleich 0.\n", "WARNING: %d values are still non-zero.\n"), n)
	}
	save(res2, dir, "Nach_Loeschen_", false)
	fmt.Println(tr("Empfehlung: Zündung aus, kurz warten, wieder an. Danach lernt das Getriebe neu (warmes Öl, gleichmäßig fahren).", "Recommendation: ignition off, wait briefly, on again. The transmission now relearns (warm oil, steady driving)."))
	return n == 0
}

func main() {
	portArg := flag.String("port", "", "COM port (z. B. COM3); leer = automatisch / empty = auto")
	ecuArg := flag.Int("addr", 0x32, "DS2 address of the transmission ECU")
	baud := flag.Int("baud", 9600, "baud rate")
	noWait := flag.Bool("nowait", false, "do not wait for Enter at the end")
	noOpen := flag.Bool("noopen", false, "do not open the viewer")
	doRd := flag.Bool("read", false, "read only, no menu")
	doRs := flag.Bool("reset", false, "delete adaptions (asks for confirmation), no menu")
	yes := flag.Bool("yes", false, "with -reset: no confirmation question")
	flag.BoolVar(&rawOut, "raw", false, "print raw telegrams")
	outDir := flag.String("out", "", "output folder (default: next to the exe)")
	flag.Parse()
	if flag.NArg() > 0 && *portArg == "" {
		*portArg = flag.Arg(0)
	}
	line := strings.Repeat("=", 58)
	fmt.Println(line)
	fmt.Printf("  %s  v%s\n", toolName, version)
	fmt.Println("  BMW GS8.60.x  |  ZF 5HP18 / 5HP19 / 5HP24")
	fmt.Printf("  (c) %s  -  PolyForm Noncommercial 1.0.0\n", credit)
	fmt.Println(line)
	fmt.Println(tr("Auslesen (nur lesend) und Löschen der Adaptionen (Byte 80-87) per DS2. Zündung EIN.", "Read (read-only) and delete the adaptions (bytes 80-87) via DS2. Ignition ON."))
	ecu := byte(*ecuArg)

	var cands []string
	if *portArg != "" {
		cands = []string{*portArg}
	} else {
		cands = listPorts()
		for i, c := range cands {
			cands[i] = strings.Fields(c)[0]
		}
		if len(cands) == 0 {
			fmt.Println(tr("Kein COM-Port gefunden. Kabel eingesteckt und Treiber (FTDI) installiert?", "No COM port found. Cable plugged in and FTDI driver installed?"))
			pause(*noWait)
			os.Exit(1)
		}
		fmt.Println(tr("Suche Steuergerät an: ", "Searching for the controller on: ") + strings.Join(cands, ", "))
	}
	var p port
	var echo int
	var used string
	for _, c := range cands {
		if pp, e, ok := probe(c, ecu, *baud); ok {
			p, echo, used = pp, e, c
			break
		}
	}
	if p == nil {
		fmt.Println(tr("\nKein Steuergerät gefunden. Prüfen: Zündung an? Richtiges Kabel (K-Line)? Anderes Programm (INPA/TunerPro) hat den Port offen?\nTipp: Mit --raw werden die Telegramme angezeigt.", "\nNo controller found. Check: ignition on? K-line cable? Another program (INPA/TunerPro) holding the port?\nTip: --raw prints the telegrams."))
		pause(*noWait)
		os.Exit(2)
	}
	defer p.Close()
	if !detect(p, ecu, &echo) {
		fmt.Println(tr("\nSteuergerät antwortet, aber die Software ist unbekannt (weder GS8.60.4 noch GS8.60.2/GS8.60.0). Es wird nichts gelesen oder gelöscht.", "\nThe controller answers, but the software is unknown (neither GS8.60.4 nor GS8.60.2/GS8.60.0). Nothing is read or deleted."))
		pause(*noWait)
		os.Exit(5)
	}
	fmt.Printf(tr("Erkannt: %s\n", "Detected: %s\n"), profLabel())
	fmt.Printf(tr("Verbunden über %s (Kabel-Echo: %s)\n\n", "Connected on %s (cable echo: %s)\n\n"), used, map[int]string{1: tr("ja", "yes"), 2: tr("nein", "no")}[echo])
	dir := outputDir(*outDir)
	rc := 0
	readAndShow := func() {
		res, ram, err := readAll(p, ecu, &echo, true)
		if err != nil {
			fmt.Println(tr("FEHLER beim Lesen: ", "ERROR while reading: ") + err.Error())
			rc = 3
			return
		}
		signatures(ram)
		fmt.Printf(tr("Gelernt: %d Werte ungleich 0\n\n", "Learned: %d non-zero values\n\n"), learned(ram))
		hf := save(res, dir, "Adaptionen_", false)
		if !*noOpen {
			fmt.Println(tr("Öffne die Auswertung im Browser ...", "Opening the viewer in your browser ..."))
			openFile(hf)
		}
	}
	switch {
	case *doRs:
		if !doReset(p, ecu, &echo, dir, *yes) {
			rc = 4
		}
	case *doRd:
		readAndShow()
	default:
		for {
			fmt.Println(tr("Was möchtest du tun?\n  1 = Adaptionen auslesen und anzeigen   [Enter]\n  2 = Adaptionen LÖSCHEN (Sicherung wird vorher automatisch gespeichert)\n  3 = Beenden", "What do you want to do?\n  1 = Read and show the adaptions   [Enter]\n  2 = DELETE the adaptions (a backup is saved automatically first)\n  3 = Exit"))
			switch ask("> ") {
			case "", "1":
				readAndShow()
			case "2":
				doReset(p, ecu, &echo, dir, false)
			case "3", "Q":
				return
			}
			fmt.Println()
		}
	}
	pause(*noWait)
	os.Exit(rc)
}
