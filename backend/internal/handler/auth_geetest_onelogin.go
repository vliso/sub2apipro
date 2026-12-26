package handler

import (
	"log/slog"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GeetestOneLoginRequest 极验一键认证（OneLogin H5）登录请求体。
type GeetestOneLoginRequest struct {
	ProcessID      string `json:"process_id" binding:"required"`
	Token          string `json:"token" binding:"required"`
	Phone          string `json:"phone"`
	AuthCode       string `json:"auth_code"`
	InvitationCode string `json:"invitation_code"`
	PromoCode      string `json:"promo_code"`
	AffCode        string `json:"aff_code"`
}

// GeetestOneLogin 极验一键认证本机号码一键登录/注册。
// POST /api/v1/auth/geetest-onelogin
func (h *AuthHandler) GeetestOneLogin(c *gin.Context) {
	if h.geetestOneLoginSvc == nil {
		response.ErrorFrom(c, service.ErrGeetestOneLoginNotConfigured)
		return
	}

	var req GeetestOneLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	phone, err := h.geetestOneLoginSvc.VerifyAndResolvePhone(c.Request.Context(), service.GeetestOneLoginProof{
		ProcessID: req.ProcessID,
		Token:     req.Token,
		Phone:     req.Phone,
		AuthCode:  req.AuthCode,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	tokenPair, user, err := h.authService.LoginOrRegisterByPhoneWithTokenPair(
		c.Request.Context(),
		phone,
		req.InvitationCode,
		req.AffCode,
		req.PromoCode,
	)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	if err := h.ensureBackendModeAllowsUser(c.Request.Context(), user); err != nil {
		if tokenPair != nil && tokenPair.RefreshToken != "" {
			_ = h.authService.RevokeRefreshToken(c.Request.Context(), tokenPair.RefreshToken)
		}
		response.ErrorFrom(c, err)
		return
	}

	if h.totpService != nil && h.settingSvc != nil && h.settingSvc.IsTotpEnabled(c.Request.Context()) && user.TotpEnabled {
		if tokenPair != nil && tokenPair.RefreshToken != "" {
			_ = h.authService.RevokeRefreshToken(c.Request.Context(), tokenPair.RefreshToken)
		}
		tempToken, err := h.totpService.CreateLoginSession(c.Request.Context(), user.ID, user.Email)
		if err != nil {
			slog.Error("failed to create 2fa session for geetest onelogin", "error", err, "user_id", user.ID)
			response.InternalError(c, "Failed to create 2FA session")
			return
		}
		response.Success(c, TotpLoginResponse{
			Requires2FA:     true,
			TempToken:       tempToken,
			UserEmailMasked: service.MaskEmail(user.Email),
		})
		return
	}

	h.authService.RecordSuccessfulLogin(c.Request.Context(), user.ID)
	response.Success(c, AuthResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		TokenType:    "Bearer",
		User:         dto.UserFromService(user),
	})
}
