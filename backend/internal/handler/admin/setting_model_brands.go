package admin

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *SettingHandler) GetModelBrands(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	body, _, err := h.settingService.GetModelBrands(c.Request.Context())
	if !response.ErrorFrom(c, err) {
		response.Success(c, body)
	}
}

func (h *SettingHandler) UpdateModelBrands(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	reader := http.MaxBytesReader(c.Writer, c.Request.Body, service.MaxModelBrandBytes)
	payload, err := io.ReadAll(reader)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		response.Error(c, http.StatusRequestEntityTooLarge, "model brands exceed 2 MiB")
		return
	}
	if err != nil || !utf8.Valid(payload) {
		response.BadRequest(c, "invalid model brands request")
		return
	}
	// Require exactly one explicit items array. A missing, repeated or null field
	// must never erase the current configuration.
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	var cfg service.ModelBrandSettings
	open, err := decoder.Token()
	if err != nil || open != json.Delim('{') {
		response.BadRequest(c, "expected a model brands object")
		return
	}
	key, err := decoder.Token()
	if err != nil || key != "items" || decoder.Decode(&cfg.Items) != nil || cfg.Items == nil || decoder.More() {
		response.BadRequest(c, "expected one items array")
		return
	}
	end, err := decoder.Token()
	if err != nil || end != json.Delim('}') || decoder.Decode(new(any)) != io.EOF {
		response.BadRequest(c, "invalid model brands object")
		return
	}
	if err := h.settingService.UpdateModelBrands(c.Request.Context(), &cfg); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}
