package httpapi_test

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"toolshed/internal/httpapi"
	"toolshed/internal/model"
	"toolshed/internal/testlib"
)

type client struct {
	*testlib.Library
	t   *testing.T
	api http.Handler
}

func newClient(t *testing.T) *client {
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	return &client{lib, t, httpapi.New(lib.Desk, lib.Store, lib.Cfg, log.New(io.Discard, "", 0))}
}

// do sends a request with the token of a role and returns the answer with its
// JSON body.
func (c *client) do(role, method, path, body string) (*httptest.ResponseRecorder, map[string]any) {
	c.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if role != "" {
		req.Header.Set("Authorization", "Bearer "+role+"-token")
	}
	rec := httptest.NewRecorder()
	c.api.ServeHTTP(rec, req)
	var answer map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil {
		c.t.Fatalf("%s %s: %v in %q", method, path, err, rec.Body)
	}
	return rec, answer
}

func (c *client) wantError(role, method, path, body string, status int, code, field string) {
	c.t.Helper()
	rec, answer := c.do(role, method, path, body)
	envelope, _ := answer["error"].(map[string]any)
	if rec.Code != status || envelope["code"] != code || envelope["field"] != field || envelope["message"] == "" {
		c.t.Errorf("%s %s %s: %d %s, want %d %s %q", method, path, body, rec.Code, rec.Body, status, code, field)
	}
}

func TestAccess(t *testing.T) {
	c := newClient(t)
	c.wantError("", "GET", "/api/v1/items", "", 401, "unauthorized", "")
	c.wantError("wrong", "GET", "/api/v1/items", "", 401, "unauthorized", "")
	c.wantError("read", "POST", "/api/v1/loans", "{}", 403, "forbidden", "")
	c.wantError("desk", "POST", "/api/v1/items", "{}", 403, "forbidden", "")
	c.wantError("admin", "PUT", "/api/v1/items", "", 405, "method_not_allowed", "")
	c.wantError("admin", "GET", "/api/v1/tools", "", 404, "not_found", "")
	if rec, _ := c.do("", "GET", "/api/v1/items", ""); rec.Header().Get("WWW-Authenticate") == "" {
		t.Error("401 without WWW-Authenticate")
	}
	if rec, _ := c.do("admin", "DELETE", "/api/v1/loans", ""); rec.Header().Get("Allow") != "GET, POST" {
		t.Errorf("Allow: %q", rec.Header().Get("Allow"))
	}
	if rec, answer := c.do("", "GET", "/healthz", ""); rec.Code != 200 || answer["status"] != "ok" {
		t.Errorf("healthz: %d %v", rec.Code, answer)
	}
}

func TestCreateItem(t *testing.T) {
	c := newClient(t)
	rec, it := c.do("admin", "POST", "/api/v1/items",
		`{"name":"Saw","category":"Wood","tags":["Hand Tool"],"copies":2,"daily_fee_cents":125,"deposit_cents":2000}`)
	if rec.Code != 201 || rec.Header().Get("Location") != "/api/v1/items/I-0001" {
		t.Fatalf("%d %s, Location %q", rec.Code, rec.Body, rec.Header().Get("Location"))
	}
	if it["id"] != "I-0001" || it["available"] != 2.0 || it["added_at"] != "2026-03-02T09:00:00Z" {
		t.Errorf("created %v", it)
	}
	rec, again := c.do("read", "GET", "/api/v1/items/I-0001", "")
	if rec.Code != 200 || again["name"] != "Saw" || rec.Header().Get("ETag") == "" {
		t.Errorf("%d %v", rec.Code, again)
	}
	c.wantError("read", "GET", "/api/v1/items/I-0002", "", 404, "not_found", "")
}

