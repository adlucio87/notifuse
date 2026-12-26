package notifuse_mjml

import (
	"net/url"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

// hostileValues are names that a contact could type in a public form.
var hostileValues = map[string]string{
	"markup":              `<a href="https://evil.test">click</a><img src=x onerror=1>`,
	"named entities":      `&lt;a href=&quot;https://evil.test&quot;&gt;click&lt;/a&gt;`,
	"double entities":     `&amp;lt;a href=x&amp;gt;click`,
	"numeric entities":    `&#60;a href=&#34;x&#34;&#62;click`,
	"attribute break out": `" onclick="evil()" x="`,
	"single quotes":       `' onclick='evil()' x='`,
	"liquid":              `{{ secret }}{% if true %}x{% endif %}`,
	"split liquid":        `{`,
}

const codeModeEmail = `<mjml><mj-head><mj-title>{{ contact.name }}</mj-title><mj-preview>P {{ contact.name }}</mj-preview></mj-head><mj-body><mj-section><mj-column>
<mj-text>Hi {{ contact.name }} <a href="https://ok.test/?n={{ contact.name }}" title="{{ contact.name }}">k</a></mj-text>
<mj-image src="https://ok.test/i.png" alt="{{ contact.name }}" href="https://ok.test/?n={{ contact.name }}" />
<mj-button href="https://ok.test/?n={{ contact.name }}">Go {{ contact.name }}</mj-button>
<mj-raw /><mj-raw><p>{% echo contact.name %}</p></mj-raw>
<mj-table><tr><td title='{{ contact.name }}'>{{ contact.name }}</td></tr></mj-table>
<mj-button>Mixed <b title="{{ contact.name }}">{{ contact.name }}</b></mj-button>
<mj-social><mj-social-element name="x" href="https://ok.test/">{{ contact.name }}</mj-social-element></mj-social>
<mj-accordion><mj-accordion-element><mj-accordion-title>{{ contact.name }}</mj-accordion-title><mj-accordion-text>{{ contact.name }}</mj-accordion-text></mj-accordion-element></mj-accordion>
<mj-navbar><mj-navbar-link href="https://ok.test/">{{ contact.name }}</mj-navbar-link></mj-navbar>
</mj-column></mj-section></mj-body></mjml>`

func visualModeEmail(t *testing.T) EmailBlock {
	t.Helper()
	block, err := UnmarshalEmailBlock([]byte(`{"id":"r","type":"mjml","children":[
{"id":"h","type":"mj-head","children":[{"id":"p","type":"mj-preview","content":"P {{ contact.name }}"}]},
{"id":"b","type":"mj-body","children":[{"id":"s","type":"mj-section","children":[{"id":"c","type":"mj-column","children":[
{"id":"t","type":"mj-text","content":"<p>Hi {{ contact.name }} <a href=\"https://ok.test/?n={{ contact.name }}\">k</a></p>"},
{"id":"i","type":"mj-image","attributes":{"src":"https://ok.test/i.png","alt":"{{ contact.name }}","href":"https://ok.test/?n={{ contact.name }}"}},
{"id":"u","type":"mj-button","content":"Go {{ contact.name }}","attributes":{"href":"https://ok.test/?n={{ contact.name }}"}},
{"id":"l","type":"mj-liquid","content":"<mj-text>L {{ contact.name }}</mj-text>"}
]}]}]}]}`))
	require.NoError(t, err)
	return block
}

// emailShape lists the tags of an email as a mail client reads them, with the names of their
// attributes and the hosts they lead to: everything that data must not be able to change.
func emailShape(t *testing.T, email string) []string {
	t.Helper()
	var shape []string
	tokenizer := html.NewTokenizer(strings.NewReader(email))
	for {
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			return shape
		}
		if kind == html.TextToken {
			continue
		}
		token := tokenizer.Token()
		if kind == html.CommentToken || kind == html.DoctypeToken {
			shape = append(shape, kind.String())
			continue
		}
		line := kind.String() + " " + token.Data
		for _, attr := range token.Attr {
			line += " " + attr.Key
			if attr.Key == "href" || attr.Key == "src" {
				address, err := url.Parse(strings.SplitN(attr.Val, "?", 2)[0])
				require.NoError(t, err)
				line += "=" + address.Scheme + "://" + address.Host
			}
		}
		shape = append(shape, line)
	}
}

