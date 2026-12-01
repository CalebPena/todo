package push

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"net/http"
	"os"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

type Service struct {
	db         *sql.DB
	publicKey  string
	privateKey string
	client     *http.Client
	contact    string
}

func New(db *sql.DB) (*Service, error) {
	s := &Service{db: db, contact: os.Getenv("VAPID_SUBJECT"), client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}}
	if s.contact == "" {
		s.contact = "https://github.com/CalebPena/todo"
	}
	err := db.QueryRow("SELECT public_key,private_key FROM push_config WHERE id=TRUE").Scan(&s.publicKey, &s.privateKey)
	if err == sql.ErrNoRows {
		privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
		if err != nil {
			return nil, err
		}
		if _, err := db.Exec("INSERT INTO push_config (id,public_key,private_key) VALUES (TRUE,$1,$2) ON CONFLICT (id) DO NOTHING", publicKey, privateKey); err != nil {
			return nil, err
		}
		err = db.QueryRow("SELECT public_key,private_key FROM push_config WHERE id=TRUE").Scan(&s.publicKey, &s.privateKey)
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	return s, nil
}

func actionToken() (string, error) {
	var bytes [32]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes[:]), nil
}

func (s *Service) snoozeMinutes(ctx context.Context, userID int) (int, error) {
	var minutes int
	err := s.db.QueryRowContext(ctx, "SELECT COALESCE((SELECT snooze_minutes FROM push_preferences WHERE user_id=$1),10)", userID).Scan(&minutes)
	return minutes, err
}
