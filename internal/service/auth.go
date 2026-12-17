package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/mayandev1/aryan-api/internal/model"
)

const (
	minPasswordLength = 8
	// O bcrypt só considera os primeiros 72 bytes da senha; acima disso
	// recusamos, em vez de truncar silenciosamente.
	maxPasswordBytes = 72
	tokenIssuer      = "aryan-api"
	roleChoices      = "must be one of ADMIN, SALES, LOGISTICS, FINANCE"
)

// UserRepository é o que o serviço de autenticação precisa da camada de dados.
type UserRepository interface {
	Create(ctx context.Context, name, email, passwordHash string, role model.Role) (model.User, error)
	CreateFirst(ctx context.Context, name, email, passwordHash string) (model.User, error)
	HasUsers(ctx context.Context) (bool, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByID(ctx context.Context, id string) (model.User, error)
	List(ctx context.Context, limit, offset int) ([]model.User, error)
	UpdateRole(ctx context.Context, id string, role model.Role) (model.User, error)
}

// AuthService cuida de cadastro, login e validação de tokens JWT.
type AuthService struct {
	users     UserRepository
	secret    []byte
	expiresIn time.Duration
	// dummyHash é comparado quando o e-mail não existe, para que o login
	// leve o mesmo tempo nos dois casos (evita descobrir e-mails pelo tempo).
	dummyHash []byte
}

func NewAuthService(users UserRepository, secret string, expiresIn time.Duration) (*AuthService, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("generating dummy hash: %w", err)
	}
	return &AuthService{
		users:     users,
		secret:    []byte(secret),
		expiresIn: expiresIn,
		dummyHash: dummy,
	}, nil
}

// Register valida os dados, gera o hash da senha e cria o usuário.
//
// Regras de acesso:
//   - sem login (caller nil), só é possível criar o primeiro usuário do
//     sistema, que é sempre ADMIN. Caso contrário, qualquer pessoa criaria
//     uma conta e teria acesso aos dados;
//   - depois disso, só um ADMIN cadastra usuários, escolhendo o setor de cada um.
func (s *AuthService) Register(ctx context.Context, in model.RegisterInput, caller *model.Principal) (model.User, error) {
	first := caller == nil
	if !first && caller.Role != model.RoleAdmin {
		return model.User{}, model.ErrForbidden
	}
	if first {
		// Checagem barata antes do bcrypt, que é caro de propósito.
		// A checagem definitiva, sem condição de corrida, está em CreateFirst.
		hasUsers, err := s.users.HasUsers(ctx)
		if err != nil {
			return model.User{}, err
		}
		if hasUsers {
			return model.User{}, model.ErrAuthRequired
		}
	}

	var v validator
	name := normalizeName(&v, "name", in.Name)
	email := normalizeEmail(&v, "email", in.Email)

	switch {
	case len(in.Password) < minPasswordLength:
		v.add("password", fmt.Sprintf("must have at least %d characters", minPasswordLength))
	case len(in.Password) > maxPasswordBytes:
		v.add("password", fmt.Sprintf("must have at most %d bytes", maxPasswordBytes))
	}
	switch {
	case first && in.Role != "" && in.Role != model.RoleAdmin:
		v.add("role", "the first user is always ADMIN")
	case !first && !in.Role.IsValid():
		v.add("role", roleChoices)
	}
	if err := v.err(); err != nil {
		return model.User{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, fmt.Errorf("hashing password: %w", err)
	}

	if first {
		return s.users.CreateFirst(ctx, name, email, string(hash))
	}
	return s.users.Create(ctx, name, email, string(hash), in.Role)
}

// Login confere as credenciais e devolve um token JWT assinado.
func (s *AuthService) Login(ctx context.Context, in model.LoginInput) (model.TokenResponse, error) {
	user, err := s.users.GetByEmail(ctx, in.Email)
	switch {
	case errors.Is(err, model.ErrNotFound):
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(in.Password))
		return model.TokenResponse{}, model.ErrInvalidCredentials
	case err != nil:
		return model.TokenResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return model.TokenResponse{}, model.ErrInvalidCredentials
	}

	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   user.ID,
		Issuer:    tokenIssuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.expiresIn)),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return model.TokenResponse{}, fmt.Errorf("signing token: %w", err)
	}

	return model.TokenResponse{
		AccessToken: signed,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.expiresIn.Seconds()),
	}, nil
}

// ValidateToken confere assinatura, algoritmo, emissor e validade do token
// e devolve o usuário (claim "sub") com o setor atual dele.
//
// O setor é lido do banco a cada requisição, e não guardado no token: assim
// uma troca de setor vale na hora, e o token de um usuário que não existe
// mais deixa de funcionar.
func (s *AuthService) ValidateToken(ctx context.Context, tokenString string) (model.Principal, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(tokenString, &claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		// Aceitar só HS256 impede ataques que trocam o algoritmo do token.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
		// Recusa base64 não canônico (bits de sobra no último caractere),
		// para que cada assinatura tenha uma única representação aceita.
		jwt.WithStrictDecoding(),
	)
	if err != nil || !model.IsValidUUID(claims.Subject) {
		return model.Principal{}, model.ErrInvalidToken
	}

	user, err := s.users.GetByID(ctx, claims.Subject)
	switch {
	case errors.Is(err, model.ErrNotFound):
		return model.Principal{}, model.ErrInvalidToken
	case err != nil:
		return model.Principal{}, err
	}
	return model.Principal{UserID: user.ID, Role: user.Role}, nil
}

// CurrentUser devolve os dados do usuário autenticado.
func (s *AuthService) CurrentUser(ctx context.Context, id string) (model.User, error) {
	return s.users.GetByID(ctx, id)
}
