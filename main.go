package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

type Report struct {
	Tool                                     string
	OS                                       string
	VendorID, ProductID                      string
	StatusMajorHex, StatusMinorHex           string
	LogicalX, LogicalY, PhysicalX, PhysicalY uint16
	ContactCountByte                         byte
}

func allowed(v, p uint16) bool { return v == 0x056a && (p == 0x4830 || p == 0x4831 || p == 0x4814) }
func decode(v, p uint16, b []byte) (Report, bool) {
	if !allowed(v, p) || len(b) < 16 || b[0] != 4 {
		return Report{}, false
	}
	word := func(i int) uint16 { return binary.LittleEndian.Uint16(b[i:]) }
	if word(1) == 0 || word(3) == 0 || word(1) == 0xffff || word(3) == 0xffff {
		return Report{}, false
	}
	return Report{"xps9365-touch-probe v0.1.0", runtime.GOOS, "056A", fmt.Sprintf("%04X", p), fmt.Sprintf("%04X", word(11)), fmt.Sprintf("%02X", b[13]), word(1), word(3), word(5), word(7), b[9]}, true
}
func main() { os.Exit(run()) }
func run() int {
	auto := flag.Bool("non-interactive", false, "skip both prompts")
	dir := flag.String("out", "probe-"+time.Now().Format("20060102-150405"), "new output folder")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		return 2
	}
	input := bufio.NewReader(os.Stdin)
	pause := func(msg string) bool {
		if *auto {
			return true
		}
		fmt.Println(msg)
		_, err := input.ReadString('\n')
		return err == nil
	}
	fmt.Println("XPS 13 9365 | Touch probe v0.1.0\nReads HID status only. No firmware dump, device changes or upload.")
	fmt.Println("Creates a local log and, on success, a JSON report in", *dir)
	if !pause("Press Enter to start or Ctrl+C to cancel.") {
		return 1
	}
	defer pause("Press Enter to exit.")
	if os.Mkdir(*dir, 0700) != nil {
		fmt.Println("Cannot create output folder. Choose a new writable path with --out.")
		return 1
	}
	f, err := os.OpenFile(filepath.Join(*dir, "probe.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		fmt.Println("Cannot create log.")
		return 1
	}
	defer f.Close()
	log := func(s string) {
		fmt.Println(s)
		if _, err := fmt.Fprintln(f, s); err != nil {
			fmt.Println("Log write failed.")
		}
	}
	log("Searching for supported Wacom HID status on " + runtime.GOOS + " ...")
	r, reason := probe()
	if reason != "" {
		log(reason)
		return 1
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil || os.WriteFile(filepath.Join(*dir, "report.json"), append(data, '\n'), 0600) != nil {
		log("Report write failed.")
		return 1
	}
	fmt.Println(string(data))
	log("Saved report.json. Review before sharing. Only share the JSON if you choose.")
	return 0
}

const missing = "No supported device returned valid status. Check model, device presence and HID access."
