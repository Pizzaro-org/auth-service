package auth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"io"
	"net/http"
)

func decode(r *http.Request, v any) bool {
	d := json.NewDecoder(r.Body)
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}

func reply(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(body)
}

func RegisterAdmin(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("POST /api/auth/admin", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Username, Password string }
		if !decode(r, &in) || in.Username == "" || in.Password == "" || len(in.Password) > 72 {
			w.WriteHeader(400)
			return
		}
		var id int
		var hash string
		err := db.QueryRowContext(r.Context(), `SELECT id,"passwordHash" FROM "AdminUser" WHERE username=$1`, in.Username).Scan(&id, &hash)
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(401)
			return
		}
		if err != nil {
			w.WriteHeader(503)
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
			w.WriteHeader(401)
			return
		}
		reply(w, map[string]any{"id": id, "username": in.Username})
	})
}
