//go:build linux

package main

import (
	"context"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-ble/ble"
	"github.com/go-ble/ble/linux"
)

// Standard BLE SIG UUIDs
var knownUUIDs = map[string]string{
	// Services
	"00001800-0000-1000-8000-00805f9b34fb": "Generic Access",
	"00001801-0000-1000-8000-00805f9b34fb": "Generic Attribute",
	"00001802-0000-1000-8000-00805f9b34fb": "Immediate Alert",
	"00001803-0000-1000-8000-00805f9b34fb": "Link Loss",
	"00001804-0000-1000-8000-00805f9b34fb": "Tx Power",
	"00001805-0000-1000-8000-00805f9b34fb": "Current Time",
	"00001806-0000-1000-8000-00805f9b34fb": "Reference Time Update",
	"0000180a-0000-1000-8000-00805f9b34fb": "Device Information",
	"0000180d-0000-1000-8000-00805f9b34fb": "Heart Rate",
	"0000180f-0000-1000-8000-00805f9b34fb": "Battery Service",
	"00001810-0000-1000-8000-00805f9b34fb": "Blood Pressure",
	"00001812-0000-1000-8000-00805f9b34fb": "Human Interface Device",
	"00001816-0000-1000-8000-00805f9b34fb": "Cycling Speed and Cadence",
	"00001818-0000-1000-8000-00805f9b34fb": "Cycling Power",
	"0000181a-0000-1000-8000-00805f9b34fb": "Environmental Sensing",
	"0000181c-0000-1000-8000-00805f9b34fb": "User Data",
	"00001820-0000-1000-8000-00805f9b34fb": "Internet Protocol Support",
	"00001827-0000-1000-8000-00805f9b34fb": "Mesh Proxy",
	"00001828-0000-1000-8000-00805f9b34fb": "Mesh Provisioning",
	"0000fef5-0000-1000-8000-00805f9b34fb": "Dialog Semiconductor",
	"0000fe9f-0000-1000-8000-00805f9b34fb": "Google",
	"0000fd6f-0000-1000-8000-00805f9b34fb": "Exposure Notification",
	// Standard characteristics
	"00002a00-0000-1000-8000-00805f9b34fb": "Device Name",
	"00002a01-0000-1000-8000-00805f9b34fb": "Appearance",
	"00002a02-0000-1000-8000-00805f9b34fb": "Peripheral Privacy Flag",
	"00002a03-0000-1000-8000-00805f9b34fb": "Reconnection Address",
	"00002a04-0000-1000-8000-00805f9b34fb": "Peripheral Preferred Connection Parameters",
	"00002a05-0000-1000-8000-00805f9b34fb": "Service Changed",
	"00002a19-0000-1000-8000-00805f9b34fb": "Battery Level",
	"00002a24-0000-1000-8000-00805f9b34fb": "Model Number",
	"00002a25-0000-1000-8000-00805f9b34fb": "Serial Number",
	"00002a26-0000-1000-8000-00805f9b34fb": "Firmware Revision",
	"00002a27-0000-1000-8000-00805f9b34fb": "Hardware Revision",
	"00002a28-0000-1000-8000-00805f9b34fb": "Software Revision",
	"00002a29-0000-1000-8000-00805f9b34fb": "Manufacturer Name",
	"00002a2a-0000-1000-8000-00805f9b34fb": "IEEE Regulatory Cert",
	"00002a50-0000-1000-8000-00805f9b34fb": "PnP ID",
	"00002b29-0000-1000-8000-00805f9b34fb": "Client Supported Features",
	"00002b2a-0000-1000-8000-00805f9b34fb": "Database Hash",
	"00002add-0000-1000-8000-00805f9b34fb": "Mesh Provisioning Data In",
	"00002ade-0000-1000-8000-00805f9b34fb": "Mesh Provisioning Data Out",
	"00002adb-0000-1000-8000-00805f9b34fb": "Mesh Proxy Data In",
	"00002adc-0000-1000-8000-00805f9b34fb": "Mesh Proxy Data Out",
	// Standard descriptors
	"00002900-0000-1000-8000-00805f9b34fb": "Char Extended Properties",
	"00002901-0000-1000-8000-00805f9b34fb": "Char User Description",
	"00002902-0000-1000-8000-00805f9b34fb": "CCCD",
	"00002903-0000-1000-8000-00805f9b34fb": "Server Characteristic Configuration",
	"00002904-0000-1000-8000-00805f9b34fb": "Char Presentation Format",
}

