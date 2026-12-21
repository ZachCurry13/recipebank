package recipe

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	ingHead  = regexp.MustCompile(`(?i)^\s*(ingredients?|you will need|what you need)\s*:?\s*$`)
	stepHead = regexp.MustCompile(`(?i)^\s*(directions?|instructions?|method|steps|preparation|how to make( it)?)\s*:?\s*$`)
	noteHead = regexp.MustCompile(`(?i)^\s*(notes?|tips?|storage)\s*:?\s*$`)
	// The layout RecipeBank asks an assistant for (web/static/js/connectprompts.js) labels these lines.
	titleLine = regexp.MustCompile(`(?i)^title\s*:\s*(\S.*)$`)
	servLine  = regexp.MustCompile(`(?i)^(?:serves|servings)\s*:?\s*(\d+(?:\.\d+)?)(?:\s*(?:-|–|to)\s*\d+)?\s*(?:people|servings?)?\.?$`)
	noteLine  = regexp.MustCompile(`(?i)^notes\s*:\s*(\S.*)$`) // "Notes:" only: a step may start with "Note:"
	mdHead    = regexp.MustCompile(`^\s*#{1,6}\s+`)            // "## Ingredients", but not "#10 can"
	stepNum   = regexp.MustCompile(`^\s*(step\s*)?\d+[.):]\s*`)
	servRE    = regexp.MustCompile(`(?i)\s*\(\s*(?:serves\s*)?(\d+)\s*(?:servings?|serv\.?|portions?)?\s*\)\s*$`)
	bullet    = regexp.MustCompile(`^\s*[-•*▢□]\s*`)
)

// FromText reads a pasted recipe without the AI: the first line is the
// title, lines under "Ingredients" are ingredients, lines under
// "Directions"/"Method"/"Steps" are steps. ok is false without both headings.
func FromText(text string) (r Recipe, ok bool) {
	r = Recipe{SourceKind: "text", Heat: -1}
	part := "intro"
	var notes []string
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		line := strings.TrimSpace(mdHead.ReplaceAllString(strings.ReplaceAll(raw, "**", ""), "")) // Markdown, as assistants write it
		switch {
		case line == "":
			continue
		case ingHead.MatchString(line):
			part = "ing"
			continue
		case stepHead.MatchString(line):
			part = "steps"
			continue
		case noteHead.MatchString(line):
			part = "notes"
			continue
		case part != "intro" && noteLine.MatchString(line):
			part, line = "notes", noteLine.FindStringSubmatch(line)[1]
		}
		line, unsure := CutUnsure(line)
		r.NeedsReview = r.NeedsReview || unsure
		switch part {
		case "intro":
			if m := titleLine.FindStringSubmatch(line); m != nil {
				line, r.Title = m[1], "" // a labeled title beats a first line that was only taken for one
			}
			if m := servLine.FindStringSubmatch(line); m != nil && r.Title != "" {
				if n, err := strconv.ParseFloat(m[1], 64); err == nil && n > 0 && n < 100 {
					r.Servings = n
				}
			} else if r.Title == "" {
				r.Title = line
				// "Unstuffed Peppers (4 serv.)": the servings go in their own field.
				if m := servRE.FindStringSubmatch(line); m != nil && strings.ContainsAny(line, "(") {
					if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && n < 100 {
						r.Servings = float64(n)
						r.Title = strings.TrimSpace(servRE.ReplaceAllString(line, ""))
					}
				}
			} else if r.Summary == "" {
				r.Summary = line
			}
		case "ing":
			if line = bullet.ReplaceAllString(line, ""); line == "" && unsure {
				line = unread
			}
			if strings.HasSuffix(line, ":") && len(line) < 40 {
				continue // a sub-heading such as "For the sauce:"
			}
			in := ParseLine(line)
			in.Unsure = unsure
			r.Ingredients = append(r.Ingredients, in)
		case "steps":
			if line = stepNum.ReplaceAllString(bullet.ReplaceAllString(line, ""), ""); line == "" && unsure {
				line = unread
			}
			if line != "" {
				r.Steps = append(r.Steps, Step{Text: line, Unsure: unsure})
			}
		case "notes":
			notes = append(notes, line)
		}
	}
	r.Notes = strings.Join(notes, "\n")
	return r, r.Title != "" && len(r.Ingredients) > 0 && len(r.Steps) > 0
}
