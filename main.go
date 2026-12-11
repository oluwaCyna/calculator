package main

import (
	"errors"
	"fmt"
	"github.com/fatih/color"
	"log"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	var isStrict bool
	var expression string

	// welcomeMessage := strings.Join([]string{
	// 	"Welcome to terminal basic calculator!",
	// 	"You can perform basic arithmetic operations like addition, subtraction, multiplication, and division.",
	// 	"Please enter your expressions in the format:e.g  3+5 with no spaces",
	// 	"You can use operators like +, -, *, and /. Happy calculating!",
	// 	"Note: The calculator follows BODMAS rules for operator precedence. you can bypass this by using the --ltr flag."}, "\n")

	// fmt.Println(color.CyanString(welcomeMessage))

	operators := [4]rune{'/', '*', '+', '-'}

	if len(os.Args) < 2 {
		log.Fatal(errors.New("no expression provided"))
	}

	if len(os.Args) > 2 {
		isFlaggedCorrectly := os.Args[1] == "--ltr"
		if !isFlaggedCorrectly {
			log.Fatal(errors.New("invalid flag usage"))
		}

		if isFlaggedCorrectly {
			isStrict = false
			expression = os.Args[2]
		} else {
			expression = os.Args[1]
		}
	} else {
		isStrict = true
		expression = os.Args[1]
	}

	slicedExpression, usedOperator := normalizeExpression(expression, operators)
	fmt.Println(slicedExpression)

	result, err := calc(isStrict, slicedExpression, usedOperator)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(color.GreenString(fmt.Sprintf("Result: %v", result)))
}

func normalizeExpression(expression string, operators [4]rune) ([]string, []string) {
	slicedExpression := make([]string, 0)
	usedOperator := make([]string, 0)
	digit := ""

	for index, ch := range expression {
		if unicode.IsDigit(ch) {
			digit += string(ch)
			if index == len(expression)-1 {
				slicedExpression = append(slicedExpression, digit)
			}
		} else if strings.ContainsRune(string(operators[:]), ch) {
			slicedExpression = append(slicedExpression, digit, string(ch))
			usedOperator = append(usedOperator, string(ch))
			digit = ""
		}
	}
	return slicedExpression, usedOperator
}

func calc(isStrict bool, slicedExpression []string, usedOperator []string) (float64, error) {
	if isStrict {
		switch {
		case strings.ContainsRune(strings.Join(usedOperator, ""), '/'):
			return runCalculation(isStrict, slicedExpression, usedOperator, '/')
		case strings.ContainsRune(strings.Join(usedOperator, ""), '*'):
			return runCalculation(isStrict, slicedExpression, usedOperator, '*')
		case strings.ContainsRune(strings.Join(usedOperator, ""), '+') || strings.ContainsRune(strings.Join(usedOperator, ""), '-'):
			plusIndex := findOperatorIndex(slicedExpression, '+')
			minusIndex := findOperatorIndex(slicedExpression, '-')
			if plusIndex == -1 || (minusIndex != -1 && minusIndex < plusIndex) {
				return runCalculation(isStrict, slicedExpression, usedOperator, '-')
			}

			return runCalculation(isStrict, slicedExpression, usedOperator, '+')
		default:
			return 0, errors.New("invalid operator")
		}
	} else {
		return runCalculation(isStrict, slicedExpression, usedOperator, rune(usedOperator[0][0]))
	}
}

func findOperatorIndex(slicedExpression []string, operator rune) int {
	for index, ch := range slicedExpression {
		if ch == string(operator) {
			return index
		}
	}
	return -1
}

func runCalculation(isStrict bool, slicedExpression []string, usedOperator []string, operator rune) (float64, error) {
	operatorIndex := findOperatorIndex(slicedExpression, operator)
	left, right, err := findOperands(slicedExpression, operatorIndex)
	if err != nil {
		return 0, err
	}

	var result float64
	switch operator {
	case '+':
		result = add(float64(left), float64(right))
	case '-':
		result = subtract(float64(left), float64(right))
	case '*':
		result = multiply(float64(left), float64(right))
	case '/':
		result = divide(float64(left), float64(right))
	default:
		return 0, errors.New("invalid operator")
	}

	slicedExpression = reBuildExpression(slicedExpression, operatorIndex, result)
	usedOperator = rebuildOperatorUsed(usedOperator, operator)

	if len(slicedExpression) == 1 {
		return strconv.ParseFloat(slicedExpression[0], 64)
	} else {
		return calc(isStrict, slicedExpression, usedOperator)
	}
}

func findOperands(slicedExpression []string, operatorIndex int) (float64, float64, error) {
	if operatorIndex == -1 || operatorIndex == 0 || operatorIndex == len(slicedExpression)-1 {
		return 0, 0, errors.New("invalid expression")
	}

	left, err := strconv.ParseFloat(slicedExpression[operatorIndex-1], 64)
	if err != nil {
		return 0, 0, err
	}

	right, err := strconv.ParseFloat(slicedExpression[operatorIndex+1], 64)
	if err != nil {
		return 0, 0, err
	}
	return left, right, nil
}

func reBuildExpression(slicedExpression []string, operatorIndex int, result float64) []string {
	newSlicedExpression := make([]string, 0)
	slicedExpression[operatorIndex-1] = strconv.FormatFloat(result, 'f', 2, 64)
	newSlicedExpression = append(slicedExpression[:operatorIndex], slicedExpression[operatorIndex+2:]...)
	fmt.Println(newSlicedExpression)
	return newSlicedExpression
}

func rebuildOperatorUsed(usedOperator []string, operator rune) []string {
	operatorIndex := findOperatorIndex(usedOperator, operator)
	return append(usedOperator[:operatorIndex], usedOperator[operatorIndex+1:]...)
}

func add(a, b float64) float64 {
	return a + b
}
func subtract(a, b float64) float64 {
	return a - b
}
func multiply(a, b float64) float64 {
	return a * b
}
func divide(a, b float64) float64 {
	if b == 0 {
		panic("division by zero")
	}
	return a / b
}
