package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type clientIPModule struct{}

func (clientIPModule) RegisterRoutes(router gin.IRouter) {
	router.GET("/ip", func(ginContext *gin.Context) { ginContext.String(http.StatusOK, ginContext.ClientIP()) })
}

// A client cannot choose the IP the per-IP limits count: X-Forwarded-For is ignored unless a proxy is trusted.
func TestClientIPIgnoresForwardedFor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	noAuth := func(*gin.Context) {}
	router := NewRouter("http://app.test", noAuth, clientIPModule{})

	for _, forwardedFor := range []string{"", "198.51.100.1", "198.51.100.2, 10.0.0.1"} {
		request := httptest.NewRequest(http.MethodGet, "/ip", nil)
		request.RemoteAddr = "203.0.113.7:4321"
		if forwardedFor != "" {
			request.Header.Set("X-Forwarded-For", forwardedFor)
		}

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)

		if recorder.Body.String() != "203.0.113.7" {
			t.Fatalf("X-Forwarded-For %q gave IP %q, want the connection's 203.0.113.7", forwardedFor, recorder.Body)
		}
	}
}
