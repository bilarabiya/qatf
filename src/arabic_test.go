package fzf

import (
	"bufio"
	"encoding/json"
	"math/rand"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/junegunn/fzf/src/algo"
	"github.com/junegunn/fzf/src/util"
)

func arabicMatch(t *testing.T, query string, text string, fuzzy bool, pos bool) ([]Offset, *[]int) {
	pattern := BuildPattern(NewChunkCache(), make(map[string]*Pattern), fuzzy, algo.FuzzyMatchV2, true, CaseSmart, true, true, false, true, nil, Delimiter{}, revision{}, []rune(query), nil, 0)
	item := &Item{text: util.ToChars([]byte(text))}
	slab := util.MakeSlab(10*1024, 2048)
	_, offsets, at := pattern.MatchItem(item, pos, slab)
	chunk := &Chunk{count: 1}
	chunk.items[0].text = util.ToChars([]byte(text))
	if found := pattern.Match(chunk, slab); !pattern.IsEmpty() && len(found) != min(len(offsets), 1) {
		t.Fatalf("%q in %q: %d in a list, %v alone", query, text, len(found), offsets)
	}
	return offsets, at
}

func TestArabicReference(t *testing.T) {
	file, err := os.Open("algo/testdata/arabic.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	ran := 0
	for lines := bufio.NewScanner(file); lines.Scan(); {
		var c struct {
			Id, Query, Text string
			Modes           []string
			Matches         [][2]int
		}
		if err := json.Unmarshal(lines.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(c.Modes, "forgiving") || strings.TrimSpace(c.Query) == "" || strings.Contains(c.Text, "\n") {
			continue
		}
		ran++
		offsets, _ := arabicMatch(t, c.Query, c.Text, false, false)
		if (len(offsets) > 0) != (len(c.Matches) > 0) {
			t.Errorf("%s: %q in %q gave %v, wanted %v", c.Id, c.Query, c.Text, offsets, c.Matches)
		}
	}
	if ran < 50 {
		t.Errorf("only %d cases ran", ran)
	}
}

func TestArabicShapes(t *testing.T) {
	for _, c := range []struct {
		query, text string
		start, end  int32
	}{
		{"لا", "abc ﻻ def", 4, 5},
		{"سلام", "x ﺳﻼﻡ y", 2, 5},
		{"^سلام$", "ﺳﻼﻡ", 0, 3},
		{"سلام$", "x ﺳﻼﻡ", 2, 5},
		{"ﺳﻼﻡ", "x سلام", 2, 6},
		{"الله", "x ﷲ", 2, 3},
		{"محمد", "a مح\u200fمد", 2, 7},
		{"def", "abc ﻻ def", 6, 9},
		{"محمود", "ﺳﻼﻡ", -1, -1},
	} {
		for _, fuzzy := range []bool{true, false} {
			offsets, at := arabicMatch(t, c.query, c.text, fuzzy, true)
			if c.start < 0 {
				if len(offsets) > 0 {
					t.Errorf("%q in %q matched", c.query, c.text)
				}
				continue
			}
			if len(offsets) != 1 || offsets[0] != (Offset{c.start, c.end}) {
				t.Errorf("%q in %q fuzzy=%v gave %v, wanted %d to %d", c.query, c.text, fuzzy, offsets, c.start, c.end)
			}
			for _, i := range *at {
				if i < int(c.start) || i >= int(c.end) {
					t.Errorf("%q in %q marks place %d", c.query, c.text, i)
				}
			}
		}
	}
}

func TestArabicShapesStayInside(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	letters := []rune("اأبةلمﻻﻼﷲﺳﻡﷺ\u200f\uFEFFَ 2٢a/")
	word := func(n int) string {
		runes := make([]rune, n)
		for i := range runes {
			runes[i] = letters[rng.Intn(len(letters))]
		}
		return string(runes)
	}
	matched := 0
	for range 100000 {
		text, query := word(1+rng.Intn(12)), []string{"", "^", "'", "!"}[rng.Intn(4)]+word(1+rng.Intn(3))+[]string{"", "$"}[rng.Intn(2)]
		offsets, at := arabicMatch(t, query, text, rng.Intn(2) == 0, true)
		size := int32(len([]rune(text)))
		for _, o := range offsets {
			matched++
			if o[0] < 0 || o[1] > size || o[0] > o[1] {
				t.Fatalf("%q in %q gave %v", query, text, offsets)
			}
		}
		if at != nil {
			for _, i := range *at {
				if i < 0 || i >= int(size) {
					t.Fatalf("%q in %q marks place %d", query, text, i)
				}
			}
		}
	}
	if matched < 1000 {
		t.Errorf("only %d matches", matched)
	}
}
