package main

import (
	"testing"
	"time"
)

func TestDrainWaitGroupWaitWhenZero(t *testing.T) {
	g := newDrainWaitGroup()
	done := make(chan struct{})
	go func() {
		g.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Wait on zero counter blocked")
	}
	if !g.WaitTimeout(time.Second) {
		t.Fatal("WaitTimeout on zero counter should return immediately")
	}
}

func TestDrainWaitGroupWaitUntilDone(t *testing.T) {
	g := newDrainWaitGroup()
	g.Add(2)
	go func() {
		time.Sleep(20 * time.Millisecond)
		g.Done()
		g.Done()
	}()
	start := time.Now()
	if !g.WaitTimeout(time.Second) {
		t.Fatal("should reach zero before timeout")
	}
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Fatalf("waited too long: %v", d)
	}
	g.Wait()
}

func TestDrainWaitGroupWaitTimeoutThenAdd(t *testing.T) {
	g := newDrainWaitGroup()
	g.Add(1)
	start := time.Now()
	if g.WaitTimeout(50 * time.Millisecond) {
		t.Fatal("expected timeout while counter is non-zero")
	}
	if d := time.Since(start); d < 40*time.Millisecond {
		t.Fatalf("WaitTimeout returned too early: %v", d)
	}
	// 旧实现会在超时后留下仍阻塞于 Wait 的 goroutine，这里立刻 Add
	// 会在 -race 下报 DATA RACE。
	g.Add(1)
	g.Done()
	g.Done()
	g.Wait()
}

func TestWaitForDrainTimeoutDoesNotHoldWait(t *testing.T) {
	gConnWg.Add(1)
	start := time.Now()
	if waitForDrain(50 * time.Millisecond) {
		gConnWg.Done()
		t.Fatal("expected waitForDrain to time out while a connection is in flight")
	}
	if d := time.Since(start); d < 40*time.Millisecond {
		gConnWg.Done()
		t.Fatalf("waitForDrain returned too early: %v", d)
	}
	// 模拟下一轮 serve 接受新连接：不得与超时路径残留的 Wait 竞态。
	gConnWg.Add(1)
	gConnWg.Done()
	gConnWg.Done()
	gConnWg.Wait()
}
