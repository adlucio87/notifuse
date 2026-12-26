package notifuse_mjml

import (
	"html"
	"regexp"
	"strings"

	"github.com/Notifuse/liquidgo/liquid"
)

// Template data is not trusted: a contact can choose their own name in a public
// form. In the HTML of an email every Liquid output is therefore escaped, unless
// the template author asks for the markup with the raw filter:
//
//	{{ global_feed.html | raw }}

// rawHTML marks an output that the template author wants as it is.
type rawHTML string

// emailFilters are the Liquid filters available only in emails.
type emailFilters struct{}

// Raw implements {{ value | raw }}.
func (f *emailFilters) Raw(input interface{}) interface{} {
	return rawHTML(liquid.ToS(input, nil))
}

// htmlEntityPattern matches complete entities only: the "&copy=1" of a URL is not one.
var htmlEntityPattern = regexp.MustCompile(`&(?:#[0-9]{1,7}|#[xX][0-9a-fA-F]{1,6}|amp|lt|gt|quot|apos);`)

func unescapeEntities(s string) string {
	return htmlEntityPattern.ReplaceAllStringFunc(s, html.UnescapeString)
}

// Numeric references, because the MJML parser turns the named ones back into
// markup before it reads the document. Braces are included since the output of a
// block goes through Liquid once more with the whole email.
var dataEscaper = strings.NewReplacer(
	"&", "&amp;",
	"<", "&#60;",
	">", "&#62;",
	`"`, "&#34;",
	"'", "&#39;",
	"{", "&#123;",
	"}", "&#125;",
)

// escapeData makes a value safe in the text and in the quoted attributes of an
// email. Entities are decoded first, so a value escaped twice reads the same and
// an entity typed by a contact cannot come back as markup.
func escapeData(s string) string {
	return dataEscaper.Replace(unescapeEntities(s))
}

// escapeLiquidOutput is the global filter of the emails.
func escapeLiquidOutput(value interface{}) interface{} {
	switch v := value.(type) {
	case nil, bool, int, int32, int64, float32, float64:
		return value
	case rawHTML:
		return string(v)
	default:
		return escapeData(liquid.ToS(v, nil))
	}
}

// plainLiquidOutput is the global filter of the texts that are not HTML, such as subjects.
func plainLiquidOutput(value interface{}) interface{} {
	if v, ok := value.(rawHTML); ok {
		return string(v)
	}
	return value
}

var braceEscaper = strings.NewReplacer("{", "&#123;", "}", "&#125;")

// mjTagPattern matches an MJML tag with its quoted attributes: closing slash, name, self-closing slash.
var mjTagPattern = regexp.MustCompile(`(?i)<(/?)(mj[a-z-]*)(?:[^>"'/]|/[^>]|"[^"]*"|'[^']*')*(/?)>`)

// attributeMarkupEntity matches the entities that would end an attribute or open a tag. Those of
// the apostrophe are left alone: the compiler always writes double quotes, and reads font names.
var attributeMarkupEntity = regexp.MustCompile(`&(#0*34|#[xX]0*22|quot|#0*60|#[xX]0*3[cC]|lt|#0*62|#[xX]0*3[eE]|gt);`)

// contentMarkupEntity matches the same in the content of a tag, numeric ones only: the named
// ones are the author's, since escapeData and escapeContent never write them.
var contentMarkupEntity = regexp.MustCompile(`&(#0*34|#[xX]0*22|#0*39|#[xX]0*27|#0*60|#[xX]0*3[cC]|#0*62|#[xX]0*3[eE]);`)

// keepEscaped protects the escaped data from the MJML compiler. Except in the content of mj-text
// and mj-raw, the compiler decodes the entities and writes the result in the HTML as it is, where
// a decoded bracket is a tag again: there, those entities are escaped once more.
func keepEscaped(mjmlString string) string {
	var out strings.Builder
	content := func(s, parent string) {
		if parent != "mj-text" && parent != "mj-raw" {
			s = contentMarkupEntity.ReplaceAllString(s, "&amp;$1;")
		}
		out.WriteString(s)
	}

	parent, position := "", 0
	for _, m := range mjTagPattern.FindAllStringSubmatchIndex(mjmlString, -1) {
		content(mjmlString[position:m[0]], parent)
		out.WriteString(attributeMarkupEntity.ReplaceAllString(mjmlString[m[0]:m[1]], "&amp;$1;"))
		position = m[1]

		closing, selfClosing := m[2] != m[3], m[6] != m[7]
		switch {
		case closing:
			parent = ""
		case !selfClosing:
			parent = strings.ToLower(mjmlString[m[4]:m[5]])
		}
	}
	content(mjmlString[position:], parent)
	return out.String()
}

// urlMarkupEncoder percent-encodes what would end a URL attribute.
var urlMarkupEncoder = strings.NewReplacer(`"`, "%22", "'", "%27", "<", "%3C", ">", "%3E")
