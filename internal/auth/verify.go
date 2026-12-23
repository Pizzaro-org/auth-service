package auth

import (
	"database/sql"
	"errors"
	"net/http"
)

func registerVerification(mux *http.ServeMux, db *sql.DB, key []byte) {
	mux.HandleFunc("POST /api/auth/otp/verify", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Email, Code string }
		if !decode(r, &in) || !validEmail(in.Email) || len(in.Code) != 6 {
			w.WriteHeader(400)
			return
		}
		// A correct code exhausts the same counter as five failed attempts.
		// PostgreSQL rechecks the predicate after concurrent row updates.
		var matched bool
		err := db.QueryRowContext(r.Context(), `
UPDATE otp_codes SET attempts=CASE WHEN digest=$2 THEN 5 ELSE attempts+1 END
WHERE email=$1 AND expires_at>clock_timestamp() AND attempts<5
RETURNING digest=$2`, in.Email, digest(key, in.Email, in.Code)).Scan(&matched)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(503)
			return
		}
		if !matched {
			w.WriteHeader(401)
			return
		}
		w.WriteHeader(204)
	})
}
