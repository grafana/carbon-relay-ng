package destination

import (
	"io"
	"net"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/grafana/carbon-relay-ng/matcher"
)

func countKeepClean() int {
	buf := make([]byte, 1<<22)
	n := runtime.Stack(buf, true)
	return strings.Count(string(buf[:n]), "(*keepSafe).keepClean(")
}

func waitKeepClean(want int) int {
	got := countKeepClean()
	for deadline := time.Now().Add(2 * time.Second); got != want && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
		got = countKeepClean()
	}
	return got
}

// a conn replaced by a new one, or closed at shutdown, must release its keepSafe
func TestKeepSafeReleasedOnReplaceAndShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go io.Copy(io.Discard, c)
		}
	}()

	m, err := matcher.New("", "", "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	base := countKeepClean()
	addr := ln.Addr().String()
	dest, err := New("test", m, addr, "", false, false, 100*time.Millisecond, 10*time.Second, 1000, 4096, 0, 0, 0, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	dest.Run()
	select {
	case <-dest.WaitOnline():
	case <-time.After(5 * time.Second):
		t.Fatal("destination did not come online")
	}
	if got := waitKeepClean(base + 1); got != base+1 {
		t.Fatalf("after first conn: %d keepClean goroutines, want %d", got, base+1)
	}

	for i := 0; i < 5; i++ {
		if err := dest.Update(map[string]string{"addr": addr}); err != nil {
			t.Fatal(err)
		}
	}
	if got := waitKeepClean(base + 1); got != base+1 {
		t.Errorf("after 5 conn replacements: %d keepClean goroutines, want %d (one per live conn)", got, base+1)
	}

	if err := dest.Shutdown(); err != nil {
		t.Fatal(err)
	}
	if got := waitKeepClean(base); got != base {
		t.Errorf("after shutdown: %d keepClean goroutines, want %d", got, base)
	}
}
