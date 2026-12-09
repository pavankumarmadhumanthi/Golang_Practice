package structs

import "fmt"

type Employee struct {
	ID         int
	Name       string
	BaseSalary float64
}

func (e Employee) Info() string {
	return fmt.Sprintf("[%d] %s", e.ID, e.Name)
}
