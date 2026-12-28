package sessionimport

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"testing"
)

func TestXftpWarningDetailsOrderAndCap(t *testing.T) {
	var part Result
	source := "Lab/bad:%s.xfp"
	// An identical string is not a typed parser reason.
	part.warnError(source, errors.New(XftpMissingHost.Error()))
	part.warnError(source, XftpMissingHost)
	raw := &fs.PathError{Op: "open", Path: "Lab/raw-%d.xfp", Err: fs.ErrPermission}
	part.warnError("Lab/raw-%d.xfp", raw)
	part.warnError("Lab/fourth.xfp", XftpInvalidPort)
	if part.Warnings[0] != part.Warnings[1] {
		t.Fatal("lookalike diagnostic fixture differs")
	}
	if _, ok := part.XftpWarningAt(0); ok {
		t.Fatal("opaque lookalike converted to typed reason")
	}
	if got, ok := part.XftpWarningAt(1); !ok || got != (XftpWarning{Source: source, Reason: XftpMissingHost}) {
		t.Fatalf("missing typed detail: %+v %v", got, ok)
	}
	if _, ok := part.XftpWarningAt(2); ok {
		t.Fatal("raw PathError converted to typed reason")
	}
	if part.Warnings[2] != "Lab/raw-%d.xfp: "+raw.Error() {
		t.Fatal("raw PathError changed")
	}
	if got, ok := part.XftpWarningAt(3); !ok || got.Reason != XftpInvalidPort {
		t.Fatalf("invalid-port detail: %+v %v", got, ok)
	}
	var result Result
	for i := 0; i < 61; i++ {
		result.warn("control %d", i)
	}
	result.merge(part)
	if len(result.Warnings) != 64 {
		t.Fatalf("warning cap: %d", len(result.Warnings))
	}
	if !reflect.DeepEqual(result.Warnings[61:], part.Warnings[:3]) {
		t.Fatalf("warning order: %q", result.Warnings[61:])
	}
	if _, ok := result.XftpWarningAt(61); ok {
		t.Fatal("lookalike detail added during merge")
	}
	if got, ok := result.XftpWarningAt(62); !ok || got.Source != source || got.Reason != XftpMissingHost {
		t.Fatalf("detail index after merge: %+v %v", got, ok)
	}
	if _, ok := result.XftpWarningAt(63); ok {
		t.Fatal("raw error detail added during merge")
	}
	if _, ok := result.XftpWarningAt(64); ok {
		t.Fatal("capped warning has dangling detail")
	}
	result.warnError("excluded.xfp", XftpInvalidPort)
	if len(result.Warnings) != 64 || len(result.xftpWarnings) != 1 {
		t.Fatalf("new detail past cap: %d %v", len(result.Warnings), result.xftpWarnings)
	}
}

func TestXftpWarningDetailsDirectCap(t *testing.T) {
	var r Result
	for i := 0; i < 66; i++ {
		name := fmt.Sprintf("%d:%%s.xfp", i)
		reason := XftpMissingHost
		if i%2 != 0 {
			reason = XftpInvalidPort
		}
		r.warnError(name, reason)
	}
	if len(r.Warnings) != 64 || len(r.xftpWarnings) != 64 {
		t.Fatalf("warning cap: %d detail count: %d", len(r.Warnings), len(r.xftpWarnings))
	}
	for i, warn := range r.Warnings {
		got, ok := r.XftpWarningAt(i)
		if !ok || got.Source != fmt.Sprintf("%d:%%s.xfp", i) || warn != fmt.Sprintf("%s: %v", got.Source, got.Reason) {
			t.Fatalf("detail %d: %+v %v; %q", i, got, ok, warn)
		}
	}
}
