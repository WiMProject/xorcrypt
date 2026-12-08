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

// chunkSeed derives the stream seed for one chunk at one layer. The loader
// recomputes the same value inline, so no key table ever appears in the file.
func chunkSeed(master int64, chunk, layer int) int64 {
	s := (master + int64(chunk)*7919 + int64(layer)*104729) % streamMod
	if s <= 0 {
		s += streamMod
	}
	return s
}

// Pack encrypts a finished Lua source string into a chunked, self-decoding
// loader. The bytes never appear as text: every chunk is a table of 32-bit
// words that only decode inside the loader.
func Pack(src string, rnd *rand.Rand, opts PackOptions) (string, error) {
	if src == "" {
		return "", fmt.Errorf("engine: nothing to pack")
	}
	if opts.Seed == 0 {
		opts.Seed = rnd.Int63n(streamMod-2) + 1
	}
	opts.Seed = normalizeSeed(opts.Seed)

	layers := cryptLayers(opts.Layers)

	// Pad to a multiple of four so every word carries exactly four bytes.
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

	packed := make([][]int64, chunks)
	perm := make([]int, chunks)

	for j, srcIdx := range order {
		buf := raw[srcIdx]
		for l := 1; l <= layers; l++ {
			buf = streamCrypt(buf, chunkSeed(opts.Seed, j+1, l))
		}
		words := make([]int64, 0, len(buf)/4)
		for i := 0; i+3 < len(buf); i += 4 {
			v := int64(buf[i])<<24 | int64(buf[i+1])<<16 | int64(buf[i+2])<<8 | int64(buf[i+3])
			words = append(words, v)
		}
		packed[j] = words
		perm[j] = srcIdx + 1
	}

	sum := checksum(data)

	dataName := sym(rnd, 4)
	unpackName := sym(rnd, 4)
	cryptName := sym(rnd, 4)
	orderName := sym(rnd, 4)
	outName := sym(rnd, 4)
	srcName := sym(rnd, 4)
	sumName := sym(rnd, 4)
	loadName := sym(rnd, 4)
	layersName := sym(rnd, 2)
	layerVar := sym(rnd, 2)
	loopVar := sym(rnd, 2)
	chunkVar := sym(rnd, 2)
	keyVar := sym(rnd, 2)
	stepVar := sym(rnd, 2)

	var b strings.Builder

	if opts.Sigil {
		b.WriteString(sigil(rnd, opts.Seed))
	}

	if opts.Watermark != "" {
		b.WriteString("-- ⟡ " + oneLine(opts.Watermark) + " ⟡\n")
	}

	if opts.AntiDebug {
		b.WriteString("if type(debug)==\"table\" and debug.getinfo and type(loadstring)==\"function\" then\n" +
			"local ok,i=pcall(debug.getinfo,loadstring,\"S\")\n" +
			"if ok and type(i)==\"table\" and i.what==\"Lua\" then return end\n" +
			"end\n")
	}

	if opts.Sigil {
		b.WriteString(section(rnd, 22))
	}

	b.WriteString("local function " + unpackName + "(t)\n")
	b.WriteString("local o={}local n=0\n")
	b.WriteString("for i=1,#t do\n")
	b.WriteString("local v=t[i]\n")
	b.WriteString("o[n+1]=string.char(math.floor(v/16777216)%256)\n")
	b.WriteString("o[n+2]=string.char(math.floor(v/65536)%256)\n")
	b.WriteString("o[n+3]=string.char(math.floor(v/256)%256)\n")
	b.WriteString("o[n+4]=string.char(v%256)\n")
	b.WriteString("n=n+4\n")
	b.WriteString("end\n")
	b.WriteString("return table.concat(o)\n")
	b.WriteString("end\n")

	if opts.Sigil {
		b.WriteString(section(rnd, 26))
	}

	b.WriteString("local function " + cryptName + "(s,k)\n")
	b.WriteString("local t={}local x=k\n")
	b.WriteString("for i=1,#s do\n")
	b.WriteString("x=(x*48271)%2147483647\n")
	b.WriteString("t[i]=string.char((string.byte(s,i)-x%256)%256)\n")
	b.WriteString("end\n")
	b.WriteString("return table.concat(t)\n")
	b.WriteString("end\n")

	if opts.Sigil {
		b.WriteString(section(rnd, 18))
		b.WriteString("local " + sym(rnd, 4) + "={" +
			strconv.FormatInt(rnd.Int63n(4294967295), 10) + "," +
			strconv.FormatInt(rnd.Int63n(4294967295), 10) + "," +
			strconv.FormatInt(rnd.Int63n(4294967295), 10) + "} --⟦ " + glyphRow(rnd, 2) + " ⟧\n")
		b.WriteString(section(rnd, 30))
	}

	b.WriteString("local " + dataName + "={\n")
	for j, words := range packed {
		b.WriteString("{")
		for i, v := range words {
			if i > 0 {
				b.WriteString(",")
				if opts.Sigil && i%9 == 0 {
					b.WriteString(" --⟦" + glyphRail(rnd, 4) + "⟧\n")
				}
			}
			b.WriteString(strconv.FormatInt(v, 10))
		}
		b.WriteString("}")
		if j < len(packed)-1 {
			b.WriteString(",")
		}
		if opts.Sigil {
			b.WriteString(" --⟦ " + glyphRow(rnd, 2) + " ⟧")
		}
		b.WriteString("\n")
	}
	b.WriteString("}\n")

	if opts.Sigil {
		b.WriteString(section(rnd, 24))
	}

	b.WriteString("local " + orderName + "={")
	for j, p := range perm {
		if j > 0 {
			b.WriteString(",")
			if opts.Sigil && j%12 == 0 {
				b.WriteString(" --⟦" + glyphRow(rnd, 2) + "⟧\n")
			}
		}
		b.WriteString(strconv.Itoa(p))
	}
	b.WriteString("}\n")

	b.WriteString("local " + layersName + "=" + strconv.Itoa(layers) + "\n")

	if opts.Sigil {
		b.WriteString(section(rnd, 28))
	}

	b.WriteString("local " + outName + "={}\n")
	b.WriteString("for " + loopVar + "=1,#" + dataName + " do\n")
	b.WriteString("local " + chunkVar + "=" + unpackName + "(" + dataName + "[" + loopVar + "])\n")
	b.WriteString("for " + layerVar + "=" + layersName + ",1,-1 do\n")
	b.WriteString("local " + keyVar + "=(" + strconv.FormatInt(opts.Seed, 10) + "+" + loopVar + "*7919+" +
		layerVar + "*104729)%2147483646\n")
	b.WriteString("if " + keyVar + "==0 then " + keyVar + "=1 end\n")
	b.WriteString(chunkVar + "=" + cryptName + "(" + chunkVar + "," + keyVar + ")\n")
	b.WriteString("end\n")
	b.WriteString(outName + "[" + orderName + "[" + loopVar + "]]=" + chunkVar + "\n")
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

	if opts.Sigil {
		b.WriteString(section(rnd, 20))
	}

	b.WriteString("local " + loadName + "=loadstring or load\n")
	b.WriteString("if type(" + loadName + ")~=\"function\" then return end\n")
	b.WriteString(loadName + "(" + srcName + ")()\n")

	if opts.Sigil {
		b.WriteString(endSigil(rnd))
	}

	return b.String(), nil
}

