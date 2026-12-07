package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"v1/vacancy"
)

func ProcessAdd(store *vacancy.VacancyStore, args []string) {
	if len(args) != 3 {
		fmt.Println("Требуется формат:\n  add <компания> <грейд> <зп>")
		return
	}

	salary, err := strconv.Atoi(args[2])
	if err != nil {
		fmt.Println("Зарплата должна быть целым числом")
		return
	}

	v, err := vacancy.MakeVacancy(args[0], args[1], salary)
	if err != nil {
		if errors.Is(err, vacancy.ErrInvalidSalary) {
			fmt.Println("Зарплата должна быть положительным числом")
		}
		if errors.Is(err, vacancy.ErrUnknownGrade) {
			fmt.Println("Неизвестный грейд")
		}
		return
	}

	store.Add(v)
	fmt.Println("Вакансия добавлена!")
}

func ProcessList(store *vacancy.VacancyStore, args []string) {
	if len(args) != 0 {
		fmt.Println("Для вывода списка вакансий введите: list")
		return
	}

	vacancies := store.List()
	if len(vacancies) == 0 {
		fmt.Println("Вакансии не найдены")
		return
	}

	for _, v := range vacancies {
		fmt.Println(v.Info())
	}
}

func ProcessTop(store *vacancy.VacancyStore, args []string) {
	if len(args) != 1 {
		fmt.Println("Требуется формат:\n top <N>")
		return
	}

	n, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("Количество вакансий должно быть числом")
		return
	}

	vacancies, err := store.Top(n)
	if errors.Is(err, vacancy.ErrNegativeLimit) {
		fmt.Println("Число вакансий не может быть отрицательным")
		return
	}

	if len(vacancies) == 0 {
		fmt.Println("Вакансии не найдены")
		return
	}

	for _, v := range vacancies {
		fmt.Println(v.Info())
	}
}

func main() {
	store := vacancy.NewVacancyStore()
	fmt.Println("Программа запущена!")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}
		switch parts[0] {
		case "add":
			ProcessAdd(store, parts[1:])
		case "list":
			ProcessList(store, parts[1:])
		case "top":
			ProcessTop(store, parts[1:])
		default:
			fmt.Println("Неизвестная команда")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}
