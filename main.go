package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strings"
)

const colorRed = "\033[0;31m"
const colorBlue = "\033[34m"
const colorNone = "\033[0m"

func main() {
	var grammar = Grammar{
		rules: make(map[string]Rule),
		start: "",
	}

	scanner := bufio.NewScanner(os.Stdin)
	for true {
		scanner.Scan()
		line := scanner.Text()

		if line == "" {
			break
		}

		lex := Lexer{
			src: line,
			i:   0,
		}

		name := lex.next()
		if name.tag != RuleToken {
			panic("Expected a rule")
		}

		if lex.next().tag != IRBToken {
			panic("expected ::= ")
		}

		rule := make(Rule, 0)
		word := make(Word, 0)

		for t := lex.next(); t.tag != EndToken; t = lex.next() {
			switch t.tag {
			case RuleToken:
				panic("Not allowed")
			case IRBToken:
				panic("Found ::=")
			case StrToken:
				word = append(word, Terminal(t.src[1:len(t.src)-1]))
			case OptToken:
				if len(word) == 0 {
					panic("Opt is bad")
				}
				rule = append(rule, word)
				word = make(Word, 0)
			case LCTToken:
				nt := lex.next()
				if nt.tag != RuleToken {
					panic("Invalid")
				}
				word = append(word, NonTerminal(nt.src))
				if lex.next().tag != RCTToken {
					panic("Invalid")
				}
			case RCTToken:
				panic("Not allowed")
			case BadToken:
				panic("Bad Token")
			default:
				panic("unreachable")
			}
		}

		if len(word) > 0 {
			rule = append(rule, word)
		}

		if len(grammar.rules) == 0 {
			grammar.start = name.src
		}
		grammar.rules[name.src] = rule

	}

	// if len(grammar.rules) == 0 {
	// 	return
	// }

	// grammar := Grammar{
	// 	start: "S",
	// 	rules: map[string]Rule{
	// 		"S": Rule{
	// 			Word{NonTerminal("number"), Terminal(" "), NonTerminal("statement")},
	// 			Word{NonTerminal("statement")},
	// 		},
	// 		"statement": Rule{
	// 			Word{Terminal("PRINT "), NonTerminal("expr-list")},
	// 			Word{Terminal("IF "), NonTerminal("expression"), NonTerminal("relop"), Terminal(" THEN "), NonTerminal("statement")},
	// 			Word{Terminal("GOTO "), NonTerminal("expression")},
	// 			// INPUT,
	// 			// LET,
	// 			// GOSUB
	// 			// RETURN
	// 			// CLEAR
	// 			// LIST
	// 			// RUN
	// 			// END
	// 		},
	// 		"expr-list": Rule{
	// 			Word{NonTerminal("expr")},
	// 			Word{NonTerminal("expr"), Terminal(", "), NonTerminal("expr-list")},
	// 		},
	// 		"expr": Rule{
	// 			Word{NonTerminal("string")},
	// 			Word{NonTerminal("expression")},
	// 		},
	// 		"var-list": Rule{
	// 			Word{NonTerminal("var")},
	// 			Word{NonTerminal("var"), Terminal(", "), NonTerminal("var")},
	// 		},
	// 		"expression": Rule{
	// 			Word{NonTerminal("opt-sign"), NonTerminal("term")},
	// 			Word{NonTerminal("opt-sign"), NonTerminal("term"), NonTerminal("signed-term-list")},
	// 		},
	// 		"signed-term-list": Rule{
	// 			Word{NonTerminal("sign"), NonTerminal("term")},
	// 			Word{NonTerminal("signed-term-list"), NonTerminal("signed-term-list")},
	// 		},
	// 		"opt-sign": Rule{
	// 			Word{Terminal("")},
	// 			Word{NonTerminal("sign")},
	// 		},
	// 		"sign": Rule{
	// 			Word{Terminal("+")},
	// 			Word{Terminal("-")},
	// 		},
	// 		"term": Rule{
	// 			Word{NonTerminal("factor")},
	// 			Word{NonTerminal("factor"), Terminal(" * "), NonTerminal("factor")},
	// 			Word{NonTerminal("factor"), Terminal(" / "), NonTerminal("factor")},
	// 		},
	// 		"factor": Rule{
	// 			Word{NonTerminal("var")},
	// 			Word{NonTerminal("number")},
	// 			Word{Terminal("("), NonTerminal("expression"), Terminal(")")},
	// 		},
	// 		"var": Rule{
	// 			Word{Terminal("A")},
	// 			Word{Terminal("B")},
	// 			Word{Terminal("C")},
	// 			Word{Terminal("D")},
	// 			Word{Terminal("E")},
	// 			Word{Terminal("F")},
	// 			Word{Terminal("G")},
	// 			Word{Terminal("H")},
	// 			Word{Terminal("I")},
	// 			Word{Terminal("J")},
	// 			Word{Terminal("K")},
	// 			Word{Terminal("L")},
	// 			Word{Terminal("M")},
	// 			Word{Terminal("N")},
	// 			Word{Terminal("O")},
	// 			Word{Terminal("P")},
	// 			Word{Terminal("Q")},
	// 			Word{Terminal("R")},
	// 			Word{Terminal("S")},
	// 			Word{Terminal("T")},
	// 			Word{Terminal("U")},
	// 			Word{Terminal("V")},
	// 			Word{Terminal("W")},
	// 			Word{Terminal("X")},
	// 			Word{Terminal("Y")},
	// 			Word{Terminal("Z")},
	// 		},
	// 		"number": Rule{
	// 			Word{NonTerminal("digit")},
	// 			Word{NonTerminal("digit"), NonTerminal("number")},
	// 		},
	// 		"digit": Rule{
	// 			Word{Terminal("0")},
	// 			Word{Terminal("1")},
	// 			Word{Terminal("2")},
	// 			Word{Terminal("3")},
	// 			Word{Terminal("4")},
	// 			Word{Terminal("5")},
	// 			Word{Terminal("6")},
	// 			Word{Terminal("7")},
	// 			Word{Terminal("8")},
	// 			Word{Terminal("9")},
	// 		},
	// 		"relop": Rule{
	// 			Word{Terminal("<")},
	// 			Word{Terminal("<=")},
	// 			Word{Terminal("<>")},
	// 			Word{Terminal(">")},
	// 			Word{Terminal(">=")},
	// 			Word{Terminal("><")},
	// 			Word{Terminal("=")},
	// 		},
	// 		"string": Rule{Word{Terminal("\""), NonTerminal("string-content"), Terminal("\"")}},
	// 		"string-content": Rule{
	// 			Word{NonTerminal("char")},
	// 			Word{NonTerminal("char"), NonTerminal("string-content")},
	// 		},
	// 		"char": Rule{
	// 			Word{NonTerminal("var")},
	// 			Word{NonTerminal("digit")},
	// 		},
	// 	}}

	for k, v := range grammar.rules {
		fmt.Println(k, "::=", v)
	}

	fmt.Println("Random Statements")
	for i := 0; i < 10; i++ {
		fmt.Println(Random(grammar))
	}

	// var word = Word{NonTerminal(grammar.start)}

	// for HasNonTerminals(word) {
	// 	// Show the current word
	// 	fmt.Println(word)

	// 	// Show the next states
	// 	words := Next(grammar, word)
	// 	for n, w := range words {
	// 		fmt.Println(n, w)
	// 	}

	// 	// Pick one of the next states
	// 	var number uint = uint(len(words))
	// 	for number >= uint(len(words)) {
	// 		fmt.Print("Choose: ")
	// 		fmt.Scanln(&number)
	// 	}

	// 	word = words[number]
	// }

	// fmt.Println(word)
}

