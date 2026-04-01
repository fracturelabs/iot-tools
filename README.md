# iot-tools

A collection of tools for IoT and BLE security testing, built by [Fracture Labs](https://fracturelabs.com).

## Tools

| Tool | Description | Install |
|---|---|---|
| [ble-enum](ble-enum/) | BLE GATT enumerator — scan, connect, dump services/characteristics/values | `go install github.com/fracturelabs/iot-tools/ble-enum@latest` |

## Overview

These tools are developed during IoT security assessments and released for the community. Each tool is self-contained in its own directory with its own `go.mod` and README.

### Platform Support

All tools currently target **Linux** and require raw HCI access (`sudo`). They communicate directly with the Bluetooth adapter, bypassing BlueZ/D-Bus for reliability.

### Requirements

- Go 1.21 or later
- Linux with a Bluetooth adapter
- Root access (for raw HCI sockets)

## Quick Start

Install a tool directly:

```bash
go install github.com/fracturelabs/iot-tools/ble-enum@latest
sudo ble-enum -scan
```

Or clone and build:

```bash
git clone https://github.com/fracturelabs/iot-tools.git
cd iot-tools/ble-enum
go mod tidy
go build -o ble-enum .
sudo ./ble-enum -scan
```

## Contributing

Issues and pull requests are welcome. If you have a tool that fits the IoT/BLE security testing space, feel free to open a PR.

## License

[MIT](LICENSE)
