package agent

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stawan15/teveus/internal/backend"
)

func waitEngineReady(t *testing.T, e *Engine) backend.Ready {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case ev := <-e.Events():
			if r, ok := ev.(backend.Ready); ok {
				return r
			}
		case <-deadline:
			t.Fatal("timed out waiting for Ready")
		}
	}
}

func TestModelCacheShowsCachedModelsWhileRefreshing(t *testing.T) {
	isolateHome(t)
	var slow atomic.Bool
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			if slow.Load() {
				<-block
			}
			io.WriteString(w, `{"data":[{"id":"m","context_length":4096}]}`)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	cfgDir := t.TempDir()
	store := NewStore(t.TempDir())
	store.Save("custom", Credential{BaseURL: srv.URL})
	start := func() *Engine {
		e, err := Start(Options{Cwd: t.TempDir(), Model: "custom/m", Mode: "default", Store: store, ConfigDir: cfgDir})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}

	e1 := start()
	r1 := waitEngineReady(t, e1)
	if len(r1.Models) == 0 || r1.Models[0].Value != "custom/m" {
		t.Fatalf("first Ready models = %+v", r1.Models)
	}
	if _, err := os.Stat(modelCachePath(cfgDir)); err != nil {
		t.Fatalf("model cache not written: %v", err)
	}
	e1.Close()

	slow.Store(true)
	e2 := start()
	r2 := waitEngineReady(t, e2)
	if len(r2.Models) == 0 || r2.Models[0].Value != "custom/m" {
		t.Fatalf("cached Ready has no models: %+v", r2.Models)
	}
	close(block)
	deadline := time.After(3 * time.Second)
	for {
		select {
		case ev := <-e2.Events():
			if _, ok := ev.(backend.Ready); ok {
				e2.Close()
				return
			}
		case <-deadline:
			e2.Close()
			t.Fatal("timed out waiting for refreshed models")
		}
	}
}
