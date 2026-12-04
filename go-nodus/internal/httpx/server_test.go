package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type clientIPModule struct{}

func (clientIPModule) RegisterRoutes(router gin.IRouter) {
	router.GET("/ip", func(ginContext *gin.Context) { ginContext.String(http.StatusOK, ginContext.ClientIP()) })
}

type canceledModule struct{}

func (canceledModule) RegisterRoutes(router gin.IRouter) {
	router.GET("/canceled", func(ginContext *gin.Context) { _ = ginContext.Error(context.Canceled) })
}

// A request the client gave up on is not a server error; context.Canceled from elsewhere still is.
func TestCanceledRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	noAuth := func(*gin.Context) {}
	router := NewRouter("http://app.test", noAuth, canceledModule{})

	requestContext, cancel := context.WithCancel(context.Background())
	cancel()

	request := httptest.NewRequest(http.MethodGet, "/canceled", nil).WithContext(requestContext)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != statusClientClosedRequest {
		t.Fatalf("canceled request = %d, want %d", recorder.Code, statusClientClosedRequest)
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/canceled", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("context.Canceled on a live request = %d, want 500", recorder.Code)
	}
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
