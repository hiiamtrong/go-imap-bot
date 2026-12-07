package s3

import (
	"strings"
	"testing"
	"time"
)

// Reminders are sent for several users at once, so two uploads inside the same second must not share
// a name: the later one would overwrite the earlier one's image and that mail would show the wrong QR.
func TestQRObjectKeyIsUniquePerReminder(t *testing.T) {
	at := time.Unix(1796023045, 0)
	first := qrObjectKey("qr-code", "TRXKKIUMNWSONG", at)
	second := qrObjectKey("qr-code", "TRXZAZCFDVMONG", at)
	if first == second {
		t.Fatalf("two reminders in the same second share the key %q", first)
	}
	if !strings.Contains(first, "TRXKKIUMNWSONG") {
		t.Errorf("key %q does not name the reminder's hash", first)
	}
}
