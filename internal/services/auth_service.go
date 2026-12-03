package services

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/repository"
)

// Claims — содержимое JWT: ID пользователя, роль и стандартные поля (exp, iat, sub, iss).
type Claims struct {
	UserID int    `json:"uid"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// TokenIssuer = "library-management-api".
const TokenIssuer = "library-management-api"

// Ошибки проверки токена.
var (
	ErrTokenExpired = errors.New("срок действия токена истёк")
	ErrTokenInvalid = errors.New("недействительный токен")
)

// TokenManager выпускает и проверяет JWT (HS256). Секрет берётся из JWT_SECRET.
type TokenManager struct {
	secret []byte
	ttl    time.Duration
}

// NewTokenManager создаёт менеджер токенов.
func NewTokenManager(secret string, ttl time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), ttl: ttl}
}

// Generate выпускает токен для пользователя.
func (m *TokenManager) Generate(u *models.User) (string, time.Time, error) {
	return m.GenerateWithTTL(u.ID, u.Role, m.ttl)
}

// GenerateWithTTL выпускает токен с заданным сроком (отрицательный — уже просроченный, для демонстрации).
func (m *TokenManager) GenerateWithTTL(userID int, role string, ttl time.Duration) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(ttl)
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(userID),
			Issuer:    TokenIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	return signed, exp, err
}

// Parse проверяет подпись, алгоритм, издателя и срок действия токена.
func (m *TokenManager) Parse(tokenString string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenString, claims,
		func(*jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // защита от alg=none
		jwt.WithIssuer(TokenIssuer),
		jwt.WithExpirationRequired(),
	)
	switch {
	case errors.Is(err, jwt.ErrTokenExpired):
		return nil, ErrTokenExpired
	case err != nil:
		return nil, ErrTokenInvalid
	case claims.UserID <= 0 || (claims.Role != models.RoleUser && claims.Role != models.RoleAdmin):
		return nil, ErrTokenInvalid
	}
	return claims, nil
}

// AuthService — регистрация, вход и данные текущего пользователя.
type AuthService struct {
	users      *repository.UserRepository
	tokens     *TokenManager
	bcryptCost int
	dummyHash  []byte
}

// NewAuthService создаёт сервис аутентификации.
func NewAuthService(users *repository.UserRepository, tokens *TokenManager) *AuthService {
	s := &AuthService{users: users, tokens: tokens, bcryptCost: bcrypt.DefaultCost}
	s.dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equalizer"), s.bcryptCost)
	return s
}

// SetBcryptCost — уменьшение стоимости bcrypt в тестах.
func (s *AuthService) SetBcryptCost(cost int) { s.bcryptCost = cost }

// Register регистрирует пользователя с ролью USER. Пароль хранится только как bcrypt-хеш.
func (s *AuthService) Register(ctx context.Context, in models.RegisterInput) (*models.User, error) {
	if err := validateRegister(&in); err != nil {
		return nil, err
	}
	hash, err := HashPassword(in.Password, s.bcryptCost)
	if err != nil {
		return nil, err
	}
	u := &models.User{Username: in.Username, Email: in.Email, PasswordHash: hash, Role: models.RoleUser}
	if err := s.users.Create(ctx, u); err != nil {
		var dup *repository.DuplicateError
		if errors.As(err, &dup) {
			if strings.Contains(dup.Constraint, "username") {
				return nil, ErrUsernameExists
			}
			return nil, ErrUserEmailExists
		}
		return nil, err
	}
	return u, nil
}

// Login проверяет учётные данные и возвращает JWT.
func (s *AuthService) Login(ctx context.Context, in models.LoginInput) (*models.LoginResult, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" || in.Password == "" {
		return nil, BadRequest("VALIDATION_ERROR", "Поля email и password обязательны")
	}
	u, err := s.users.GetByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		// сравнение с фиктивным хешем: время ответа не выдаёт, существует ли Email
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(in.Password))
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if !CheckPassword(u.PasswordHash, in.Password) {
		return nil, ErrInvalidCredentials
	}
	token, exp, err := s.tokens.Generate(u)
	if err != nil {
		return nil, err
	}
	return &models.LoginResult{AccessToken: token, TokenType: "Bearer", ExpiresAt: exp, User: *u}, nil
}

// Me возвращает текущего пользователя по ID из токена.
func (s *AuthService) Me(ctx context.Context, userID int) (*models.User, error) {
	u, err := s.users.GetByID(ctx, userID)
	return u, orNotFound(err, ErrUserNotFound)
}

// HashPassword — bcrypt-хеш пароля.
func HashPassword(password string, cost int) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	return string(h), err
}

// CheckPassword сравнивает пароль с bcrypt-хешем.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func validateRegister(in *models.RegisterInput) error {
	in.Username = strings.TrimSpace(in.Username)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	n := utf8.RuneCountInString(in.Username)
	switch {
	case n < 3 || n > 50:
		return BadRequest("VALIDATION_ERROR", "username должен содержать от 3 до 50 символов")
	case !IsValidEmail(in.Email):
		return BadRequest("VALIDATION_ERROR", "Некорректный Email")
	case len(in.Password) < 8:
		return BadRequest("VALIDATION_ERROR", "Пароль должен содержать минимум 8 символов")
	case len(in.Password) > 72: // ограничение bcrypt
		return BadRequest("VALIDATION_ERROR", "Пароль не длиннее 72 байт")
	}
	return nil
}
