package algo

import "github.com/junegunn/fzf/src/util"

const (
	arabicLo   = 0x0600
	arabicHi   = 0x08FF
	arabicMark = 1
)

var arabicLetters, arabicTargets = func() (table [arabicHi - arabicLo + 1]uint16, targets [arabicHi - arabicLo + 1]bool) {
	for from, to := range arabicPlain {
		if from < arabicLo || from > arabicHi {
			continue
		}
		if to == "" {
			table[from-arabicLo] = arabicMark
			continue
		}
		letter := []rune(to)[0]
		table[from-arabicLo] = uint16(letter)
		if letter >= arabicLo {
			targets[letter-arabicLo] = true
		}
	}
	return
}()

func arabicLetter(r rune) rune {
	if i := uint32(r - arabicLo); i <= arabicHi-arabicLo {
		if to := arabicLetters[i]; to > arabicMark {
			return rune(to)
		}
	}
	return r
}

func isArabicTarget(r rune) bool {
	i := uint32(r - arabicLo)
	return i <= arabicHi-arabicLo && arabicTargets[i]
}

func isArabicMark(r rune) bool {
	if i := uint32(r - arabicLo); i <= arabicHi-arabicLo {
		return arabicLetters[i] == arabicMark
	}
	return r >= 0x200B && (r <= 0x200F || r >= 0x202A && r <= 0x202E || r >= 0x2060 && r <= 0x2069 || r == 0xFEFF)
}

func OpenArabicShapes(text *util.Chars) (*util.Chars, []int32) {
	runes := text.Runes()
	opened := make([]rune, 0, len(runes)+8)
	from := make([]int32, 0, len(runes)+8)
	for i, r := range runes {
		if util.IsArabicShape(r) {
			if to, found := arabicShapes[r]; found {
				for _, letter := range to {
					opened = append(opened, letter)
					from = append(from, int32(i))
				}
				continue
			}
		}
		opened = append(opened, r)
		from = append(from, int32(i))
	}
	chars := util.RunesToChars(opened)
	return &chars, from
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
		if util.IsArabicShape(r) {
			if to, found := arabicShapes[r]; found {
				folded = append(folded, []rune(to)...)
				changed = true
				continue
			}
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
