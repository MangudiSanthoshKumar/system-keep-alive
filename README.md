# RDP Keep Alive

![Screenshot](screenshot.png)

A tiny, free Windows app that keeps your Remote Desktop (RDP) session from disconnecting when you're idle.

It periodically nudges the mouse a few pixels (and back) and optionally taps the invisible F15 key, so Windows sees regular activity and doesn't start the idle timeout. It also stops the machine from sleeping or locking the screen while it's running.

- Single `.exe`, no installer, no .NET or PowerShell needed
- No network access, no data collection, no files or registry changes
- Starts and stops with one button; closing the window turns everything off
- Open source (about 200 lines of Go) so you can read exactly what it does

## Download

Go to the [Releases page](../../releases) and download `RDPKeepAlive.exe` from the latest release. You can check the download against the `SHA256SUMS.txt` file attached to the same release:

```powershell
Get-FileHash .\RDPKeepAlive.exe -Algorithm SHA256
```

## How to use

1. Copy `RDPKeepAlive.exe` to the **remote machine** (the one you connect to with RDP) and run it there.
2. Set how often it should act (in seconds, 5 to 600, default 30).
3. Click **Start**. The status line shows the time of the last action.
4. Click **Stop** (or close the window) to turn it off.

Options:

| Option | What it does |
|---|---|
| Move mouse every (seconds) | How often the app sends activity |
| Also tap F15 key | Sends an invisible key press as an extra activity signal |
| Keep this window on top | Keeps the app window visible above others |

> **Run it inside the RDP session** (on the remote machine). The disconnect is decided by the remote machine's idle timer, so only activity generated there counts.

## Windows SmartScreen / antivirus warnings

The release build is not code-signed, and security tools often flag any program that simulates input. If Windows shows "Windows protected your PC", click **More info → Run anyway**. If you'd rather not trust a binary, build it yourself (below) and compare the result with the source.

## Build from source

You need [Go](https://go.dev/dl/) 1.21 or newer.

```bash
# On Windows (PowerShell)
go build -ldflags "-H=windowsgui -s -w" -o RDPKeepAlive.exe .

# On Linux / macOS (cross-compile for Windows)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-H=windowsgui -s -w" -o RDPKeepAlive.exe .
```

## Limitations

- It cannot get around a **hard session time limit** set by Group Policy (for example, "end session after 60 minutes"). That limit disconnects you even when you're active.
- Keep the RDP window open on your local PC. A minimized RDP window can still time out because of the network connection.
- Keeping a session alive also stops the screen from locking. Lock your own PC when you step away.

## Disclaimer

This tool is provided for personal use, as is, without warranty. Idle timeouts are often a deliberate security control. **Check your organization's IT and security policy before using it**, especially on work or client machines. You are responsible for how you use it; the author is not responsible for any policy violation, data loss, or other consequence.

## Contributing

Bug reports and pull requests are welcome. Please open an issue first for larger changes. Ideas that would be nice to have:

- Start minimized to the system tray
- Option to start with Windows
- Active-hours schedule (for example, 9:00 to 18:00)

## License

[MIT](LICENSE)
