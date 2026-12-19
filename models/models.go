package models

import "strings"

type User struct {
	ID, Rating int
	Name, Role string
	Blocked    bool
}

type Category struct {
	ID   int
	Name string
}

type Task struct {
	ID, CategoryID, Level                            int
	Title, Category, Question, Kind, Options, Answer string
	Solved                                           bool
}

func (t Task) Choices() []string { return strings.Split(t.Options, "\n") }
func (t Task) Format() string {
	switch t.Kind {
	case "test":
		return "Тест"
	case "code":
		return "Чтение кода"
	default:
		return "Короткий ответ"
	}
}

type Submission struct {
	Date, Title, Response string
	Points                int
	Correct               bool
}

func Rank(rating int) string {
	switch {
	case rating < 950:
		return "Стажёр"
	case rating < 1050:
		return "Новичок"
	case rating < 1150:
		return "Специалист"
	case rating < 1200:
		return "Эксперт"
	default:
		return "Мастер"
	}
}

// Уровни 1, 2 и 3 дают соответственно 50, 75 и 100 баллов.
func (t Task) Check(response string) (bool, int) {
	if strings.EqualFold(strings.TrimSpace(response), t.Answer) {
		return true, 25 * (t.Level + 1)
	}
	return false, -10 * t.Level
}
