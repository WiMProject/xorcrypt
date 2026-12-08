package engine

import (
	"fmt"
	"math/rand"
	"strings"
)

// base85Chars is 85 printable characters, all safe inside a Lua quoted string.
const base85Chars = "!#$%&()*+,-./0123456789:;<=>?ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz{|}~"

func newAlphabet(rnd *rand.Rand) string {
	b := []byte(base85Chars)
	rnd.Shuffle(len(b), func(i, j int) { b[i], b[j] = b[j], b[i] })
	return string(b)
}

func base85Encode(data []byte, alphabet string) string {
	var b strings.Builder
	for i := 0; i < len(data); i += 4 {
		var v uint64
		for j := 0; j < 4; j++ {
			v <<= 8
			if i+j < len(data) {
				v |= uint64(data[i+j])
			}
		}
		var digits [5]byte
		for j := 4; j >= 0; j-- {
			digits[j] = alphabet[v%85]
			v /= 85
		}
		b.Write(digits[:])
	}
	return b.String()
}

type stream struct {
	state uint64
}

func newStream(seed int64) *stream {
	s := seed % 2147483646
	if s <= 0 {
		s = 1
	}
	return &stream{state: uint64(s)}
}

func (s *stream) next() byte {
	s.state = s.state * 48271 % 2147483647
	return byte(s.state % 256)
}

func streamCrypt(data []byte, seed int64) []byte {
	st := newStream(seed)
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b + st.next()
	}
	return out
}

func streamDecrypt(data []byte, seed int64) []byte {
	st := newStream(seed)
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b - st.next()
	}
	return out
}

func checksum(data []byte) int {
	h := 0
	for i, b := range data {
		h = (h + int(b)*(i+1)) % 65521
	}
	return h
}

// luaBase85 emits the decode helper as Lua source.
func luaBase85(alphaVar, revVar, fnVar string) string {
	return fmt.Sprintf(`local %[2]s={}for i=1,#%[1]s do %[2]s[string.sub(%[1]s,i,i)]=i-1 end
local function %[3]s(s)
local o={}local n=0
for i=1,#s,5 do
local v=0
for j=i,i+4 do v=v*85+%[2]s[string.sub(s,j,j)] end
o[n+1]=string.char(math.floor(v/16777216)%%256)
o[n+2]=string.char(math.floor(v/65536)%%256)
o[n+3]=string.char(math.floor(v/256)%%256)
o[n+4]=string.char(v%%256)
n=n+4
end
return table.concat(o)
end
`, alphaVar, revVar, fnVar)
}

// luaStream emits the stream decryptor as Lua source.
func luaStream(fnVar string) string {
	return fmt.Sprintf(`local function %s(s,k)
local t={}local x=k
for i=1,#s do
x=(x*48271)%%2147483647
t[i]=string.char((string.byte(s,i)-x%%256)%%256)
end
return table.concat(t)
end
`, fnVar)
}

// chunkString splits a blob into pieces of roughly equal size.
func chunkString(s string, parts int) []string {
	if parts < 1 {
		parts = 1
	}
	if parts > len(s) {
		parts = len(s)
	}
	size := (len(s) + parts - 1) / parts
	var out []string
	for i := 0; i < len(s); i += size {
		end := i + size
		if end > len(s) {
			end = len(s)
		}
		out = append(out, s[i:end])
	}
	return out
}
