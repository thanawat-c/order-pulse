package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = errors.New("อีเมลหรือรหัสผ่านไม่ถูกต้อง")
	ErrInvalidToken       = errors.New("เซสชันหมดอายุหรือไม่ถูกต้อง กรุณาเข้าสู่ระบบใหม่")
)

type JWTClaims struct {
	Sub      uint   `json:"sub"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
	Iat      int64  `json:"iat"`
	Exp      int64  `json:"exp"`
}

func getJWTSecret() []byte {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if secret == "" {
		secret = "orderpulse-b2b-erp-hmac-sha256-default-key-2026"
	}
	return []byte(secret)
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// GenerateJWT creates an RFC 7519 HS256 signed JWT token.
func GenerateJWT(user models.User) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(24 * time.Hour)

	headerJSON := `{"alg":"HS256","typ":"JWT"}`
	claims := JWTClaims{
		Sub:      user.ID,
		Email:    user.Email,
		FullName: user.FullName,
		Role:     user.Role,
		Iat:      now.Unix(),
		Exp:      exp.Unix(),
	}
	claimsBytes, err := json.Marshal(claims)
	if err != nil {
		return "", time.Time{}, err
	}

	headerB64 := base64.RawURLEncoding.EncodeToString([]byte(headerJSON))
	claimsB64 := base64.RawURLEncoding.EncodeToString(claimsBytes)
	signingInput := headerB64 + "." + claimsB64

	mac := hmac.New(sha256.New, getJWTSecret())
	mac.Write([]byte(signingInput))
	sigB64 := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return fmt.Sprintf("%s.%s", signingInput, sigB64), exp, nil
}

// VerifyJWT validates the HMAC-SHA256 signature in constant time and checks token expiration.
func VerifyJWT(tokenStr string) (*JWTClaims, error) {
	parts := strings.Split(strings.TrimSpace(tokenStr), ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, getJWTSecret())
	mac.Write([]byte(signingInput))
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return nil, ErrInvalidToken
	}

	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}

	var claims JWTClaims
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if time.Now().Unix() > claims.Exp {
		return nil, ErrInvalidToken
	}

	return &claims, nil
}

type RegisterUserInput struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (s *OrderService) RegisterUser(input RegisterUserInput) (*models.User, string, time.Time, error) {
	name := strings.TrimSpace(input.FullName)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := strings.TrimSpace(input.Password)

	if name == "" {
		return nil, "", time.Time{}, errors.New("กรุณากรอกชื่อ-นามสกุล")
	}
	if email == "" || !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return nil, "", time.Time{}, errors.New("กรุณากรอกที่อยู่อีเมลให้ถูกต้อง")
	}
	if len(password) < 6 {
		return nil, "", time.Time{}, errors.New("รหัสผ่านต้องมีความยาวอย่างน้อย 6 ตัวอักษร")
	}

	// Check for duplicate email
	var count int64
	s.db.Model(&models.User{}).Where("LOWER(email) = ?", email).Count(&count)
	if count > 0 {
		return nil, "", time.Time{}, errors.New("อีเมลนี้ถูกลงทะเบียนใช้งานในระบบแล้ว กรุณาเข้าสู่ระบบ")
	}

	// Determine role: If first user in DB, promote to SUPERADMIN; otherwise default to STAFF (or requested role if valid)
	var totalUsers int64
	s.db.Model(&models.User{}).Count(&totalUsers)

	role := "STAFF"
	if totalUsers == 0 {
		role = "SUPERADMIN"
	} else if input.Role != "" {
		upperRole := strings.ToUpper(strings.TrimSpace(input.Role))
		if upperRole == "STAFF" || upperRole == "VIEWER" || upperRole == "ADMIN" || upperRole == "SUPERADMIN" {
			role = upperRole
		}
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, "", time.Time{}, fmt.Errorf("เข้ารหัสรหัสผ่านไม่สำเร็จ: %w", err)
	}

	user := models.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     name,
		Role:         role,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, "", time.Time{}, fmt.Errorf("บันทึกข้อมูลผู้ใช้ไม่สำเร็จ: %w", err)
	}

	token, exp, err := GenerateJWT(user)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	return &user, token, exp, nil
}

func (s *OrderService) AuthenticateUser(email, password string) (*models.User, string, time.Time, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	if normalizedEmail == "" || password == "" {
		return nil, "", time.Time{}, ErrInvalidCredentials
	}

	var user models.User
	if err := s.db.Where("LOWER(email) = ?", normalizedEmail).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", time.Time{}, ErrInvalidCredentials
		}
		return nil, "", time.Time{}, err
	}

	if !VerifyPassword(user.PasswordHash, password) {
		return nil, "", time.Time{}, ErrInvalidCredentials
	}

	token, exp, err := GenerateJWT(user)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	return &user, token, exp, nil
}

func (s *OrderService) GetUserByID(userID uint) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
