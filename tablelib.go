package lua

import (
	"sort"
	"strings"
)

func OpenTable(L *LState) int {
	tabmod := L.RegisterModule(TabLibName, tableFuncs)
	L.Push(tabmod)
	return 1
}

var tableFuncs = map[string]LGFunction{
	"getn":   tableGetN,
	"concat": tableConcat,
	"insert": tableInsert,
	"maxn":   tableMaxN,
	"remove": tableRemove,
	"sort":   tableSort,
}

func tableSort(L *LState) int {
	tbl := L.CheckTable(1)
	sorter := lValueArraySorter{L, nil, tbl.array}
	if L.GetTop() != 1 {
		sorter.Fn = L.CheckFunction(2)
	}
	sort.Sort(sorter)
	return 0
}

func tableGetN(L *LState) int {
	L.Push(LNumber(L.CheckTable(1).Len()))
	return 1
}

func tableMaxN(L *LState) int {
	L.Push(LNumber(L.CheckTable(1).MaxN()))
	return 1
}

func tableRemove(L *LState) int {
	tbl := L.CheckTable(1)
	if L.GetTop() == 1 {
		L.Push(tbl.Remove(-1))
	} else {
		L.Push(tbl.Remove(L.CheckInt(2)))
	}
	return 1
}

// How much table.concat does between two looks at the context.
const (
	concatCheckPieces = 256
	concatCheckBytes  = 64 << 10
)

// checkContext raises an error if the context is done. The VM asks the context once per
// instruction, which a long loop in a Go function never reaches, so such a loop calls this.
// A coroutine's context is derived from its creator's, and asking it does not reach a context
// that counts or measures when asked, so the main thread's is asked as well.
func (ls *LState) checkContext() {
	threads := []*LState{ls}
	if main := ls.G.MainThread; main != ls {
		threads = append(threads, main)
	}
	for _, th := range threads {
		if th.ctx == nil {
			continue
		}
		select {
		case <-th.ctx.Done():
			ls.RaiseError("%s", th.ctx.Err().Error())
		default:
		}
	}
}

func tableConcat(L *LState) int {
	tbl := L.CheckTable(1)
	sep := LString(L.OptString(2, ""))
	i := L.OptInt(3, 1)
	j := L.OptInt(4, tbl.Len())
	if L.GetTop() == 3 {
		if i > tbl.Len() || i < 1 {
			L.Push(emptyLString)
			return 1
		}
	}
	i = intMax(intMin(i, tbl.Len()), 1)
	j = intMin(intMin(j, tbl.Len()), tbl.Len())
	if i > j {
		L.Push(emptyLString)
		return 1
	}
	// The pieces are gathered in Go, not on the Lua stack, whose size limits how many there
	// can be. The buffer grows as it goes, so a limit on memory sees the result being built.
	var buf strings.Builder
	pieces, checked := 0, 0
	for ; i <= j; i++ {
		v := tbl.RawGetInt(i)
		if !LVCanConvToString(v) {
			L.RaiseError("invalid value (%s) at index %d in table for concat", v.Type().String(), i)
		}
		buf.WriteString(LVAsString(v))
		if i != j {
			buf.WriteString(string(sep))
		}
		if pieces++; pieces >= concatCheckPieces || buf.Len()-checked >= concatCheckBytes {
			L.checkContext()
			pieces, checked = 0, buf.Len()
		}
	}
	L.Push(LString(buf.String()))
	return 1
}

func tableInsert(L *LState) int {
	tbl := L.CheckTable(1)
	nargs := L.GetTop()
	if nargs == 1 {
		L.RaiseError("wrong number of arguments")
	}

	if L.GetTop() == 2 {
		tbl.Append(L.Get(2))
		return 0
	}
	tbl.Insert(int(L.CheckInt(2)), L.CheckAny(3))
	return 0
}

//
