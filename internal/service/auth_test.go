package service

import (
	"context"
	"errors"
	"fmt"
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

func (f *fakeUserRepo) Create(_ context.Context, name, email, hash string, role model.Role) (model.User, error) {
	if _, exists := f.users[email]; exists {
		return model.User{}, model.ErrEmailAlreadyExists
	}
	id := fmt.Sprintf("00000000-0000-4000-8000-%012d", len(f.users)+1)
	u := model.User{ID: id, Name: name, Email: email, Role: role, PasswordHash: hash}
	f.users[email] = u
	return u, nil
}

func (f *fakeUserRepo) CreateFirst(ctx context.Context, name, email, hash string) (model.User, error) {
	if len(f.users) > 0 {
		return model.User{}, model.ErrAuthRequired
	}
	return f.Create(ctx, name, email, hash, model.RoleAdmin)
}

func (f *fakeUserRepo) GetByID(_ context.Context, id string) (model.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return model.User{}, model.ErrNotFound
}

func (f *fakeUserRepo) List(context.Context, int, int) ([]model.User, error) {
	users := []model.User{}
	for _, u := range f.users {
		users = append(users, u)
	}
	return users, nil
}

// UpdateRole reproduz a regra do repositório real: nunca ficar sem ADMIN.
func (f *fakeUserRepo) UpdateRole(ctx context.Context, id string, role model.Role) (model.User, error) {
	u, err := f.GetByID(ctx, id)
	if err != nil {
		return model.User{}, err
	}
	if u.Role == model.RoleAdmin && role != model.RoleAdmin {
		admins := 0
		for _, other := range f.users {
			if other.Role == model.RoleAdmin {
				admins++
			}
		}
		if admins == 1 {
			return model.User{}, model.ErrLastAdmin
		}
	}
	u.Role = role
	f.users[u.Email] = u
	return u, nil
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
	}, nil)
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
			}, nil)

			var valErr *model.ValidationError
			gotErr := errors.As(err, &valErr)
			if gotErr != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoginAndValidateToken(t *testing.T) {
	svc, repo := newTestAuthService(t)
	ctx := context.Background()

	if _, err := svc.Register(ctx, model.RegisterInput{Name: "Maria", Email: "maria@example.com", Password: "senha-forte-123"}, nil); err != nil {
		t.Fatalf("register: %v", err)
	}

	resp, err := svc.Login(ctx, model.LoginInput{Email: "MARIA@example.com", Password: "senha-forte-123"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if resp.TokenType != "Bearer" || resp.ExpiresIn != 3600 {
		t.Errorf("token type/expires = %q/%d, want Bearer/3600", resp.TokenType, resp.ExpiresIn)
	}

	principal, err := svc.ValidateToken(ctx, resp.AccessToken)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	maria := repo.users["maria@example.com"]
	if principal.UserID != maria.ID || principal.Role != model.RoleAdmin {
		t.Errorf("principal = %+v, want user %s with role ADMIN", principal, maria.ID)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	svc, _ := newTestAuthService(t)
	ctx := context.Background()
	_, _ = svc.Register(ctx, model.RegisterInput{Name: "Maria", Email: "maria@example.com", Password: "senha-forte-123"}, nil)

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
	ctx := context.Background()
	user, err := svc.Register(ctx, model.RegisterInput{Name: "Maria", Email: "maria@example.com", Password: "senha-forte-123"}, nil)
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	now := time.Now()
	valid := jwt.RegisteredClaims{
		Subject:   user.ID,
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
	notUUID := valid
	notUUID.Subject = "user-1"
	// Token legítimo de um usuário que não existe mais no banco.
	deletedUser := valid
	deletedUser.Subject = "00000000-0000-4000-8000-999999999999"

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
		"subject not a UUID": signToken(t, jwt.SigningMethodHS256, []byte(testSecret), notUUID),
		"deleted user":       signToken(t, jwt.SigningMethodHS256, []byte(testSecret), deletedUser),
	}

	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := svc.ValidateToken(ctx, token); !errors.Is(err, model.ErrInvalidToken) {
				t.Errorf("err = %v, want ErrInvalidToken", err)
			}
		})
	}

	// Controle: o mesmo token com as claims válidas é aceito.
	if _, err := svc.ValidateToken(ctx, signToken(t, jwt.SigningMethodHS256, []byte(testSecret), valid)); err != nil {
		t.Errorf("valid token rejected: %v", err)
	}
}

