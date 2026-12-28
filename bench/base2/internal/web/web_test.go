package web_test

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"toolshed/internal/model"
	"toolshed/internal/store"
	"toolshed/internal/testlib"
	"toolshed/internal/web"
)

// browser visits the site and keeps the session cookie.
type browser struct {
	*testlib.Library
	t      *testing.T
	site   http.Handler
	cookie *http.Cookie
	accept string // Accept-Language
}

func newBrowser(t *testing.T) *browser {
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	return &browser{Library: lib, t: t,
		site: web.New(lib.Desk, lib.Store, lib.Cfg, lib.Clock, lib.Bus, log.New(io.Discard, "", 0))}
}

func (b *browser) do(req *http.Request) *httptest.ResponseRecorder {
	if b.cookie != nil {
		req.AddCookie(b.cookie)
	}
	req.Header.Set("Accept-Language", b.accept)
	rec := httptest.NewRecorder()
	b.site.ServeHTTP(rec, req)
	return rec
}

func (b *browser) get(path string) *httptest.ResponseRecorder {
	return b.do(httptest.NewRequest("GET", path, nil))
}

func (b *browser) post(path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return b.do(req)
}

func (b *browser) login() {
	b.t.Helper()
	rec := b.post("/login", url.Values{"token": {"desk-token"}})
	if rec.Code != http.StatusSeeOther || len(rec.Result().Cookies()) != 1 {
		b.t.Fatalf("login: %d", rec.Code)
	}
	b.cookie = rec.Result().Cookies()[0]
}

var csrfField = regexp.MustCompile(`name="csrf" value="([^"]+)"`)

func (b *browser) csrf() string {
	b.t.Helper()
	m := csrfField.FindStringSubmatch(b.get("/loans").Body.String())
	if m == nil {
		b.t.Fatal("no CSRF token on the page")
	}
	return m[1]
}

func (b *browser) wantPage(path string, status int, parts ...string) {
	b.t.Helper()
	rec := b.get(path)
	if rec.Code != status {
		b.t.Errorf("%s: status %d, want %d", path, rec.Code, status)
	}
	for _, part := range parts {
		if !strings.Contains(rec.Body.String(), part) {
			b.t.Errorf("%s: %q is missing in\n%s", path, part, rec.Body)
		}
	}
}

