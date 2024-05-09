package main

type Tokenizer struct {
	input string
	pos   int
}

func NewTokenizer(input string) *Tokenizer {
	return &Tokenizer{input: input}
}

func (t *Tokenizer) Next() Token {
	if t.pos >= len(t.input) {
		return NewToken(EOF, "")
	}

	switch t.input[t.pos] {
	case '(':
		t.pos++
		return NewToken(ParenLeft, "(")
	case ')':
		t.pos++
		return NewToken(ParenRight, ")")
	}

	start := t.pos
	for t.pos < len(t.input) && (t.input[t.pos] >= '0' && t.input[t.pos] <= '9' || t.input[t.pos] == '.') {
		t.pos++
	}

	if start != t.pos {
		return NewToken(Number, t.input[start:t.pos])
	}

	switch t.input[t.pos] {
	case '+', '-', '*', '/':
		t.pos++
		return NewToken(Operator, t.input[start:t.pos])
	}

	return NewToken(EOF, "")
}

func (t *Tokenizer) Iter() chan Token {
	c := make(chan Token)

	go func() {
		defer close(c)

		for {
			token := t.Next()
			if token.Type == EOF {
				break
			}

			c <- token
		}
	}()

	return c
}