func TestRegisterAccessRule(t *testing.T) {
	ctx := context.Background()
	in := func(email string, role model.Role) model.RegisterInput {
		return model.RegisterInput{Name: "U", Email: email, Password: "senha-forte-123", Role: role}
	}
	admin := &model.Principal{UserID: "a", Role: model.RoleAdmin}

	svc, repo := newTestAuthService(t)

	// O primeiro usuário só pode ser ADMIN.
	if _, err := svc.Register(ctx, in("first@example.com", model.RoleSales), nil); !isFieldError(err, "role") {
		t.Fatalf("first user as SALES: err = %v, want validation error on role", err)
	}

	// Sistema vazio: o primeiro usuário entra sem login, como ADMIN.
	first, err := svc.Register(ctx, in("first@example.com", ""), nil)
	if err != nil {
		t.Fatalf("first user without login: %v", err)
	}
	if first.Role != model.RoleAdmin {
		t.Errorf("first user role = %q, want ADMIN", first.Role)
	}

	// Já existe usuário: sem login é recusado.
	if _, err := svc.Register(ctx, in("second@example.com", model.RoleSales), nil); !errors.Is(err, model.ErrAuthRequired) {
		t.Fatalf("second user without login: err = %v, want ErrAuthRequired", err)
	}

	// Logado, mas fora do setor ADMIN: proibido.
	for _, role := range []model.Role{model.RoleSales, model.RoleLogistics, model.RoleFinance} {
		caller := &model.Principal{UserID: "x", Role: role}
		if _, err := svc.Register(ctx, in("second@example.com", model.RoleSales), caller); !errors.Is(err, model.ErrForbidden) {
			t.Errorf("register by %s: err = %v, want ErrForbidden", role, err)
		}
	}

	// ADMIN precisa informar um setor válido.
	for _, role := range []model.Role{"", "BOSS"} {
		if _, err := svc.Register(ctx, in("second@example.com", role), admin); !isFieldError(err, "role") {
			t.Errorf("register with role %q: err = %v, want validation error on role", role, err)
		}
	}

	// ADMIN cadastra com o setor escolhido.
	second, err := svc.Register(ctx, in("second@example.com", model.RoleLogistics), admin)
	if err != nil {
		t.Fatalf("register by ADMIN: %v", err)
	}
	if second.Role != model.RoleLogistics || repo.users["second@example.com"].Role != model.RoleLogistics {
		t.Errorf("second user role = %q, want LOGISTICS", second.Role)
	}
}

func isFieldError(err error, field string) bool {
	var valErr *model.ValidationError
	return errors.As(err, &valErr) && valErr.Fields[field] != ""
}

func TestUserServiceUpdateRole(t *testing.T) {
	ctx := context.Background()
	repo := &fakeUserRepo{users: map[string]model.User{}}
	svc := NewUserService(repo)
	admin, _ := repo.CreateFirst(ctx, "Admin", "admin@example.com", "hash")
	seller, _ := repo.Create(ctx, "Vendedor", "seller@example.com", "hash", model.RoleSales)

	if _, err := svc.UpdateRole(ctx, seller.ID, model.UpdateRoleInput{Role: "BOSS"}); !isFieldError(err, "role") {
		t.Errorf("unknown role: err = %v, want validation error", err)
	}
	if _, err := svc.UpdateRole(ctx, admin.ID, model.UpdateRoleInput{Role: model.RoleSales}); !errors.Is(err, model.ErrLastAdmin) {
		t.Errorf("demoting the only ADMIN: err = %v, want ErrLastAdmin", err)
	}

	got, err := svc.UpdateRole(ctx, seller.ID, model.UpdateRoleInput{Role: model.RoleAdmin})
	if err != nil || got.Role != model.RoleAdmin {
		t.Fatalf("promoting to ADMIN: role = %q, err = %v", got.Role, err)
	}
	// Com dois ADMINs, um deles pode deixar de ser.
	if _, err := svc.UpdateRole(ctx, admin.ID, model.UpdateRoleInput{Role: model.RoleFinance}); err != nil {
		t.Errorf("demoting one of two ADMINs: %v", err)
	}
}
