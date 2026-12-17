package httpapi

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

const sessionCookie = "sidenotes_session"
const csrfCookie = "sidenotes_csrf"

type authUser struct {
	ID          int64  `json:"id"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	TOTPEnabled bool   `json:"totpEnabled"`
	SessionID   string `json:"-"`
	CSRFHash    []byte `json:"-"`
}
type authContextKey struct{}
type loginAttempt struct {
	Count   int
	ResetAt time.Time
}
type loginLimiter struct {
	mu       sync.Mutex
	attempts map[string]loginAttempt
}

func newLoginLimiter() *loginLimiter { return &loginLimiter{attempts: map[string]loginAttempt{}} }
func (l *loginLimiter) allowed(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	a := l.attempts[key]
	if now.After(a.ResetAt) {
		a = loginAttempt{ResetAt: now.Add(15 * time.Minute)}
	}
	if a.Count >= 8 {
		return false
	}
	a.Count++
	l.attempts[key] = a
	return true
}
func (l *loginLimiter) clear(key string) { l.mu.Lock(); delete(l.attempts, key); l.mu.Unlock() }

func EnsureInitialAdmin(ctx context.Context, db *pgxpool.Pool, email, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" && password == "" {
		return nil
	}
	if email == "" || len(password) < 12 {
		return errors.New("ADMIN_INITIAL_EMAIL and an ADMIN_INITIAL_PASSWORD of at least 12 characters must be supplied together")
	}
	var exists bool
	if err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE role='admin')`).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `INSERT INTO users(email,password_hash,role) VALUES($1,$2,'admin') ON CONFLICT(email) DO NOTHING`, email, hash)
	return err
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	ip := r.RemoteAddr
	if !a.loginLimit.allowed(ip) {
		writeError(w, http.StatusTooManyRequests, "too many login attempts; try again later")
		return
	}
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		TOTP     string `json:"totp"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	var user authUser
	var passwordHash string
	var encrypted []byte
	var disabled bool
	err := a.db.QueryRow(r.Context(), `SELECT id,email,role,password_hash,totp_secret_encrypted,disabled FROM users WHERE email=$1`, input.Email).Scan(&user.ID, &user.Email, &user.Role, &passwordHash, &encrypted, &disabled)
	if err != nil || disabled || !verifyPassword(input.Password, passwordHash) {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if len(encrypted) > 0 {
		secret, err := a.decryptSecret(encrypted)
		if err != nil || !validateTOTP(string(secret), input.TOTP, time.Now()) {
			writeError(w, http.StatusUnauthorized, "invalid authenticator code")
			return
		}
		user.TOTPEnabled = true
	}
	token, err := randomToken(32)
	if err != nil {
		writeError(w, 500, "could not create session")
		return
	}
	csrf, err := randomToken(32)
	if err != nil {
		writeError(w, 500, "could not create session")
		return
	}
	sessionID, err := randomUUID()
	if err != nil {
		writeError(w, 500, "could not create session")
		return
	}
	expires := time.Now().Add(7 * 24 * time.Hour)
	_, _ = a.db.Exec(r.Context(), `DELETE FROM sessions WHERE expires_at<=now()`)
	_, err = a.db.Exec(r.Context(), `INSERT INTO sessions(id,user_id,token_hash,csrf_token_hash,expires_at,ip_address,user_agent) VALUES($1,$2,$3,$4,$5,$6,$7)`, sessionID, user.ID, tokenDigest(token), tokenDigest(csrf), expires, ip, truncate(r.UserAgent(), 500))
	if err != nil {
		writeError(w, 500, "could not create session")
		return
	}
	a.loginLimit.clear(ip)
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: token, Path: "/", HttpOnly: true, Secure: a.config.SecureCookies, SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: 604800})
	http.SetCookie(w, &http.Cookie{Name: csrfCookie, Value: csrf, Path: "/", HttpOnly: false, Secure: a.config.SecureCookies, SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: 604800})
	writeJSON(w, http.StatusOK, map[string]any{"user": user, "csrfToken": csrf})
}

func (a *API) withSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		var user authUser
		var encrypted []byte
		err = a.db.QueryRow(r.Context(), `SELECT u.id,u.email,u.role,s.id::text,s.csrf_token_hash,u.totp_secret_encrypted FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at>now() AND NOT u.disabled`, tokenDigest(cookie.Value)).Scan(&user.ID, &user.Email, &user.Role, &user.SessionID, &user.CSRFHash, &encrypted)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		user.TOTPEnabled = len(encrypted) > 0
		_, _ = a.db.Exec(r.Context(), `UPDATE sessions SET last_seen_at=now() WHERE id=$1`, user.SessionID)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), authContextKey{}, user)))
	})
}

func (a *API) requireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		user, ok := r.Context().Value(authContextKey{}).(authUser)
		if !ok {
			writeError(w, 401, "authentication required")
			return
		}
		cookie, err := r.Cookie(csrfCookie)
		provided := r.Header.Get("X-CSRF-Token")
		if err != nil || provided == "" || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(provided)) != 1 || subtle.ConstantTimeCompare(tokenDigest(provided), user.CSRFHash) != 1 {
			writeError(w, http.StatusForbidden, "invalid CSRF token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *API) sessionInfo(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(authContextKey{}).(authUser)
	writeJSON(w, 200, map[string]any{"user": user})
}
func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(authContextKey{}).(authUser)
	_, _ = a.db.Exec(r.Context(), `DELETE FROM sessions WHERE id=$1`, user.SessionID)
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.config.SecureCookies, SameSite: http.SameSiteStrictMode})
	http.SetCookie(w, &http.Cookie{Name: csrfCookie, Value: "", Path: "/", MaxAge: -1, Secure: a.config.SecureCookies, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) setupTOTP(w http.ResponseWriter, r *http.Request) {
	if a.config.AppSecret == "" {
		writeError(w, 503, "APP_SECRET is required for two-factor authentication")
		return
	}
	user := r.Context().Value(authContextKey{}).(authUser)
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		writeError(w, 500, "could not create authenticator secret")
		return
	}
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	encrypted, err := a.encryptSecret([]byte(secret))
	if err != nil {
		writeError(w, 500, "could not protect authenticator secret")
		return
	}
	_, err = a.db.Exec(r.Context(), `UPDATE users SET totp_pending_encrypted=$1 WHERE id=$2`, encrypted, user.ID)
	if err != nil {
		writeError(w, 500, "could not save authenticator secret")
		return
	}
	issuer := url.QueryEscape("旁枝 Side Notes")
	label := url.PathEscape("旁枝:" + user.Email)
	uri := fmt.Sprintf("otpauth://totp/%s?secret=%s&issuer=%s", label, secret, issuer)
	writeJSON(w, 200, map[string]string{"secret": secret, "uri": uri})
}
func (a *API) confirmTOTP(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Code string `json:"code"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	user := r.Context().Value(authContextKey{}).(authUser)
	var encrypted []byte
	if err := a.db.QueryRow(r.Context(), `SELECT totp_pending_encrypted FROM users WHERE id=$1`, user.ID).Scan(&encrypted); err != nil || len(encrypted) == 0 {
		writeError(w, 400, "no authenticator setup is pending")
		return
	}
	secret, err := a.decryptSecret(encrypted)
	if err != nil || !validateTOTP(string(secret), input.Code, time.Now()) {
		writeError(w, 400, "invalid authenticator code")
		return
	}
	_, err = a.db.Exec(r.Context(), `UPDATE users SET totp_secret_encrypted=totp_pending_encrypted,totp_pending_encrypted=NULL WHERE id=$1`, user.ID)
	if err != nil {
		writeError(w, 500, "could not enable authenticator")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (a *API) disableTOTP(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	user := r.Context().Value(authContextKey{}).(authUser)
	var hash string
	if err := a.db.QueryRow(r.Context(), `SELECT password_hash FROM users WHERE id=$1`, user.ID).Scan(&hash); err != nil || !verifyPassword(input.Password, hash) {
		writeError(w, 401, "invalid password")
		return
	}
	_, _ = a.db.Exec(r.Context(), `UPDATE users SET totp_secret_encrypted=NULL,totp_pending_encrypted=NULL WHERE id=$1`, user.ID)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) changePassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if len(input.NewPassword) < 12 {
		writeError(w, 400, "new password must contain at least 12 characters")
		return
	}
	user := r.Context().Value(authContextKey{}).(authUser)
	var currentHash string
	if err := a.db.QueryRow(r.Context(), `SELECT password_hash FROM users WHERE id=$1`, user.ID).Scan(&currentHash); err != nil || !verifyPassword(input.CurrentPassword, currentHash) {
		writeError(w, 401, "current password is incorrect")
		return
	}
	newHash, err := hashPassword(input.NewPassword)
	if err != nil {
		writeError(w, 500, "could not protect password")
		return
	}
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		writeError(w, 500, "could not change password")
		return
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `UPDATE users SET password_hash=$1,updated_at=now() WHERE id=$2`, newHash, user.ID); err == nil {
		_, err = tx.Exec(r.Context(), `DELETE FROM sessions WHERE user_id=$1 AND id<>$2`, user.ID, user.SessionID)
	}
	if err != nil {
		writeError(w, 500, "could not change password")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		writeError(w, 500, "could not change password")
		return
	}
	w.WriteHeader(204)
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}
func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		argon2.IDKey([]byte(password), make([]byte, 16), 3, 64*1024, 2, 32)
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	expected, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
func randomToken(n int) (string, error) {
	raw := make([]byte, n)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
func randomUUID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:]), nil
}
func tokenDigest(value string) []byte { sum := sha256.Sum256([]byte(value)); return sum[:] }
func truncate(value string, max int) string {
	if len(value) > max {
		return value[:max]
	}
	return value
}
func (a *API) cipher() (cipher.AEAD, error) {
	if len(a.config.AppSecret) < 32 {
		return nil, errors.New("APP_SECRET must be at least 32 characters")
	}
	key := sha256.Sum256([]byte(a.config.AppSecret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
func (a *API) encryptSecret(value []byte) ([]byte, error) {
	gcm, err := a.cipher()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, value, nil), nil
}
func (a *API) decryptSecret(value []byte) ([]byte, error) {
	gcm, err := a.cipher()
	if err != nil {
		return nil, err
	}
	size := gcm.NonceSize()
	if len(value) < size {
		return nil, errors.New("invalid encrypted secret")
	}
	return gcm.Open(nil, value[:size], value[size:], nil)
}
func validateTOTP(secret, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return false
	}
	for offset := -1; offset <= 1; offset++ {
		if subtle.ConstantTimeCompare([]byte(totpCode(secret, now.Add(time.Duration(offset)*30*time.Second))), []byte(code)) == 1 {
			return true
		}
	}
	return false
}
func totpCode(secret string, at time.Time) string {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(secret))
	if err != nil {
		return ""
	}
	counter := uint64(at.Unix() / 30)
	msg := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		msg[i] = byte(counter)
		counter >>= 8
	}
	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(msg)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	binary := (uint32(sum[offset])&0x7f)<<24 | (uint32(sum[offset+1])&0xff)<<16 | (uint32(sum[offset+2])&0xff)<<8 | (uint32(sum[offset+3]) & 0xff)
	return fmt.Sprintf("%06d", binary%1000000)
}
