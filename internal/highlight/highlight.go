// Package highlight bridges Chroma's SQL lexer and styles to go-prompt's
// lexer interface so that the REPL input line can be colourised live.
package highlight

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	prompt "github.com/elk-language/go-prompt"
	istrings "github.com/elk-language/go-prompt/strings"
)

// PromptLexer returns a go-prompt Lexer that tokenises SQL with Chroma and
// converts each token to a coloured go-prompt token. Falls back gracefully if
// the configured style is unknown.
func PromptLexer(styleName string) prompt.Lexer {
	return prompt.NewEagerLexer(makeLexFunc(styleName))
}

func makeLexFunc(styleName string) prompt.LexerFunc {
	style := lookupStyle(styleName)
	lexer := chroma.Coalesce(sqlLexer())

	return func(input string) []prompt.Token {
		if input == "" {
			return nil
		}
		it, err := lexer.Tokenise(nil, input)
		if err != nil {
			return nil
		}
		var (
			tokens []prompt.Token
			byteAt istrings.ByteNumber
		)
		for tok := it(); tok != chroma.EOF; tok = it() {
			length := istrings.ByteNumber(len(tok.Value))
			if length == 0 {
				continue
			}
			color := tokenColor(style, tok.Type)
			tokens = append(tokens, prompt.NewSimpleToken(
				byteAt,
				byteAt+length-1,
				prompt.SimpleTokenWithColor(color),
			))
			byteAt += length
		}
		return tokens
	}
}

func sqlLexer() chroma.Lexer {
	for _, name := range []string{"sqlite3", "sqlite", "sql", "tsql", "mysql", "postgres"} {
		if l := lexers.Get(name); l != nil {
			return l
		}
	}
	return lexers.Fallback
}

func lookupStyle(name string) *chroma.Style {
	if s := styles.Get(name); s != nil {
		return s
	}
	return styles.Fallback
}

// tokenColor maps a Chroma token type to the nearest go-prompt 16-colour value
// using the active style. Background colour is intentionally dropped — leaving
// it transparent lets the user's terminal theme shine through.
func tokenColor(style *chroma.Style, tt chroma.TokenType) prompt.Color {
	entry := style.Get(tt)
	if entry.Colour.IsSet() {
		return ansiColor(entry.Colour)
	}
	return categoryColor(tt)
}

// categoryColor provides a sensible default for token types the style does not
// cover explicitly.
func categoryColor(tt chroma.TokenType) prompt.Color {
	switch tt.Category() {
	case chroma.Keyword:
		return prompt.Yellow
	case chroma.Name:
		switch tt {
		case chroma.NameFunction, chroma.NameBuiltin, chroma.NameBuiltinPseudo:
			return prompt.Cyan
		case chroma.NameVariable, chroma.NameVariableAnonymous, chroma.NameVariableClass,
			chroma.NameVariableGlobal, chroma.NameVariableInstance, chroma.NameVariableMagic:
			return prompt.Green
		}
		return prompt.White
	case chroma.Literal:
		switch tt.SubCategory() {
		case chroma.LiteralString:
			return prompt.Green
		case chroma.LiteralNumber:
			return prompt.Blue
		}
		return prompt.LightGray
	case chroma.Comment:
		return prompt.DarkGray
	case chroma.Operator, chroma.Punctuation:
		return prompt.Fuchsia
	case chroma.Error:
		return prompt.Red
	}
	return prompt.DefaultColor
}

// ansiColor finds the closest of the 16 ANSI colours that go-prompt supports
// given Chroma's 24-bit colour. It's a tiny RGB-distance lookup — fast enough
// to run on every keystroke.
func ansiColor(c chroma.Colour) prompt.Color {
	r, g, b := int(c.Red()), int(c.Green()), int(c.Blue())
	best := prompt.DefaultColor
	bestDist := 1 << 30
	for col, rgb := range ansiPalette {
		dr := r - rgb[0]
		dg := g - rgb[1]
		db := b - rgb[2]
		d := dr*dr + dg*dg + db*db
		if d < bestDist {
			bestDist = d
			best = col
		}
	}
	return best
}

// ansiPalette is a tiny lookup mapping each go-prompt Color to a representative
// 24-bit RGB tuple. Values come from the standard xterm 16-colour palette.
var ansiPalette = map[prompt.Color][3]int{
	prompt.Black:     {0, 0, 0},
	prompt.DarkRed:   {170, 0, 0},
	prompt.DarkGreen: {0, 170, 0},
	prompt.Brown:     {170, 85, 0},
	prompt.DarkBlue:  {0, 0, 170},
	prompt.Purple:    {170, 0, 170},
	prompt.Cyan:      {0, 170, 170},
	prompt.LightGray: {170, 170, 170},
	prompt.DarkGray:  {85, 85, 85},
	prompt.Red:       {255, 85, 85},
	prompt.Green:     {85, 255, 85},
	prompt.Yellow:    {255, 255, 85},
	prompt.Blue:      {85, 85, 255},
	prompt.Fuchsia:   {255, 85, 255},
	prompt.Turquoise: {85, 255, 255},
	prompt.White:     {255, 255, 255},
}

// StyleNames returns the list of styles known to Chroma. Useful for help
// menus and tab completion.
func StyleNames() []string {
	return styles.Names()
}
