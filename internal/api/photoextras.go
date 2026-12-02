package api

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/zachcurry13/recipebank/internal/recipe"
)

// Two things a printed page often carries besides the recipe: the web address it came from and
// a page number ("1/2"). The reader copies them on their own lines; they are taken out of the
// recipe text here.
var (
	addressLine = regexp.MustCompile(`(?im)^\s*web address:\s*(https?://\S+)\s*$`)
	pageLine    = regexp.MustCompile(`(?im)^\s*page:\s*(\d+)\s*(?:of|/)\s*(\d+)\s*$`)
)

type photoExtras struct {
	URL      string
	Page, Of int // 0 when no page number was seen
}

func splitExtras(copied string) (string, photoExtras) {
	var x photoExtras
	if m := addressLine.FindStringSubmatch(copied); m != nil {
		x.URL = strings.TrimRight(m[1], ".,;)")
	}
	if m := pageLine.FindStringSubmatch(copied); m != nil {
		x.Page, _ = strconv.Atoi(m[1])
		x.Of, _ = strconv.Atoi(m[2])
	}
	copied = addressLine.ReplaceAllString(copied, "")
	copied = pageLine.ReplaceAllString(copied, "")
	return strings.TrimSpace(copied), x
}

// sameTitle: every word of the shorter title (3+ letters) is in the other one.
func sameTitle(a, b string) bool {
	words := func(s string) map[string]bool {
		m := map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r < 'a' || r > 'z' }) {
			if len(w) > 2 {
				m[w] = true
			}
		}
		return m
	}
	x, y := words(a), words(b)
	if len(x) > len(y) {
		x, y = y, x
	}
	for w := range x {
		if !y[w] {
			return false
		}
	}
	return len(x) > 0
}

// printedAddress returns the address when it opens and has the recipe in a standard format with
// the same title as the photo: small models misread long addresses, so a wrong one is dropped.
func (s *Server) printedAddress(ctx context.Context, rc recipe.Recipe, addr string) string {
	if addr == "" {
		return ""
	}
	page, _, err := s.fetch(ctx, addr, 5<<20)
	if err != nil {
		return ""
	}
	if web, ok := recipe.FromHTML(page); ok && sameTitle(web.Title, rc.Title) {
		return addr
	}
	return ""
}