func TestBodiesAreChecked(t *testing.T) {
	c := newClient(t)
	const items = "/api/v1/items"
	c.wantError("admin", "POST", items, "", 400, "bad_json", "")
	c.wantError("admin", "POST", items, "{", 400, "bad_json", "")
	c.wantError("admin", "POST", items, `[1]`, 400, "bad_json", "")
	c.wantError("admin", "POST", items, `{"name":"a"} {}`, 400, "bad_json", "")
	c.wantError("admin", "POST", items, `{"nmae":"a"}`, 400, "bad_json", "nmae")
	c.wantError("admin", "POST", items, `{"name":"a","copies":"2"}`, 400, "bad_json", "copies")
	c.wantError("admin", "POST", items, `{"name":"a","copies":0}`, 422, "invalid", "copies")
	c.wantError("admin", "POST", items, `{}`, 422, "invalid", "name")
	c.wantError("admin", "POST", items, `{"name":"`+strings.Repeat("a", 70000)+`"}`, 413, "body_too_large", "")
	c.wantError("desk", "POST", "/api/v1/members", `{"name":"Ada","tier":"gold"}`, 422, "invalid", "tier")
	if got := c.Store.Seq(); got != 0 {
		t.Errorf("bad requests wrote %d events", got)
	}
}

func TestListsArePaged(t *testing.T) {
	c := newClient(t)
	for _, name := range []string{"Echo", "Alpha", "Delta", "Bravo", "Charlie"} {
		c.Item(t, model.Item{Name: name})
	}
	var names []string
	path, pages := "/api/v1/items?sort=name&limit=2", 0
	for cursor := ""; ; pages++ {
		rec, answer := c.do("read", "GET", path+cursor, "")
		if rec.Code != 200 || answer["total"] != 5.0 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		for _, row := range answer["data"].([]any) {
			names = append(names, row.(map[string]any)["name"].(string))
		}
		next := answer["next_cursor"].(string)
		if next == "" {
			break
		}
		cursor = "&cursor=" + next
	}
	if got := strings.Join(names, " "); got != "Alpha Bravo Charlie Delta Echo" || pages != 2 {
		t.Errorf("got %s after %d full pages", got, pages)
	}

	_, answer := c.do("read", "GET", "/api/v1/items", "")
	if len(answer["data"].([]any)) != 3 {
		t.Error("the default limit is not page_size")
	}
	c.wantError("read", "GET", "/api/v1/items?sort=id&cursor="+answer["next_cursor"].(string), "", 400, "bad_query", "cursor")
	c.wantError("read", "GET", "/api/v1/items?limit=201", "", 400, "bad_query", "limit")
	c.wantError("read", "GET", "/api/v1/items?sort=age", "", 400, "bad_query", "sort")
	c.wantError("read", "GET", "/api/v1/items?available=maybe", "", 400, "bad_query", "available")
}

func TestMembers(t *testing.T) {
	c := newClient(t)
	rec, m := c.do("desk", "POST", "/api/v1/members", `{"name":"Ada","email":"Ada@example.org","tier":"plus"}`)
	if rec.Code != 201 || m["id"] != "M-0001" || m["email"] != "ada@example.org" || m["open_loans"] != 0.0 {
		t.Fatalf("%d %v", rec.Code, m)
	}
	c.wantError("desk", "POST", "/api/v1/members", `{"name":"Eve","email":"ada@example.org"}`, 409, "email_taken", "email")
	c.Member(t, "Bela", model.TierBasic)
	_, answer := c.do("read", "GET", "/api/v1/members?tier=plus&blocked=false&q=ada", "")
	if rows := answer["data"].([]any); len(rows) != 1 || rows[0].(map[string]any)["name"] != "Ada" {
		t.Errorf("filtered list: %v", answer)
	}
	c.wantError("read", "GET", "/api/v1/members?tier=gold", "", 400, "bad_query", "tier")
}

