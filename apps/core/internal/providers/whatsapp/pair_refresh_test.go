package whatsapp

import (
	"context"
	"strings"
	"testing"

	"go.mau.fi/whatsmeow"
	waevents "go.mau.fi/whatsmeow/types/events"
	"google.golang.org/grpc/codes"

	"calyx/core/internal/calyxerr"
)

func TestARefreshedPairingCodeSendsNoPushNotification(t *testing.T) {
	p := newProvider(t, "DEVICE_IDENTITY_FIREFOX_LINUX", "es-ES")
	var pushes []bool
	p.pairPhone = func(_ context.Context, _ string, showPush bool, _ whatsmeow.PairClientType, _ string) (string, error) {
		pushes = append(pushes, showPush)
		return "WXYZ-2345", nil
	}
	if _, err := p.requestPairingCode(context.Background(), "34600111222", true); err != nil {
		t.Fatal(err)
	}
	code, err := p.refreshPairingCode(context.Background(), "34600111222", false)
	if err != nil || code != "WXYZ-2345" {
		t.Fatalf("got %q %v", code, err)
	}
	// The first code shows a notification on the phone; the phone itself asks for the next one.
	if len(pushes) != 2 || !pushes[0] || pushes[1] {
		t.Errorf("showPushNotification of each request: %v, want [true false]", pushes)
	}
}

func TestAForcedRefreshEndsThePairing(t *testing.T) {
	p := newProvider(t, "DEVICE_IDENTITY_FIREFOX_LINUX", "es-ES")
	p.pairPhone = func(context.Context, string, bool, whatsmeow.PairClientType, string) (string, error) {
		t.Error("a forced refresh must not ask for a code")
		return "", nil
	}
	_, err := p.refreshPairingCode(context.Background(), "34600111222", true)
	if calyxerr.CodeOf(err) != codes.DeadlineExceeded ||
		!strings.Contains(err.Error(), "WhatsApp asks for a new pairing code. Start the pairing again.") {
		t.Errorf("got %v", err)
	}
}

func TestTheRefreshEventReachesThePairing(t *testing.T) {
	p := newProvider(t, "", "")
	p.mu.Lock()
	p.pairing = true
	p.mu.Unlock()
	p.handleEvent(&waevents.PairCodeRefresh{ForceManualRefresh: true})
	select {
	case force := <-p.codeRefresh:
		if !force {
			t.Error("ForceManualRefresh was lost")
		}
	default:
		t.Fatal("the pairing did not get the refresh")
	}
}

func TestARefreshOutsideAPairingIsDropped(t *testing.T) {
	p := newProvider(t, "", "")
	// Two events: a full channel must not block the event handler of whatsmeow either.
	p.handleEvent(&waevents.PairCodeRefresh{})
	p.handleEvent(&waevents.PairCodeRefresh{})
	select {
	case <-p.codeRefresh:
		t.Error("a refresh outside a pairing reached the channel")
	default:
	}
}