func CountNonTerminals(word Word) int {
	var result = 0
	for _, sym := range word {
		if !sym.IsTerminal() {
			result += 1
		}
	}
	return result
}

func Random(grammar Grammar) Word {
	var word = Word{NonTerminal(grammar.start)}

	max := 20
	var i = 0

	for HasNonTerminals(word) {
		if i > max {
			break
		}

		words := Next(grammar, word)
		index := rand.Intn(len(words))
		word = words[index]

		i += 1
	}

	return word
}

func Next(grammar Grammar, word Word) []Word {
	words := make([]Word, 0)

	for i, sym := range word {
		if sym.IsTerminal() {
			continue
		}

		wrule := word[i].(NonTerminal)
		rule := grammar.rules[string(wrule)]

		for _, opt := range rule {
			words = append(words, Substitute(i, slices.Clone(word), opt))
		}
	}

	return words
}

func Substitute(idx int, main Word, sub Word) Word {
	result := slices.Delete(main, idx, idx+1)
	for i, sym := range sub {
		result = slices.Insert(result, idx+i, sym)
	}
	return result
}

func HasNonTerminals(language []Symbol) bool {
	for _, s := range language {
		if !s.IsTerminal() {
			return true
		}
	}
	return false
}

type Symbol interface {
	IsTerminal() bool
}

