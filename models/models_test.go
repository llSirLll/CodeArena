package models

import "testing"

func TestRank(t *testing.T) {
	cases := map[int]string{
		949: "Стажёр", 950: "Новичок", 1049: "Новичок", 1050: "Специалист",
		1149: "Специалист", 1150: "Эксперт", 1199: "Эксперт", 1200: "Мастер",
	}
	for rating, want := range cases {
		if got := Rank(rating); got != want {
			t.Errorf("%d: %s, ожидалось %s", rating, got, want)
		}
	}
}

func TestCheck(t *testing.T) {
	for level, reward := range []int{50, 75, 100} {
		task := Task{Level: level + 1, Answer: "SELECT"}
		ok, points := task.Check("  select ")
		if !ok || points != reward {
			t.Errorf("level %d reward %d", task.Level, points)
		}
		ok, points = task.Check("DELETE")
		if ok || points != -10*task.Level {
			t.Errorf("level %d penalty %d", task.Level, points)
		}
	}
}
