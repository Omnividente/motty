package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"motty/internal/ai/store"
)

// Exact copied helper from main.go, needed for file-list test of ai_sql.go.
// This fixture does not test the full relay process or login/auth wrapping.
func authorize(w http.ResponseWriter, r *http.Request, token string) bool {
	if token != "" && r.URL.Query().Get("token") != token {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	return true
}

func TestHistoryUnicodeRelayWASM(t *testing.T) {
	binary := os.Getenv("MOTTY_4440_WASM")
	if binary == "" {
		t.Fatal("missing test WASM binary")
	}
	ai, err := store.Open(filepath.Join(t.TempDir(), "synthetic-ai.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ai.Close()
	service := newAISQLService(ai.Executor())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ai/sql" {
			http.NotFound(w, r)
			return
		}
		service.serveOne(w, r, "synthetic-review-only")
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	run := "^TestHistoryUnicodeReviewWeb$"
	if os.Getenv("MOTTY_4440_MIXED") == "1" {
		run = "^TestHistoryUnicodeReviewWebMixedVersion$"
	}
	cmd := exec.CommandContext(ctx, filepath.Join(runtime.GOROOT(), "lib", "wasm", "go_js_wasm_exec"), binary, "-test.v", "-test.run", run, "-test.timeout=60s")
	cmd.Env = append(os.Environ(), "MOTTY_4440_RELAY_URL="+server.URL+"/ai/sql?token=synthetic-review-only")
	out, err := cmd.CombinedOutput()
	t.Logf("actual Node WASM client output:\n%s", out)
	if err != nil {
		t.Errorf("WASM child exit: %v (context=%v)", err, ctx.Err())
	}
	// Native relay already exercised via actual HTTP; show cancellation with
	// a real HTTP request blocked on the store's sole held database connection.
	tx, err := ai.Executor().BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	reqBody, _ := json.Marshal(store.SQLRequest{Op: "query", SQL: `SELECT id FROM conversations ORDER BY id LIMIT 1`})
	qctx, qcancel := context.WithCancel(context.Background())
	defer qcancel()
	req, err := http.NewRequestWithContext(qctx, http.MethodPost, server.URL+"/ai/sql?token=synthetic-review-only", bytes.NewReader(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	done := make(chan error, 1)
	prior := ai.Executor().Stats().WaitCount
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if resp != nil {
			resp.Body.Close()
		}
		done <- err
	}()
	start := time.Now()
	for ai.Executor().Stats().WaitCount == prior && time.Since(start) < 2*time.Second {
		time.Sleep(time.Millisecond)
	}
	if ai.Executor().Stats().WaitCount == prior {
		t.Fatal("relay blocked query not observed")
	}
	qcancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("HTTP request cancellation=%v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("HTTP request did not cancel")
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	// Server query released; a fresh actual wire request still succeeds.
	resp, err := http.Post(server.URL+"/ai/sql?token=synthetic-review-only", "application/json", strings.NewReader(string(reqBody)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var result store.SQLResult
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil || result.Error != "" || resp.StatusCode != 200 || len(result.Rows) != 1 {
		t.Errorf("relay reuse status=%d err=%v result=%+v", resp.StatusCode, err, result)
	}
	t.Log("real loopback HTTP request canceled while DB connection was occupied, and next request succeeded")
}
