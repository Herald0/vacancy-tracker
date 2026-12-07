package vacancy

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	ErrInvalidSalary = errors.New("salary must be greater than zero")
	ErrUnknownGrade  = errors.New("unknown grade")
	ErrNegativeLimit = errors.New("limit cannot be negative")
)

var grades = []string{"junior", "middle", "senior"}

type Vacancy struct {
	Company string
	Salary  int
	Grade   string
}

func MakeVacancy(company, grade string, salary int) (Vacancy, error) {
	grade = strings.ToLower(grade)

	var errs []error
	if salary <= 0 {
		errs = append(errs, ErrInvalidSalary)
	}
	if !slices.Contains(grades, strings.ToLower(grade)) {
		errs = append(errs, ErrUnknownGrade)
	}

	if len(errs) > 0 {
		return Vacancy{}, errors.Join(errs...)
	}

	return Vacancy{
		Company: company,
		Salary:  salary,
		Grade:   grade,
	}, nil
}

func (v Vacancy) Info() string {
	return fmt.Sprintf("Company: %s, Salary: %d, Grade: %s", v.Company, v.Salary, v.Grade)
}

type VacancyStore struct {
	items []Vacancy
}

func NewVacancyStore() *VacancyStore {
	return &VacancyStore{}
}

func (vs *VacancyStore) Add(v Vacancy) {
	vs.items = append(vs.items, v)
}

func (vs *VacancyStore) List() []Vacancy {
	return slices.Clone(vs.items)
}

func (vs *VacancyStore) Top(n int) ([]Vacancy, error) {
	if n < 0 {
		return nil, ErrNegativeLimit
	}
	if n == 0 || len(vs.items) == 0 {
		return nil, nil
	}
	if n > len(vs.items) {
		n = len(vs.items)
	}

	sortedVacancies := slices.SortedFunc(slices.Values(vs.items), func(a, b Vacancy) int {
		return cmp.Compare(b.Salary, a.Salary)
	})

	return sortedVacancies[:n], nil
}
