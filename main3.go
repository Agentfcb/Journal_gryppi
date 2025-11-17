package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Student структура представляет студента
type Student struct {
	LastName   string
	FirstName  string
	MiddleName string
	Grades     []int
}

// NewStudent создает нового студента
func NewStudent(lastName, firstName, middleName string) *Student {
	return &Student{
		LastName:   lastName,
		FirstName:  firstName,
		MiddleName: middleName,
		Grades:     make([]int, 0),
	}
}

// AddGrade добавляет оценку студенту
func (s *Student) AddGrade(grade int) {
	s.Grades = append(s.Grades, grade)
}

// GetAverageScore вычисляет средний балл студента
func (s *Student) GetAverageScore() float64 {
	if len(s.Grades) == 0 {
		return 0.0
	}

	sum := 0
	for _, grade := range s.Grades {
		sum += grade
	}
	return float64(sum) / float64(len(s.Grades))
}

// GetFullName возвращает полное имя студента
func (s *Student) GetFullName() string {
	return fmt.Sprintf("%s %s %s", s.LastName, s.FirstName, s.MiddleName)
}

// String возвращает строковое представление студента
func (s *Student) String() string {
	average := s.GetAverageScore()
	gradesStr := make([]string, len(s.Grades))
	for i, grade := range s.Grades {
		gradesStr[i] = strconv.Itoa(grade)
	}

	return fmt.Sprintf("%s: оценки [%s], средний балл: %.2f",
		s.GetFullName(), strings.Join(gradesStr, ", "), average)
}

// Journal представляет журнал группы
type Journal struct {
	students map[string]*Student // ключ - ФИО студента
}

// NewJournal создает новый журнал
func NewJournal() *Journal {
	return &Journal{
		students: make(map[string]*Student),
	}
}

// AddStudent добавляет студента в журнал
func (j *Journal) AddStudent(student *Student) {
	key := student.GetFullName()
	j.students[key] = student
	fmt.Printf("Студент %s добавлен в журнал\n", key)
}

// AddGradeToStudent добавляет оценку студенту
func (j *Journal) AddGradeToStudent(fullName string, grade int) bool {
	student, exists := j.students[fullName]
	if !exists {
		return false
	}
	student.AddGrade(grade)
	return true
}

// FilterByAverageScore фильтрует студентов по среднему баллу
func (j *Journal) FilterByAverageScore(minScore, maxScore float64) []*Student {
	var result []*Student

	for _, student := range j.students {
		average := student.GetAverageScore()
		if average >= minScore && average <= maxScore {
			result = append(result, student)
		}
	}

	// Сортировка по среднему баллу (по убыванию)
	sort.Slice(result, func(i, j int) bool {
		return result[i].GetAverageScore() > result[j].GetAverageScore()
	})

	return result
}

// GetAllStudents возвращает всех студентов
func (j *Journal) GetAllStudents() []*Student {
	var students []*Student
	for _, student := range j.students {
		students = append(students, student)
	}

	// Сортировка по ФИО
	sort.Slice(students, func(i, j int) bool {
		return students[i].GetFullName() < students[j].GetFullName()
	})

	return students
}

// PrintAllStudents выводит всех студентов
func (j *Journal) PrintAllStudents() {
	students := j.GetAllStudents()
	if len(students) == 0 {
		fmt.Println("В журнале нет студентов")
		return
	}

	fmt.Println("\n=== ВСЕ СТУДЕНТЫ ===")
	for i, student := range students {
		fmt.Printf("%d. %s\n", i+1, student)
	}
}

// PrintStudentsWithLowScores выводит студентов с низким средним баллом
func (j *Journal) PrintStudentsWithLowScores(threshold float64) {
	lowScoreStudents := j.FilterByAverageScore(0, threshold)

	if len(lowScoreStudents) == 0 {
		fmt.Printf("\nСтудентов со средним баллом ниже %.1f не найдено\n", threshold)
		return
	}

	fmt.Printf("\n=== СТУДЕНТЫ СО СРЕДНИМ БАЛЛОМ НИЖЕ %.1f ===\n", threshold)
	for i, student := range lowScoreStudents {
		fmt.Printf("%d. %s\n", i+1, student)
	}
}

func main() {
	journal := NewJournal()
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("=== ЖУРНАЛ УСПЕВАЕМОСТИ СТУДЕНТОВ ===")

	for {
		fmt.Println("\nВыберите действие:")
		fmt.Println("1. Добавить студента")
		fmt.Println("2. Добавить оценку студенту")
		fmt.Println("3. Показать всех студентов")
		fmt.Println("4. Показать студентов с низким средним баллом (< 4.0)")
		fmt.Println("5. Выйти")
		fmt.Print("Введите номер действия: ")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			addStudent(journal, scanner)
		case "2":
			addGrade(journal, scanner)
		case "3":
			journal.PrintAllStudents()
		case "4":
			journal.PrintStudentsWithLowScores(4.0)
		case "5":
			fmt.Println("Выход из программы...")
			return
		default:
			fmt.Println("Неверный выбор. Попробуйте снова.")
		}
	}
}

func addStudent(journal *Journal, scanner *bufio.Scanner) {
	fmt.Print("Введите фамилию студента: ")
	scanner.Scan()
	lastName := scanner.Text()

	fmt.Print("Введите имя студента: ")
	scanner.Scan()
	firstName := scanner.Text()

	fmt.Print("Введите отчество студента: ")
	scanner.Scan()
	middleName := scanner.Text()

	student := NewStudent(lastName, firstName, middleName)
	journal.AddStudent(student)
}

func addGrade(journal *Journal, scanner *bufio.Scanner) {
	students := journal.GetAllStudents()
	if len(students) == 0 {
		fmt.Println("В журнале нет студентов. Сначала добавьте студентов.")
		return
	}

	fmt.Println("\nВыберите студента:")
	for i, student := range students {
		fmt.Printf("%d. %s\n", i+1, student.GetFullName())
	}

	fmt.Print("Введите номер студента: ")
	scanner.Scan()
	studentIndex, err := strconv.Atoi(scanner.Text())
	if err != nil || studentIndex < 1 || studentIndex > len(students) {
		fmt.Println("Неверный номер студента")
		return
	}

	selectedStudent := students[studentIndex-1]

	fmt.Print("Введите оценку (2-5): ")
	scanner.Scan()
	grade, err := strconv.Atoi(scanner.Text())
	if err != nil || grade < 2 || grade > 5 {
		fmt.Println("Неверная оценка. Допустимые значения: 2, 3, 4, 5")
		return
	}

	journal.AddGradeToStudent(selectedStudent.GetFullName(), grade)
	fmt.Printf("Оценка %d добавлена студенту %s\n", grade, selectedStudent.GetFullName())
}
