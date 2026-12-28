package md

import (
	"bytes"
	"unicode"
	"unicode/utf8"

	cf "github.com/kentaro-m/blackfriday-confluence"
	bf "github.com/russross/blackfriday/v2"

	"github.com/ankitpokhrel/jira-cli/pkg/md/jirawiki"
)

// The renderer escapes every hyphen, and Jira does not link an escaped issue key.
// A NUL hides a plain hyphen from the renderer, because Jira text cannot contain NUL.
const hiddenHyphen = 0

// ToJiraMD translates CommonMark to Jira flavored markdown.
func ToJiraMD(md string) string {
	if md == "" {
		return md
	}

	renderer := &cf.Renderer{Flags: cf.IgnoreMacroEscaping}
	r := bf.New(bf.WithRenderer(renderer), bf.WithExtensions(bf.CommonExtensions))

	ast := r.Parse([]byte(md))
	ast.Walk(func(node *bf.Node, _ bool) bf.WalkStatus {
		if node.Type == bf.Text || node.Type == bf.Code {
			hidePlainHyphens(node)
		}
		return bf.GoToNext
	})

	return string(bytes.ReplaceAll(renderer.Render(ast), []byte{hiddenHyphen}, []byte{'-'}))
}

// FromJiraMD translates Jira flavored markdown to CommonMark.
func FromJiraMD(jfm string) string {
	return jirawiki.Parse(jfm)
}

func hidePlainHyphens(node *bf.Node) {
	text := bytes.Clone(node.Literal)
	for i, c := range node.Literal {
		if c == '-' && isPlainHyphen(node.Literal, i) && !endsStrikethrough(node, i) {
			text[i] = hiddenHyphen
		}
	}
	node.Literal = text
}

// isPlainHyphen reports if Jira shows the hyphen at index i as text: inside a word,
// or between spaces after other text on the line.
func isPlainHyphen(text []byte, i int) bool {
	prev, _ := utf8.DecodeLastRune(text[:i])
	next, _ := utf8.DecodeRune(text[i+1:])
	if isWordRune(prev) && isWordRune(next) {
		return true
	}

	line := text[bytes.LastIndexByte(text[:i], '\n')+1 : i]
	return isJiraSpace(prev) && isJiraSpace(next) && len(bytes.TrimSpace(line)) > 0
}

// endsStrikethrough reports if the hyphen is the second character of struck text.
// Jira does not strike out text such as -e-mail-.
func endsStrikethrough(node *bf.Node, i int) bool {
	return node.Parent.Type == bf.Del && node.Prev == nil && utf8.RuneCount(node.Literal[:i]) == 1
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// isJiraSpace excludes Unicode spaces, because Jira reads a hyphen next to them as markup.
func isJiraSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n'
}
