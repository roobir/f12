package agent

import (
	"io"
	"net"
	"net/http"
	"sync"
	"testing"
)

// serve answers until the test ends, and closes the store only after the last request, which may still write to it.
func serve(t *testing.T, l net.Listener, handler http.Handler, st io.Closer) {
	t.Helper()
	var open sync.RWMutex
	closed := false
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		open.RLock()
		defer open.RUnlock()
		if !closed {
			handler.ServeHTTP(w, q)
		}
	})}
	go server.Serve(l)
	t.Cleanup(func() {
		server.Close()
		open.Lock()
		closed = true
		open.Unlock()
		st.Close()
	})
}
