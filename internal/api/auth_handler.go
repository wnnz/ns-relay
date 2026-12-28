package api

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/wnnz/ns-relay/internal/auth"
)

type authHandler struct {
	svc          *auth.Service
	cookieSecure bool
}

func (h *authHandler) status(w http.ResponseWriter, r *http.Request) {
	needs, err := h.svc.NeedsSetup(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "AUTH_ERROR", "检查系统状态失败")
		return
	}
	res := auth.Status{NeedsSetup: needs}
	if !needs {
		if c, err := r.Cookie(auth.SessionCookieName); err == nil && c.Value != "" {
			if user, err := h.svc.ValidateToken(r.Context(), c.Value); err == nil {
				res.Authenticated = true
				res.Username = user.Username
			}
		}
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *authHandler) setup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	token, user, err := h.svc.Setup(r.Context(), body.Username, body.Password, r.UserAgent())
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrAlreadyInitialized):
			writeError(w, http.StatusConflict, "ALREADY_INITIALIZED", "管理员账号已初始化，请直接登录")
		case errors.Is(err, auth.ErrWeakInput):
			writeError(w, http.StatusBadRequest, "WEAK_INPUT", "用户名需 3-64 位，且密码长度需在 8-72 位之间")
		default:
			writeError(w, http.StatusInternalServerError, "SETUP_FAILED", "初始化管理员失败")
		}
		return
	}
	h.setSessionCookie(w, token)
	writeJSON(w, http.StatusCreated, auth.Status{
		NeedsSetup:    false,
		Authenticated: true,
		Username:      user.Username,
	})
}

func (h *authHandler) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	token, user, err := h.svc.Login(r.Context(), body.Username, body.Password, r.UserAgent())
	if err != nil {
		writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "用户名或密码不正确")
		return
	}
	h.setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, auth.Status{
		NeedsSetup:    false,
		Authenticated: true,
		Username:      user.Username,
	})
}

func (h *authHandler) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.SessionCookieName); err == nil && c.Value != "" {
		if err := h.svc.Logout(r.Context(), c.Value); err != nil {
			log.Printf("[api] logout session cleanup failed: %v", err)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *authHandler) changePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "未登录")
		return
	}
	var body struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeDecodeError(w, err, "请求体格式无效")
		return
	}
	currentToken := ""
	if c, err := r.Cookie(auth.SessionCookieName); err == nil {
		currentToken = c.Value
	}
	if err := h.svc.ChangePassword(r.Context(), user.ID, body.CurrentPassword, body.NewPassword, currentToken); err != nil {
		switch {
		case errors.Is(err, auth.ErrInvalidCredentials):
			writeError(w, http.StatusBadRequest, "INVALID_PASSWORD", "当前密码不正确")
		case errors.Is(err, auth.ErrWeakInput):
			writeError(w, http.StatusBadRequest, "WEAK_PASSWORD", "新密码长度需在 8-72 位之间")
		default:
			writeError(w, http.StatusInternalServerError, "UPDATE_FAILED", "修改密码失败")
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *authHandler) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(14 * 24 * time.Hour),
	})
}
