package algo

import "github.com/junegunn/fzf/src/util"

const (
	arabicLo = 0x0622
	arabicHi = 0x06D5
)

var arabicLetters = func() (table [arabicHi - arabicLo + 1]uint16) {
	for to, from := range map[rune]string{
		'ا': "آأإٱٲٳٵ",
		'و': "ؤ",
		'ي': "ئىیېے",
		'ه': "ةھۀہە",
		'ك': "کڪ",
	} {
		for _, r := range from {
			table[r-arabicLo] = uint16(to)
		}
	}
	return
}()

func arabicLetter(r rune) rune {
	if i := uint32(r - arabicLo); i <= arabicHi-arabicLo {
		if to := arabicLetters[i]; to > 0 {
			return rune(to)
		}
	}
	return r
}

func isArabicTarget(r rune) bool {
	return r == 'ا' || r == 'و' || r == 'ي' || r == 'ه' || r == 'ك'
}

func isArabicMark(r rune) bool {
	if r < 0x0610 || r > 0x200D {
		return false
	}
	return r <= 0x061A || r == 0x0621 || r == 0x0640 ||
		r >= 0x064B && r <= 0x065F || r == 0x0670 ||
		r >= 0x06D6 && r <= 0x06DC || r >= 0x06DF && r <= 0x06E8 ||
		r >= 0x06EA && r <= 0x06ED || r >= 0x0897 && r <= 0x089F ||
		r >= 0x08CA && r <= 0x08E1 || r >= 0x08E3 && r <= 0x08FF ||
		r == 0x200C || r == 0x200D
}

func FoldArabic(text string) string {
	runes := []rune(text)
	folded := make([]rune, 0, len(runes))
	changed := false
	for _, r := range runes {
		if isArabicMark(r) {
			changed = true
			continue
		}
		to := arabicLetter(r)
		if r >= 0x0660 && r <= 0x0669 || r >= 0x06F0 && r <= 0x06F9 {
			to = normalized[r]
		}
		changed = changed || to != r
		folded = append(folded, to)
	}
	if !changed || len(folded) == 0 {
		return text
	}
	return string(folded)
}

func indexArabicRune(runes []rune, target rune, from int) int {
	for i := from; i < len(runes); i++ {
		if arabicLetter(runes[i]) == target {
			return i
		}
	}
	return -1
}

func lastIndexArabicRune(runes []rune, target rune, from int) int {
	for i := len(runes) - 1; i >= from; i-- {
		if arabicLetter(runes[i]) == target {
			return i
		}
	}
	return -1
}

func skipArabicMarks(text *util.Chars, index int, limit int, step int) int {
	for index != limit && isArabicMark(text.Get(index)) {
		index += step
	}
	return index
}