// normalizeUUID converts dashless or short UUIDs to standard 8-4-4-4-12 format.
func normalizeUUID(uuid string) string {
	uuid = strings.ToLower(uuid)
	if strings.Contains(uuid, "-") {
		return uuid
	}
	if len(uuid) == 4 {
		return "0000" + uuid + "-0000-1000-8000-00805f9b34fb"
	}
	if len(uuid) == 32 {
		return uuid[:8] + "-" + uuid[8:12] + "-" + uuid[12:16] + "-" + uuid[16:20] + "-" + uuid[20:]
	}
	return uuid
}

func lookupUUID(uuid string) string {
	if name, ok := knownUUIDs[normalizeUUID(uuid)]; ok {
		return name
	}
	return ""
}

func shortUUID(uuid string) string {
	if len(uuid) >= 8 {
		return uuid[:8] + "..."
	}
	return uuid
}

func propsString(p ble.Property) string {
	var flags []string
	if p&ble.CharBroadcast != 0 {
		flags = append(flags, "broadcast")
	}
	if p&ble.CharRead != 0 {
		flags = append(flags, "read")
	}
	if p&ble.CharWriteNR != 0 {
		flags = append(flags, "write-without-response")
	}
	if p&ble.CharWrite != 0 {
		flags = append(flags, "write")
	}
	if p&ble.CharNotify != 0 {
		flags = append(flags, "notify")
	}
	if p&ble.CharIndicate != 0 {
		flags = append(flags, "indicate")
	}
	if p&ble.CharSignedWrite != 0 {
		flags = append(flags, "auth-signed-write")
	}
	if p&ble.CharExtended != 0 {
		flags = append(flags, "extended")
	}
	return strings.Join(flags, ", ")
}

func hexDump(data []byte, prefix string) string {
	if len(data) == 0 {
		return prefix + "(empty)"
	}
	var lines []string
	for i := 0; i < len(data); i += 16 {
		end := i + 16
		if end > len(data) {
			end = len(data)
		}
		chunk := data[i:end]
		hexParts := make([]string, len(chunk))
		for j, b := range chunk {
			hexParts[j] = fmt.Sprintf("%02x", b)
		}
		hexStr := strings.Join(hexParts, " ")
		asciiBytes := make([]byte, len(chunk))
		for j, b := range chunk {
			if b >= 32 && b < 127 {
				asciiBytes[j] = b
			} else {
				asciiBytes[j] = '.'
			}
		}
		lines = append(lines, fmt.Sprintf("%s%04x  %-48s  |%s|", prefix, i, hexStr, string(asciiBytes)))
	}
	return strings.Join(lines, "\n")
}

func classifyATTError(errStr string) string {
	lower := strings.ToLower(errStr)
	switch {
	case strings.Contains(lower, "unlikely"):
		return "Unlikely Error (0x0E)"
	case strings.Contains(lower, "not permitted") || strings.Contains(lower, "read not permitted"):
		return "Read Not Permitted (0x02)"
	case strings.Contains(lower, "write not permitted"):
		return "Write Not Permitted (0x03)"
	case strings.Contains(lower, "insufficient authen"):
		return "Insufficient Authentication (0x05)"
	case strings.Contains(lower, "insufficient author"):
		return "Insufficient Authorization (0x06)"
	case strings.Contains(lower, "insufficient encr"):
		return "Insufficient Encryption (0x0F)"
	case strings.Contains(lower, "invalid handle"):
		return "Invalid Handle (0x01)"
	case strings.Contains(lower, "attribute not found"):
		return "Attribute Not Found (0x0A)"
	case strings.Contains(lower, "invalid offset"):
		return "Invalid Offset (0x07)"
	case strings.Contains(lower, "closed pipe"):
		return "Connection Lost"
	default:
		if len(errStr) > 80 {
			return errStr[:80]
		}
		return errStr
	}
}

