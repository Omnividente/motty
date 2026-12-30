package workbench

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

// A focused derivative of the selected-RDP case in
// TestQuickConnectDefaultsAccountsAndLeavesNoHost. Never dial the LAN.
func TestReviewQuickConnectIsolatedCancellation(t *testing.T) {
	t.Run("selected RDP", func(t *testing.T) {
		_, opt := newWorld(t)
		started := make(chan string, 1)
		returned := make(chan error, 1)
		opt.DialDirect = func(ctx context.Context, network, addr string) (net.Conn, error) {
			started <- network + " " + addr
			<-ctx.Done()
			returned <- ctx.Err()
			return nil, ctx.Err()
		}
		state := newTestState(t, opt)
		state.hosts = nil
		state.hostSearchType = connectionRDP
		typeSearch(state, "rdp.invalid")
		state.Click(hitConnect)
		if len(state.sessions) != 1 {
			t.Fatalf("temporary sessions=%d", len(state.sessions))
		}
		host := state.sessions[0].host
		if host.Protocol != protocolRDP || host.Port != defaultRDPPort || host.User != "administrator" || host.CatalogID == "" || len(state.hosts) != 0 {
			t.Fatal("temporary RDP selection not preserved")
		}
		var target string
		waitUntil(t, state, "isolated RDP dial", func() bool {
			select {
			case target = <-started:
				return true
			default:
				return false
			}
		})
		if target != "tcp rdp.invalid:3389" {
			t.Fatalf("unexpected synthetic target %q", target)
		}
		state.Close()
		select {
		case err := <-returned:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("dial returned %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("dial not canceled by Close")
		}
		t.Log("selected RDP; synthetic direct dial began and returned context.Canceled after Close; no actual socket")
	})
}
