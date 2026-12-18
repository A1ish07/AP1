package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Hourly rate: %.2f | Hours: %.1f | Earned: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}
func (c *Company) ListEmployees() {
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func Run() {
	c := NewCompany()
	c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 3000})
	c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 15, HoursWorked: 80})

	if err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Carol", MonthlySalary: 2500}); err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
