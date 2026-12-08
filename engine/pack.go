package engine

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// License is an optional runtime gate baked into the loader.
type License struct {
	// Bind is a Lua expression evaluated to a string that identifies the host
	// (for example `tostring(game.PlaceId)`). Empty disables the binding check.
	Bind string
	// Expect is the 31-bit checksum the bound value must produce.
	Expect int
	// Expires is a Unix timestamp. Zero disables the expiry check.
	Expires int64
}

// PackOptions controls how the encrypted payload is wrapped.
type PackOptions struct {
	Seed       int64
	Chunks     int
	Layers     int
	Watermark  string
	License    *License
	AntiDebug  bool
	AntiTamper bool
	Sigil      bool
	Alphabet   string
}

const streamMod = 2147483646

// MaxCryptLayers is the ceiling on stacked stream passes.
const MaxCryptLayers = 8

func normalizeSeed(seed int64) int64 {
	s := seed % streamMod
	if s < 0 {
		s = -s
	}
	if s == 0 {
		s = 1
	}
	return s
}

// cryptLayers maps a user-facing layer count onto the number of stream passes
// that actually run inside the loader.
func cryptLayers(layers int) int {
	n := (layers + 1) / 2
	if n < 1 {
		n = 1
	}
	if n > MaxCryptLayers {
		n = MaxCryptLayers
	}
	return n
}

