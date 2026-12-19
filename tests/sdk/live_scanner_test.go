//go:build !windows

package sdk_test

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/henosch/google-console-seo-geo/internal/infrastructure/analyzer"
	"github.com/henosch/google-console-seo-geo/internal/infrastructure/crawler"
	"github.com/henosch/google-console-seo-geo/internal/sdk"
)

// A start command usually spawns the real server as a child (npm -> node).
// Both have to be gone after the scan, also when the scan fails.
func TestLiveScanner_StopsChildProcessesOfStartCommand(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "child.pid")

	ready := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := os.Stat(pidFile); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer ready.Close()

	// A port nobody listens on: the crawl fails right away.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedURL := "http://" + listener.Addr().String()
	listener.Close()

	scanner := sdk.NewLiveScanner(analyzer.NewSiteAnalyzer(), crawler.NewSiteCrawler())
	_, err = scanner.Scan(sdk.Config{
		Mode:        "full",
		URL:         closedURL,
		MaxPages:    1,
		StartCmd:    sdk.StringOrArray{fmt.Sprintf("sleep 300 & echo $! > '%s.tmp'; mv '%s.tmp' '%s'; wait", pidFile, pidFile, pidFile)},
		WaitFor:     sdk.StringOrArray{ready.URL},
		WaitTimeout: 10 * time.Second,
	})
	if err == nil {
		t.Fatal("expected the crawl of a closed port to fail")
	}

	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 40; i++ {
		if !processRunning(pid) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	t.Fatalf("child process %d is still running after the scan", pid)
}

// processRunning ignores zombies: without an init process (containers) a killed
// orphan stays in the process table.
func processRunning(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return true
	}
	fields := strings.Fields(string(stat[strings.LastIndex(string(stat), ")")+1:]))
	return len(fields) == 0 || fields[0] != "Z"
}
