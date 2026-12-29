package vault_test

import (
	"context"
	"runtime"
	"sync/atomic"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/vault"
)

func TestNilEngineRejected(t *testing.T) {
	if _, err := vault.New(nil, nil, nil, newFakeClock(testEpoch)); err == nil {
		t.Fatal("New(nil) succeeded, want error")
	}
}

func TestNilClockRejected(t *testing.T) {
	if _, err := vault.New(newDoubleEngine(), nil, nil, nil); err == nil {
		t.Fatal("New without a clock succeeded, want error")
	}
}

func TestAtCapacityIgnoresUnsetQuota(t *testing.T) {
	v, _ := openWords(t)

	atCapacity, err := v.AtCapacity(context.Background())
	if err != nil {
		t.Fatalf("AtCapacity: %v", err)
	}
	if atCapacity {
		t.Fatal("AtCapacity = true, want false without a quota")
	}
}

func TestClosedVaultRejectsOperations(t *testing.T) {
	ctx := context.Background()
	v, err := openDouble()
	if err != nil {
		t.Fatalf("openDouble: %v", err)
	}
	if err := v.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if err := v.Update(ctx, func(*vault.Txn) error { return nil }); err == nil {
		t.Fatal("Update on closed vault succeeded, want error")
	}
	if err := v.View(ctx, func(*vault.Txn) error { return nil }); err == nil {
		t.Fatal("View on closed vault succeeded, want error")
	}
	if _, err := v.UsedBytes(ctx); err == nil {
		t.Fatal("UsedBytes on closed vault succeeded, want error")
	}
	if _, err := v.AtCapacity(ctx); err == nil {
		t.Fatal("AtCapacity on closed vault succeeded, want error")
	}
	if err := v.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

type closeRecordingEngine struct {
	*doubleEngine
	closed atomic.Bool
}

func (e *closeRecordingEngine) Close() error {
	e.closed.Store(true)

	return e.doubleEngine.Close()
}

func TestCloseWaitsForTheRunningReadAndRefusesNewOnes(t *testing.T) {
	ctx := context.Background()
	engine := &closeRecordingEngine{doubleEngine: newDoubleEngine()}
	v, err := vault.New(engine, nil, nil, newFakeClock(testEpoch))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	closeOutcome := make(chan error, 1)

	if err := v.View(ctx, func(*vault.Txn) error {
		go func() { closeOutcome <- v.Close() }()
		for v.View(ctx, func(*vault.Txn) error { return nil }) == nil {
			runtime.Gosched()
		}
		if engine.closed.Load() {
			t.Error("engine closed during a read, want it open until the read ends")
		}

		return nil
	}); err != nil {
		t.Fatalf("View: %v", err)
	}

	if err := <-closeOutcome; err != nil {
		t.Fatalf("Close: %v", err)
	}
	if !engine.closed.Load() {
		t.Error("engine still open after Close, want it closed")
	}
}
