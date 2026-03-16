package main

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type calcRequest struct {
	Expression string `json:"expression"`
}

type calcResponse struct {
	Result float64 `json:"result"`
}

func main() {
	app := fiber.New()

	app.Post("/api/calc", func(c *fiber.Ctx) error {
		var req calcRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
		}

		result, err := evalExpression(req.Expression)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(calcResponse{Result: result})
	})

	if err := app.Listen(":8080"); err != nil {
		panic(err)
	}
}

func evalExpression(input string) (float64, error) {
	trimmed := strings.ReplaceAll(input, " ", "")
	if trimmed == "" {
		return 0, errors.New("empty expression")
	}

	numbers := []float64{}
	operators := []rune{}

	pushOperator := func(op rune) error {
		for len(operators) > 0 && precedence(operators[len(operators)-1]) >= precedence(op) {
			if err := applyOp(&numbers, &operators); err != nil {
				return err
			}
		}
		operators = append(operators, op)
		return nil
	}

	for i := 0; i < len(trimmed); {
		ch := trimmed[i]
		if isDigit(ch) || ch == '.' || (ch == '-' && isUnaryMinus(trimmed, i)) {
			start := i
			i++
			for i < len(trimmed) && (isDigit(trimmed[i]) || trimmed[i] == '.') {
				i++
			}
			value, err := strconv.ParseFloat(trimmed[start:i], 64)
			if err != nil {
				return 0, errors.New("invalid number")
			}
			numbers = append(numbers, value)
			continue
		}

		switch ch {
		case '+', '-', '*', '/':
			if err := pushOperator(rune(ch)); err != nil {
				return 0, err
			}
			i++
		default:
			return 0, errors.New("invalid character")
		}
	}

	for len(operators) > 0 {
		if err := applyOp(&numbers, &operators); err != nil {
			return 0, err
		}
	}

	if len(numbers) != 1 {
		return 0, errors.New("invalid expression")
	}

	result := numbers[0]
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return 0, errors.New("invalid result")
	}

	return result, nil
}

func applyOp(numbers *[]float64, operators *[]rune) error {
	if len(*numbers) < 2 || len(*operators) == 0 {
		return errors.New("invalid expression")
	}

	right := (*numbers)[len(*numbers)-1]
	left := (*numbers)[len(*numbers)-2]
	*numbers = (*numbers)[:len(*numbers)-2]

	op := (*operators)[len(*operators)-1]
	*operators = (*operators)[:len(*operators)-1]

	switch op {
	case '+':
		*numbers = append(*numbers, left+right)
	case '-':
		*numbers = append(*numbers, left-right)
	case '*':
		*numbers = append(*numbers, left*right)
	case '/':
		if right == 0 {
			return errors.New("division by zero")
		}
		*numbers = append(*numbers, left/right)
	default:
		return errors.New("invalid operator")
	}

	return nil
}

func precedence(op rune) int {
	if op == '*' || op == '/' {
		return 2
	}
	return 1
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isUnaryMinus(expr string, index int) bool {
	if expr[index] != '-' {
		return false
	}
	if index == 0 {
		return true
	}
	prev := expr[index-1]
	return prev == '+' || prev == '-' || prev == '*' || prev == '/'
}
