// Package textstat conta palavras, linhas e caracteres de um texto.
package textstat

import (
	"strings"
	"unicode/utf8"
)

// CountWords devolve o número de palavras de s, separadas por espaço em
// branco Unicode.
func CountWords(s string) int {
	return len(strings.Fields(s))
}

// CountLines devolve o número de linhas de s.
func CountLines(s string) int {
	return strings.Count(s, "\n")
}

// CountChars devolve o número de caracteres Unicode (runes) de s, não o
// número de bytes.
func CountChars(s string) int {
	return utf8.RuneCountInString(s)
}