func scanDevices(ctx context.Context, duration time.Duration) {
	fmt.Printf("[*] Scanning for BLE devices (%s)...\n\n", duration)
	seen := make(map[string]bool)

	handler := ble.AdvHandler(func(a ble.Advertisement) {
		addr := a.Addr().String()
		if seen[addr] {
			return
		}
		seen[addr] = true

		name := a.LocalName()
		if name == "" {
			name = "(no name)"
		}
		rssi := a.RSSI()

		var svcLabels []string
		for _, u := range a.Services() {
			uStr := u.String()
			label := lookupUUID(uStr)
			if label != "" {
				svcLabels = append(svcLabels, label)
			} else if len(uStr) >= 8 {
				svcLabels = append(svcLabels, uStr[:8]+"...")
			} else {
				svcLabels = append(svcLabels, uStr)
			}
		}

		svcStr := ""
		if len(svcLabels) > 0 {
			svcStr = fmt.Sprintf("  Services: [%s]", strings.Join(svcLabels, ", "))
		}

		mfrStr := ""
		if md := a.ManufacturerData(); len(md) > 0 {
			mfrStr = fmt.Sprintf("  Mfr: %s", hex.EncodeToString(md))
		}

		connectable := ""
		if a.Connectable() {
			connectable = " [connectable]"
		}

		fmt.Printf("  %s  RSSI: %d  Name: %s%s%s%s\n", addr, rssi, name, connectable, svcStr, mfrStr)
	})

	if err := ble.Scan(ctx, false, handler, nil); err != nil {
		switch {
		case err == context.DeadlineExceeded:
			fmt.Println("\n[*] Scan complete.")
		case err == context.Canceled:
			fmt.Println("\n[*] Scan canceled.")
		default:
			fmt.Fprintf(os.Stderr, "\n[!] Scan error: %v\n", err)
		}
	}
}

type readResult struct {
	handle uint16
	name   string
	uuid   string
	reason string
	data   []byte
}

func dumpGATT(ctx context.Context, addr string, readDelay time.Duration, noRead bool) {
	fmt.Printf("[*] Connecting to %s...\n", addr)

	filter := func(a ble.Advertisement) bool {
		return strings.EqualFold(a.Addr().String(), addr)
	}

	connectCtx, connectCancel := context.WithTimeout(ctx, 15*time.Second)
	defer connectCancel()

	client, err := ble.Connect(connectCtx, filter)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[!] Connection failed: %v\n", err)
		os.Exit(1)
	}
	defer client.CancelConnection()

	// Request maximum MTU to avoid truncated reads
	if mtu, err := client.ExchangeMTU(512); err == nil {
		fmt.Printf("[+] Connected! (MTU: %d)\n\n", mtu)
	} else {
		fmt.Printf("[+] Connected! (MTU negotiation failed, using default)\n\n")
	}

	profile, err := client.DiscoverProfile(true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[!] Service discovery failed: %v\n", err)
		return
	}

	sep := strings.Repeat("=", 100)
	thinSep := strings.Repeat("-", 100)

	var results struct {
		data    []readResult
		blocked []readResult
		errors  []readResult
	}

	for _, svc := range profile.Services {
		svcUUID := normalizeUUID(svc.UUID.String())
		svcName := lookupUUID(svcUUID)
		svcLabel := ""
		if svcName != "" {
			svcLabel = "  " + svcName
		}

		fmt.Println(sep)
		fmt.Printf("SERVICE: %s%s\n", svcUUID, svcLabel)
		fmt.Printf("  Handle: 0x%04X\n", svc.Handle)
		fmt.Println(thinSep)

		for _, char := range svc.Characteristics {
			charUUID := normalizeUUID(char.UUID.String())
			charName := lookupUUID(charUUID)
			charLabel := ""
			if charName != "" {
				charLabel = fmt.Sprintf("  [%s]", charName)
			}

			props := propsString(char.Property)
			fmt.Printf("  CHAR: %s%s\n", charUUID, charLabel)
			fmt.Printf("    Handle: 0x%04X  Properties: %s\n", char.ValueHandle, props)

			if !noRead && char.Property&ble.CharRead != 0 {
				time.Sleep(readDelay)

				// Use ReadLongCharacteristic to handle values longer than MTU
				data, err := client.ReadLongCharacteristic(char)
				if err != nil {
					reason := classifyATTError(err.Error())
					fmt.Printf("    READ: %s\n", reason)
					if strings.Contains(reason, "Not Permitted") ||
						strings.Contains(reason, "Authentication") ||
						strings.Contains(reason, "Encryption") ||
						strings.Contains(reason, "Unlikely") {
						results.blocked = append(results.blocked, readResult{char.ValueHandle, charName, charUUID, reason, nil})
					} else {
						results.errors = append(results.errors, readResult{char.ValueHandle, charName, charUUID, reason, nil})
					}
				} else if len(data) > 0 {
					fmt.Printf("    Value (%d bytes):\n", len(data))
					fmt.Println(hexDump(data, "      "))
					results.data = append(results.data, readResult{char.ValueHandle, charName, charUUID, "", data})
				} else {
					fmt.Printf("    Value: (empty)\n")
					results.data = append(results.data, readResult{char.ValueHandle, charName, charUUID, "", nil})
				}
			}

			for _, desc := range char.Descriptors {
				descUUID := normalizeUUID(desc.UUID.String())
				descName := lookupUUID(descUUID)
				descLabel := ""
				if descName != "" {
					descLabel = fmt.Sprintf("  (%s)", descName)
				}

				data, err := client.ReadDescriptor(desc)
				if err != nil {
					fmt.Printf("    DESC: %s%s\n", descUUID, descLabel)
				} else {
					fmt.Printf("    DESC: %s%s = %s\n", descUUID, descLabel, hex.EncodeToString(data))
				}
			}

			fmt.Println()
		}
	}

	fmt.Println(sep)

	// Summary
	if !noRead && (len(results.data) > 0 || len(results.blocked) > 0 || len(results.errors) > 0) {
		fmt.Println()
		fmt.Println(sep)
		fmt.Println("SUMMARY")
		fmt.Println(sep)

		if len(results.data) > 0 {
			fmt.Printf("\n  DATA RETURNED (%d characteristics):\n", len(results.data))
			for _, r := range results.data {
				name := r.name
				if name == "" {
					name = shortUUID(r.uuid)
				}
				if r.data != nil {
					// Show ASCII inline if all bytes are printable
					ascii := true
					for _, b := range r.data {
						if b < 32 || b > 126 {
							ascii = false
							break
						}
					}
					if ascii && len(r.data) > 0 {
						fmt.Printf("    0x%04X  %-24s  %q\n", r.handle, name, string(r.data))
					} else {
						fmt.Printf("    0x%04X  %-24s  (%d bytes)  %s\n", r.handle, name, len(r.data), hex.EncodeToString(r.data))
					}
				} else {
					fmt.Printf("    0x%04X  %-24s  (empty)\n", r.handle, name)
				}
			}
		}

		if len(results.blocked) > 0 {
			fmt.Printf("\n  BLOCKED (%d characteristics):\n", len(results.blocked))
			for _, r := range results.blocked {
				name := r.name
				if name == "" {
					name = shortUUID(r.uuid)
				}
				fmt.Printf("    0x%04X  %-24s  %s\n", r.handle, name, r.reason)
			}
		}

		if len(results.errors) > 0 {
			fmt.Printf("\n  ERRORS (%d characteristics):\n", len(results.errors))
			for _, r := range results.errors {
				name := r.name
				if name == "" {
					name = shortUUID(r.uuid)
				}
				fmt.Printf("    0x%04X  %-24s  %s\n", r.handle, name, r.reason)
			}
		}
		fmt.Println()
	}

	fmt.Println("[*] GATT enumeration complete.")
}

