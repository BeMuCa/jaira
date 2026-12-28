package web

import (
	"bytes"
	"embed"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"toolshed/internal/config"
	"toolshed/internal/i18n"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

//go:embed templates
var templates embed.FS

// pageSet holds the templates by the tag of their language and their name.
type pageSet map[string]map[string]*template.Template

// parsePages parses every page together with the layout, once per language. The
// templates are part of the program, so an error in one is a mistake of the
// programmer.
func parsePages(cfg *config.Config) pageSet {
	set := pageSet{}
	for _, lang := range i18n.Languages {
		set[lang.Tag] = map[string]*template.Template{}
		for _, name := range []string{"login", "items", "item", "members", "member", "loans", "message"} {
			set[lang.Tag][name] = template.Must(template.New("layout.html").Funcs(functions(cfg, lang)).
				ParseFS(templates, "templates/layout.html", "templates/"+name+".html"))
		}
	}
	return set
}

// functions returns what the templates of one language can call. Whatever a
// person reads goes through t, date, time or money.
func functions(cfg *config.Config, lang *i18n.Language) template.FuncMap {
	return template.FuncMap{
		"lang":     func() string { return lang.Tag },
		"language": func() *i18n.Language { return lang },
		"t":        lang.Text,
		"date":     lang.Date,
		"money":    lang.Money,
		"day":      func(t time.Time) model.Date { return model.DateOf(t, cfg.Location()) },
		"time":     func(t time.Time) string { return lang.Time(t.In(cfg.Location())) },

		// Keys of the catalogue for values that are kept as a code.
		"status":       func(s model.LoanStatus) string { return "status." + string(s) },
		"tier":         func(t model.Tier) string { return "tier." + string(t) },
		"memberStatus": func(m store.MemberRow) string { return "status." + memberStatus(m) },
		"memberName":   func(l store.LoanRow) string { return memberName(lang, l) },
	}
}

// language returns the language the visitor asked for.
func language(r *http.Request) *i18n.Language { return i18n.Choose(r.Header.Get("Accept-Language")) }

// frame is what the layout needs around the content of a page.
type frame struct {
	Library string
	Title   string
	User    string
	CSRF    string
	Page    any
}

// render writes a page in the language of the visitor. It is built in memory
// first, because an error in the middle could not be turned into a proper answer
// any more.
func (s *Site) render(w http.ResponseWriter, r *http.Request, sess *session, status int, name, title string, page any) {
	lang := language(r)
	f := frame{Library: s.cfg.Name, Title: title, Page: page}
	if sess != nil {
		f.User, f.CSRF = sess.user, sess.csrf
	}
	var buf bytes.Buffer
	if err := s.pages[lang.Tag][name].Execute(&buf, f); err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Language", lang.Tag)
	w.WriteHeader(status)
	// An error here means the browser has gone away.
	buf.WriteTo(w)
}

// message shows a page that only says something. title and text are keys of the
// catalogue.
func (s *Site) message(w http.ResponseWriter, r *http.Request, sess *session, status int, title, text string, args ...any) {
	lang := language(r)
	s.render(w, r, sess, status, "message", lang.Text(title), lang.Text(text, args...))
}

func (s *Site) notFound(w http.ResponseWriter, r *http.Request, sess *session, text, what string) {
	s.message(w, r, sess, http.StatusNotFound, "message.not_found", text, what)
}

func (s *Site) fail(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Printf("web: %v", err)
	http.Error(w, language(r).Text("message.internal"), http.StatusInternalServerError)
}

// pager is a page of a longer list and the links to its neighbours.
type pager struct {
	Number int
	Pages  int
	Total  int
	Prev   string // address of the page before, "" on the first page
	Next   string // address of the page after, "" on the last page
	size   int
}

// newPager reads the page number from the address u of the list. A number outside
// the list shows the nearest page, as the list may have become shorter meanwhile.
func newPager(u *url.URL, total, size int) pager {
	p := pager{Pages: max(1, (total+size-1)/size), Total: total, size: size}
	n, _ := strconv.Atoi(u.Query().Get("page"))
	p.Number = min(max(1, n), p.Pages)
	if p.Number > 1 {
		p.Prev = withParam(u, "page", strconv.Itoa(p.Number-1))
	}
	if p.Number < p.Pages {
		p.Next = withParam(u, "page", strconv.Itoa(p.Number+1))
	}
	return p
}

// bounds returns the range of rows on the page.
func (p pager) bounds() (from, to int) {
	from = (p.Number - 1) * p.size
	return from, min(from+p.size, p.Total)
}

// withParam returns the address u with one query parameter changed.
func withParam(u *url.URL, name, value string) string {
	q := u.Query()
	q.Set(name, value)
	return u.Path + "?" + q.Encode()
}

// sortLink is the title of a column that sorts the list when it is clicked.
type sortLink struct {
	Title string
	URL   string
	Mark  string // arrow on the column the list is sorted by
}

// sortLinks builds the links for columns given by their sort key, which is also
// the name of the field in the catalogue. Clicking the current column turns the
// order around.
func sortLinks(r *http.Request, current string, columns ...string) []sortLink {
	var links []sortLink
	lang := language(r)
	for _, key := range columns {
		link := sortLink{Title: lang.Text("field." + key)}
		switch current {
		case key:
			key, link.Mark = "-"+key, "▲"
		case "-" + key:
			link.Mark = "▼"
		}
		u := *r.URL
		q := u.Query()
		q.Del("page")
		u.RawQuery = q.Encode()
		link.URL = withParam(&u, "sort", key)
		links = append(links, link)
	}
	return links
}