func TestLoanFromStartToEnd(t *testing.T) {
	c := newClient(t)
	c.Item(t, model.Item{Name: "Saw", DailyFeeCents: 100})
	c.Member(t, "Ada", model.TierBasic)
	body := `{"item_id":"I-0001","member_id":"M-0001"}`

	rec, l := c.do("desk", "POST", "/api/v1/loans", body)
	if rec.Code != 201 || l["id"] != "L-00001" || l["due_on"] != "2026-03-09" || l["status"] != "open" {
		t.Fatalf("%d %v", rec.Code, l)
	}
	if _, set := l["returned_at"]; set {
		t.Error("an open loan has a returned_at")
	}
	c.wantError("desk", "POST", "/api/v1/loans", body, 409, "no_copy_left", "")
	c.wantError("desk", "POST", "/api/v1/loans", `{"item_id":"I-0001","member_id":"M-0009"}`, 404, "not_found", "member_id")

	if rec, l = c.do("desk", "POST", "/api/v1/loans/L-00001/renew", ""); rec.Code != 200 || l["renewals"] != 1.0 {
		t.Errorf("renew: %d %v", rec.Code, l)
	}
	c.Clock.Set(testlib.Time(t, "2026-03-05T09:00:00Z"))
	if rec, l = c.do("desk", "POST", "/api/v1/loans/L-00001/return", ""); rec.Code != 200 || l["fee_cents"] != 300.0 || l["status"] != "returned" {
		t.Errorf("return: %d %v", rec.Code, l)
	}
	c.wantError("desk", "POST", "/api/v1/loans/L-00001/return", "", 409, "already_returned", "")
	c.wantError("desk", "POST", "/api/v1/loans/L-00002/return", "", 404, "not_found", "")

	for query, want := range map[string]int{"status=returned": 1, "status=open": 0, "item=I-0001": 1, "member=M-0002": 0} {
		if _, answer := c.do("read", "GET", "/api/v1/loans?"+query, ""); answer["total"] != float64(want) {
			t.Errorf("%s: %v", query, answer)
		}
	}
}

func TestReports(t *testing.T) {
	c := newClient(t)
	c.Item(t, model.Item{Name: "Saw", DailyFeeCents: 100})
	c.Lend(t, "I-0001", c.Member(t, "Ada", model.TierBasic))
	c.Clock.Set(testlib.Time(t, "2026-03-12T09:00:00Z"))
	if _, rep := c.do("read", "GET", "/api/v1/reports/overdue", ""); len(rep["loans"].([]any)) != 1 || rep["today"] != "2026-03-12" {
		t.Errorf("overdue: %v", rep)
	}
	if _, rep := c.do("read", "GET", "/api/v1/reports/usage?from=2026-03-01", ""); len(rep["items"].([]any)) != 1 || rep["from"] != "2026-03-01" {
		t.Errorf("usage: %v", rep)
	}
	c.wantError("read", "GET", "/api/v1/reports/revenue?to=soon", "", 400, "bad_query", "to")
	c.wantError("read", "GET", "/api/v1/reports/profit", "", 404, "not_found", "")

	req := httptest.NewRequest("GET", "/api/v1/reports/revenue?format=csv", nil)
	req.Header.Set("Authorization", "Bearer read-token")
	rec := httptest.NewRecorder()
	c.api.ServeHTTP(rec, req)
	if rec.Header().Get("Content-Type") != "text/csv; charset=utf-8" || rec.Body.String() != "month,returns,fees\n" {
		t.Errorf("CSV: %q %q", rec.Header().Get("Content-Type"), rec.Body)
	}
}

