// Command probe starts one background run and exits. ../../spawn_unix_test.go
// builds it twice: with 'go build' and with 'go test -c'.
package main

import (
	"os"
	"time"

	"github.com/BeMuCa/jaira/core/bgrun"
	"github.com/BeMuCa/jaira/core/selfupdate"
)

func main() { probe() }

func probe() {
	const off = "JAIRA_NO_UPDATE_CHECK"
	if os.Getenv(off) == "1" {
		// The background run itself: stay long enough to be seen.
		time.Sleep(time.Minute)
		return
	}
	switch os.Getenv("PROBE") {
	case "bgrun":
		bgrun.Task{Stamp: os.Getenv("PROBE_STAMP"), DisableEnv: off, Every: time.Hour}.Spawn()
	case "selfupdate":
		if err := selfupdate.SpawnRefresh(); err != nil {
			panic(err)
		}
	default:
		panic("PROBE is not set")
	}
}
