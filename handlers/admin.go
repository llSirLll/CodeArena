package handlers

import (
	"errors"
	"github.com/lib/pq"
	"net/http"
	"strings"
	"unicode/utf8"
)

func (a App) admin(w http.ResponseWriter, r *http.Request, p *Page) error {
	if err := a.loadCatalog(p); err != nil {
		return err
	}
	if err := a.loadUsers(p, true); err != nil {
		return err
	}
	if id := number(r.URL.Query().Get("task")); id != 0 {
		if err := a.loadTask(p, id); err != nil {
			return err
		}
	}
	for _, c := range p.Categories {
		if c.ID == number(r.URL.Query().Get("category")) {
			p.Category = c
		}
	}
	if err := a.DB.QueryRow("SELECT count(*), count(*) FILTER(WHERE correct) FROM submissions").Scan(&p.Total, &p.Solved); err != nil {
		return err
	}
	return a.Views.ExecuteTemplate(w, "admin", p)
}

func saved(w http.ResponseWriter, r *http.Request, err error) error {
	var pg *pq.Error
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23503":
			return bad(w, "Проверь категорию. Чтобы удалить её, сначала перенеси или удали её задания.")
		case "23505":
			return bad(w, "Это название уже занято.")
		}
	}
	if err != nil {
		return err
	}
	return redirect(w, r, "/admin")
}

func (a App) saveCategory(w http.ResponseWriter, r *http.Request, p *Page) error {
	id := number(field(r, "id"))
	name := field(r, "name")
	if name == "" || utf8.RuneCountInString(name) > 60 {
		return bad(w, "Укажи название до 60 символов.")
	}
	var err error
	if id == 0 {
		_, err = a.DB.Exec("INSERT INTO categories(name) VALUES($1)", name)
	} else {
		_, err = a.DB.Exec("UPDATE categories SET name=$1 WHERE id=$2", name, id)
	}
	return saved(w, r, err)
}

func (a App) saveTask(w http.ResponseWriter, r *http.Request, p *Page) error {
	id := number(field(r, "id"))
	title, question := field(r, "title"), field(r, "question")
	answer, kind := field(r, "answer"), field(r, "kind")
	level, category := number(field(r, "level")), number(field(r, "category"))
	if title == "" || utf8.RuneCountInString(title) > 100 || question == "" || answer == "" || utf8.RuneCountInString(answer) > 200 ||
		level < 1 || level > 3 || category < 1 || (kind != "test" && kind != "short" && kind != "code") {
		return bad(w, "Проверь название, условие, ответ, формат, уровень и категорию.")
	}
	options := ""
	if kind == "test" {
		var choices []string
		found := false
		for _, line := range strings.Split(field(r, "options"), "\n") {
			choice := strings.TrimSpace(line)
			if choice == "" {
				continue
			}
			if utf8.RuneCountInString(choice) > 200 {
				return bad(w, "Вариант длиннее 200 символов.")
			}
			for _, other := range choices {
				if strings.EqualFold(choice, other) {
					return bad(w, "Варианты должны отличаться.")
				}
			}
			choices = append(choices, choice)
			if strings.EqualFold(answer, choice) {
				found = true
			}
		}
		if !found || len(choices) < 2 {
			return bad(w, "Укажи минимум два варианта и один из них впиши в поле ответа.")
		}
		options = strings.Join(choices, "\n")
	}
	var err error
	if id == 0 {
		_, err = a.DB.Exec(`INSERT INTO tasks(title,question,kind,options,answer,level,category_id)
 VALUES($1,$2,$3,$4,$5,$6,$7)`, title, question, kind, options, answer, level, category)
	} else {
		_, err = a.DB.Exec(`UPDATE tasks SET title=$1,question=$2,kind=$3,options=$4,answer=$5,level=$6,category_id=$7
 WHERE id=$8`, title, question, kind, options, answer, level, category, id)
	}
	return saved(w, r, err)
}

func (a App) remove(w http.ResponseWriter, r *http.Request, p *Page) error {
	id := number(r.PathValue("id"))
	var err error
	switch r.PathValue("kind") {
	case "task":
		_, err = a.DB.Exec("DELETE FROM tasks WHERE id=$1", id)
	case "category":
		_, err = a.DB.Exec("DELETE FROM categories WHERE id=$1", id)
	default:
		return bad(w, "Неизвестный тип")
	}
	return saved(w, r, err)
}

func (a App) block(w http.ResponseWriter, r *http.Request, p *Page) error {
	_, err := a.DB.Exec(`WITH changed AS (
 UPDATE users SET blocked=NOT blocked WHERE id=$1 AND role='user' RETURNING id)
 DELETE FROM sessions WHERE user_id IN (SELECT id FROM changed)`, number(r.PathValue("id")))
	return saved(w, r, err)
}
