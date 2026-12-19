package handlers

import (
	"codearena/models"
	"net/http"
)

func (a App) profile(w http.ResponseWriter, r *http.Request, p *Page) error {
	rows, err := a.DB.Query(`SELECT to_char(created_at,'DD.MM.YYYY HH24:MI'),title,response,correct,points
 FROM submissions WHERE user_id=$1 ORDER BY id DESC`, p.Me.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var s models.Submission
		if err = rows.Scan(&s.Date, &s.Title, &s.Response, &s.Correct, &s.Points); err != nil {
			return err
		}
		p.History = append(p.History, s)
		if s.Correct {
			p.Solved++
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	p.Total = len(p.History)
	if p.Total > 0 {
		p.Accuracy = 100 * p.Solved / p.Total
	}
	return a.Views.ExecuteTemplate(w, "profile", p)
}

func (a App) loadUsers(p *Page, all bool) error {
	rows, err := a.DB.Query(`SELECT id,username,rating,role,blocked FROM users
 WHERE $1 OR (role='user' AND NOT blocked) ORDER BY rating DESC,id`, all)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var u models.User
		if err = rows.Scan(&u.ID, &u.Name, &u.Rating, &u.Role, &u.Blocked); err != nil {
			return err
		}
		p.Users = append(p.Users, u)
	}
	return rows.Err()
}
func (a App) leaders(w http.ResponseWriter, r *http.Request, p *Page) error {
	if err := a.loadUsers(p, false); err != nil {
		return err
	}
	return a.Views.ExecuteTemplate(w, "leaders", p)
}