func main() {
	scanCmd := flag.Bool("scan", false, "Scan for BLE devices")
	scanDuration := flag.Duration("scan-duration", 10*time.Second, "Scan duration")
	addr := flag.String("b", "", "Device address to connect to")
	readDelay := flag.Duration("delay", 200*time.Millisecond, "Delay between characteristic reads")
	noRead := flag.Bool("no-read", false, "Skip reading characteristics (enumerate only)")
	hciID := flag.Int("hci", 0, "HCI device ID (default 0 = hci0)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "BLE GATT Enumerator\n\n")
		fmt.Fprintf(os.Stderr, "Connects to a BLE device and enumerates all GATT services,\n")
		fmt.Fprintf(os.Stderr, "characteristics, and descriptors. Reads all readable characteristics\n")
		fmt.Fprintf(os.Stderr, "and displays values. Uses raw HCI (no BlueZ dependency).\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  %s -scan                              Scan for BLE devices\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -b DE:AD:BE:EF:CA:FE               Dump GATT for a device\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -b DE:AD:BE:EF:CA:FE -no-read      Enumerate only\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *addr == "" && flag.NArg() > 0 && !*scanCmd {
		*addr = flag.Arg(0)
	}

	if !*scanCmd && *addr == "" {
		flag.Usage()
		os.Exit(1)
	}

	device, err := linux.NewDevice(ble.OptDeviceID(*hciID))
	if err != nil {
		fmt.Fprintf(os.Stderr, "[!] Failed to open HCI device (hci%d): %v\n", *hciID, err)
		fmt.Fprintf(os.Stderr, "[*] Try running with sudo or check 'hciconfig -a'\n")
		os.Exit(1)
	}
	ble.SetDefaultDevice(device)

	ctx := context.Background()

	if *scanCmd {
		scanCtx, scanCancel := context.WithTimeout(ctx, *scanDuration)
		defer scanCancel()
		scanDevices(scanCtx, *scanDuration)
	} else {
		dumpGATT(ctx, *addr, *readDelay, *noRead)
	}
}
