//go:build js && wasm

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"syscall/js"
	"testing"
)

// Test transport only: Node fetch carries the actual production web driver's
// SQLRequest/SQLResult JSON to a real loopback native aiSQLService. This is not
// webstate's browser synchronous XHR, browser UI, or full relay executable.
func reviewPromise(p js.Value) (js.Value, error) {
	type answer struct {
		value js.Value
		err   error
	}
	c := make(chan answer, 1)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any { c <- answer{value: args[0]}; return nil })
	bad := js.FuncOf(func(_ js.Value, args []js.Value) any {
		c <- answer{err: fmt.Errorf("test fetch: %s", args[0].String())}
		return nil
	})
	defer ok.Release()
	defer bad.Release()
	p.Call("then", ok, bad)
	a := <-c
	return a.value, a.err
}

func reviewInstallWebTransport(t *testing.T) (*int, error) {
	t.Helper()
	endpoint := os.Getenv("MOTTY_4440_RELAY_URL")
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Path != "/ai/sql" || u.Query().Get("token") != "synthetic-review-only" {
		return nil, fmt.Errorf("invalid loopback test endpoint")
	}
	calls := 0
	SetWebTransport(func(request SQLRequest) (SQLResult, error) {
		calls++
		body, err := json.Marshal(request)
		if err != nil {
			return SQLResult{}, err
		}
		if request.Op == "query" && (strings.Contains(request.SQL, "motty_ai_contains") || strings.Contains(request.SQL, "LIKE ?1")) {
			t.Logf("production web query=%q args=%+v", request.SQL, request.Args)
		}
		opts := js.ValueOf(map[string]any{"method": "POST", "headers": map[string]any{"Content-Type": "application/json"}, "body": string(body)})
		response, err := reviewPromise(js.Global().Call("fetch", endpoint, opts))
		if err != nil {
			return SQLResult{}, err
		}
		if response.Get("status").Int() != 200 {
			return SQLResult{}, fmt.Errorf("relay HTTP %d", response.Get("status").Int())
		}
		value, err := reviewPromise(response.Call("text"))
		if err != nil {
			return SQLResult{}, err
		}
		var result SQLResult
		err = json.Unmarshal([]byte(value.String()), &result)
		return result, err
	})
	t.Cleanup(func() { SetWebTransport(nil) })
	return &calls, nil
}

func TestHistoryUnicodeReviewWeb(t *testing.T) {
	calls, err := reviewInstallWebTransport(t)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open("synthetic-ai.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	saved, literal, body := reviewHistorySeed(t, s)
	reviewHistoryMatrix(t, s, saved, literal, body)
	t.Run("pre-cancel-no-wire", func(t *testing.T) {
		before := *calls
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := s.ConversationsContext(ctx, "ASCII", 50); !errors.Is(err, context.Canceled) {
			t.Errorf("pre-cancel error=%v", err)
		}
		if *calls != before {
			t.Errorf("pre-cancel forwarded SQL: before=%d after=%d", before, *calls)
		}
	})
	t.Logf("actual web SQL wire calls=%d, matching client and relay revisions", *calls)
}

func TestHistoryUnicodeReviewWebMixedVersion(t *testing.T) {
	calls, err := reviewInstallWebTransport(t)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open("synthetic-ai.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.CreateConversation("synthetic Проверка", ""); err != nil {
		t.Fatal(err)
	}
	if rows, err := s.Conversations("", 50); err != nil || len(rows) != 1 {
		t.Fatal("mixed version unfiltered list control", len(rows), err)
	}
	rows, err := s.Conversations("проверка", 50)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "no such function") || len(rows) != 0 {
		t.Fatalf("mixed-version expected explicit unknown-function error: rows=%v err=%v", rows, err)
	}
	t.Logf("new JS driver → old relay explicit query error=%v; wire calls=%d (not a deployed-browser claim)", err, *calls)
}
