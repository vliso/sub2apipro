//go:build unit

package admin

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestBackupHandler_CreateBackup_RejectsMalformedJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewBackupHandler(nil, nil, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/admin/backups", bytes.NewBufferString(`{"expire_days":"not-a-number"}`))
	c.Request.Header.Set("Content-Type", "application/json")

	require.NotPanics(t, func() {
		h.CreateBackup(c)
	})
	require.Equal(t, http.StatusBadRequest, w.Code)
}
