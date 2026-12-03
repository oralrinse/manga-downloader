package cmd

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// overlapWriter fails the test if two writers are ever inside Write at the same
// time, and records every byte it receives.
type overlapWriter struct {
	mu      sync.Mutex
	buf     bytes.Buffer
	inside  int32
	overlap bool
}

func (w *overlapWriter) Write(p []byte) (int, error) {
	if atomic.AddInt32(&w.inside, 1) > 1 {
		w.overlap = true
	}
	time.Sleep(time.Millisecond)
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.buf.Write(p)
	atomic.AddInt32(&w.inside, -1)
	return n, err
}

func (w *overlapWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

// The progress bar paints from its own goroutine while chapter workers print
// lines. Both must go through progressMu, otherwise a log line can be cut in
// half on a terminal (P25 audit S4 #19).
func TestProgressBarAndLinesShareOneWriterLock(t *testing.T) {
	prev := progressOutput
	defer func() { progressOutput = prev }()

	w := &overlapWriter{}
	progressOutput = w

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				printProgress("- saved file %d\n", j)
			}
		}()
		go func() {
			defer wg.Done()
			bar := lockedWriter{w}
			for j := 0; j < 5; j++ {
				if _, err := bar.Write([]byte("[bar frame]\n")); err != nil {
					t.Errorf("bar write: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()

	if w.overlap {
		t.Fatal("bar frames and progress lines wrote to the same writer at the same time")
	}
	out := w.String()
	if strings.Count(out, "- saved file ") != 20 {
		t.Fatalf("expected 20 saved-file lines, got %d in %q", strings.Count(out, "- saved file "), out)
	}
	if strings.Count(out, "[bar frame]") != 20 {
		t.Fatalf("expected 20 bar frames, got %d", strings.Count(out, "[bar frame]"))
	}
}

// The bar writer must not swallow or reorder bytes: mpb measures progress by
// the bytes it hands to the writer.
func TestLockedWriterIsTransparent(t *testing.T) {
	prev := progressOutput
	defer func() { progressOutput = prev }()
	progressOutput = io.Discard

	var buf bytes.Buffer
	lw := lockedWriter{&buf}
	payload := []byte("frame-1\nframe-2\n")
	n, err := lw.Write(payload)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if n != len(payload) {
		t.Fatalf("Write returned %d, want %d", n, len(payload))
	}
	if buf.String() != string(payload) {
		t.Fatalf("writer changed the bytes: %q", buf.String())
	}
}
