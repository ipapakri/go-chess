package gateway

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ChessClaims represents the JWT claims for chess game authentication
type ChessClaims struct {
	Sub    string `json:"sub"`    // user identifier
	GameID string `json:"gameId"` // game identifier
	Seat   string `json:"seat"`   // "white", "black", or "spectator"
	Role   string `json:"role"`   // "player" or "spectator"
	jwt.RegisteredClaims
}

// JWTManager handles JWT generation and validation
type JWTManager struct {
	secretKey []byte
	issuer    string
	audience  string
}

// NewJWTManager creates a new JWTManager
func NewJWTManager(secretKey string, issuer string, audience string) *JWTManager {
	return &JWTManager{
		secretKey: []byte(secretKey),
		issuer:    issuer,
		audience:  audience,
	}
}

// GenerateToken creates a new JWT token for a user joining a game
func (m *JWTManager) GenerateToken(userID, gameID, seat, role string, duration time.Duration) (string, error) {
	claims := ChessClaims{
		Sub:    userID,
		GameID: gameID,
		Seat:   seat,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Audience:  jwt.ClaimStrings{m.audience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secretKey)
}

// ValidateToken validates a JWT token and returns the claims
func (m *JWTManager) ValidateToken(tokenString string) (*ChessClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &ChessClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*ChessClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	// Verify audience
	if err := claims.verifyAudienceStrict(m.audience); err != nil {
		return nil, err
	}

	// Verify issuer
	if err := claims.verifyIssuerStrict(m.issuer); err != nil {
		return nil, err
	}

	return claims, nil
}

// CanMakeMove checks if the user is authorized to make a move
func (claims *ChessClaims) CanMakeMove(gameID, currentTurn string) error {
	// Verify game ID matches
	if claims.GameID != gameID {
		return fmt.Errorf("token is for game %s, but move is for game %s", claims.GameID, gameID)
	}

	// Only players can make moves
	if claims.Role != "player" {
		return errors.New("spectators cannot make moves")
	}

	// Verify it's the player's turn
	if claims.Seat != currentTurn {
		return fmt.Errorf("it's %s's turn, but token is for %s", currentTurn, claims.Seat)
	}

	// Token is still valid (expiration already checked in ValidateToken)
	return nil
}

// verifyAudienceStrict checks audience and returns a detailed error
func (c *ChessClaims) verifyAudienceStrict(expected string) error {
	if len(c.Audience) == 0 {
		return errors.New("token has no audience claim")
	}

	for _, aud := range c.Audience {
		if aud == expected {
			return nil // Valid audience found
		}
	}

	return fmt.Errorf("token audience %v does not include expected audience '%s'",
		c.Audience, expected)
}

// verifyIssuerStrict checks issuer and returns a detailed error
func (c *ChessClaims) verifyIssuerStrict(expected string) error {
	if c.Issuer == "" {
		return errors.New("token has no issuer claim")
	}

	if c.Issuer != expected {
		return fmt.Errorf("token issuer '%s' does not match expected issuer '%s'",
			c.Issuer, expected)
	}

	return nil
}
