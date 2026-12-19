package handlers

import (
	"codearena/models"
	"net/http"
	"strconv"
	"unicode/utf8"
)

func (a App) loadCatalog(p *Page) error {
	categories, err := a.DB.Query("SELECT id,name FROM categories ORDER BY id")
	if err != nil {
		return err
	}
	defer categories.Close()
	for categories.Next() {
		var c models.Category
		if err = categories.Scan(&c.ID, &c.Name); err != nil {
			return err
		}
		p.Categories = append(p.Categories, c)
	}
	if err = categories.Err(); err != nil {
		return err
	}
	rows, err := a.DB.Query(`SELECT t.id,t.title,t.kind,t.level,c.name,
 EXISTS(SELECT 1 FROM submissions WHERE user_id=$1 AND task_id=t.id AND correct)
 FROM tasks t JOIN categories c ON c.id=t.category_id
 WHERE ($2=0 OR c.id=$2) AND ($3=0 OR t.level=$3) ORDER BY t.level,t.id`, p.Me.ID, p.CategoryID, p.Level)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var t models.Task
		if err = rows.Scan(&t.ID, &t.Title, &t.Kind, &t.Level, &t.Category, &t.Solved); err != nil {
			return err
		}
		p.Tasks = append(p.Tasks, t)
	}
	return rows.Err()
}

func (a App) catalog(w http.ResponseWriter, r *http.Request, p *Page) error {
	p.CategoryID = number(r.URL.Query().Get("category"))
	p.Level = number(r.URL.Query().Get("level"))
	if err := a.loadCatalog(p); err != nil {
		return err
	}
	return a.Views.ExecuteTemplate(w, "catalog", p)
}

func (a App) loadTask(p *Page, id int) error {
	t := &p.Task
	return a.DB.QueryRow(`SELECT t.id,t.category_id,c.name,t.title,t.question,t.kind,t.options,t.answer,t.level,
 EXISTS(SELECT 1 FROM submissions WHERE user_id=$1 AND task_id=t.id AND correct)
 FROM tasks t JOIN categories c ON c.id=t.category_id WHERE t.id=$2`, p.Me.ID, id).Scan(
		&t.ID, &t.CategoryID, &t.Category, &t.Title, &t.Question, &t.Kind, &t.Options, &t.Answer, &t.Level, &t.Solved)
}

func (a App) task(w http.ResponseWriter, r *http.Request, p *Page) error {
	if err := a.loadTask(p, number(r.PathValue("id"))); err != nil {
		return err
	}
	if r.URL.Query().Has("result") {
		var points int
		err := a.DB.QueryRow("SELECT points FROM submissions WHERE user_id=$1 AND task_id=$2 ORDER BY id DESC LIMIT 1", p.Me.ID, p.Task.ID).Scan(&points)
		if err != nil {
			return err
		}
		p.Message = "Неверно. Изменение рейтинга " + strconv.Itoa(points) + ". Попробуй ещё раз."
		if points > 0 {
			p.Message = "Верно! +" + strconv.Itoa(points) + " к рейтингу."
		}
	}
	return a.Views.ExecuteTemplate(w, "task", p)
}

func (a App) submit(w http.ResponseWriter, r *http.Request, p *Page) error {
	response := field(r, "answer")
	if response == "" || utf8.RuneCountInString(response) > 200 {
		return bad(w, "Введи ответ до 200 символов.")
	}
	id := number(r.PathValue("id"))
	// История и рейтинг должны измениться вместе. Блокируем строку игрока
	// до завершения транзакции, чтобы два клика не дали двойную награду.
	tx, err := a.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var uid int
	err = tx.QueryRow("SELECT id FROM users WHERE id=$1 AND NOT blocked FOR UPDATE", p.Me.ID).Scan(&uid)
	if err != nil {
		return err
	}
	var t models.Task
	err = tx.QueryRow(`SELECT title,answer,level,EXISTS(SELECT 1 FROM submissions
 WHERE user_id=$1 AND task_id=$2 AND correct) FROM tasks WHERE id=$2 FOR SHARE`, uid, id).Scan(&t.Title, &t.Answer, &t.Level, &t.Solved)
	if err != nil {
		return err
	}
	if t.Solved {
		return redirect(w, r, r.URL.Path)
	}
	correct, points := t.Check(response)
	_, err = tx.Exec("INSERT INTO submissions(user_id,task_id,title,response,correct,points) VALUES($1,$2,$3,$4,$5,$6)", uid, id, t.Title, response, correct, points)
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE users SET rating=rating+$1 WHERE id=$2", points, uid)
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	return redirect(w, r, r.URL.Path+"?result=1")
}
