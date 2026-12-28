package auth

import (
	"context"
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"

	"github.com/welingtonfr/distrobin/internal/core/failure"
)

var (
	ErrInvalidInput       = failure.New("invalid_user", "invalid name, email or password (password of 8 to 128 characters)", http.StatusBadRequest)
	ErrInvalidCredentials = failure.New("invalid_credentials", "incorrect email or password", http.StatusUnauthorized)
	ErrEmailTaken         = failure.New("email_taken", "email already registered", http.StatusConflict)
	ErrUserNotFound       = failure.New("user_not_found", "user not found", http.StatusNotFound)
)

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

func (i *Issuer) Issue(userID uuid.UUID) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID.String(),
		"iat": now.Unix(),
		"exp": now.Add(i.ttl).Unix(),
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

func (s *Service) Register(ctx context.Context, name, email, password string) error {
	return s.create(ctx, name, email, password, Guest)
}

func (s *Service) Bootstrap(ctx context.Context, name, email, password string) (bool, error) {
	_, total, err := s.users.List(ctx, 1, 0)
	if err != nil || total > 0 {
		return false, err
	}
	err = s.create(ctx, name, email, password, Superadmin)
	if errors.Is(err, ErrEmailTaken) {
		return false, nil
	}
	return err == nil, err
}

func (s *Service) create(ctx context.Context, name, email, password string, role Role) error {
	user, err := newUser(name, email, password, role)
	if err != nil {
		return err
	}
	if user.PasswordHash, err = argon2id.CreateHash(password, argon2id.DefaultParams); err != nil {
		return err
	}
	return s.users.Create(ctx, user)
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	if len(password) > maxPassword {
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
	return s.issuer.Issue(user.ID)
}

func (s *Service) Me(ctx context.Context, token string) (User, error) {
	userID, err := s.issuer.Parse(token)
	if err != nil {
		return User{}, failure.Unauthenticated
	}
	user, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, ErrUserNotFound) {
		return User{}, failure.Unauthenticated
	}
	return user, err
}