func TestUnknownParametersAreRefused(t *testing.T) {
	c := newClient(t)
	c.Item(t, model.Item{Name: "Saw"})
	c.Lend(t, "I-0001", c.Member(t, "Ada", model.TierBasic))
	for _, path := range []string{
		"items", "items/I-0001", "items/I-0001/log", "members", "members/M-0001", "members/M-0001/log",
		"loans", "loans/L-00001", "reports/overdue", "reports/revenue", "reports/usage",
	} {
		c.wantError("read", "GET", "/api/v1/"+path+"?colour=red", "", 400, "unknown_parameter", "colour")
	}
	c.wantError("desk", "POST", "/api/v1/loans/L-00001/renew?days=9", "", 400, "unknown_parameter", "days")
	c.wantError("read", "GET", "/api/v1/reports/overdue?from=2026-01-01", "", 400, "unknown_parameter", "from")
	c.wantError("read", "GET", "/api/v1/items?a;b", "", 400, "bad_query", "")
	c.wantError("", "GET", "/api/v1/items?colour=red", "", 401, "unauthorized", "")
	if l, _ := c.Store.Loan("L-00001", c.Desk.Today()); l.Renewals != 0 {
		t.Error("a refused request renewed the loan")
	}
}

func TestLogs(t *testing.T) {
	c := newClient(t)
	c.do("admin", "POST", "/api/v1/items", `{"name":"Saw"}`)
	c.do("desk", "POST", "/api/v1/members", `{"name":"Ada Brandt","email":"ada@example.org"}`)
	c.do("desk", "POST", "/api/v1/loans", `{"item_id":"I-0001","member_id":"M-0001"}`)
	c.do("desk", "POST", "/api/v1/loans/L-00001/renew", "")
	c.do("desk", "POST", "/api/v1/loans/L-00001/return", "")

	rec, answer := c.do("read", "GET", "/api/v1/items/I-0001/log?limit=2", "")
	rows, _ := answer["data"].([]any)
	if rec.Code != 200 || answer["total"] != 4.0 || len(rows) != 2 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if first := rows[0].(map[string]any); first["by"] != "boss" || first["type"] != "item.added" || first["at"] != "2026-03-02T09:00:00Z" {
		t.Errorf("first entry: %v", first)
	}
	_, answer = c.do("read", "GET", "/api/v1/items/I-0001/log?limit=2&cursor="+answer["next_cursor"].(string), "")
	rows, _ = answer["data"].([]any)
	if len(rows) != 2 || rows[0].(map[string]any)["type"] != "loan.renewed" || answer["next_cursor"] != "" {
		t.Errorf("second page: %v", answer)
	}
	_, answer = c.do("read", "GET", "/api/v1/members/M-0001/log?sort=-seq&limit=1", "")
	last := answer["data"].([]any)[0].(map[string]any)
	if answer["total"] != 4.0 || last["by"] != "desk" || last["loan_id"] != "L-00001" || last["changes"].(map[string]any)["fee_cents"] != 0.0 {
		t.Errorf("member: %v", answer)
	}
	c.wantError("read", "GET", "/api/v1/items/I-0009/log", "", 404, "not_found", "")
	c.wantError("read", "GET", "/api/v1/members/M-0009/log", "", 404, "not_found", "")
	c.wantError("read", "GET", "/api/v1/members/M-0001/log?sort=at", "", 400, "bad_query", "sort")
}

