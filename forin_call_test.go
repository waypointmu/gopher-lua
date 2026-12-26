package lua

import "testing"

// A call inside a generic for's expression list keeps its result: the for's registers are declared
// before the expressions are compiled, and the call used to claim none.
func TestCallInGenericForExpressions(t *testing.T) {
	for _, src := range []string{
		`local n = 0 for p in (f("a") .. "\n"):gmatch("(.-)\n") do assert(p == "a") n = n + 1 end assert(n == 1)`,
		`for p in (f("a") .. "\n").gmatch("b\n", "(.-)\n") do assert(p == "b") end`,
		`local n = 0 for k, v in pairs({ f("a") .. "b", f("c") }) do n = n + 1 assert(v == (k == 1 and "ab" or "c")) end assert(n == 2)`,
		`local t = { ["ab"] = { 7 } } for _, v in ipairs(t[f("a") .. "b"]) do assert(v == 7) end`,
		`local function it(s) return next, { s } end for _, v in it(f("x") .. f("y")) do assert(v == "xy") end`,
		`for i = #(f("a") .. "b"), #(f("abc") .. "") do assert(i >= 2 and i <= 3) end`,
	} {
		L := NewState()
		if err := L.DoString(`local function f(s) return s end ` + src); err != nil {
			t.Errorf("%s: %v", src, err)
		}
		L.Close()
	}
}
