package recipe

import (
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// unsureRE is how a reader marks what it couldn't make out: "[?]" (RecipeBank's own), or the words an
// outside assistant tends to use.
var unsureRE = regexp.MustCompile(`(?i)\s*\[\s*(?:\?+|unclear|illegible|unreadable)\s*\]`)

// unread stands for a line nobody could read at all: it must stay, or an ingredient would be missing unnoticed.
const unread = "[?]"

// CutUnsure takes such marks out of a line and reports whether there were any. The line is then flagged
// "not sure" instead, so an amount nobody could read never looks certain.
func CutUnsure(line string) (string, bool) {
	if !unsureRE.MatchString(line) {
		return line, false
	}
	if cut := strings.TrimSpace(unsureRE.ReplaceAllString(line, "")); cut != "" {
		return cut, true
	}
	return unread, true
}

// WebAddress is u when it's an ordinary web address, else "": it becomes a link, so nothing else may.
func WebAddress(u string) string {
	u = strings.TrimSpace(u)
	if low := strings.ToLower(u); strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "http://") {
		return u
	}
	return ""
}

// Num is a number the way an AI may write it: 15, 15.0, "15", "$3.99", "4-6 servings" (the first), null. Words it
// can't be sure of ("1 hour") are 0, "not given", never a guess.
type Num float64

var numText = regexp.MustCompile(`(?i)^\s*[$€£]?\s*(\d+(?:\.\d+)?)\s*(?:(?:-|–|to)\s*\d+(?:\.\d+)?)?\s*(?:min(?:ute)?s?|serv(?:ing)?s?|people)?\.?\s*$`)

func (n *Num) UnmarshalJSON(b []byte) error {
	var f float64
	if json.Unmarshal(b, &f) == nil { // null leaves 0
		*n = Num(f)
		return nil
	}
	var s string
	if json.Unmarshal(b, &s) != nil {
		return errors.New("a number was expected")
	}
	if m := numText.FindStringSubmatch(s); m != nil {
		f, _ = strconv.ParseFloat(m[1], 64)
	}
	*n = Num(f)
	return nil
}

// Int is n rounded, for minutes.
func (n Num) Int() int { return int(math.Round(float64(n))) }
