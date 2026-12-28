package md

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToJiraMD(t *testing.T) {
	jfm := `# H1
Some _Markdown_ text.

## H2
Foobar.

### H3
Fuga

> quote

- - - -

**strong text**
~~strikethrough text~~
[Example Domain](http://www.example.com/)
![](https://path.to/image.jpg)

* list1
* list2
* list3

Paragraph

1. number1
2. number2
3. number3

|a  |b  |c  |
|---|---|---|
|1  |2  |3  |
|4  |5  |6  |

{panel:title=My Title}
**Subtitle**

Some text with a title
{panel}

` + "```go" + `
package main

import "fmt"

func main() {
    fmt.Println("hello world")
}` + "```"

	expected := `h1. H1
Some _Markdown_ text.

h2. H2
Foobar.

h3. H3
Fuga

{quote}
quote

{quote}


----
*strong text*
-strikethrough text-
[Example Domain|http://www.example.com/]
!https://path.to/image.jpg!

* list1
* list2
* list3

Paragraph

# number1
# number2
# number3

||a||b||c||
|1|2|3|
|4|5|6|

{panel:title=My Title}
*Subtitle*

Some text with a title
{panel}

` + "```go" + `
package main

import "fmt"

func main\(\) {
    fmt.Println\("hello world"\)
}` + "```\n\n"

	assert.Equal(t, expected, ToJiraMD(jfm))
}

func TestToJiraMDHyphens(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{"issue key", "PROJECT-123", "PROJECT-123"},
		{"issue keys in a sentence", "See PROJECT-123, (PROJECT-4).", "See PROJECT-123, \\(PROJECT-4\\)."},
		{"issue key in bold text", "**PROJECT-123**", "*PROJECT-123*"},
		{"issue key in struck text", "~~PROJECT-123~~", "-PROJECT-123-"},
		{"issue key in inline code", "`PROJECT-123`", "{{PROJECT-123}}"},
		{"word", "security-cluster", "security-cluster"},
		{"word with many hyphens", "a-b-c 2026-01-02", "a-b-c 2026-01-02"},
		{"non-ASCII word", "ā-ž", "ā-ž"},
		{"hyphen between spaces", "one - two", "one - two"},
		{"hyphen between no-break spaces", "a\u00a0-\u00a0b", "a\u00a0\\-\u00a0b"},
		{"strikethrough", "~~gone~~", "-gone-"},
		{"struck word with a hyphen as second character", "~~e-mail~~", "-e\\-mail-"},
		{"Jira strikethrough as text", "a -text- b", "a \\-text\\- b"},
		{"negative number", "-5", "\\-5"},
		{"list", "- PROJECT-1\n- b - c", "* PROJECT-1\n* b - c"},
		{"hyphen at line start", "text\n- more", "text\n\\- more"},
		{"escaped hyphen at line start", "\\- text", "\\- text"},
		{"escaped hyphen in a word", "PROJECT\\-123", "PROJECT\\-123"},
		{"two dashes", "a -- b", "a \\-\\- b"},
		{"three dashes", "a --- b", "a \\-\\-\\- b"},
		{"dashes in a word", "a--b", "a\\-\\-b"},
		{"command flag", "--dry-run", "\\-\\-dry-run"},
		{"horizontal rule", "---", "----\n"},
		{"link", "[PROJECT-1 docs](https://my-host.com/a-b)", "[PROJECT-1 docs|https://my-host.com/a-b]"},
		{"plain URL", "https://my-host.com/a-b", "[https://my-host.com/a-b|https://my-host.com/a-b]"},
		{"code block", "```\na-b \\- c -d-\n```", "{code}\na-b \\- c -d-\n{code}"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, strings.TrimSuffix(ToJiraMD(tc.input), "\n\n"))
		})
	}
}
