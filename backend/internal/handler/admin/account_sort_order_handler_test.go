package admin

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAccountHandlerUpdateSortOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("updates sort order batch", func(t *testing.T) {
		adminSvc := newStubAdminService()
		handler := NewAccountHandler(adminSvc, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		router := gin.New()
		router.PUT("/api/v1/admin/accounts/sort-order", handler.UpdateSortOrder)

		body := `{"updates":[{"id":5,"sort_order":1},{"id":2,"sort_order":2}]}`
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/accounts/sort-order", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, []service.AccountSortOrderUpdate{
			{ID: 5, SortOrder: 1},
			{ID: 2, SortOrder: 2},
		}, adminSvc.lastAccountSortUpdates)
	})

	t.Run("rejects empty updates", func(t *testing.T) {
		adminSvc := newStubAdminService()
		handler := NewAccountHandler(adminSvc, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		router := gin.New()
		router.PUT("/api/v1/admin/accounts/sort-order", handler.UpdateSortOrder)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/accounts/sort-order", bytes.NewBufferString(`{"updates":[]}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Empty(t, adminSvc.lastAccountSortUpdates)
	})

	t.Run("propagates not found error", func(t *testing.T) {
		adminSvc := newStubAdminService()
		adminSvc.updateAccountSortOrdersErr = service.ErrAccountNotFound
		handler := NewAccountHandler(adminSvc, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
		router := gin.New()
		router.PUT("/api/v1/admin/accounts/sort-order", handler.UpdateSortOrder)

		body := `{"updates":[{"id":999,"sort_order":1}]}`
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/accounts/sort-order", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}
