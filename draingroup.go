package main

import (
	"sync"
	"time"
)

// drainWaitGroup 与 sync.WaitGroup 用法相同（Add/Done/Wait），并提供
// 可超时退出的 WaitTimeout。超时返回后不会留下仍阻塞在 Wait 上的
// goroutine，因此调用方可以立即再次 Add，而不会触发
// “WaitGroup is reused before previous Wait has returned” 竞态。
type drainWaitGroup struct {
	mu   sync.Mutex
	n    int
	zero chan struct{}
}

func newDrainWaitGroup() *drainWaitGroup {
	ch := make(chan struct{})
	close(ch)
	return &drainWaitGroup{zero: ch}
}

func (g *drainWaitGroup) Add(delta int) {
	if delta == 0 {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.n == 0 && delta > 0 {
		g.zero = make(chan struct{})
	}
	g.n += delta
	if g.n < 0 {
		panic("drainWaitGroup: negative counter")
	}
	if g.n == 0 {
		close(g.zero)
	}
}

func (g *drainWaitGroup) Done() {
	g.Add(-1)
}

func (g *drainWaitGroup) Wait() {
	g.mu.Lock()
	ch := g.zero
	g.mu.Unlock()
	<-ch
}

// WaitTimeout 等待计数归零。在 timeout 内归零返回 true，超时返回 false。
func (g *drainWaitGroup) WaitTimeout(timeout time.Duration) bool {
	g.mu.Lock()
	ch := g.zero
	g.mu.Unlock()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-ch:
		return true
	case <-timer.C:
		return false
	}
}
