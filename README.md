# claudeslap

Slap your MacBook to interrupt Claude Code.

Detects physical slaps via the Apple Silicon accelerometer, sends Escape to stop generation, and optionally types a response.

## Requirements

- macOS on Apple Silicon (M1 Pro+, M2+)
- Go (build-time only)
- Terminal.app or iTerm2

## Install

```bash
git clone https://github.com/jeffreyyang/claudeslap.git
cd claudeslap
bash install.sh
```

## Usage

Run in a terminal tab alongside your Claude Code session:

```bash
claudeslap
```

### Flags

```
-threshold 0.3       # sensitivity in g's (lower = more sensitive)
-cooldown 800ms      # min time between slaps
-message "Shut up."  # text sent after Escape
-respond=false       # Escape only, no message
```

### Examples

```bash
claudeslap                                # just stop (Escape)
claudeslap -respond                       # stop + "Shut up."
claudeslap -respond -message "Be concise" # stop + custom message
claudeslap -threshold 0.5                 # less sensitive
```

## How it works

1. Reads the accelerometer via [apple-silicon-accelerometer](https://github.com/taigrr/apple-silicon-accelerometer) (IOKit HID, requires setuid root)
2. Detects a magnitude spike above the threshold
3. Checks the frontmost app is a supported terminal
4. Checks `claude` is running in that terminal session (TTY-level, not just system-wide)
5. Sends Escape + message + Return via CGEvent

## Safety

- Only fires when Terminal frontmost
- Verifies `claude` is running in the focused terminal session specifically
- 800ms cooldown between slaps

## License

MIT