func TestRoleReadSeesNoPersonalData(t *testing.T) {
	c := newClient(t)
	c.Item(t, model.Item{Name: "Saw", DailyFeeCents: 100})
	c.do("desk", "POST", "/api/v1/members", `{"name":"Ada Maria Brandt","email":"ada@example.org","phone":"030 5550101"}`)
	c.Lend(t, "I-0001", "M-0001")
	c.Clock.Set(testlib.Time(t, "2026-03-12T09:00:00Z"))
	for path, name := range map[string]string{
		"members": "Ada B.", "members/M-0001": "Ada B.", "members/M-0001/log": "", "loans": "Ada B.",
		"loans/L-00001": "Ada B.", "items/I-0001/log": "", "reports/overdue": "Ada B.", "reports/overdue?format=csv": "Ada B.",
	} {
		get := func(token string) string {
			req := httptest.NewRequest("GET", "/api/v1/"+path, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			c.api.ServeHTTP(rec, req)
			if rec.Code != 200 {
				t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
			}
			return rec.Body.String()
		}
		body := get("read-token")
		for _, secret := range []string{"Brandt", "Maria", "ada@", "5550101", "email", "phone"} {
			if strings.Contains(body, secret) {
				t.Errorf("%s shows %q: %s", path, secret, body)
			}
		}
		if !strings.Contains(body, name) {
			t.Errorf("%s: %q is missing: %s", path, name, body)
		}
		if name != "" && !strings.Contains(get("desk-token"), "Ada Maria Brandt") {
			t.Errorf("%s: the desk does not see the name", path)
		}
	}
	for query, want := range map[string]float64{"q=ada@example.org": 0, "q=brandt": 0, "q=ada": 1} {
		if _, answer := c.do("read", "GET", "/api/v1/members?"+query, ""); answer["total"] != want {
			t.Errorf("read, %s: %v", query, answer)
		}
		if _, answer := c.do("desk", "GET", "/api/v1/members?"+query, ""); answer["total"] != 1.0 {
			t.Errorf("desk, %s: %v", query, answer)
		}
	}
}

func TestForgetMember(t *testing.T) {
	c := newClient(t)
	c.Item(t, model.Item{Name: "Saw"})
	c.do("desk", "POST", "/api/v1/members", `{"name":"Ada Brandt","email":"ada@example.org"}`)
	c.Lend(t, "I-0001", "M-0001")
	const forget = "/api/v1/members/M-0001/forget"
	c.wantError("desk", "POST", forget, "", 403, "forbidden", "")
	c.wantError("admin", "GET", forget, "", 405, "method_not_allowed", "")
	c.wantError("admin", "POST", forget, "", 409, "open_loans", "")
	c.wantError("admin", "POST", "/api/v1/members/M-0009/forget", "", 404, "not_found", "")
	c.do("desk", "POST", "/api/v1/loans/L-00001/return", "")
	rec, m := c.do("admin", "POST", forget, "")
	if rec.Code != 200 || m["name"] != "former member" || m["email"] != "" || m["forgotten"] != true {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	c.wantError("admin", "POST", forget, "", 409, "member_forgotten", "")
	c.wantError("desk", "POST", "/api/v1/loans", `{"item_id":"I-0001","member_id":"M-0001"}`, 409, "member_forgotten", "")
	if _, l := c.do("read", "GET", "/api/v1/loans/L-00001", ""); l["member_name"] != "former member" || l["member_id"] != "M-0001" {
		t.Errorf("the loan: %v", l)
	}
	for query, want := range map[string]float64{"": 0, "?forgotten=true": 1, "?forgotten=all": 1} {
		if _, answer := c.do("read", "GET", "/api/v1/members"+query, ""); answer["total"] != want {
			t.Errorf("%s: %v", query, answer)
		}
	}
	if _, m := c.do("read", "GET", "/api/v1/members/M-0001", ""); m["name"] != "former member" {
		t.Errorf("for the role read: %v", m)
	}
}

func TestLoanHasTheFeeSoFar(t *testing.T) {
	c := newClient(t)
	c.Item(t, model.Item{Name: "Saw", DailyFeeCents: 100})
	c.Lend(t, "I-0001", c.Member(t, "Ada", model.TierBasic))
	c.Clock.Set(testlib.Time(t, "2026-03-05T09:00:00Z"))
	if _, l := c.do("read", "GET", "/api/v1/loans/L-00001", ""); l["fee_so_far_cents"] != 300.0 {
		t.Errorf("open: %v", l)
	}
	c.do("desk", "POST", "/api/v1/loans/L-00001/return", "")
	if _, l := c.do("read", "GET", "/api/v1/loans/L-00001", ""); l["fee_cents"] != 300.0 || l["fee_so_far_cents"] != nil {
		t.Errorf("returned: %v", l)
	}
}
