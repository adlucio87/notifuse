package http

import (
	"html/template"
	"net/http"
	"net/url"
)

// leavingPage names the destination of a link that this instance did not sign. Anyone can
// write such a link, so the visitor decides: a redirect would lend our domain to phishing.
var leavingPage = template.Must(template.New("leaving").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex, nofollow">
<title>You are leaving this site</title>
<style>
body{font-family:system-ui,sans-serif;max-width:32rem;margin:15vh auto;padding:0 1rem;color:#222;line-height:1.5}
code{display:block;background:#f3f3f3;padding:.75rem;border-radius:.4rem;overflow-wrap:anywhere}
a{display:inline-block;margin-top:1rem;padding:.6rem 1rem;border:1px solid #222;border-radius:.4rem;color:#222;text-decoration:none}
</style>
</head>
<body>
<h1>You are leaving this site</h1>
<p>This link leads to <strong>{{.Host}}</strong>. Continue only if you trust it.</p>
<code>{{.URL}}</code>
<a href="{{.URL}}" rel="noopener noreferrer nofollow">Continue to {{.Host}}</a>
</body>
</html>
`))

// writeLeavingPage asks the visitor to confirm a destination. Only web addresses are offered.
func writeLeavingPage(w http.ResponseWriter, destination string) {
	parsed, err := url.Parse(destination)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		http.Error(w, "Invalid redirect URL", http.StatusBadRequest)
		return
	}

	header := w.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("Cache-Control", "no-store")
	_ = leavingPage.Execute(w, struct{ Host, URL string }{parsed.Hostname(), parsed.String()})
}
