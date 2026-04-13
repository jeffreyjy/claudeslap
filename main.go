package main

/*
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation
#include <CoreGraphics/CoreGraphics.h>
#include <stdlib.h>

static void post_key(CGKeyCode key) {
    CGEventRef d = CGEventCreateKeyboardEvent(NULL, key, true);
    CGEventRef u = CGEventCreateKeyboardEvent(NULL, key, false);
    if (d) { CGEventPost(kCGHIDEventTap, d); CFRelease(d); }
    if (u) { CGEventPost(kCGHIDEventTap, u); CFRelease(u); }
}

static void post_utf8(const char *s) {
    CFStringRef str = CFStringCreateWithCString(NULL, s, kCFStringEncodingUTF8);
    if (!str) return;
    CFIndex len = CFStringGetLength(str);
    UniChar *buf = (UniChar *)malloc(len * sizeof(UniChar));
    CFStringGetCharacters(str, CFRangeMake(0, len), buf);
    CFRelease(str);
    CGEventRef d = CGEventCreateKeyboardEvent(NULL, 0, true);
    CGEventRef u = CGEventCreateKeyboardEvent(NULL, 0, false);
    if (d) { CGEventKeyboardSetUnicodeString(d, (UniCharCount)len, buf); CGEventPost(kCGHIDEventTap, d); CFRelease(d); }
    if (u) { CGEventKeyboardSetUnicodeString(u, (UniCharCount)len, buf); CGEventPost(kCGHIDEventTap, u); CFRelease(u); }
    free(buf);
}
*/
import "C"

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/taigrr/apple-silicon-accelerometer/sensor"
	"github.com/taigrr/apple-silicon-accelerometer/shm"
)

const (
	keyEscape = 0x35
	keyReturn = 0x24
)

var terminals = map[string]bool{
	"Terminal": true,
	"iTerm2":   true,
}

func main() {
	threshold := flag.Float64("threshold", 0.3, "g's above resting (lower = more sensitive)")
	cooldown  := flag.Duration("cooldown", 800*time.Millisecond, "min time between slaps")
	message   := flag.String("message", "Shut up.", "text to type and submit after Escape")
	respond   := flag.Bool("respond", false, "type and submit the message after Escape")
	flag.Parse()

	if os.Geteuid() != 0 {
		die("needs root (setuid). install via: bash install.sh")
	}

	ring, err := shm.CreateRing(shm.NameAccel)
	if err != nil {
		die("shm: %v", err)
	}
	defer ring.Close()
	defer ring.Unlink()

	go sensor.Run(sensor.Config{AccelRing: ring})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	time.Sleep(150 * time.Millisecond)
	logf("listening (threshold=%.2fg, message=%q)", *threshold, *message)

	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()

	var cursor uint64
	var lastSlap time.Time

	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}

		samples, next := ring.ReadNew(cursor, shm.AccelScale)
		cursor = next

		for _, s := range samples {
			mag := math.Sqrt(s.X*s.X + s.Y*s.Y + s.Z*s.Z)
			if math.Abs(mag-1.0) < *threshold {
				continue
			}
			if time.Since(lastSlap) < *cooldown {
				continue
			}
			lastSlap = time.Now()

			front := frontmostApp()
			if !terminals[front] {
				logf("ignored (front app: %q)", front)
				break
			}
			if !claudeInFrontSession(front) {
				logf("ignored (no claude in front session)")
				break
			}

			if *respond {
				logf("SLAP → Esc + %q", *message)
				sendMessage(*message)
			} else {
				logf("SLAP → Esc")
				C.post_key(keyEscape)
			}
			break
		}
	}
}

func sendMessage(msg string) {
	C.post_key(keyEscape)
	time.Sleep(150 * time.Millisecond)
	cs := C.CString(msg)
	C.post_utf8(cs)
	C.free(unsafe.Pointer(cs))
	time.Sleep(50 * time.Millisecond)
	C.post_key(keyReturn)
}

func frontmostApp() string {
	asn, err := exec.Command("lsappinfo", "front").Output()
	if err != nil {
		return ""
	}
	out, err := exec.Command("lsappinfo", "info", "-only", "name", strings.TrimSpace(string(asn))).Output()
	if err != nil {
		return ""
	}
	s := string(out)
	i := strings.Index(s, `="`)
	if i < 0 {
		return ""
	}
	s = s[i+2:]
	j := strings.Index(s, `"`)
	if j < 0 {
		return ""
	}
	return s[:j]
}

// claudeInFrontSession returns true only if `claude` is running in the
// currently focused terminal session, using the same TTY-walk approach as
// slap-claude-code. Gets the TTY via AppleScript, then checks ps for a
// matching claude process on that TTY. Falls back to a global pgrep for
// terminals that don't expose a TTY via AppleScript (Warp, Ghostty, etc.)
func claudeInFrontSession(app string) bool {
	tty := ttyForApp(app)
	if tty == "" {
		return exec.Command("pgrep", "-x", "claude").Run() == nil
	}
	out, err := exec.Command("ps", "-t", tty, "-o", "args=").Output()
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(out)), "claude")
}

func ttyForApp(app string) string {
	var script string
	switch app {
	case "iTerm2":
		script = `tell application "iTerm2" to tell current session of current window to get tty`
	case "Terminal":
		script = `tell application "Terminal" to get tty of selected tab of front window`
	default:
		return ""
	}
	out, err := exec.Command("osascript", "-e", script).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func logf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "claudeslap: "+format+"\n", a...)
}

func die(format string, a ...any) {
	logf(format, a...)
	os.Exit(1)
}
