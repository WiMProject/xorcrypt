package engine

import (
	"regexp"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

// runLua executes a chunk and returns everything it printed.
func runLua(src string) (string, error) {
	L := lua.NewState()
	defer L.Close()

	var out strings.Builder
	L.SetGlobal("print", L.NewFunction(func(l *lua.LState) int {
		n := l.GetTop()
		parts := make([]string, 0, n)
		for i := 1; i <= n; i++ {
			parts = append(parts, l.ToStringMeta(l.Get(i)).String())
		}
		out.WriteString(strings.Join(parts, "\t"))
		out.WriteByte('\n')
		return 0
	}))

	err := L.DoString(src)
	return normalizePositions(out.String()), err
}

var posPattern = regexp.MustCompile(`<string>:(\d+)`)

// normalizePositions strips line numbers from runtime messages so transformed
// output can be compared with the original.
func normalizePositions(s string) string {
	return posPattern.ReplaceAllString(s, "<string>:LINE")
}

// luaSamples are Lua 5.1 compatible programs with observable output.
var luaSamples = []struct {
	name string
	src  string
}{
	{"arith", `local a = 1 + 2 * 3 ^ 2
local b = (1 + 2) * 3
local c = -2 ^ 2
local f = 7 % 3
print(a, b, c, f)`},
	{"strings", `local a = "line\nbreak"
local b = 'single'
local c = [[long
string]]
print(a)
print(b)
print(c)
print(#a, #b, #c)`},
	{"functions", `local function add(x, y) return x + y end
local function fact(n) if n <= 1 then return 1 end return n * fact(n - 1) end
print(add(2, 3), fact(5))`},
	{"closures", `local function counter()
  local n = 0
  return function()
    n = n + 1
    return n
  end
end
local c = counter()
print(c(), c(), c())`},
	{"loops", `local total = 0
for i = 1, 10 do total = total + i end
local n = 0
while n < 3 do n = n + 1 end
repeat n = n - 1 until n <= 0
print(total, n)`},
	{"tables", `local t = {1, 2, 3, x = 10, ["y"] = 20}
local sum = 0
for i = 1, #t do sum = sum + t[i] end
for k, v in pairs({a = 1, b = 2}) do sum = sum + v end
print(sum, t.x, t.y)`},
	{"methods", `local Obj = {}
Obj.__index = Obj
function Obj.new(v) return setmetatable({v = v}, Obj) end
function Obj:get() return self.v end
function Obj:add(n) self.v = self.v + n return self end
local o = Obj.new(5)
print(o:get(), o:add(3):get())`},
	{"varargs", `local function pack(...)
  local n = select("#", ...)
  local t = {...}
  return n, t[1], t[n]
end
print(pack(1, 2, 3))`},
	{"conditionals", `local function cls(n)
  if n < 0 then return "neg"
  elseif n == 0 then return "zero"
  else return "pos" end
end
print(cls(-1), cls(0), cls(1))`},
	{"nested-scope", `local x = 1
do
  local x = 2
  print(x)
end
print(x)`},
	{"early-return", `local function f(n)
  if n > 10 then return "big" end
  if n > 5 then return "mid" end
  return "small"
end
print(f(1), f(7), f(11))`},
	{"string-lib", `local s = "hello world"
print(s:upper(), s:sub(1, 5), s:find("world"), s:gsub("o", "0"))`},
	{"inventory", `local Inventory = {}
Inventory.__index = Inventory

function Inventory.new(size)
  return setmetatable({size = size, items = {}, count = 0}, Inventory)
end

function Inventory:add(name, qty)
  if self.count >= self.size then return false, "full" end
  self.items[name] = (self.items[name] or 0) + (qty or 1)
  self.count = self.count + 1
  return true
end

function Inventory:total()
  local sum = 0
  for _, v in pairs(self.items) do sum = sum + v end
  return sum
end

local inv = Inventory.new(4)
print(inv:add("sword"), inv:add("potion", 3), inv:add("shield"))
print(inv:total())

local names = {}
for k in pairs(inv.items) do names[#names + 1] = k end
table.sort(names)
print(table.concat(names, ","))`},
	{"tokenizer", `local function tokenize(s)
  local out, i, n = {}, 1, #s
  while i <= n do
    local c = s:sub(i, i)
    if c == " " then
      i = i + 1
    elseif c:match("%d") then
      local j = i
      while j <= n and s:sub(j, j):match("%d") do j = j + 1 end
      out[#out + 1] = {kind = "num", value = tonumber(s:sub(i, j - 1))}
      i = j
    else
      out[#out + 1] = {kind = "op", value = c}
      i = i + 1
    end
  end
  return out
end

local toks = tokenize("12 + 34 * 2")
local acc = 0
for _, t in ipairs(toks) do
  if t.kind == "num" then acc = acc + t.value end
end
print(#toks, acc)`},
	{"pcall", `local function risky(n)
  if n < 0 then error("negative") end
  return n * 2
end

print(pcall(risky, 5))
print(pcall(risky, -1))

local ok, err = pcall(function() return risky(-2) end)
print(ok, type(err))`},
	{"coroutines", `local co = coroutine.create(function(a)
  local b = coroutine.yield(a + 1)
  local c = coroutine.yield(b * 2)
  return c + 3
end)
print(coroutine.resume(co, 1))
print(coroutine.resume(co, 10))
print(coroutine.resume(co, 100))`},
	{"numbers", `print(0.1 + 0.2, 1/3, 2^53, -0.5, 1e10, 0x10, 1e-3)
print(math.floor(-3.5), math.max(1,2,3), math.min(1,2,3))
print(string.format("%.2f", 3.14159), string.format("%d", 42))`},
	{"closures-deep", `local function outer(a)
  local b = a * 2
  local function inner(c)
    local d = b + c
    return function(e) return d + e + a end
  end
  return inner
end
print(outer(1)(2)(3))`},
	{"upvalue-write", `local function make()
  local state = {n = 0}
  local function bump(d)
    state.n = state.n + d
    return state.n
  end
  local function reset()
    state.n = 0
  end
  return bump, reset
end
local b, r = make()
print(b(2), b(3), b(4))
r()
print(b(1))`},
	{"multi-return", `local function two() return 1, 2 end
local function three() return 1, 2, 3 end
local a, b, c = two()
print(a, b, c)
print(three())
local t = {two(), three()}
print(#t, t[1], t[2], t[3], t[4])`},
}

func TestProtectPreservesBehaviour(t *testing.T) {
	profiles := []struct {
		name string
		opts Options
	}{
		{"body", Options{Numbers: 1, Noise: 1, DeadFuncs: 2, AliasGlobals: true, PoolStrings: true, Rename: true}},
		{"flatten", Options{Flatten: true, MinFlatten: 2, Numbers: 1, Noise: 1, DeadFuncs: 2, AliasGlobals: true, PoolStrings: true, Rename: true}},
		{"flatten-only", Options{Flatten: true, MinFlatten: 2, Rename: true}},
		{"packed", DefaultOptions()},
	}

	for _, sample := range luaSamples {
		want, err := runLua(sample.src)
		if err != nil {
			t.Fatalf("%s: baseline failed: %v", sample.name, err)
		}
		for _, profile := range profiles {
			t.Run(sample.name+"/"+profile.name, func(t *testing.T) {
				opts := profile.opts
				opts.Seed = 12345
				res, err := Protect(sample.src, opts)
				if err != nil {
					t.Fatalf("protect: %v", err)
				}
				got, err := runLua(res.Source)
				if err != nil {
					t.Fatalf("protected run failed: %v\n--- source ---\n%s", err, res.Source)
				}
				if got != want {
					t.Fatalf("output mismatch\nwant: %q\ngot:  %q\n--- source ---\n%s", want, got, res.Source)
				}
			})
		}
	}
}

func TestProtectOutputIsOpaque(t *testing.T) {
	src := `local secret = "SUPER_SECRET_TOKEN_12345"
print(secret)`
	res, err := Protect(src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(res.Source, "SUPER_SECRET_TOKEN_12345") {
		t.Fatal("string literal leaked into output")
	}
	if strings.Contains(res.Source, "local secret") {
		t.Fatal("identifier leaked into output")
	}
	if len(res.Source) < 200 {
		t.Fatalf("output suspiciously small: %d bytes", len(res.Source))
	}
}

func TestProtectRejectsBroken(t *testing.T) {
	if _, err := Protect("local x = ", DefaultOptions()); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestPackedPayloadLeavesNoReadableStrings(t *testing.T) {
	src := `local secret = "SUPER_SECRET_TOKEN_12345" print(secret)`
	res, err := Protect(src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(res.Source, "⟦") {
		t.Fatal("expected glyph rails in the sigil output")
	}
	for _, line := range strings.Split(res.Source, "\n") {
		if strings.Count(line, `"`) != 2 {
			continue
		}
		start := strings.Index(line, `"`)
		end := strings.LastIndex(line, `"`)
		if end-start-1 >= 40 {
			t.Fatalf("a long string literal survived into the loader: %q", line)
		}
	}
	if !strings.Contains(res.Source, "XORCIST") {
		t.Fatal("expected the seal banner")
	}
	if !strings.Contains(res.Source, "⟦") {
		t.Fatal("expected glyph rails in the sigil output")
	}
}

func TestPackedOutputRunsAtEveryDepth(t *testing.T) {
	src := `local total = 0
for i = 1, 5 do total = total + i end
print(total)`
	want, err := runLua(src)
	if err != nil {
		t.Fatal(err)
	}

	for _, layers := range []int{1, 2, 5, 8, 12} {
		opts := DefaultOptions()
		opts.Seed = 9001
		opts.Layers = layers
		res, err := Protect(src, opts)
		if err != nil {
			t.Fatalf("layers %d: %v", layers, err)
		}
		got, err := runLua(res.Source)
		if err != nil {
			t.Fatalf("layers %d: run failed: %v\n%s", layers, err, res.Source)
		}
		if got != want {
			t.Fatalf("layers %d: got %q want %q", layers, got, want)
		}
	}
}
func TestProtectDeterministicWithSeed(t *testing.T) {
	src := `local a = 1 print(a)`
	opts := DefaultOptions()
	opts.Seed = 777
	first, err := Protect(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Protect(src, opts)
	if err != nil {
		t.Fatal(err)
	}
	if first.Source != second.Source {
		t.Fatal("same seed produced different output")
	}
}
