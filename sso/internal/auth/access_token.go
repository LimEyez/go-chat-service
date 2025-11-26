package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/limeyez/go-chat-service/sso/internal/service/utils"
)

var privateKey = "thisIsPrivateToken"

type AccessToken struct {
	TokenStr    string
	ParsedToken *jwt.Token
	Payload     *jwt.MapClaims
}

// Parse разбирает access токен (jwt). Проверяет токен на валидность.
//
// Возвращает *jwt.Token и ошибку.
func (t *AccessToken) Parse() (*jwt.Token, error) {
	if t.ParsedToken != nil {
		return t.ParsedToken, nil
	} else {
		token, err := jwt.Parse(t.TokenStr, func(t *jwt.Token) (any, error) { return []byte(privateKey), nil }, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
		if err != nil {
			return nil, err
		}
		return token, nil
	}
}

// GetPayload возваращает тело access токена и ошибку
func (t *AccessToken) GetPayload() (*jwt.MapClaims, error) {
	if t.Payload != nil {
		return t.Payload, nil
	}
	decodedToken, err := t.Parse()
	if err != nil {
		return nil, fmt.Errorf("access token getPayload err: %w", err)
	}
	claims, ok := decodedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("токен не является типом AccessToken")
	}
	return &claims, nil

}

// IsExpired проверяет истекший токен или нет,возвращает ошибку
func (t *AccessToken) IsExpired() error {
	claims, err := t.GetPayload()
	if err != nil {
		return fmt.Errorf("access token IsExired err: %w", err)
	}
	//Получаем время жизни токена
	exp, ok := (*claims)["exp"].(int64)
	if !ok {
		return errors.New("проблема получения времени жизни AccessToken")
	}
	//Получаем время выдачи токена
	iat, ok := (*claims)["iat"].(int64)
	if !ok {
		return errors.New("проблема получения времени выдачи AccessToken")
	}
	//Проверка истекшего срока действия токена, если true - неактуален
	if utils.IsTokenExpired(iat, exp) {
		return jwt.ErrTokenExpired
	}
	return nil

}

// CreateAccessToken создает новый JWT access token для пользователя.
//
// userId — идентификатор пользователя, для которого создается токен.
// lifeTime — время жизни токена в секундах. (default = 30min)
//
// Возвращает AccessToken и ошибку.
func CreateAccessToken(userId int64, lifeTime int) (*AccessToken, error) {

	if userId <= 0 {
		return nil, errors.New("userId не может быть равен 0")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": userId,            //идентификатор пользователя (Subject)
			"iat": time.Now().Unix(), //Время выдачи токена (Issued At)
			"exp": lifeTime,          //Время действия токена (Expiration)
		})
	s, err := token.SignedString([]byte(privateKey))

	if err != nil {
		return nil, fmt.Errorf("access токен не может быть сгенерирован: %w", err)
	}
	return &AccessToken{TokenStr: s}, nil
}
