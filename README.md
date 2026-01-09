# SSH Port Forwardr

A graphical application to manage SSH port forwarding tunnels easily.

This tool helps developers who need to connect to remote services (like databases) through a jumphost or secure server without typing long SSH commands in the terminal every time.

## Features

- Manage multiple SSH servers.
- Save multiple port forwarding configurations for each server.
- Connect and disconnect tunnels with a single click.
- Real-time logs to monitor connection status and errors.
- Modern and clean interface.

## Installation

### From Source

You need Go installed on your machine (version 1.22 or newer).

1. Clone this repository.
2. Install dependencies (Linux only):
   ```bash
   sudo apt-get install libgl1-mesa-dev xorg-dev libxxf86vm-dev
   ```
3. Run the application:
   ```bash
   go run .
   ```

### Pre-built Binaries

Go to the Releases page in this repository to download the version for your operating system (Windows, Linux, or macOS).

## Usage

1. **Add Server**: Click the "Add Server" button. fill in the server details (Host, User, Port) and choose between Password or Key authentication.
2. **Add Forward**: Click on the server you created. Click "Add Forward" to specify the local port and the remote destination (Host and Port).
3. **Connect**: Click the "Start" button next to the forward configuration. The status will change to "Active".
4. **Logs**: Check the "Logs" tab to see detailed connection information or troubleshoot errors.

## Tech Stack

- **Language**: Go (Golang)
- **GUI Framework**: Fyne
- **SSH Library**: golang.org/x/crypto/ssh
