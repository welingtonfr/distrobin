package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"uuid"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"

	"github.com/welingtonfr/distrobin/internal/core/failure"
	"github.com/welingtonfr/distrobin/internal/core/id"
)

var (
	ErrInvalidInput       = failure.New("invalid_user", "invalid name, email or password (password of 8 to 128 characters)")
	ErrInvalidCredentials = failure.New("invalid_credentials", "incorrect email or password")
	ErrEmailTaken         = failure.New("email_taken", "email already registered")
	ErrUserNotFound       = failure.New("user_not_found", "user not found")
	ErrUnauthenticated    = failure.Unauthenticated
)

type UserStore interface {
	Create(ctx context.Context, user User) error
	FindByEmail(ctx context.Context, email string) (User, error)
	FindByID(ctx context.Context, userID uuid.UUID) (User, error)
	List(ctx context.Context, limit, offset int) ([]User, int, error)
	UpdateRole(ctx context.Context, userID uuid.UUID, role Role) error
}

type Issuer struct {
	secret []byte
	ttl    time.Duration
}

func NewIssuer(secret string, ttl time.Duration) (*Issuer, error) {
	if len(secret) < 32 {
		return nil, errors.New("o segredo precisa de pelo menos 32 bytes")
	}
	return &Issuer{secret: []byte(secret), ttl: ttl}, nil
}

func (i *Issuer) Issue(userID uuid.UUID, role Role) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  userID.String(),
		"role": string(role),
		"iat":  now.Unix(),
		"exp":  now.Add(i.ttl).Unix(),
	}).SignedString(i.secret)
}

func (i *Issuer) Parse(token string) (uuid.UUID, error) {
	var claims jwt.MapClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return i.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil {
		return uuid.Nil(), err
	}
	subject, err := claims.GetSubject()
	if err != nil {
		return uuid.Nil(), err
	}
	return uuid.Parse(subject)
}

type Service struct {
	users     UserStore
	issuer    *Issuer
	dummyHash string
}

func NewService(users UserStore, issuer *Issuer) (*Service, error) {
	dummy, err := argon2id.CreateHash("dummy", argon2id.DefaultParams)
	if err != nil {
		return nil, err
	}
	return &Service{users: users, issuer: issuer, dummyHash: dummy}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *Service) Register(ctx context.Context, name, email, password string) error {
	return s.create(ctx, name, email, password, Guest)
}

// CreateSuperadmin é usado pelo cmd/seed; não há rota para ele.
func (s *Service) CreateSuperadmin(ctx context.Context, name, email, password string) error {
	return s.create(ctx, name, email, password, Superadmin)
}

func (s *Service) Bootstrap(ctx context.Context, name, email, password string) (bool, error) {
	_, total, err := s.users.List(ctx, 1, 0)
	if err != nil || total > 0 {
		return false, err
	}
	return true, s.CreateSuperadmin(ctx, name, email, password)
}

func (s *Service) create(ctx context.Context, name, email, password string, role Role) error {
	name, email = strings.TrimSpace(name), normalizeEmail(email)
	address, err := mail.ParseAddress(email)
	if name == "" || err != nil || address.Address != email || len(password) < 8 || len(password) > 128 {
		return ErrInvalidInput
	}
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return err
	}
	return s.users.Create(ctx, User{ID: id.New(), Name: name, Email: email, PasswordHash: hash, Role: role})
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	if len(password) > 128 {
		return "", ErrInvalidCredentials
	}
	user, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	found := err == nil
	if !found {
		if !errors.Is(err, ErrUserNotFound) {
			return "", err
		}
		user.PasswordHash = s.dummyHash
	}
	ok, err := argon2id.ComparePasswordAndHash(password, user.PasswordHash)
	if err != nil {
		return "", err
	}
	if !found || !ok {
		return "", ErrInvalidCredentials
	}
	return s.issuer.Issue(user.ID, user.Role)
}

// Me devolve o dono do token, lido do banco para refletir o papel atual.
func (s *Service) Me(ctx context.Context, token string) (User, error) {
	userID, err := s.issuer.Parse(token)
	if err != nil {
		return User{}, ErrUnauthenticated
	}
	user, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, ErrUserNotFound) {
		return User{}, ErrUnauthenticated
	}
	return user, err
}
