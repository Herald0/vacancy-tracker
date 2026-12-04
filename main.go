package main

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

var (
	ErrInvalidSalary      = errors.New("salary must be greater than zero")
	ErrInvalidSalaryValue = errors.New("salary must be an integer")
	ErrUnknownGrade       = errors.New("unknown grade")
	ErrInvalidLimitValue  = errors.New("limit must be an integer")
	ErrNegativeLimit      = errors.New("limit cannot be negative")
)

var grades = []string{"junior", "middle", "senior"}

type Vacancy struct {
	Company string
	Salary  int
	Grade   string
}

func (v Vacancy) PrintInfo() {
	fmt.Printf("Company: %s, Salary: %d, Grade: %s\n", v.Company, v.Salary, v.Grade)
}

func (v Vacancy) ValidateVacancy() error {
	var errs []error

	if v.Salary <= 0 {
		errs = append(errs, ErrInvalidSalary)
	}
	if !slices.Contains(grades, strings.ToLower(v.Grade)) {
		errs = append(errs, ErrUnknownGrade)
	}

	return errors.Join(errs...)
}

func ProcessAdd(company, grade, salaryStr string, vacancies *[]Vacancy) error {
	salary, err := strconv.Atoi(salaryStr)
	if err != nil {
		return ErrInvalidSalaryValue
	}
	vacancy := Vacancy{
		Company: company,
		Salary:  salary,
		Grade:   grade,
	}
	if err := vacancy.ValidateVacancy(); err != nil {
		return err
	}
	*vacancies = append(*vacancies, vacancy)
	return nil
}

func ProcessList(vacancies []Vacancy) {
	if len(vacancies) == 0 {
		fmt.Println("Вакансии не найдены")
		return
	}
	for _, v := range vacancies {
		v.PrintInfo()
	}
}

func ProcessTop(nStr string, vacancies []Vacancy) error {
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return ErrInvalidLimitValue
	}
	if n < 0 {
		return ErrNegativeLimit
	}
	if n == 0 || len(vacancies) == 0 {
		return nil
	}

	sortedVacancies := slices.SortedFunc(slices.Values(vacancies), func(a, b Vacancy) int {
		return cmp.Compare(b.Salary, a.Salary)
	})
	for i := 0; i < n && i < len(sortedVacancies); i++ {
		sortedVacancies[i].PrintInfo()
	}

	return nil
}

func main() {
	vacancies := []Vacancy{}
	fmt.Println("Программа запущена!")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}
		switch parts[0] {
		case "add":
			if len(parts) != 4 {
				fmt.Println("Требуется формат:\n  add <компания> <грейд> <зп>")
				continue
			}
			if err := ProcessAdd(parts[1], parts[2], parts[3], &vacancies); err != nil {
				if errors.Is(err, ErrInvalidSalaryValue) {
					fmt.Println("Зарплата должна быть целым числом")
				}
				if errors.Is(err, ErrInvalidSalary) {
					fmt.Println("Зарплата должна быть положительным числом")
				}
				if errors.Is(err, ErrUnknownGrade) {
					fmt.Println("Неизвестный грейд")
				}
				continue
			}
			fmt.Println("Вакансия добавлена!")
		case "list":
			if len(parts) != 1 {
				fmt.Println("Для вывода списка вакансий введите: list")
				continue
			}
			ProcessList(vacancies)
		case "top":
			if len(parts) != 2 {
				fmt.Println("Требуется формат:\n  top <N>")
				continue
			}
			if err := ProcessTop(parts[1], vacancies); err != nil {
				if errors.Is(err, ErrInvalidLimitValue) {
					fmt.Println("Количество вакансий должно быть числом")
				}
				if errors.Is(err, ErrNegativeLimit) {
					fmt.Println("Число вакансий не может быть отрицательным")
				}
			}
		default:
			fmt.Println("Неизвестная команда")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}
