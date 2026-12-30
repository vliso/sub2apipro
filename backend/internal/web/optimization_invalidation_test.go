//go:build embed

package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/optimization"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestOptimizationNewRequestSkipsPendingHTML(t *testing.T) {
	s, err := NewFrontendServer(&optimizedPayload{site: optimization.Site{
		Config: optimization.Default(), Name: "Updated",
	}})
	require.NoError(t, err)
	release := make(chan struct{})
	defer close(release)
	s.indexSF.DoChan("index-html", func() (any, error) {
		<-release
		return &CachedHTML{Content: []byte("Old")}, nil
	})
	s.InvalidateCache()
	r := gin.New()
	r.Use(s.Middleware())
	result := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		result <- w
	}()
	select {
	case w := <-result:
		require.Equal(t, http.StatusOK, w.Code)
		require.Contains(t, w.Body.String(), "<title>Updated</title>")
	case <-time.After(2 * time.Second):
		t.Fatal("new homepage request joined the old settings load")
	}
}
