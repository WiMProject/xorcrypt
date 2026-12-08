package engine

import "testing"

var samples = []struct {
	name string
	src  string
}{
	{"simple", `local x = 1
local y = x + 2
print(y)`},
	{"functions", `local function add(a, b)
  return a + b
end

local t = {add = add, nums = {1, 2, 3}, ["key"] = "value"}

function t:greet(name)
  return "hello " .. name
end

print(t:greet("world"), t.add(1, 2))`},
	{"loops", `local total = 0
for i = 1, 10 do
  total = total + i
end
for k, v in pairs({a = 1, b = 2}) do
  total = total + v
end
local n = 0
while n < 3 do
  n = n + 1
  if n == 2 then
    break
  end
end
repeat
  n = n - 1
until n <= 0`},
	{"strings", `local a = "line\nbreak\tand \"quotes\""
local b = 'single \' quote'
local c = [[long
string]]
local d = [==[has ]] inside]==]
local e = "\65\66\67\120\121\122"
print(a, b, c, d, e)`},
	{"varargs", `local function pack(...)
  local args = {...}
  return #args, select(1, ...)
end
print(pack(1, 2, 3))`},
	{"luau-types", `--!strict
type Point = { x: number, y: number }
export type Maybe<T> = T?

local function dist(a: Point, b: Point): number
  local dx: number = a.x - b.x
  local dy: number = b.y - b.y
  return math.sqrt(dx * dx + dy * dy)
end

local p: Point = { x = 0, y = 0 }
local q = { x = 3, y = 4 } :: Point
print(dist(p, q))`},
	{"compound", `local a = 1
a += 2
a *= 3
local t = {n = 1}
t.n += 4
print(a, t.n)`},
	{"operators", `local a = 1 + 2 * 3 ^ 2
local b = (1 + 2) * 3
local c = -2 ^ 2
local d = "a" .. "b" .. "c"
local e = 1 < 2 and 3 > 2 or false
local f = 7 // 2 % 3
print(a, b, c, d, e, f)`},
	{"method-call", `local obj = {}
function obj.new()
  return setmetatable({}, {__index = obj})
end
function obj:run(x)
  return self.value + x
end
local o = obj.new()
print(o:run(2))`},
	{"semicolons", `local a = 1; local b = 2; print(a, b)`},
	{"nested-tables", `local cfg = {
  window = { width = 800, height = 600 },
  items = { { id = 1, tags = {"a", "b"} }, { id = 2, tags = {} } },
  [1 + 1] = "two",
}`},
	{"continue-loop", `for i = 1, 10 do
  if i % 2 == 0 then
    continue
  end
  print(i)
end`},
}

func TestParseEmitIdempotent(t *testing.T) {
	for _, tc := range samples {
		t.Run(tc.name, func(t *testing.T) {
			ast, err := Parse(tc.src)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			first := Emit(ast, EmitOptions{})
			ast2, err := Parse(first)
			if err != nil {
				t.Fatalf("reparse:\n%s\n\nerror: %v", first, err)
			}
			second := Emit(ast2, EmitOptions{})
			if first != second {
				t.Fatalf("not idempotent:\n--- first ---\n%s\n--- second ---\n%s", first, second)
			}
		})
	}
}

func TestParseRejectsBroken(t *testing.T) {
	cases := []string{
		"local x = ",
		"if x then",
		"local = 1",
		"function f( end",
	}
	for _, src := range cases {
		if _, err := Parse(src); err == nil {
			t.Fatalf("expected error for %q", src)
		}
	}
}
