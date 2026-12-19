package handlers

import (
	"codearena/models"
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type App struct {
	DB    *sql.DB
	Views *template.Template
}

// Данные для HTML. Заполняем только нужные для текущей страницы поля.
type Page struct {
	Me                                         models.User
	Categories                                 []models.Category
	Tasks                                      []models.Task
	Task                                       models.Task
	Category                                   models.Category
	Users                                      []models.User
	History                                    []models.Submission
	Solved, Total, Accuracy, CategoryID, Level int
	Message                                    string
}

type action func(http.ResponseWriter, *http.Request, *Page) error

func (a App) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", a.guard("", a.catalog))
	mux.HandleFunc("GET /leaders", a.guard("", a.leaders))
	mux.HandleFunc("GET /login", a.guard("", a.login))
	mux.HandleFunc("POST /login", a.guard("", a.login))
	mux.HandleFunc("GET /register", a.guard("", a.register))
	mux.HandleFunc("POST /register", a.guard("", a.register))
	mux.HandleFunc("POST /logout", a.guard("user", a.logout))
	mux.HandleFunc("GET /profile", a.guard("user", a.profile))
	mux.HandleFunc("GET /task/{id}", a.guard("user", a.task))
	mux.HandleFunc("POST /task/{id}", a.guard("user", a.submit))
	mux.HandleFunc("GET /admin", a.guard("admin", a.admin))
	mux.HandleFunc("POST /admin/category", a.guard("admin", a.saveCategory))
	mux.HandleFunc("POST /admin/task", a.guard("admin", a.saveTask))
	mux.HandleFunc("POST /admin/delete/{kind}/{id}", a.guard("admin", a.remove))
	mux.HandleFunc("POST /admin/block/{id}", a.guard("admin", a.block))
}

// Проверяем права на сервере для каждого защищённого запроса.
func (a App) guard(access string, next action) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; form-action 'self'; base-uri 'none'")
		if r.Host != "127.0.0.1:18089" && r.Host != "localhost:18089" {
			http.Error(w, "Открой http://127.0.0.1:18089", 403)
			return
		}
		if r.Method == "POST" {
			r.Body = http.MaxBytesReader(w, r.Body, 65536)
			if r.ParseForm() != nil {
				http.Error(w, "Проверь размер формы", 400)
				return
			}
		}
		p := &Page{}
		if c, err := r.Cookie("arena"); err == nil {
			err = a.DB.QueryRow(`SELECT u.id,u.username,u.role,u.rating FROM users u
 JOIN sessions s ON u.id=s.user_id WHERE s.token=$1 AND s.expires_at>now() AND NOT u.blocked`, c.Value).Scan(&p.Me.ID, &p.Me.Name, &p.Me.Role, &p.Me.Rating)
			if err != nil && err != sql.ErrNoRows {
				failure(w, err)
				return
			}
		}
		if access != "" && p.Me.ID == 0 {
			http.Redirect(w, r, "/login", 303)
			return
		}
		if access == "admin" && p.Me.Role != "admin" {
			http.Error(w, "Только для администратора", 403)
			return
		}
		if err := next(w, r, p); err != nil {
			if err == sql.ErrNoRows {
				http.NotFound(w, r)
				return
			}
			failure(w, err)
		}
	}
}

func failure(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, "Ошибка сервера. Подробности в консоли.", 500)
}
func number(s string) int                      { n, _ := strconv.Atoi(s); return n }
func field(r *http.Request, key string) string { return strings.TrimSpace(r.PostFormValue(key)) }
func redirect(w http.ResponseWriter, r *http.Request, path string) error {
	http.Redirect(w, r, path, 303)
	return nil
}
func bad(w http.ResponseWriter, msg string) error { http.Error(w, msg, 400); return nil }
