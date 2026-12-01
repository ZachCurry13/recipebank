// photoeval is a hand-run check of how well a vision model reads recipe photos.
// Each photo (name.jpg) sits next to an answer key (name.txt):
//
//	title: Pound Cake
//	count: 5                 <- how many ingredient lines the card has
//	1 | butter               <- an amount and a word from the same line
//
// It sends the photos through the app's own reader prompt and scores the
// answers. Nothing is saved or changed.
//
//	go run ./cmd/photoeval -dir <folder> -model qwen3.5:4b [-nothink] [-v]
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zachcurry13/recipebank/internal/llm"
)

type key struct {
	title string
	count int
	items [][2]string // amount, word
}

func main() {
	dir := flag.String("dir", ".", "folder with photos and answer keys")
	base := flag.String("base", "http://localhost:11434/v1", "OpenAI-style address")
	model := flag.String("model", "", "vision model")
	think := flag.Bool("think", false, "leave the model's thinking on (the app now turns it off)")
	verbose := flag.Bool("v", false, "print what the model copied")
	flag.Parse()
	files, _ := filepath.Glob(filepath.Join(*dir, "*.jpg"))
	c := &llm.Client{BaseURL: *base, KeepThinking: *think}
	var secs float64
	var empty, titles, counts, hit, total, n int
	for _, f := range files {
		k, err := readKey(strings.TrimSuffix(f, ".jpg") + ".txt")
		data, err2 := os.ReadFile(f)
		if err != nil || err2 != nil {
			fmt.Println("skip", filepath.Base(f), err, err2)
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		t0 := time.Now()
		out, u, err := c.ReadImages(ctx, *model, llm.TranscribePrompt(nil), []llm.Image{{Data: data, MediaType: "image/jpeg"}})
		cancel()
		d := time.Since(t0).Seconds()
		secs += d
		n++
		text, perr := llm.ParseTranscript(out)
		if err != nil || perr != nil {
			empty++
			fmt.Printf("%-28s %5.1fs  FAILED %v %v\n", filepath.Base(f), d, err, perr)
			continue
		}
		tOK, got, h := score(k, text)
		titles += b2i(tOK)
		counts += b2i(got-k.count <= 1 && k.count-got <= 1) // one stray line (an author's name) is not a miss
		hit += h
		total += len(k.items)
		fmt.Printf("%-28s %5.1fs  tok %-5d title %-3v lines %d/%d  amounts %d/%d\n",
			filepath.Base(f), d, u.CompletionTokens, yn(tOK), got, k.count, h, len(k.items))
		if *verbose {
			fmt.Println(indent(text))
		}
	}
	fmt.Printf("\n%d photos, %d failed or empty, %.1fs each on average\ntitle right %d, line count right %d, amounts right %d of %d\n",
		n, empty, secs/float64(max(n, 1)), titles, counts, hit, total)
}

func readKey(path string) (key, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return key{}, err
	}
	var k key
	for _, l := range strings.Split(string(raw), "\n") {
		switch {
		case strings.HasPrefix(l, "title:"):
			k.title = strings.TrimSpace(l[6:])
		case strings.HasPrefix(l, "count:"):
			fmt.Sscan(l[6:], &k.count)
		case strings.Contains(l, "|"):
			a, w, _ := strings.Cut(l, "|")
			k.items = append(k.items, [2]string{strings.TrimSpace(a), strings.ToLower(strings.TrimSpace(w))})
		}
	}
	return k, nil
}

var fractions = strings.NewReplacer("½", "1/2", "¼", "1/4", "¾", "3/4", "⅓", "1/3", "⅔", "2/3")

// score checks the title, counts the lines under "Ingredients:" and looks for
// each key amount on a line that has the key word.
func score(k key, text string) (titleOK bool, lines, hits int) {
	t := strings.ToLower(fractions.Replace(text))
	titleOK = true
	for _, w := range strings.Fields(strings.ToLower(k.title)) {
		titleOK = titleOK && strings.Contains(t, w)
	}
	in, started := false, false
	var got []string
	for _, l := range strings.Split(t, "\n") {
		l = strings.TrimSpace(strings.TrimLeft(l, "-*• "))
		switch {
		case strings.HasPrefix(l, "ingredients"):
			in = true
		case strings.HasPrefix(l, "instructions"), strings.HasPrefix(l, "directions"), len(l) > 70:
			in = false
		case !in && !started && l != "" && !strings.Contains(t, "ingredients:"):
			// no "Ingredients:" line (thinking-off answers often skip it): the lines after the title are the list
			started, in = true, true
		case in && l != "":
			lines++
			got = append(got, strings.ReplaceAll(l, " ", ""))
		}
	}
	for _, it := range k.items {
		amt := strings.ReplaceAll(it[0], " ", "")
		for _, l := range got {
			if strings.Contains(l, amt) && strings.Contains(l, strings.ReplaceAll(it[1], " ", "")) {
				hits++
				break
			}
		}
	}
	return
}

func yn(b bool) string {
	if b {
		return "ok"
	}
	return "NO"
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n    ") + "\n"
}