// Pack encrypts a finished Lua source string into a chunked, self-decoding
// loader. The payload never appears as a contiguous literal.
func Pack(src string, rnd *rand.Rand, opts PackOptions) (string, error) {
	if src == "" {
		return "", fmt.Errorf("engine: nothing to pack")
	}
	if opts.Seed == 0 {
		opts.Seed = rnd.Int63n(streamMod-2) + 1
	}
	opts.Seed = normalizeSeed(opts.Seed)
	if opts.Alphabet == "" {
		opts.Alphabet = newAlphabet(rnd)
	}

	layers := cryptLayers(opts.Layers)

	// Pad to a multiple of four so every chunk divides evenly into base85
	// groups and no zero bytes leak into the decoded source.
	data := []byte(src)
	for len(data)%4 != 0 {
		data = append(data, '\n')
	}

	chunks := opts.Chunks
	if chunks <= 0 {
		chunks = 4 + len(data)/1400 + layers
		if chunks > 32 {
			chunks = 32
		}
	}
	if chunks > len(data)/4 {
		chunks = len(data) / 4
	}
	if chunks < 1 {
		chunks = 1
	}

	size := (len(data) + chunks - 1) / chunks
	size = (size + 3) / 4 * 4

	raw := make([][]byte, 0, chunks)
	for lo := 0; lo < len(data); lo += size {
		hi := lo + size
		if hi > len(data) {
			hi = len(data)
		}
		raw = append(raw, data[lo:hi])
	}
	chunks = len(raw)

	order := rnd.Perm(chunks)

	encoded := make([]string, chunks)
	keys := make([][]int64, layers)
	for l := range keys {
		keys[l] = make([]int64, chunks)
	}
	perm := make([]int, chunks)

	for j, srcIdx := range order {
		buf := raw[srcIdx]
		for l := 0; l < layers; l++ {
			seed := normalizeSeed(opts.Seed +
				int64(j+1)*7919 +
				int64(l+1)*104729 +
				int64(rnd.Intn(65536)%32768))
			keys[l][j] = seed
			buf = streamCrypt(buf, seed)
		}
		encoded[j] = base85Encode(buf, opts.Alphabet)
		perm[j] = srcIdx + 1
	}

	sum := checksum(data)

	alphaName := sym(rnd, 4)
	revName := sym(rnd, 4)
	decName := sym(rnd, 4)
	cryName := sym(rnd, 4)
	tblName := sym(rnd, 4)
	keyName := sym(rnd, 4)
	idxName := sym(rnd, 4)
	outName := sym(rnd, 4)
	srcName := sym(rnd, 4)
	sumName := sym(rnd, 4)
	loadName := sym(rnd, 4)
	layerVar := sym(rnd, 2)
	loopVar := sym(rnd, 2)
	chunkVar := sym(rnd, 2)
	stepVar := sym(rnd, 2)

	var b strings.Builder

	if opts.Sigil {
		b.WriteString(sigil(rnd, opts.Seed))
	}

	if opts.Watermark != "" {
		b.WriteString("--[[ ⟡ ")
		b.WriteString(opts.Watermark)
		b.WriteString(" ⟡ ]]\n")
	}

	if opts.AntiDebug {
		b.WriteString("if type(debug)==\"table\" and debug.getinfo and type(loadstring)==\"function\" then\n" +
			"local ok,i=pcall(debug.getinfo,loadstring,\"S\")\n" +
			"if ok and type(i)==\"table\" and i.what==\"Lua\" then return end\n" +
			"end\n")
	}

	b.WriteString("local " + alphaName + "=" + quoteLua(opts.Alphabet) + "\n")
	b.WriteString("local " + revName + "={}\n")
	b.WriteString("for i=1,#" + alphaName + " do " + revName + "[string.sub(" + alphaName + ",i,i)]=i-1 end\n")

	b.WriteString("local function " + decName + "(s)\n")
	b.WriteString("local t={}local n=0\n")
	b.WriteString("for i=1,#s,5 do\n")
	b.WriteString("local v=0\n")
	b.WriteString("for j=i,i+4 do local c=" + revName + "[string.sub(s,j,j)] if not c then return \"\" end v=v*85+c end\n")
	b.WriteString("t[n+1]=string.char(math.floor(v/16777216)%256)\n")
	b.WriteString("t[n+2]=string.char(math.floor(v/65536)%256)\n")
	b.WriteString("t[n+3]=string.char(math.floor(v/256)%256)\n")
	b.WriteString("t[n+4]=string.char(v%256)\n")
	b.WriteString("n=n+4\n")
	b.WriteString("end\n")
	b.WriteString("return table.concat(t)\n")
	b.WriteString("end\n")

	b.WriteString("local function " + cryName + "(s,k)\n")
	b.WriteString("local t={}local x=k\n")
	b.WriteString("for i=1,#s do\n")
	b.WriteString("x=(x*48271)%2147483647\n")
	b.WriteString("t[i]=string.char((string.byte(s,i)-x%256)%256)\n")
	b.WriteString("end\n")
	b.WriteString("return table.concat(t)\n")
	b.WriteString("end\n")

	b.WriteString("local " + tblName + "={\n")
	for j, value := range encoded {
		b.WriteString(quoteLua(value))
		b.WriteString(",")
		if opts.Sigil && j%4 == 3 {
			b.WriteString(" --⟦ " + glyphRow(rnd, 3) + " ⟧")
		}
		b.WriteString("\n")
	}
	b.WriteString("}\n")

	b.WriteString("local " + keyName + "={")
	for l, row := range keys {
		if l > 0 {
			b.WriteString(",")
		}
		b.WriteString("{")
		for j, s := range row {
			if j > 0 {
				b.WriteString(",")
			}
			b.WriteString(strconv.FormatInt(s, 10))
		}
		b.WriteString("}")
	}
	b.WriteString("}\n")

	b.WriteString("local " + idxName + "={")
	for j, p := range perm {
		if j > 0 {
			b.WriteString(",")
		}
		b.WriteString(strconv.Itoa(p))
	}
	b.WriteString("}\n")

	b.WriteString("local " + outName + "={}\n")
	b.WriteString("for " + loopVar + "=1,#" + tblName + " do\n")
	b.WriteString("local " + chunkVar + "=" + decName + "(" + tblName + "[" + loopVar + "])\n")
	b.WriteString("for " + layerVar + "=#" + keyName + ",1,-1 do " +
		chunkVar + "=" + cryName + "(" + chunkVar + "," + keyName + "[" + layerVar + "][" + loopVar + "]) end\n")
	b.WriteString(outName + "[" + idxName + "[" + loopVar + "]]=" + chunkVar + "\n")
	b.WriteString("end\n")
	b.WriteString("local " + srcName + "=table.concat(" + outName + ")\n")

	if opts.AntiTamper {
		b.WriteString("local " + sumName + "=0\n")
		b.WriteString("for " + stepVar + "=1,#" + srcName + " do " + sumName + "=(" + sumName +
			"+string.byte(" + srcName + "," + stepVar + ")*" + stepVar + ")%65521 end\n")
		b.WriteString("if " + sumName + "~=" + strconv.Itoa(sum) + " then return end\n")
	}

	if opts.License != nil {
		b.WriteString(licenseGuard(*opts.License))
	}

	b.WriteString("local " + loadName + "=loadstring or load\n")
	b.WriteString("if type(" + loadName + ")~=\"function\" then return end\n")
	b.WriteString(loadName + "(" + srcName + ")()\n")

	if opts.Sigil {
		b.WriteString("--" + glyphRow(rnd, 14) + "\n")
	}

	return b.String(), nil
}

