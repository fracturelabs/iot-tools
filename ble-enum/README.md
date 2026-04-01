# ble-enum

Generic BLE GATT enumerator. Connects to a BLE device and dumps all services, characteristics, descriptors, and readable values in a clean table format. Uses raw HCI — no BlueZ/D-Bus dependency.

Inspired by the now-deprecated [bleah](https://github.com/evilsocket/bleah) tool.

## Install

```bash
go install github.com/fracturelabs/iot-tools/ble-enum@latest
```

Or build from source:

```bash
git clone https://github.com/fracturelabs/iot-tools.git
cd iot-tools/ble-enum
go mod tidy
go build -o ble-enum .
```

## Usage

```bash
# Scan for nearby BLE devices
sudo ./ble-enum -scan

# Scan with longer duration
sudo ./ble-enum -scan -scan-duration 30s

# Dump full GATT table with characteristic reads
sudo ./ble-enum -b DE:AD:BE:EF:CA:FE

# Enumerate only (no reads — safe for fragile devices)
sudo ./ble-enum -b DE:AD:BE:EF:CA:FE -no-read

# Slower reads (for devices that drop connections under load)
sudo ./ble-enum -b DE:AD:BE:EF:CA:FE -delay 500ms

# Use a different HCI adapter
sudo ./ble-enum -b DE:AD:BE:EF:CA:FE -hci 1
```

Requires `sudo` for raw HCI socket access. **Linux only** — the raw HCI backend does not support macOS or Windows.

## Features

- Direct HCI access — bypasses BlueZ/D-Bus entirely
- Single persistent connection for all reads
- Auto-labels standard BLE SIG services, characteristics, and descriptors
- Reads all readable characteristics with hex + ASCII dump
- Classifies ATT errors (Unlikely, Not Permitted, Insufficient Auth, etc.)
- Summary of data returned, blocked reads, and errors
- Configurable read delay to avoid overwhelming devices
- `-no-read` mode for safe enumeration without triggering reads

## Adding Custom UUIDs

Edit the `knownUUIDs` map in `main.go` to add vendor-specific labels:

```go
var knownUUIDs = map[string]string{
    // Add custom UUIDs here
    "12345678-1234-1234-1234-123456789abc": "My Custom Service",
}
```

## Output Format

```
====================================================================================================
SERVICE: 0000180a-0000-1000-8000-00805f9b34fb  Device Information
  Handle: 0x000E
----------------------------------------------------------------------------------------------------
  CHAR: 00002a29-0000-1000-8000-00805f9b34fb  [Manufacturer Name]
    Handle: 0x0010  Properties: read
    Value (13 bytes):
      0000  41 63 6d 65 20 43 6f 72 70                        |Acme Corp|

====================================================================================================
SUMMARY
====================================================================================================

  DATA RETURNED (1 characteristics):
    0x0010  Manufacturer Name         (13 bytes)
```

## Dependencies

Built on [go-ble/ble](https://github.com/go-ble/ble) — a Bluetooth Low Energy library for Go that provides direct HCI access on Linux. Thanks to the go-ble contributors for making raw BLE communication accessible from Go.

## License

[MIT](../LICENSE)
