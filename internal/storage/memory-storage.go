package storage

import (
	"crypto/sha256"
	"sync"

	"github.com/kimkachailo/auth-service/internal/domain"
)

type Database struct {
	users      map[int]domain.User
	sessions   map[[32]byte]domain.Session
	lastUserID int
	umu        sync.RWMutex
	smu        sync.RWMutex
}

func NewDatabase() *Database {
	return &Database{
		users:    make(map[int]domain.User),
		sessions: make(map[[32]byte]domain.Session),
	}
}

func (d *Database) AddUser(emailAddress string, hash string, timeStamp string) (domain.User, error) {
	d.umu.Lock()
	defer d.umu.Unlock()
	for _, v := range d.users {
		if v.Email == emailAddress {
			return domain.User{}, domain.ErrEmailAlreadyExists
		}
	}
	d.lastUserID++
	d.users[d.lastUserID] = domain.User{
		ID:           d.lastUserID,
		Email:        emailAddress,
		PasswordHash: hash,
		CreatedAt:    timeStamp,
	}
	return d.users[d.lastUserID], nil
}

func (d *Database) FindUserByID(ID int) (domain.User, error) {
	d.umu.RLock()
	defer d.umu.RUnlock()
	v, ok := d.users[ID]
	if ok {
		return v, nil
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (d *Database) FindUserByEmail(emailAddress string) (domain.User, error) {
	d.umu.RLock()
	defer d.umu.RUnlock()
	for k, v := range d.users {
		if v.Email == emailAddress {
			return d.users[k], nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (d *Database) AddSession(session domain.Session) {
	d.smu.Lock()
	defer d.smu.Unlock()
	d.sessions[session.TokenHash] = session
}

func (d *Database) FindSession(token string) (domain.Session, error) {
	d.smu.RLock()
	defer d.smu.RUnlock()
	session, ok := d.sessions[sha256.Sum256([]byte(token))]
	if !ok {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	return session, nil
}

func (d *Database) DeleteSession(token string) {
	d.smu.Lock()
	defer d.smu.Unlock()
	delete(d.sessions, sha256.Sum256([]byte(token)))
}
