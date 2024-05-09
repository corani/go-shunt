package main

import (
	"errors"
	"fmt"
)

var ErrEvaluate = errors.New("evaluation error")

// evaluate using shunting yard algorithm.
func evaluate(expr string) (float64, error) {
	t := NewTokenizer(expr)

	operators := NewStack[Token]()
	output := NewQueue[Token]()
	prev := Token{Type: ParenLeft}

	for token := range t.Iter() {
		switch token.Type {
		case Number:
			// Append numbers directly to the output.
			output.Append(token)
		case Operator:
			// Unary operators have the highest precedence.
			if prev.Type == ParenLeft || prev.Type == Operator {
				token.NumArgs = 1
				token.Precedence = 100
			}

			// Pop operators from the stack until we find an operator with lower precedence.
			for !operators.Empty() {
				top := operators.Peek()
				if top.Type != Operator || top.Precedence < token.Precedence {
					break
				}

				output.Append(top)
				operators.Pop()
			}

			operators.Push(token)
		case ParenLeft:
			// Always push left parenthesis to the operator stack as a sentinel.
			operators.Push(token)
		case ParenRight:
			// Pop operators from the stack until we find the matching left parenthesis.
			for !operators.Empty() {
				top := operators.Peek()
				if top.Type == ParenLeft {
					break
				}

				output.Append(top)
				operators.Pop()
			}

			if operators.Empty() {
				return 0, fmt.Errorf("%w: Mismatched parentheses", ErrEvaluate)
			}

			// Pop the left parenthesis sentinel.
			operators.Pop()
		}

		prev = token
	}

	// Pop any remaining operators from the stack.
	for !operators.Empty() {
		top := operators.Peek()
		if top.Type == ParenLeft || top.Type == ParenRight {
			return 0, fmt.Errorf("%w: Mismatched parentheses", ErrEvaluate)
		}

		output.Append(top)
		operators.Pop()
	}

	fmt.Println("RPN:", output)

	// Evaluate the output queue in RPN.
	var (
		stack []float64
		err   error
	)

	for token := range output.Iter() {
		stack, err = token.Evaluate(stack)
		if err != nil {
			return 0, err
		}
	}

	// The result should be the only element in the stack.
	if len(stack) != 1 {
		return 0, fmt.Errorf("%w: invalid expression, stack has %v elements",
			ErrEvaluate, len(stack))
	}

	return stack[0], nil
}