func TestCompileTemplate_DataIsNeverMarkup(t *testing.T) {
	compile := func(t *testing.T, mode, name string) string {
		t.Helper()
		req := CompileTemplateRequest{WorkspaceID: "w", MessageID: "m", TemplateData: MapOfAny{
			"contact": map[string]interface{}{"name": name}, "secret": "TOPSECRET",
		}}
		if mode == "code" {
			source := codeModeEmail
			req.MjmlSource = &source
		} else {
			req.VisualEditorTree = visualModeEmail(t)
		}
		resp, err := CompileTemplate(req)
		require.NoError(t, err)
		require.True(t, resp.Success, "%+v", resp.Error)
		return *resp.HTML
	}

	for _, mode := range []string{"code", "visual"} {
		// The attribute order of the visual editor is not stable, hence the sorting
		expected := sortedShape(emailShape(t, compile(t, mode, "Bob")))
		for name, value := range hostileValues {
			t.Run(mode+"/"+name, func(t *testing.T) {
				email := compile(t, mode, value)
				assert.Equal(t, expected, sortedShape(emailShape(t, email)))
				assert.NotContains(t, email, "TOPSECRET")
			})
		}
	}
}

func sortedShape(shape []string) []string {
	for i, line := range shape {
		words := strings.Fields(line)
		sort.Strings(words)
		shape[i] = strings.Join(words, " ")
	}
	return shape
}

func TestCompileTemplate_DataReadsAsTyped(t *testing.T) {
	const name = `Tom & "Jerry" <3 O'Neil`
	source := codeModeEmail
	for mode, req := range map[string]CompileTemplateRequest{
		"code":   {MjmlSource: &source},
		"visual": {VisualEditorTree: visualModeEmail(t)},
	} {
		t.Run(mode, func(t *testing.T) {
			req.WorkspaceID, req.MessageID = "w", "m"
			req.TemplateData = MapOfAny{"contact": map[string]interface{}{"name": name}}
			resp, err := CompileTemplate(req)
			require.NoError(t, err)
			require.True(t, resp.Success, "%+v", resp.Error)

			doc, err := html.Parse(strings.NewReader(*resp.HTML))
			require.NoError(t, err)
			var text strings.Builder
			var alts []string
			var walk func(*html.Node)
			walk = func(n *html.Node) {
				if n.Type == html.TextNode {
					text.WriteString(n.Data)
				}
				if n.Data == "img" {
					for _, a := range n.Attr {
						if a.Key == "alt" {
							alts = append(alts, a.Val)
						}
					}
				}
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c)
				}
			}
			walk(doc)
			assert.Contains(t, text.String(), "Hi "+name)
			assert.Contains(t, text.String(), "Go "+name)
			assert.Contains(t, text.String(), "P "+name)
			assert.Contains(t, alts, name)
		})
	}
}

func TestCompileTemplate_LinksAndRawFilterKeepWorking(t *testing.T) {
	source := `<mjml><mj-body><mj-section><mj-column><mj-text><a href="{{ unsubscribe_url }}">bye</a>{{ feed.html | raw }}</mj-text><mj-button href="{{ unsubscribe_url }}">b</mj-button></mj-column></mj-section></mj-body></mjml>`
	resp, err := CompileTemplate(CompileTemplateRequest{WorkspaceID: "w", MessageID: "m", MjmlSource: &source, TemplateData: MapOfAny{
		"unsubscribe_url": "https://ok.test/u?a=1&copy=2",
		"feed":            map[string]interface{}{"html": "<strong>News</strong>"},
	}})
	require.NoError(t, err)
	require.True(t, resp.Success, "%+v", resp.Error)
	assert.Equal(t, 2, strings.Count(*resp.HTML, `href="https://ok.test/u?a=1&copy=2"`))
	assert.Contains(t, *resp.HTML, "<strong>News</strong>")
}

func TestLiquidOutput_SubjectsStayPlain(t *testing.T) {
	data := map[string]interface{}{"name": `Tom & "Jerry"`}
	subject, err := ProcessLiquidTemplate("Hi {{ name }}", data, "subject")
	require.NoError(t, err)
	assert.Equal(t, `Hi Tom & "Jerry"`, subject)
}

func TestLiquidOutput_ComparisonsSeeTheOriginalValue(t *testing.T) {
	data := map[string]interface{}{"name": "A&B", "n": 3}
	out, err := processLiquidHTML(`{% if name == "A&B" %}yes{% endif %} {{ name }} {{ name | escape }} {{ n | plus: 1 }}{% capture x %}{{ name }}{% endcapture %} {{ x }}`, data, "b")
	require.NoError(t, err)
	assert.Equal(t, "yes A&amp;B A&amp;B 4 A&amp;B", out)
}
