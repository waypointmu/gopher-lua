package lua

import (
	"context"
	"strings"
	"testing"
)

func countedContext(n int64) *askedContext {
	c := &askedContext{Context: context.Background(), done: make(chan struct{})}
	c.left.Store(n)
	return c
}

func (c *askedContext) asked(n int64) int64 { return n - c.left.Load() }

// A context that counts the times the VM asks it (a budget) must be asked for every instruction
// of a coroutine too, not only be able to cancel it.
func TestCoroutineRunsUnderTheResumersContext(t *testing.T) {
	const loop = `for i = 1, 100000 do end`
	for name, src := range map[string]string{
		"resume":        `assert(coroutine.resume(coroutine.create(work)))`,
		"wrap":          `coroutine.wrap(work)()`,
		"nested":        `coroutine.wrap(function() assert(coroutine.resume(coroutine.create(function() coroutine.wrap(work)() end))) end)()`,
		"after a yield": `local co = coroutine.wrap(function() coroutine.yield() work() end) co() co()`,
		"made before":   `before()`,
	} {
		t.Run(name, func(t *testing.T) {
			L := NewState()
			defer L.Close()
			// made while the state has no context
			if err := L.DoString("function work() " + loop + " end\nbefore = coroutine.wrap(function() work() end)"); err != nil {
				t.Fatal(err)
			}
			L.SetContext(countedContext(5000))
			err := L.DoString(src)
			if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
				t.Fatalf("not stopped: %v", err)
			}
		})
	}
}

// The context a coroutine was made or last resumed under does not follow it: the next resume's does.
func TestCoroutineResumedUnderAnotherContext(t *testing.T) {
	L := NewState()
	defer L.Close()
	ctx, cancel := context.WithCancel(context.Background())
	L.SetContext(ctx)
	if err := L.DoString(`gen = coroutine.wrap(function() local i = 0 while true do i = i + 1 coroutine.yield(i) end end) assert(gen() == 1)`); err != nil {
		t.Fatal(err)
	}
	cancel()
	second := countedContext(1000000)
	L.SetContext(second)
	if err := L.DoString(`assert(gen() == 2)`); err != nil {
		t.Fatal(err)
	}
	if n := second.asked(1000000); n < 8 {
		t.Fatalf("the coroutine's instructions were not counted: asked %d times", n)
	}
	L.RemoveContext()
	if err := L.DoString(`assert(gen() == 3)`); err != nil {
		t.Fatal(err)
	}
}

// A host resuming through the Go API is a resumer too, and a context the host sets on a
// coroutine itself stays.
func TestCoroutineContextThroughTheAPI(t *testing.T) {
	L := NewState()
	defer L.Close()
	if err := L.DoString(`co = coroutine.create(function() while true do coroutine.yield() end end) assert(coroutine.resume(co))`); err != nil {
		t.Fatal(err)
	}
	co := L.GetGlobal("co").(*LState)
	counted := countedContext(1000)
	L.SetContext(counted)
	if st, err, _ := L.Resume(co, nil); st != ResumeYield {
		t.Fatal(err)
	}
	if co.Context() != context.Context(counted) {
		t.Fatalf("context = %v, want the resumer's", co.Context())
	}
	own := countedContext(1000)
	co.SetContext(own)
	if st, err, _ := L.Resume(co, nil); st != ResumeYield {
		t.Fatal(err)
	}
	if co.Context() != context.Context(own) || own.asked(1000) == 0 {
		t.Fatalf("context = %v, want the one set on the coroutine", co.Context())
	}
}
