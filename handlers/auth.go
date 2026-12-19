package handlers

import (
	"crypto/rand"
	"database/sql"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"unicode/utf8"
)

func (a App) register(w http.ResponseWriter, r *http.Request, p *Page) error {
	if r.Method == "POST" {
		name := field(r, "username")
		password := r.PostFormValue("password")
		if name == "" || utf8.RuneCountInString(name) > 32 || len(password) < 8 || len(password) > 72 {
			p.Message = "Укажи имя до 32 символов и пароль длиной 8–72 байта."
		} else {
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			result, err := a.DB.Exec("INSERT INTO users(username,password_hash) VALUES($1,$2) ON CONFLICT DO NOTHING", name, string(hash))
			if err != nil {
				return err
			}
			count, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if count == 1 {
				return redirect(w, r, "/login?new=1")
			}
			p.Message = "Это имя уже занято."
		}
	}
	return a.Views.ExecuteTemplate(w, "register", p)
}

func (a App) login(w http.ResponseWriter, r *http.Request, p *Page) error {
	if r.URL.Query().Get("new") == "1" {
		p.Message = "Аккаунт создан. Теперь войди."
	}
	if r.Method == "POST" {
		var id int
		var hash string
		err := a.DB.QueryRow("SELECT id,password_hash FROM users WHERE username=$1 AND NOT blocked", field(r, "username")).Scan(&id, &hash)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if err == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.PostFormValue("password"))) == nil {
			token := rand.Text()
			_, err = a.DB.Exec("INSERT INTO sessions(token,user_id,expires_at) VALUES($1,$2,now()+interval '8 hours')", token, id)
			if err != nil {
				return err
			}
			http.SetCookie(w, &http.Cookie{Name: "arena", Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 28800})
			return redirect(w, r, "/")
		}
		p.Message = "Проверь имя и пароль. Возможно, аккаунт заблокирован."
	}
	return a.Views.ExecuteTemplate(w, "login", p)
}

func (a App) logout(w http.ResponseWriter, r *http.Request, p *Page) error {
	c, err := r.Cookie("arena")
	if err != nil {
		return err
	}
	if _, err = a.DB.Exec("DELETE FROM sessions WHERE token=$1", c.Value); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: "arena", Path: "/", MaxAge: -1})
	return redirect(w, r, "/")
}
