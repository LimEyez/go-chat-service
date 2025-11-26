package repository

import "time"

type SessionInfo struct {
	ID               int64  //Session ID
	HashTkn          string //Хеш refresh-токена
	Expiration       int    //Время жизни токена
	Issued           int64  //Время выдачи токена
	DeviceId         string //Device id
	UserId           int64  //Device id
	HashProof        string // Хеш Device secret
	PreviosSessionID int64  // Прошлый ID session
	IsRevoked        bool   //Статус анулирования
}

type AddedSessionInfo struct {
	HashTkn          string //Хеш refresh-токена
	DeviceId         string //Device id
	UserId           int64  //Device id
	HashProof        string // Хеш Device secret
	PreviosSessionID int64  // Прошлый ID session
}

type SessionRepository struct {
	//Тут db
}

func NewSessionRepository() *SessionRepository {
	return &SessionRepository{}
}

//GetRefreshTokenInfo возвращает из бд информацию по рефреш токену
func (r *SessionRepository) GetSession(hashToken string) (SessionInfo, error) {

	// Нужно доделать !!!!!!!!!!!!!!!!!!!!!!!!!!
	return SessionInfo{
		HashTkn:    "1234",
		Expiration: int(time.Hour) * 24 * 30,
		Issued:     time.Now().Unix(),
		DeviceId:   "1",
		UserId:     1,
		HashProof:  "c1771ad95972ef1ab887140489863ede4faad7458441a3a8a4781454e368b52d",
	}, nil
}

// AddSession добавляет новую запись refresh token и возвращшает id записи
func (r *SessionRepository) AddSession(info *AddedSessionInfo) (addedSessionID int64, err error) {
	return 1, nil
}

// SetRevoked устанавливает поле revoked = true у переданного sessionID
func (r *SessionRepository) SetRevoked(sessionID int64) error {
	return nil
}
