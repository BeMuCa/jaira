package i18n

import (
	"strconv"
	"strings"
)

// Choose returns the language that suits the header Accept-Language best. Of
// languages wanted equally the one named first wins. Without a match the answer
// is the first of Languages.
func Choose(acceptLanguage string) *Language {
	best, bestQuality := Languages[0], 0.0
	for _, part := range strings.Split(acceptLanguage, ",") {
		tag, params, _ := strings.Cut(part, ";")
		quality := qualityOf(params)
		if quality <= bestQuality {
			continue
		}
		if l := find(strings.TrimSpace(tag)); l != nil {
			best, bestQuality = l, quality
		}
	}
	return best
}

// find returns the language for a tag like "de" or "de-AT", or nil. "*" stands
// for any language.
func find(tag string) *Language {
	if tag == "*" {
		return Languages[0]
	}
	primary, _, _ := strings.Cut(tag, "-")
	for _, l := range Languages {
		if strings.EqualFold(primary, l.Tag) {
			return l
		}
	}
	return nil
}

// qualityOf reads the weight in the parameters of a language, which is 1 when it
// is missing. A weight that cannot be read counts as not wanted.
func qualityOf(params string) float64 {
	for _, param := range strings.Split(params, ";") {
		name, value, _ := strings.Cut(strings.TrimSpace(param), "=")
		if !strings.EqualFold(strings.TrimSpace(name), "q") {
			continue
		}
		q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil || !(q >= 0 && q <= 1) {
			return 0
		}
		return q
	}
	return 1
}
