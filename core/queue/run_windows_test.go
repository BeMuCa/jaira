package queue

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// What a run is seen to use is what it has now: a peak at its start does not
// stay with it.
func TestJobMemoryFallsAfterAPeak(t *testing.T) {
	const big = 400
	if file := os.Getenv("JAIRA_TEST_PEAK"); file != "" {
		held := make([]byte, big<<20)
		for i := 0; i < len(held); i += 4096 {
			held[i] = 1
		}
		held = nil
		debug.FreeOSMemory()
		_ = os.WriteFile(file, nil, 0o644)
		time.Sleep(time.Minute)
		return
	}
	file := filepath.Join(t.TempDir(), "freed")
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(job)
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(os.Args[0], "-test.run=^TestJobMemoryFallsAfterAPeak$")
	c.Env = append(os.Environ(), "JAIRA_TEST_PEAK="+file)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	p, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(c.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(p)
	if err := windows.AssignProcessToJobObject(job, p); err != nil {
		t.Fatal(err)
	}
	for i := 0; ; i++ {
		if _, err := os.Stat(file); err == nil {
			break
		}
		if i == 600 {
			t.Fatal("no peak")
		}
		time.Sleep(50 * time.Millisecond)
	}
	_, peak, ok := jobUsage(job)
	now, known := jobMemory(job)
	if !ok || !known || peak < big || now <= 0 || now > peak-big/2 {
		t.Errorf("%d MB now (%v), peak %d MB (%v)", now, known, peak, ok)
	}
}
