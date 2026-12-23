package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"math/big"
	"net/http"
	"net/mail"
	"strings"
)

func digest(key []byte, email, code string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(email + "\x00" + code))
	return mac.Sum(nil)
}

func validEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s && len(s) <= 254 && s == strings.ToLower(strings.TrimSpace(s))
}

func RegisterOTP(mux *http.ServeMux, db *sql.DB, key []byte) {
	registerVerification(mux, db, key)
	mux.HandleFunc("POST /api/auth/otp/issue", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email string }
		if !decode(r, &in) || !validEmail(in.Email) {
			w.WriteHeader(400)
			return
		}
		n, err := rand.Int(rand.Reader, big.NewInt(900000))
		if err != nil {
			w.WriteHeader(503)
			return
		}
		code := fmt.Sprint(n.Int64() + 100000)
		result, err := db.ExecContext(r.Context(), `
INSERT INTO otp_codes(email,digest,expires_at)
VALUES($1,$2,now()+interval '5 minutes')
ON CONFLICT(email) DO UPDATE SET digest=excluded.digest,expires_at=excluded.expires_at,
attempts=0,issued_at=now() WHERE otp_codes.issued_at <= now()-interval '60 seconds'`, in.Email, digest(key, in.Email, code))
		if err != nil {
			w.WriteHeader(503)
			return
		}
		count, err := result.RowsAffected()
		if err != nil {
			w.WriteHeader(503)
			return
		}
		if count == 0 {
			w.WriteHeader(429)
			return
		}
		// Only the authenticated Next.js mailer receives the code.
		reply(w, map[string]string{"code": code})
	})
}
