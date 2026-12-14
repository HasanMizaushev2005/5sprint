package trainings

import "github.com/Yandex-Practicum/tracker/internal/personaldata"

type Training struct {
	// TODO: добавить поля
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
}