// oneLine flattens a user-supplied string so it cannot break a comment.
func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}

var bracketPairs = [][2]string{
	{"⟦", "⟧"},
	{"⟪", "⟫"},
	{"⟬", "⟭"},
	{"⟮", "⟯"},
	{"⌈", "⌉"},
	{"⌊", "⌋"},
	{"⎰", "⎱"},
}

// section renders one decorative rule that separates loader stages.
func section(rnd *rand.Rand, n int) string {
	pair := bracketPairs[rnd.Intn(len(bracketPairs))]
	return "--" + pair[0] + glyphRail(rnd, n) + pair[1] + "\n"
}

// glyphSets are printable, newline-free UTF-8 runs used for the decorative
// seal. They carry no meaning and never appear inside executable code.
var glyphSets = []string{
	"ᚠᚢᚦᚨᚱᚲᚷᚹᚺᚾᛁᛃᛈᛉᛊᛏᛒᛖᛗᛚᛜᛞᛟ",
	"⌀⌁⌃⌄⌅⌆⌇⌌⌍⌎⌏⌐⌑⌒⌓⌔⌕⌖⌗",
	"⟁⟐⟑⟒⟓⟔⟕⟖⟗⟘⟙⟚⟛",
	"⧉⧊⧋⧌⧍⧎⧏⧐⧑⧒⧓⧔⧕",
	"☰☱☲☳☴☵☶☷",
	"✦✧✩✪✫✬✭✮✯✰✶✷✸✹✺✻✼✽",
	"◈◉◊○◌◍◎●◐◑◒◓◔◕",
	"⟅⟆⟇⟈⟉⟊⟋⟌⟍⟎⟏",
	"ᛝᛞᛟᛠᛡᛢᛣᛤ",
	"⌘⌙⌚⌛⌜⌝⌞⌟",
	"⚚⚛⚜⚝",
	"⛢⛣⛤⛥⛦⛧",
	"⏣⏢⏥⏦⏧⏨",
	"ꙮꙭꙬ",
	"𐍈𐍉",
	"⚶⚷⚸⚹",
	"⯐⯑⯒⯓",
	"⌬⍟⍠⍡⍢",
	"ᔑᔒᔓᔔᔕᔖ",
	"☥☦☧☨☩☪",
	"⍣⍤⍥⍦",
	"⟰⟱⟲⟳⟴",
	"ↀↁↂↃↄ",
	"⏚⏛⏜⏝",
	"⟁⟂⟃⟄⟅⟆⟇⟈⟉⟊⟋⟌⟍⟎⟏⟐⟑⟒⟓⟔⟕⟖⟗⟘⟙⟚⟛",
}

