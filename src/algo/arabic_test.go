package algo

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/junegunn/fzf/src/util"
)

func TestFoldArabic(t *testing.T) {
	for from, to := range map[string]string{
		"أَحْمَد": "احمد",
		"المكتبة": "المكتبه",
		"٢٠٠٤":    "2004",
		"۲۰۰۴":    "2004",
		"کتابی":   "كتابي",
		"ســلام":  "سلام",
		"ء":       "ء",
		"abc é":   "abc é",
		"":        "",
	} {
		if got := FoldArabic(from); got != to {
			t.Errorf("%q: got %q, wanted %q", from, got, to)
		}
	}
}

func TestArabicMatches(t *testing.T) {
	algos := map[string]Algo{"v1": FuzzyMatchV1, "v2": FuzzyMatchV2, "exact": ExactMatchNaive, "prefix": PrefixMatch, "suffix": SuffixMatch, "equal": EqualMatch}
	for _, c := range []struct {
		text, pattern, algos string
		start, end           int
	}{
		{"أَحْمَد", "احمد", "exact prefix suffix equal v1 v2", 0, 7},
		{"تقرير أَحْمَد.pdf", "احمد", "exact v1 v2", 6, 13},
		{"المكتبة", "المكتبه", "exact prefix suffix equal v1 v2", 0, 7},
		{"سنة ٢٠٠٤", "2004", "exact suffix v1 v2", 4, 8},
		{"سنة 2004", "2004", "exact suffix v1 v2", 4, 8},
		{"هذا كتابٌ", "كتاب", "suffix", 4, 9},
		{"كتابٌ", "كتاب", "prefix", 0, 4},
		{"كتابٌ", "كتاب", "suffix equal", 0, 5},
		{"شيء", "شي", "exact prefix v1 v2", 0, 2},
		{"سلم", "سلام", "exact prefix suffix equal v1 v2", -1, -1},
		{"أَحْمَد.txt", "احمد", "equal suffix", -1, -1},
		{"َ", "ا", "exact prefix suffix equal v1 v2", -1, -1},
	} {
		for _, name := range strings.Fields(c.algos) {
			for _, forward := range []bool{true, false} {
				chars := util.ToChars([]byte(c.text))
				got, _ := algos[name](false, true, forward, &chars, []rune(c.pattern), true, nil)
				if got.Start != c.start || got.End != c.end {
					t.Errorf("%s forward=%v: %q in %q gave %d to %d, wanted %d to %d", name, forward, c.pattern, c.text, got.Start, got.End, c.start, c.end)
				}
			}
		}
	}
}

func TestArabicLiteral(t *testing.T) {
	chars := util.ToChars([]byte("أَحْمَد"))
	for _, algo := range []Algo{FuzzyMatchV1, FuzzyMatchV2, ExactMatchNaive, PrefixMatch, SuffixMatch, EqualMatch} {
		if got, _ := algo(false, false, true, &chars, []rune("احمد"), true, nil); got.Start >= 0 {
			t.Errorf("literal search matched %v", got)
		}
	}
}

func TestArabicPrefilterChangesNothing(t *testing.T) {
	defer func() { disableRunePrefilter = false }()
	rng := rand.New(rand.NewSource(1))
	letters := []rune("اأإآبةهىيئؤوكکءَّـ٢2۴ aé/.")
	word := func(n int) string {
		var sb strings.Builder
		for range n {
			sb.WriteRune(letters[rng.Intn(len(letters))])
		}
		return sb.String()
	}
	matched := 0
	for range 200000 {
		text, pattern := word(1+rng.Intn(14)), []rune(FoldArabic(word(1+rng.Intn(4))))
		pattern = NormalizeRunes(pattern)
		for _, algo := range []Algo{FuzzyMatchV1, FuzzyMatchV2, ExactMatchNaive} {
			forward := rng.Intn(2) == 0
			chars := util.ToChars([]byte(text))
			disableRunePrefilter = false
			fast, _ := algo(false, true, forward, &chars, pattern, false, nil)
			disableRunePrefilter = true
			slow, _ := algo(false, true, forward, &chars, pattern, false, nil)
			if fast != slow {
				t.Fatalf("%q in %q: %v with the filter, %v without", string(pattern), text, fast, slow)
			}
			if fast.Start >= 0 {
				matched++
			}
		}
	}
	if matched < 1000 {
		t.Errorf("only %d matches", matched)
	}
}