// glyphSets are printable, newline-free UTF-8 runs used for the decorative
// seal. They carry no meaning and never appear inside executable code.
var glyphSets = []string{
	"ᚠᚢᚦᚨᚱᚲᚷᚹᚺᚾᛁᛃᛈᛉᛊᛏᛒᛖᛗᛚᛜᛞᛟ",
	"⌀⌁⌃⌄⌅⌆⌇⌌⌍⌎⌏⌐⌑⌒⌓⌔⌕⌖⌗",
	"⟁⟐⟑⟒⟓⟔⟕⟖⟗⟘⟙⟚⟛",
	"⧉⧊⧋⧌⧍⧎⧏⧐⧑⧒⧓⧔⧕",
	"☰☱☲☳☴☵☶☷",
	"✦✧✩✪✫✬✭✮✯✰",
	"◈◉◊○◌◍◎●◐◑◒◓",
	"⟅⟆⟇⟈⟉⟊⟋⟌⟍⟎⟏",
	"ᛝᛞᛟᛠᛡᛢᛣᛤ",
	"⌘⌙⌚⌛⌜⌝⌞⌟",
}

func glyphRow(rnd *rand.Rand, n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		set := glyphSets[rnd.Intn(len(glyphSets))]
		runes := []rune(set)
		start := rnd.Intn(len(runes))
		take := 3 + rnd.Intn(5)
		for j := 0; j < take; j++ {
			b.WriteRune(runes[(start+j)%len(runes)])
		}
		b.WriteByte(' ')
	}
	return strings.TrimSpace(b.String())
}

// sigil renders the seal that frames the loader. Purely decorative: it is a
// comment block, so it cannot change how the chunk behaves.
func sigil(rnd *rand.Rand, seed int64) string {
	var b strings.Builder
	b.WriteString("--[[ ⟁ ")
	b.WriteString(glyphRow(rnd, 2))
	b.WriteString(" · XORCIST · seal " + strconv.FormatInt(seed%0xFFFFFF, 16) + " · ")
	b.WriteString(glyphRow(rnd, 2))
	b.WriteString(" ⟁ ]]\n")
	for i := 0; i < 3; i++ {
		b.WriteString("--⟦ " + glyphRow(rnd, 4) + " ⟧\n")
	}
	return b.String()
}

func licenseGuard(lic License) string {
	var b strings.Builder
	b.WriteString("do\n")
	if lic.Bind != "" {
		b.WriteString("local v=tostring(" + lic.Bind + ")\n")
		b.WriteString("local h=0\n")
		b.WriteString("for i=1,#v do h=(h+string.byte(v,i)*(i%97+1))%2147483647 end\n")
		b.WriteString("if h~=" + strconv.Itoa(lic.Expect) + " then return end\n")
	}
	if lic.Expires > 0 {
		b.WriteString("local t=os and os.time and os.time() or 0\n")
		b.WriteString("if t>" + strconv.FormatInt(lic.Expires, 10) + " then return end\n")
	}
	b.WriteString("end\n")
	return b.String()
}

// BindChecksum mirrors the loader's host-binding hash so callers can compute
// the value to store in License.Expect.
func BindChecksum(v string) int {
	h := 0
	for i := 0; i < len(v); i++ {
		h = (h + int(v[i])*(i%97+1)) % 2147483647
	}
	return h
}

const symAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// sym returns a short identifier that is unlikely to collide with user code.
func sym(rnd *rand.Rand, n int) string {
	var b strings.Builder
	b.WriteByte('_')
	for i := 0; i < n; i++ {
		b.WriteByte(symAlphabet[rnd.Intn(len(symAlphabet))])
	}
	return b.String()
}
