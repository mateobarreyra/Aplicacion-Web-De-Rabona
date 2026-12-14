package Logic

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"DeRabona/DataBase"
)

var (
	ErrCredencialesInvalidas = errors.New("usuario o contraseña incorrectos")
	ErrTokenInvalido         = errors.New("sesión inválida o expirada")
)

// Claims define el payload firmado dentro del JWT.
type Claims struct {
	Username string `json:"username"`
	Rol      string `json:"rol"`
	jwt.RegisteredClaims
}

type AuthService struct {
	Repo *DataBase.Queries
}

func jwtSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "clave_secreta_de_rabona_2026"
	}
	return []byte(secret)
}

// RegistrarUsuario hashea la contraseña con bcrypt y guarda el usuario en PostgreSQL.
func (s *AuthService) RegistrarUsuario(ctx context.Context, username, password, rol string) error {
	if rol != "admin" && rol != "usuario" {
		return errors.New("rol inválido")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.Repo.CreateUsuario(ctx, DataBase.CreateUsuarioParams{
		Username:     username,
		PasswordHash: string(hash),
		Rol:          rol,
	})
	return err
}

// Login valida las credenciales con bcrypt y devuelve un JWT firmado con HS256.
func (s *AuthService) Login(ctx context.Context, username, password string) (string, time.Time, error) {
	u, err := s.Repo.GetUsuarioByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, ErrCredencialesInvalidas
	}
	if err != nil {
		return "", time.Time{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", time.Time{}, ErrCredencialesInvalidas
	}

	expirationTime := time.Now().Add(2 * time.Hour)
	claims := &Claims{
		Username: u.Username,
		Rol:      u.Rol,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret())
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expirationTime, nil
}

// ValidarToken verifica la firma HMAC y la expiración del JWT.
func (s *AuthService) ValidarToken(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	tkn, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de firma inesperado: %v", token.Header["alg"])
		}
		return jwtSecret(), nil
	})
	if err != nil || !tkn.Valid {
		return nil, ErrTokenInvalido
	}
	return claims, nil
}

// SeedUsuarios crea el usuario administrador por defecto si aún no existe.
func (s *AuthService) SeedUsuarios(ctx context.Context) {
	if _, err := s.Repo.GetUsuarioByUsername(ctx, "admin"); errors.Is(err, sql.ErrNoRows) {
		_ = s.RegistrarUsuario(ctx, "admin", "admin123", "admin")
	}
}
