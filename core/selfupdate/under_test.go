package selfupdate

import "testing"

func TestAPathGoesBeforeTheQueryOfAnOverride(t *testing.T) {
	for base, want := range map[string]string{
		"https://h/api":               "https://h/api/releases/latest",
		"https://h/api?token=a&b=%20": "https://h/api/releases/latest?token=a&b=%20",
		"https://h/api?":              "https://h/api/releases/latest?",
		"https://h/api#f?x":           "https://h/api/releases/latest#f?x",
	} {
		if got := under(base, "/releases/latest"); got != want {
			t.Errorf("under(%q) = %q, want %q", base, got, want)
		}
	}
	t.Setenv("JAIRA_RELEASE_DOWNLOADS", "https://h/d?token=a")
	if got, want := New().DownloadURL("v1", "checksums.txt"), "https://h/d/v1/checksums.txt?token=a"; got != want {
		t.Errorf("DownloadURL = %q, want %q", got, want)
	}
}
