
local ok, msg = pcall(function()
  string.dump()
end)
assert(not ok and string.find(msg, "GopherLua does not support the string.dump"))
assert(string.find("","aaa") == nil)
assert(string.gsub("hello world", "(%w+)", "%1 %1 %c") == "hello hello %c world world %c")

local ret1, ret2, ret3, ret4 = string.find("aaa bbb", "(%w+())")
assert(ret1 == 1)
assert(ret2 == 3)
assert(ret3 == "aaa")
assert(ret4 == 4)

-- positions out of range, by Lua 5.1's rules
do
  local function is(want, ...)
    local got = {}
    for i = 1, select('#', ...) do got[i] = tostring((select(i, ...))) end
    got = table.concat(got, " ")
    assert(got == want, "got '" .. got .. "', want '" .. want .. "'")
  end

  -- find and match: init is taken into 1 .. #s+1, a negative one counting from the end
  for _, plain in ipairs({true, false}) do
    is("nil", string.find("abc", "a", 5, plain))
    is("nil", string.find("abc", "a", 100, plain))
    is("nil", string.find("", "a", 2, plain))
    is("nil", string.find("abc", "c", math.huge, plain))
    is("4 3", string.find("abc", "", 4, plain))
    is("4 3", string.find("abc", "", 100, plain))
    is("2 1", string.find("abc", "", 2, plain))
    is("3 2", string.find("abc", "", -1, plain))
    is("1 0", string.find("abc", "", -100, plain))
    is("1 0", string.find("", "", 10, plain))
    is("1 1", string.find("abc", "a", 0, plain))
    is("1 1", string.find("abc", "a", -100, plain))
    is("2 2", string.find("abc", "b", -math.huge, plain))
    is("3 3", string.find("abc", "c", -1, plain))
    is("nil", string.find("abc", "b", -1, plain))
  end
  is("4 3", string.find("abc", "$", 100))
  is("4 3 4", string.find("abc", "()", 100))
  is("nil", string.find("abc", ".", 4))
  is("2 2", string.find("a.b", ".", 1, true, "extra"))

  is("nil", string.match("abc", "a", 100))
  is("nil", string.match("abc", "z"))
  is("", string.match("abc", "", 100))
  is("4", string.match("abc", "()", 100))
  is("", string.match("abc", "x*", 100))
  is("a", string.match("abc", ".", -100))
  is("c", string.match("abc", ".", -1))

  -- sub
  is("", string.sub("abc", 4))
  is("", string.sub("abc", 100, 200))
  is("abc", string.sub("abc", -100))
  is("abc", string.sub("abc", 0, 100))
  is("abc", string.sub("abc", -math.huge, math.huge))
  is("", string.sub("abc", 1, 0))
  is("", string.sub("abc", 1, -100))
  is("", string.sub("", 1, 1))

  -- byte: one byte unless an end is given, and none outside the string
  is("97", string.byte("abc"))
  is("98", string.byte("abc", 2, nil))
  is("99", string.byte("abc", -1))
  is("", string.byte("abc", 0))
  is("", string.byte("abc", 4))
  is("", string.byte("abc", -4))
  is("", string.byte(""))
  is("97 98 99", string.byte("abc", 0, 100))
  is("97 98 99", string.byte("abc", -100, -1))
  is("97 98 99", string.byte("abc", -math.huge, math.huge))
  is("", string.byte("abc", 2, 1))
  is("", string.byte("abc", 1, 0))
end
