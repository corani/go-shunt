package main

import "fmt"

type TokenType int

const (
	Number TokenType = iota
	Operator
	ParenLeft
	ParenRight

	EOF TokenType = -1
)

type Token struct {
	Type       TokenType
	AsString   string
	AsFloat    float64
	Precedence int
	NumArgs    int
}

func NewToken(t TokenType, s string) Token {
	var (
		f float64
		p int
		n int
	)

	switch t {
	case Number:
		fmt.Sscanf(s, "%f", &f)
	case Operator:
		switch s {
		case "+", "-":
			p, n = 1, 2
		case "*", "/":
			p, n = 2, 2
		}
	}

	return Token{Type: t, AsString: s, AsFloat: f, Precedence: p, NumArgs: n}
}

func (t Token) String() string {
	switch t.Type {
	case Number, ParenLeft, ParenRight:
		return t.AsString
	case EOF:
		return "<EOF>"
	case Operator:
		return fmt.Sprintf("%s/%d", t.AsString, t.NumArgs)
	default:
		return "<invalid>"
	}
}

func (t *Token) Float() float64 {
	return t.AsFloat
}

func (t *Token) Evaluate(stack []float64) ([]float64, error) {
	if t.Type == Number {
		return append(stack, t.AsFloat), nil
	}

	if len(stack) < t.NumArgs {
		return stack, fmt.Errorf("%w: Not enough operands", ErrEvaluate)
	}

	switch t.NumArgs {
	// Unary operators.
	case 1:
		a := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		switch t.AsString {
		case "+":
			return append(stack, a), nil
		case "-":
			return append(stack, -a), nil
		}
	// Binary operators.
	case 2:
		a, b := stack[len(stack)-2], stack[len(stack)-1]
		stack = stack[:len(stack)-2]

		switch t.AsString {
		case "+":
			return append(stack, a+b), nil
		case "-":
			return append(stack, a-b), nil
		case "*":
			return append(stack, a*b), nil
		case "/":
			return append(stack, a/b), nil
		}
	}

	return stack, nil
}
