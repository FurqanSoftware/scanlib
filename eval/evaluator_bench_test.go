package eval

import (
	"bytes"
	"math/rand"
	"strconv"
	"testing"

	"git.furqansoftware.net/toph/scanlib/ast"
)

const benchN = 200000

// benchWords returns benchN space-separated lowercase words of 3 to 10
// letters, preceded by a line holding benchN.
func benchWords() []byte {
	r := rand.New(rand.NewSource(1))
	var buf bytes.Buffer
	buf.WriteString(strconv.Itoa(benchN))
	buf.WriteByte('\n')
	for i := 0; i < benchN; i++ {
		if i > 0 {
			buf.WriteByte(' ')
		}
		l := 3 + r.Intn(8)
		for j := 0; j < l; j++ {
			buf.WriteByte(byte('a' + r.Intn(26)))
		}
	}
	buf.WriteByte('\n')
	return buf.Bytes()
}

// benchInts returns benchN space-separated integers in [0, 1000000), preceded
// by a line holding benchN.
func benchInts() []byte {
	r := rand.New(rand.NewSource(1))
	var buf bytes.Buffer
	buf.WriteString(strconv.Itoa(benchN))
	buf.WriteByte('\n')
	for i := 0; i < benchN; i++ {
		if i > 0 {
			buf.WriteByte(' ')
		}
		buf.WriteString(strconv.Itoa(r.Intn(1000000)))
	}
	buf.WriteByte('\n')
	return buf.Bytes()
}

func benchEvaluate(b *testing.B, spec string, input []byte) {
	source, err := ast.ParseString("bench", spec)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(input)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Evaluate(source, bytes.NewReader(input))
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEvaluateScanOnly(b *testing.B) {
	benchEvaluate(b, `var N int
scan N
eol
var S [N]string
for i := 0 ... N
	scan S[i]
end
eol
eof
`, benchWords())
}

func BenchmarkEvaluateInts(b *testing.B) {
	benchEvaluate(b, `var N int
scan N
check N >= 1, N <= 1000000
eol
var A [N]int
for i := 0 ... N
	scan A[i]
	check A[i] >= 0, A[i] < 1000000
	if i > 0
		check A[i] + A[i-1] >= 0
	end
end
eol
eof
`, benchInts())
}

func BenchmarkEvaluateStrings(b *testing.B) {
	benchEvaluate(b, `var N int
scan N
check N >= 1, N <= 1000000
eol
var S [N]string
for i := 0 ... N
	scan S[i]
	check len(S[i]) >= 1, len(S[i]) <= 10, strings.alpha(S[i])
end
eol
eof
`, benchWords())
}

func BenchmarkEvaluateRegexp(b *testing.B) {
	benchEvaluate(b, `var N int
scan N
check N >= 1, N <= 1000000
eol
var S [N]string
for i := 0 ... N
	scan S[i]
	check regexp.fullmatch(S[i], "[a-z]+")
end
eol
eof
`, benchWords())
}
