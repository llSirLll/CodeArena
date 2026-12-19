package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuest(t *testing.T) {
	mux := http.NewServeMux()
	App{}.Routes(mux)
	for _, path := range []string{"/admin", "/profile", "/task/1"} {
		req := httptest.NewRequest("GET", "http://127.0.0.1:18089"+path, nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != 303 || w.Header().Get("Location") != "/login" {
			t.Errorf("guest: %s %d", path, w.Code)
		}
	}
}
