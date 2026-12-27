package milestone

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SafeFile is the file name the milestone on the ref with this key has on
// disk, where the ref carries it as file. Nothing else turns what a ref says
// into a name on disk, and what goes onto a ref passes through here too.
//
// A name that is good on every platform and has its ref's ID in it stays as it is.
// Any other is made anew from its readable part and the ID, so no two milestones get the same.
// A ref from before IDs is keyed by the milestone's name and its file was
// always <key>.md: whatever name it carries, that is the one it stands for.
func SafeFile(key, file string) string {
	id, label := key, strings.TrimSuffix(strings.TrimSuffix(file, ".md"), "-"+key)
	if !IsID(key) {
		id, label, file = LegacyID(key), key, key+".md"
	}
	if _, has, _ := SplitFile(strings.TrimSuffix(file, ".md")); plainFile(file) && (has == key || !IsID(key)) {
		return file
	}
	label = strings.Trim(unsafeChars.ReplaceAllString(strings.ToValidUTF8(label, "-"), "-"), " .-")
	for i := range label {
		if i > 100 { // bytes, cut at a letter
			label = label[:i]
			break
		}
	}
	if safe := label + "-" + id + ".md"; label != "" && plainFile(safe) {
		return safe
	}
	return "milestone-" + id + ".md"
}

var (
	unsafeChars = regexp.MustCompile(`[/\\:*?"<>|\p{Cc}]+`)
	// deviceName is a name Windows opens a device for, with any extension.
	deviceName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|conin\$|conout\$|(com|lpt)[0-9¹²³]) *(\.|$)`)
)

// plainFile reports whether file is one name, no path and no drive, that every
// platform can hold. Spaces and letters of any script are fine.
func plainFile(file string) bool {
	return strings.HasSuffix(file, ".md") && utf8.ValidString(file) && len(file) <= 240 &&
		!strings.ContainsFunc(file, unicode.IsControl) && !unsafeChars.MatchString(file) && !deviceName.MatchString(file)
}
