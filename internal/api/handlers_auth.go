package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/raceordie690/speakeasy/internal/auth"
	"github.com/raceordie690/speakeasy/internal/store"
)

const (
	sessionCookie = "speakeasy_session"
	sessionTTL    = 30 * 24 * time.Hour
)

type ctxKey int

const userKey ctxKey = 0

// currentUser returns the authenticated user placed by requireAuth.
func currentUser(r *http.Request) store.User {
	return r.Context().Value(userKey).(store.User)
}

// requireAuth resolves the session cookie to a user or fails with 401.
func (d *Deps) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || c.Value == "" {
			writeError(w, http.StatusUnauthorized, "unauthenticated", "sign in required")
			return
		}
		user, err := d.Store.GetSessionUser(r.Context(), auth.HashToken(c.Value))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthenticated", "session expired or invalid")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey, user)))
	}
}

type userResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

func toUserResponse(u store.User) userResponse {
	return userResponse{ID: u.ID.String(), Email: u.Email, DisplayName: u.DisplayName}
}

func (d *Deps) startSession(w http.ResponseWriter, r *http.Request, u store.User) bool {
	token, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return false
	}
	err = d.Store.CreateSession(r.Context(), store.CreateSessionParams{
		TokenHash: tokenHash,
		UserID:    u.ID,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(sessionTTL), Valid: true},
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return false
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionTTL / time.Second),
		HttpOnly: true,
		Secure:   d.Cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
	return true
}

func (d *Deps) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if !strings.Contains(req.Email, "@") || len(req.Email) < 3 || len(req.Email) > 254 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "invalid email address")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "password must be at least 8 characters")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	user, err := d.Store.CreateUser(r.Context(), store.CreateUserParams{
		Email: req.Email, PasswordHash: hash, DisplayName: strings.TrimSpace(req.DisplayName),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeError(w, http.StatusConflict, "email_taken", "an account with this email already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	if !d.startSession(w, r, user) {
		return
	}
	writeJSON(w, http.StatusCreated, toUserResponse(user))
}

func (d *Deps) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	user, err := d.Store.GetUserByEmail(r.Context(), strings.TrimSpace(strings.ToLower(req.Email)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "bad_credentials", "wrong email or password")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	ok, err := auth.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		writeError(w, http.StatusUnauthorized, "bad_credentials", "wrong email or password")
		return
	}
	if !d.startSession(w, r, user) {
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (d *Deps) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		_ = d.Store.DeleteSession(r.Context(), auth.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: d.Cfg.SecureCookies, SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (d *Deps) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, toUserResponse(currentUser(r)))
}