func TestLogin(t *testing.T) {
	b := newBrowser(t)
	if rec := b.get("/members?q=a"); rec.Code != 303 || rec.Header().Get("Location") != "/login?next=%2Fmembers%3Fq%3Da" {
		t.Errorf("without a session: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := b.post("/login", url.Values{"token": {"nonsense"}}); rec.Code != 401 {
		t.Errorf("unknown token: %d", rec.Code)
	}
	if rec := b.post("/login", url.Values{"token": {"read-token"}}); rec.Code != 403 {
		t.Errorf("read token: %d", rec.Code)
	}
	for next, want := range map[string]string{
		"/members?q=a": "/members?q=a", "": "/items", "//evil.example": "/items",
		"https://evil.example/": "/items", `/\evil.example`: "/items",
	} {
		rec := b.post("/login", url.Values{"token": {"desk-token"}, "next": {next}})
		if got := rec.Header().Get("Location"); rec.Code != 303 || got != want {
			t.Errorf("next=%q leads to %q", next, got)
		}
	}
	b.login()
	b.wantPage("/items", 200, "<h1>Items</h1>")
	b.Clock.Advance(12 * time.Hour)
	if rec := b.get("/items"); rec.Code != 303 {
		t.Errorf("after 12 hours: %d", rec.Code)
	}
}

func TestLogout(t *testing.T) {
	b := newBrowser(t)
	b.login()
	if rec := b.post("/logout", nil); rec.Code != 403 {
		t.Errorf("logout without CSRF token: %d", rec.Code)
	}
	if rec := b.post("/logout", url.Values{"csrf": {b.csrf()}}); rec.Code != 303 {
		t.Errorf("logout: %d", rec.Code)
	}
	if rec := b.get("/items"); rec.Code != 303 {
		t.Errorf("the old cookie still works: %d", rec.Code)
	}
}

func TestItemPages(t *testing.T) {
	b := newBrowser(t)
	b.login()
	b.wantPage("/items", 200, "No items found.")
	b.Item(t, model.Item{Name: "Ladder 10", Category: "Ladders", DailyFeeCents: 250})
	b.Item(t, model.Item{Name: "Ladder 2", Notes: "<script>"})
	b.Item(t, model.Item{Name: "Saw", Copies: 2, Tags: []string{"wood"}})
	b.Item(t, model.Item{Name: "Drill"})
	b.wantPage("/items", 200,
		`<tr class="item" id="item-I-0001" data-id="I-0001">`, `<td class="fee">2.50</td>`,
		"Page 1 of 2", "4 in total", `href="/items?page=2"`)
	b.wantPage("/items?page=2", 200, `<td class="available">2 of 2</td>`, "Page 2 of 2")
	b.wantPage("/items?q=ladder&sort=-name", 200, "2 in total", `value="ladder"`)
	b.wantPage("/items?sort=color", 400)
	b.wantPage("/items/I-0002", 200, "<h1>Ladder 2</h1>", "&lt;script&gt;", "All copies are here.")
	b.wantPage("/items/I-0009", 404, "There is no item I-0009.")
	b.wantPage("/tools", 404)

	body := b.get("/items?q=ladder").Body.String()
	if strings.Index(body, "Ladder 2") > strings.Index(body, "Ladder 10") {
		t.Error("Ladder 2 must come before Ladder 10")
	}
}

func TestNewItemsShowUpAtOnce(t *testing.T) {
	b := newBrowser(t)
	b.login()
	b.Item(t, model.Item{Name: "Saw"})
	b.wantPage("/items", 200, "1 in total")
	b.Item(t, model.Item{Name: "Drill"})
	b.wantPage("/items", 200, "2 in total")
	if _, err := b.Desk.RetireItem("I-0001"); err != nil {
		t.Fatal(err)
	}
	b.wantPage("/items", 200, "1 in total", "Drill")
}

func TestMemberPages(t *testing.T) {
	b := newBrowser(t)
	b.login()
	ada := b.Member(t, "Ada", model.TierBasic)
	b.Member(t, "Bela", model.TierPlus)
	b.wantPage("/members", 200, `<tr class="member" id="member-M-0001" data-id="M-0001">`, "2 in total")
	b.wantPage("/members/M-0001", 200, "<h1>Ada</h1>", "Nothing lent.", `<dd class="status">active</dd>`)
	b.Lend(t, b.Item(t, model.Item{Name: "Saw", DailyFeeCents: 100}), ada)
	b.Clock.Set(testlib.Time(t, "2026-03-05T09:00:00Z"))
	b.login()
	b.wantPage("/members/M-0001", 200, `<tr class="loan open" id="loan-L-00001"`, `<td class="fee">3.00</td>`)
	b.Desk.Block(ada)
	b.wantPage("/members/M-0001", 200, `<dd class="status">blocked</dd>`)
	b.wantPage("/members/M-0009", 404)
}

func TestLendAndReturn(t *testing.T) {
	b := newBrowser(t)
	b.login()
	b.Item(t, model.Item{Name: "Saw", DailyFeeCents: 100})
	b.Member(t, "Ada", model.TierBasic)
	b.Member(t, "Bela", model.TierBasic)
	csrf := b.csrf()

	form := url.Values{"item_id": {"i-1"}, "member_id": {"m-1"}}
	if rec := b.post("/loans/lend", form); rec.Code != 403 {
		t.Errorf("without CSRF token: %d", rec.Code)
	}
	form.Set("csrf", csrf)
	rec := b.post("/loans/lend", form)
	if rec.Code != 303 || rec.Header().Get("Location") != "/loans?done=L-00001" {
		t.Fatalf("lend: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	b.wantPage("/loans?done=L-00001", 200, "L-00001: Saw lent to Ada, due on 2026-03-09.", `<tr class="loan open" id="loan-L-00001"`)

	form.Set("member_id", "M-0002")
	if rec := b.post("/loans/lend", form); rec.Code != 409 || !strings.Contains(rec.Body.String(), `<p class="error" data-code="no_copy_left">`) {
		t.Errorf("second lend: %d\n%s", rec.Code, rec.Body)
	}
	if rec := b.post("/loans/return", url.Values{"csrf": {csrf}, "loan_id": {"L-9"}}); rec.Code != 404 {
		t.Errorf("unknown loan: %d", rec.Code)
	}
	if rec := b.post("/loans/return", url.Values{"csrf": {csrf}, "loan_id": {"L-1"}}); rec.Code != 303 {
		t.Errorf("return: %d", rec.Code)
	}
	b.wantPage("/loans?done=L-00001", 200, "L-00001: Saw is back, the fee is 1.00.", "Everything is here.")
}

func TestPagesInGerman(t *testing.T) {
	b := newBrowser(t)
	b.accept = "de-DE,de;q=0.9,en;q=0.5"
	b.wantPage("/login", 200, `<html lang="de">`, "<h1>Anmelden</h1>", "Token <input")
	if rec := b.post("/login", url.Values{"token": {"nonsense"}}); !strings.Contains(rec.Body.String(), "Dieses Token ist nicht bekannt.") {
		t.Errorf("unknown token:\n%s", rec.Body)
	}
	b.login()
	b.wantPage("/items", 200, "Keine Gegenstände gefunden.")
	b.Item(t, model.Item{Name: "Säge", DailyFeeCents: 1250, DepositCents: 100000, Copies: 2})
	b.Member(t, "Ada Brandt", model.TierStaff)
	b.wantPage("/items", 200, "<h1>Gegenstände</h1>", "Gebühr pro Tag</a>", `<td class="fee">12,50</td>`,
		`<td class="available">2 von 2</td>`, "Seite 1 von 1", "1 insgesamt")
	b.wantPage("/items/I-0001", 200, `<dd class="deposit">1000,00</dd>`, `<dd class="added">02.03.2026</dd>`,
		`<dd class="status">aktiv</dd>`, "Alle Exemplare sind da.")
	b.wantPage("/items/I-0009", 404, "<h1>Nicht gefunden</h1>", "Es gibt keinen Gegenstand I-0009.")
	b.wantPage("/members", 200, "<h1>Mitglieder</h1>", `<td class="tier">Team</td>`, `<td class="status">aktiv</td>`)

	form := url.Values{"csrf": {b.csrf()}, "item_id": {"I-1"}, "member_id": {"M-1"}}
	b.post("/loans/lend", form)
	b.wantPage("/loans?done=L-00001", 200, "L-00001: Säge ausgeliehen an Ada Brandt, fällig am 30.03.2026.",
		`<tr class="loan open"`, `<td class="lent">02.03.2026 10:00</td>`, `<td class="due">30.03.2026</td>`, `<td class="status">offen</td>`)
	form.Set("item_id", "I-9")
	if rec := b.post("/loans/lend", form); rec.Code != 404 || !strings.Contains(rec.Body.String(), "es gibt keinen Gegenstand &#34;I-0009&#34;") {
		t.Errorf("unknown item: %d\n%s", rec.Code, rec.Body)
	}
	b.Clock.Set(testlib.Time(t, "2026-03-05T09:00:00Z"))
	b.login()
	b.wantPage("/members/M-0001", 200, `<dd class="joined">02.03.2026</dd>`, `<td class="fee">37,50</td>`, "Gebühr bisher")
	b.post("/loans/return", url.Values{"csrf": {b.csrf()}, "loan_id": {"L-1"}})
	b.wantPage("/loans?done=L-00001", 200, "L-00001: Säge ist zurück, die Gebühr beträgt 37,50.", "Alles ist da.")

	rec := b.get("/items")
	if h := rec.Header(); h.Get("Content-Language") != "de" || h.Get("Vary") != "Accept-Language" {
		t.Errorf("headers: %v", h)
	}
	b.accept = "fr"
	b.wantPage("/items", 200, `<html lang="en">`, "<h1>Items</h1>", `<td class="fee">12.50</td>`)
}

// TestNoGapsInTheCatalogue looks for keys that were shown because the catalogue
// has no text for them.
func TestNoGapsInTheCatalogue(t *testing.T) {
	b := newBrowser(t)
	gap := regexp.MustCompile(`\b(nav|pager|login|search|field|available|status|tier|member|items?|members|loans|message|error)\.[a-z_]+`)
	b.login()
	saw := b.Item(t, model.Item{Name: "Saw", Copies: 3})
	old := b.Item(t, model.Item{Name: "Old"})
	for _, tier := range model.Tiers {
		b.Lend(t, saw, b.Member(t, "Ada", tier))
	}
	if _, err := b.Desk.RetireItem(old); err != nil {
		t.Fatal(err)
	}
	b.Clock.Set(testlib.Time(t, "2026-03-20T09:00:00Z"))
	b.login()
	for _, b.accept = range []string{"en", "de"} {
		for _, path := range []string{
			"/login", "/items", "/items?q=x", "/items?sort=x", "/items/I-0001", "/items/" + old, "/items/x", "/members",
			"/members?q=x", "/members/M-0001", "/members/M-0002", "/members/x", "/loans", "/loans?done=L-00001", "/x",
		} {
			if found := gap.FindString(b.get(path).Body.String()); found != "" {
				t.Errorf("%s in %s shows %q", path, b.accept, found)
			}
		}
	}
}

func TestFormerMember(t *testing.T) {
	b := newBrowser(t)
	b.login()
	ada := b.Member(t, "Ada Brandt", model.TierBasic)
	loan := b.Lend(t, b.Item(t, model.Item{Name: "Saw"}), ada)
	if _, err := b.Desk.Return(loan); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Desk.Forget(ada); err != nil {
		t.Fatal(err)
	}
	b.wantPage("/members", 200, "No members found.")
	b.wantPage("/members/M-0001", 200, "<h1>former member</h1>", `<dd class="status">forgotten</dd>`, `<dd class="email"></dd>`)
	b.accept = "de"
	b.wantPage("/members/M-0001", 200, "<h1>ehemaliges Mitglied</h1>", `<dd class="status">gelöscht</dd>`)
}

func TestChangesAreMadeInTheNameOfTheToken(t *testing.T) {
	b := newBrowser(t)
	b.login()
	saw := b.Item(t, model.Item{Name: "Saw"})
	b.Member(t, "Ada", model.TierBasic)
	csrf := b.csrf()
	b.post("/loans/lend", url.Values{"csrf": {csrf}, "item_id": {"I-1"}, "member_id": {"M-1"}})
	b.post("/loans/return", url.Values{"csrf": {csrf}, "loan_id": {"L-1"}})
	page, err := b.Store.Log(store.LogQuery{Item: saw})
	if err != nil || len(page.Rows) != 3 || page.Rows[1].By != "desk" || page.Rows[2].By != "desk" {
		t.Errorf("%+v, %v", page.Rows, err)
	}
}
