package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

var operations = [3]string{"AVG", "SUM", "MED"}

func main() {
	numbersStrRaw := getStringNumbers()
	numbers, err := normalizeStrNumbers(numbersStrRaw)
	if err != nil {
		fmt.Println(err)
		return
	}

	if len(numbers) == 0 {
		fmt.Println("Ошибка: вы не ввели ни одного числа.")
		return
	}

	res, operation, err := chooseAndHandleOperation(numbers)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Результат выполнения операции %s по заданному набору чисел %v: %d\n", operation, numbers, res)
}

func normalizeStrNumbers(n string) ([]int, error) {
	numbersRaw := strings.FieldsFunc(n, func(r rune) bool {
		return r == ',' || r == ' '
	})
	numbers, err := convertStrSliceToIntSlice(numbersRaw)
	return numbers, err
}

func getStringNumbers() string {
	fmt.Println("Введите числа через запятую: ")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return scanner.Text()
	}
	return ""
}

func chooseAndHandleOperation(s []int) (int, string, error) {
	var operation string
	availableOperations := strings.Join(operations[:], ", ")
	fmt.Printf("Введите операцию. Доступные операции - %s: ", availableOperations)
	fmt.Scan(&operation)
	if !slices.Contains(operations[:], operation) {
		return 0, "", fmt.Errorf("Выбрана недопустимая операция. Доступные операции: %s", availableOperations)
	}
	if operation == operations[0] {
		// AVG
		res := calculateAVG(s)
		return res, operation, nil
	} else if operation == operations[1] {
		// SUM
		res := calculateSUM(s)
		return res, operation, nil
	} else {
		// MED
		res := calculateMED(s)
		return res, operation, nil
	}
}

func calculateAVG(numbers []int) int {
	var sum int
	for _, v := range numbers {
		sum += v
	}
	return sum / len(numbers)
}

func calculateSUM(numbers []int) int {
	var res int
	for _, v := range numbers {
		res += v
	}
	return res
}

func calculateMED(numbers []int) int {
	slLen := len(numbers)
	numbersCopy := make([]int, slLen)
	copy(numbersCopy, numbers)
	sort.Ints(numbersCopy)
	if slLen%2 == 0 {
		return (numbersCopy[slLen/2-1] + numbersCopy[slLen/2]) / 2
	}
	return numbersCopy[slLen/2]
}

func convertStrSliceToIntSlice(sliceStr []string) ([]int, error) {
	res := make([]int, len(sliceStr))
	for i, v := range sliceStr {
		num, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("Ошибка конвертации элемента %s. Содержимое ошибки: %v", v, err)
		}
		res[i] = num
	}
	return res, nil
}