// glyphRow renders n short runs separated by spaces, for comment tails.
func glyphRow(rnd *rand.Rand, n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		set := []rune(glyphSets[rnd.Intn(len(glyphSets))])
		start := rnd.Intn(len(set))
		take := 3 + rnd.Intn(5)
		if take > len(set) {
			take = len(set)
		}
		for j := 0; j < take; j++ {
			b.WriteRune(set[(start+j)%len(set)])
		}
		b.WriteByte(' ')
	}
	return strings.TrimSpace(b.String())
}

// glyphRail renders a dense, space-free run of exotic glyphs.
func glyphRail(rnd *rand.Rand, n int) string {
	var b strings.Builder
	for written := 0; written < n; {
		set := []rune(glyphSets[rnd.Intn(len(glyphSets))])
		start := rnd.Intn(len(set))
		take := 3 + rnd.Intn(5)
		if take > len(set) {
			take = len(set)
		}
		for j := 0; j < take && written < n; j++ {
			b.WriteRune(set[(start+j)%len(set)])
			written++
		}
	}
	return b.String()
}

// sigil renders the seal that frames the loader. Purely decorative: it is a
// comment block, so it cannot change how the chunk behaves.
func sigil(rnd *rand.Rand, seed int64) string {
	var b strings.Builder
	seal := strconv.FormatInt(seed%0xFFFFFF, 16)
	b.WriteString("--[[ ⟁ " + glyphRail(rnd, 12) + " ⟡ XORCIST ⟡ seal " + seal + " ⟡ " +
		glyphRail(rnd, 12) + " ⟁ ]]\n")
	b.WriteString(section(rnd, 34))
	b.WriteString(section(rnd, 52))
	b.WriteString("--⟦ ⟡ " + glyphRaj(rnd) + " ⟡ ⟧\n")
	b.WriteString(section(rnd, 34))
	return b.String()
}

func endSigil(rnd *rand.Rand) string {
	var b strings.Builder
	b.WriteString(section(rnd, 44))
	b.WriteString("--⟦ ⟡ " + glyphRaj(rnd) + " ⟡ ⟧\n")
	b.WriteString(section(rnd, 30))
	b.WriteString("--[[ ⟁ " + glyphRail(rnd, 10) + " ⟡ seal " + strconv.FormatInt(rnd.Int63n(0xFFFFFF), 16) + " ⟡ " +
		glyphRail(rnd, 10) + " ⟁ ]]\n")
	return b.String()
}

// glyphRaj renders a dense rail of forty-odd glyphs for banner centers.
func glyphRaj(rnd *rand.Rand) string {
	return glyphRail(rnd, 40)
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