type Terminal string

func (t Terminal) IsTerminal() bool {
	return true
}

type NonTerminal string

func (nt NonTerminal) IsTerminal() bool {
	return false
}

type Word []Symbol

func (w Word) String() string {
	var b strings.Builder
	for _, sym := range w {
		switch s := sym.(type) {
		case NonTerminal:
			b.WriteString(colorRed)
			b.WriteString("<")
			b.WriteString(string(s))
			b.WriteString(">")
			b.WriteString(colorNone)
		case Terminal:
			b.WriteString(string(s))
		}
	}
	return b.String()
}

type Rule []Word

func (r Rule) String() string {
	var b strings.Builder
	for i, word := range r {
		if i > 0 {
			b.WriteString(colorBlue)
			b.WriteString(" | ")
			b.WriteString(colorNone)
		}
		b.WriteString(word.String())
	}
	return b.String()
}

type Grammar struct {
	start string
	rules map[string]Rule
}

type TokenTag int

type Token struct {
	tag TokenTag
	src string
}

const (
	RuleToken TokenTag = iota
	IRBToken
	StrToken
	OptToken
	LCTToken
	RCTToken
	BadToken
	EndToken
)

type Lexer struct {
	src string
	i   int
}

func (l *Lexer) next() Token {
	if l.i >= len(l.src) {
		return Token{
			tag: EndToken,
			src: "",
		}
	}
	for l.src[l.i] == ' ' {
		l.i += 1
	}

	if l.i >= len(l.src) {
		return Token{
			tag: EndToken,
			src: "",
		}
	}

	start := l.i
	char := l.src[l.i]
	var tag = BadToken

	switch {
	case char == ':':
		// Just guess for now lmao
		// l.src[l.i + 1] == ':'
		// l.src[l.i + 2] == '='
		l.i += 3
		tag = IRBToken
	case char == '"':
		tag = StrToken
		l.i += 1
		for l.src[l.i] != '"' {
			l.i += 1
		}
		l.i += 1
	case char == '|':
		tag = OptToken
		l.i += 1
	case (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z'):
		tag = RuleToken
		l.i += 1
	loop:
		for l.i < len(l.src) {
			c := l.src[l.i]
			switch {
			case (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'):
				l.i += 1
			default:
				break loop
			}
		}
	case char == '<':
		tag = LCTToken
		l.i += 1
	case char == '>':
		tag = RCTToken
		l.i += 1
	default:
		tag = BadToken
	}

	return Token{
		tag: tag,
		src: l.src[start:l.i],
	}
}
