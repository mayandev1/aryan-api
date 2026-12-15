package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSwaggerOnlyWhenEnabled(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		// Os handlers não são chamados neste teste, então podem ser nil.
		router := New(Handlers{}, nil, Options{EnableSwagger: enabled})

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))

		want := http.StatusNotFound
		if enabled {
			want = http.StatusOK
		}
		if rec.Code != want {
			t.Errorf("EnableSwagger=%v: status = %d, want %d", enabled, rec.Code, want)
		}
	}
}
