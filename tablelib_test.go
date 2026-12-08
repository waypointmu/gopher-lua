package lua

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// table.concat must not be limited by the size of the Lua stack, which a piece per slot was.
func TestTableConcatLargerThanTheStack(t *testing.T) {
	L := NewState(Options{RegistrySize: 256, RegistryMaxSize: 512})
	defer L.Close()
	err := L.DoString(`
		local t = {} for i = 1, 100000 do t[i] = "x" end
		assert(table.concat(t) == string.rep("x", 100000))
		assert(table.concat(t, ", ") == string.rep("x, ", 99999) .. "x")
		assert(#table.concat(t, "--", 10, 5009) == 5000 * 3 - 2)
		assert(table.concat({1, "a", 2.5}, "+") == "1+a+2.5")
		assert(table.concat({5}) == "5")
		assert(table.concat({}, ",") == "")
		local co = coroutine.wrap(function() return #table.concat(t, ",") end)
		assert(co() == 199999)
		t[70000] = {}
		local ok, e = pcall(table.concat, t)
		assert(not ok and string.find(e, "at index 70000", 1, true), e)
	`)
	if err != nil {
		t.Fatal(err)
	}
}

// askedContext ends after it has been asked for Done a number of times, as a budget does.
type askedContext struct {
	context.Context
	left atomic.Int64
	done chan struct{}
	once sync.Once
}

// Done is also called from the goroutine that passes a cancel on to a derived context.
func (c *askedContext) Done() <-chan struct{} {
	if c.left.Add(-1) < 0 {
		c.once.Do(func() { close(c.done) })
	}
	return c.done
}

func (c *askedContext) Err() error {
	select {
	case <-c.done:
		return context.DeadlineExceeded
	default:
		return nil
	}
}

// A long table.concat asks the context as it goes, so a budget or a cancel stops it part way,
// also in a coroutine, whose own context is only derived from the state's.
func TestTableConcatAsksTheContext(t *testing.T) {
	for _, tc := range []struct{ name, call string }{
		{"main", `table.concat(t)`},
		{"coroutine", `coroutine.wrap(function() return table.concat(t) end)()`},
	} {
		for what, element := range map[string]string{"many pieces": `""`, "large pieces": `string.rep("x", 1048576)`} {
			t.Run(tc.name+"/"+what, func(t *testing.T) {
				n := 200000
				if what == "large pieces" {
					n = 200
				}
				L := NewState()
				defer L.Close()
				tbl := L.CreateTable(n, 0)
				if err := L.DoString("piece = " + element); err != nil {
					t.Fatal(err)
				}
				for i := 1; i <= n; i++ {
					tbl.RawSetInt(i, L.GetGlobal("piece"))
				}
				L.SetGlobal("t", tbl)
				ctx := &askedContext{Context: context.Background(), done: make(chan struct{})}
				ctx.left.Store(100)
				L.SetContext(ctx)
				err := L.DoString("local r = " + tc.call)
				if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
					t.Fatalf("not stopped: %v", err)
				}
			})
		}
	}
}
