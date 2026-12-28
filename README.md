# XPS 9365 touch probe

A small offline console tool for comparing Wacom HID status on Dell XPS 13 9365 2-in-1 laptops. Independent community project. It reads a status report. It cannot dump or restore firmware, extract calibration, test touch input, or tell you which update to install.

## Why collect reports?

After an incompatible update on a QHD+ unit, finger and pen input stopped working. The device originally reported 056A:4830. We recovered HID communication and observed changes in separate sensor measurements during contact. Normal input still fails. A working Sharp SHP146B (3200 × 1800) would be particularly helpful for comparison. No experimental update is recommended.

## Run on your own XPS 9365

Download the appropriate **x86-64** file and SHA256SUMS.txt from [Releases](https://github.com/dzolotarev/xps9365-touch-probe/releases/latest). These community builds are unsigned. Review the source or build locally if preferred. Run from a writable directory.

Windows PowerShell

```powershell
Get-FileHash .\xps9365-touch-probe-windows-amd64.exe -Algorithm SHA256
.\xps9365-touch-probe-windows-amd64.exe
```

Linux

```sh
sha256sum xps9365-touch-probe-linux-amd64
chmod +x xps9365-touch-probe-linux-amd64
./xps9365-touch-probe-linux-amd64
```

Compare the hash against the matching line before executing. Linux needs read access to the matching hidraw node. If access is denied, stop and ask your administrator. Avoid granting broad device access.

Press Enter to start and again to exit. Use `--non-interactive` to skip prompts and `--out NEW_FOLDER` to choose a destination. The default is a new probe-YYYYMMDD-HHMMSS folder. A successful run saves report.json alongside probe.log. A failed read does not prove a hardware fault.

## Contribute

Check finger and pen operation separately. Review the JSON and optionally [open a public comparison issue](https://github.com/dzolotarev/xps9365-touch-probe/issues/new?template=panel.md). You can also type the product ID and version manually. Please omit firmware, vendor utilities, serial numbers, service tags, screenshots and logs. Links to official public service information are welcome.

The program has no upload function. It records only tool version, OS family, vendor and product IDs, two hexadecimal status version fields and numeric sensor parameters. Sensor dimensions and the contact count byte are tentative interpretations for comparison. They are not display pixels or a measured count of touches.

## Scope and implementation

The tool requests HID feature 0x04 and decodes the first 16 bytes. It never sends SET_FEATURE, enters a bootloader or flashes anything. Product IDs 4830 and 4831 are comparison targets. 4814 is accepted to measure our experimental unit. No system model check is performed.

- Windows uses the WCOM4830/4831 interface, usage page FF11, usage 11 hex and a 257-byte feature buffer. Tested on one experimental unit reporting 4814.
- Linux checks the I2C bus, vendor and product via sysfs and HIDIOCGRAWINFO before requesting 16 bytes via HIDIOCGFEATURE. Cross-compiled, awaiting hardware validation.
- Status version interpretation follows the public [fwupd Wacom RAW layout](https://github.com/fwupd/fwupd/blob/main/plugins/wacom-raw/fu-wacom-raw.rs). The status fields may differ from a Windows device revision or an installer version.

## Build

Go 1.23 or later, standard library only. Run `go test ./...` and `go vet ./...`. From a POSIX shell:

```sh
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -o xps9365-touch-probe-windows-amd64.exe .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -o xps9365-touch-probe-linux-amd64 .
```

MIT applies to this project's own code. See GO-LICENSE.txt for the Go runtime and standard library. No vendor firmware, drivers or vendor binaries are distributed. No affiliation with Dell or Wacom.