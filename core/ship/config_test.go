package ship

import (
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	c, err := ParseConfig("# full suite\r\ngo test ./...\r\n")
	if err != nil || len(c.Command) != 3 || c.Wait != 30*time.Minute {
		t.Fatalf("%+v %v", c, err)
	}
	if c, err = ParseConfig("wait 5m\nsh all.sh"); err != nil || c.Wait != 5*time.Minute {
		t.Fatalf("%+v %v", c, err)
	}
	for _, bad := range []string{"", "# only", "wait 5m", "a\nb", "wait soon\na", "wait -1m\na", "wait 1m\nwait 2m\na", "wait\na"} {
		if _, err := ParseConfig(bad); err == nil {
			t.Errorf("%q is taken", bad)
		}
	}
}
