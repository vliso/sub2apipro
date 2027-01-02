package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/sysutil"
	"github.com/Wei-Shaw/sub2api/internal/server/drain"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestHealthRouteSupportsGetAndHeadWithBootID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterCommonRoutes(r)

	// drain.Begin is process-global and intentionally has no production reset.
	// Keep this test repeatable under `go test -count=N` by checking the initial
	// state before asserting the non-draining response.
	if !drain.Draining() {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			req := httptest.NewRequest(method, "/health", nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			require.Equal(t, http.StatusOK, rec.Code, "method=%s", method)
			require.Equal(t, sysutil.BootID(), rec.Header().Get(sysutil.BootIDHeader), "method=%s", method)
		}
		drain.Begin()
	}

	// Drain state cannot be reversed in production, so the remainder always
	// asserts the stable draining response, including repeated test runs.
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		req := httptest.NewRequest(method, "/health", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		require.Equal(t, http.StatusServiceUnavailable, rec.Code, "draining method=%s", method)
		require.Equal(t, sysutil.BootID(), rec.Header().Get(sysutil.BootIDHeader), "draining method=%s", method)
	}
}
