package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/mayandev1/aryan-api/internal/model"
)

const testSecret = "test-secret-with-at-least-32-characters!!"

type fakeUserRepo struct {
	users map[string]model.User // chave: e-mail
}

func (f *fakeUserRepo) Create(_ context.Context, name, email, hash string) (model.User, error) {
	if _, exists := f.users[email]; exists {
		return model.User{}, model.ErrEmailAlreadyExists
	}
	u := model.User{ID: "user-" + email, Name: name, Email: email, PasswordHash: hash}
	f.users[email] = u
	return u, nil
}

func (f *fakeUserRepo) CreateFirst(ctx context.Context, name, email, hash string) (model.User, error) {
	if len(f.users) > 0 {
		return model.User{}, model.ErrAuthRequired
	}
	return f.Create(ctx, name, email, hash)
}

func (f *fakeUserRepo) HasUsers(context.Context) (bool, error) { return len(f.users) > 0, nil }

func (f *fakeUserRepo) GetByEmail(_ context.Context, email string) (model.User, error) {
	u, ok := f.users[strings.ToLower(email)]
	if !ok {
		return model.User{}, model.ErrNotFound
	}
	return u, nil
}

func newTestAuthService(t *testing.T) (*AuthService, *fakeUserRepo) {
	t.Helper()
	repo := &fakeUserRepo{users: map[string]model.User{}}
	svc, err := NewAuthService(repo, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("NewAuthService: %v", err)
	}
	return svc, repo
}

func TestRegisterHashesPassword(t *testing.T) {
	svc, repo := newTestAuthService(t)

	user, err := svc.Register(context.Background(), model.RegisterInput{
		Name: "Maria", Email: "Maria@Example.com", Password: "senha-forte-123",
	}, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stored := repo.users["maria@example.com"]
	if stored.PasswordHash == "senha-forte-123" {
		t.Fatal("password stored in plain text")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("senha-forte-123")); err != nil {
		t.Errorf("stored hash does not match password: %v", err)
	}
	if user.Email != "maria@example.com" {
		t.Errorf("email = %q, want normalized", user.Email)
	}
}

func TestRegisterPasswordLength(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"7 chars", strings.Repeat("a", 7), true},
		{"8 chars", strings.Repeat("a", 8), false},
		{"72 bytes", strings.Repeat("a", 72), false},
		{"73 bytes", strings.Repeat("a", 73), true},
		// "é" ocupa 2 bytes: 37 caracteres = 74 bytes.
		{"multibyte over 72 bytes", strings.Repeat("é", 37), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newTestAuthService(t)
			_, err := svc.Register(context.Background(), model.RegisterInput{
				Name: "X", Email: "x@example.com", Password: tt.password,
			}, false)

			var valErr *model.ValidationError
			gotErr := errors.As(err, &valErr)
			if gotErr != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoginAndValidateToken(t *testing.T) {
	svc, _ := newTestAuthService(t)
	ctx := context.Background()

	if _, err := svc.Register(ctx, model.RegisterInput{Name: "Maria", Email: "maria@example.com", Password: "senha-forte-123"}, false); err != nil {
		t.Fatalf("register: %v", err)
	}

	resp, err := svc.Login(ctx, model.LoginInput{Email: "MARIA@example.com", Password: "senha-forte-123"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if resp.TokenType != "Bearer" || resp.ExpiresIn != 3600 {
		t.Errorf("token type/expires = %q/%d, want Bearer/3600", resp.TokenType, resp.ExpiresIn)
	}

	userID, err := svc.ValidateToken(resp.AccessToken)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if userID != "user-maria@example.com" {
		t.Errorf("userID = %q, want the registered user's ID", userID)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	svc, _ := newTestAuthService(t)
	ctx := context.Background()
	_, _ = svc.Register(ctx, model.RegisterInput{Name: "Maria", Email: "maria@example.com", Password: "senha-forte-123"}, false)

	for name, in := range map[string]model.LoginInput{
		"wrong password": {Email: "maria@example.com", Password: "errada-123"},
		"unknown email":  {Email: "ninguem@example.com", Password: "senha-forte-123"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Login(ctx, in)
			if !errors.Is(err, model.ErrInvalidCredentials) {
				t.Errorf("err = %v, want ErrInvalidCredentials", err)
			}
		})
	}
}

func signToken(t *testing.T, method jwt.SigningMethod, key any, claims jwt.RegisteredClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("signing: %v", err)
	}
	return s
}

func TestValidateTokenRejectsInvalidTokens(t *testing.T) {
	svc, _ := newTestAuthService(t)
	now := time.Now()
	valid := jwt.RegisteredClaims{
		Subject:   "user-1",
		Issuer:    tokenIssuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}

	expired := valid
	expired.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Minute))
	noExp := valid
	noExp.ExpiresAt = nil
	wrongIssuer := valid
	wrongIssuer.Issuer = "other-api"
	noSubject := valid
	noSubject.Subject = ""

	tests := map[string]string{
		"garbage":            "abc.def.ghi",
		"empty":              "",
		"wrong secret":       signToken(t, jwt.SigningMethodHS256, []byte("another-secret-with-32-characters!!"), valid),
		"wrong algorithm":    signToken(t, jwt.SigningMethodHS384, []byte(testSecret), valid),
		"alg none":           signToken(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"expired":            signToken(t, jwt.SigningMethodHS256, []byte(testSecret), expired),
		"without expiration": signToken(t, jwt.SigningMethodHS256, []byte(testSecret), noExp),
		"wrong issuer":       signToken(t, jwt.SigningMethodHS256, []byte(testSecret), wrongIssuer),
		"without subject":    signToken(t, jwt.SigningMethodHS256, []byte(testSecret), noSubject),
	}

	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := svc.ValidateToken(token); !errors.Is(err, model.ErrInvalidToken) {
				t.Errorf("err = %v, want ErrInvalidToken", err)
			}
		})
	}

	// Controle: o mesmo token com as claims válidas é aceito.
	if _, err := svc.ValidateToken(signToken(t, jwt.SigningMethodHS256, []byte(testSecret), valid)); err != nil {
		t.Errorf("valid token rejected: %v", err)
	}
}

func TestRegisterAccessRule(t *testing.T) {
	ctx := context.Background()
	in := func(email string) model.RegisterInput {
		return model.RegisterInput{Name: "U", Email: email, Password: "senha-forte-123"}
	}

	svc, _ := newTestAuthService(t)

	// Sistema vazio: o primeiro usuário entra sem login.
	if _, err := svc.Register(ctx, in("first@example.com"), false); err != nil {
		t.Fatalf("first user without login: %v", err)
	}

	// Já existe usuário: sem login é recusado.
	if _, err := svc.Register(ctx, in("second@example.com"), false); !errors.Is(err, model.ErrAuthRequired) {
		t.Fatalf("second user without login: err = %v, want ErrAuthRequired", err)
	}

	// Com login, o cadastro funciona.
	if _, err := svc.Register(ctx, in("second@example.com"), true); err != nil {
		t.Fatalf("second user with login: %v", err)
	}
}
