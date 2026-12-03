package services

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/AppakGQ/library-management-api/internal/models"
)

const testSecret = "unit-secret-unit-secret-unit-secret-1"

func TestJWTContainsUserRoleAndExpiry(t *testing.T) {
	tm := NewTokenManager(testSecret, 15*time.Minute)
	token, exp, err := tm.Generate(&models.User{ID: 42, Role: models.RoleAdmin})
	if err != nil {
		t.Fatal(err)
	}
	c, err := tm.Parse(token)
	if err != nil {
		t.Fatalf("валидный токен отклонён: %v", err)
	}
	if c.UserID != 42 || c.Role != models.RoleAdmin || c.Subject != "42" {
		t.Fatalf("неверные claims: %+v", c)
	}
	if d := c.ExpiresAt.Time.Sub(exp); d > time.Second || d < -time.Second {
		t.Fatalf("exp не совпадает")
	}
}

func TestJWTRejectsExpiredForeignAndNoneAlg(t *testing.T) {
	tm := NewTokenManager(testSecret, time.Hour)
	expired, _, _ := tm.GenerateWithTTL(1, models.RoleUser, -time.Second)
	if _, err := tm.Parse(expired); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("ожидалась ErrTokenExpired, получено %v", err)
	}
	foreign, _, _ := NewTokenManager("other-secret-other-secret-other-1234", time.Hour).GenerateWithTTL(1, models.RoleAdmin, time.Hour)
	if _, err := tm.Parse(foreign); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("чужая подпись должна отклоняться, получено %v", err)
	}
	none := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{UserID: 1, Role: models.RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{Issuer: TokenIssuer, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}})
	s, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := tm.Parse(s); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("alg=none должен отклоняться, получено %v", err)
	}
}

func TestPasswordIsStoredAsBcryptHash(t *testing.T) {
	hash, err := HashPassword("Secret123!", bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if hash == "Secret123!" || !strings.HasPrefix(hash, "$2a$") {
		t.Fatalf("ожидался bcrypt-хеш, получено %q", hash)
	}
	if !CheckPassword(hash, "Secret123!") || CheckPassword(hash, "wrong-pass") {
		t.Fatal("проверка пароля работает неверно")
	}
}

func TestValidation(t *testing.T) {
	for email, ok := range map[string]bool{"a@b.kz": true, "bad": false, "a@b": false, "@b.kz": false, "a@@b.kz": false} {
		if IsValidEmail(email) != ok {
			t.Errorf("IsValidEmail(%q) != %v", email, ok)
		}
	}
	if err := ValidateBookInput(&models.BookInput{Title: " ", Author: "A", Genre: "G", Year: 2000, TotalCopies: 1}); err == nil {
		t.Error("пустой title должен вызывать ошибку")
	}
	if err := validateRegister(&models.RegisterInput{Username: "ab", Email: "a@b.kz", Password: "12345678"}); err == nil {
		t.Error("короткий username должен вызывать ошибку")
	}
	in := models.LoanInput{BookID: 1, ReaderID: 1}
	if err := ValidateLoanInput(&in); err != nil || in.Days != DefaultLoanDays {
		t.Errorf("срок по умолчанию: %v %d", err, in.Days)
	}
	if AvailabilityPercent(1, 3) != 33.33 || AvailabilityPercent(0, 0) != 0 {
		t.Error("AvailabilityPercent считает неверно")
	}
}
