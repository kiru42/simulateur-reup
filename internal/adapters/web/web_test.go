package web

// The site as a browser sees it: requests through every middleware, on a real
// SQLite database in a temporary directory.

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/kiru42/simulateur-reup/internal/adapters/auth"
	"github.com/kiru42/simulateur-reup/internal/adapters/sqlite"
	"github.com/kiru42/simulateur-reup/internal/app"
	"github.com/kiru42/simulateur-reup/internal/domain"
)

type plainPasswords struct{} // bcrypt is slow on purpose

func (plainPasswords) Hash(p string) (string, error) { return "hash:" + p, nil }
func (plainPasswords) Check(h, p string) bool        { return h == "hash:"+p }

func newSite(t *testing.T) *fiber.App {
	t.Helper()
	conn, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	signer, err := auth.NewSigner(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{
		App:    app.New(app.Deps{Users: &sqlite.Users{DB: conn}, Scenarios: &sqlite.Scenarios{DB: conn}, Passwords: plainPasswords{}}),
		Signer: signer, Log: slog.New(slog.DiscardHandler), AppName: "Test", Ready: conn.PingContext,
	}
	return s.Fiber()
}

// browser keeps the cookies between requests.
type browser struct {
	t       *testing.T
	site    *fiber.App
	cookies map[string]string
}

func newBrowser(t *testing.T, site *fiber.App) *browser {
	b := &browser{t: t, site: site, cookies: map[string]string{}}
	b.do("GET", "/login", nil) // gets the CSRF cookie
	return b
}

type answer struct {
	*http.Response
	body string
}

// do sends a request with its CSRF token; headers are name, value pairs.
func (b *browser) do(method, path string, form url.Values, headers ...string) answer {
	b.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set(csrfHeader, b.cookies[csrfCookie])
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	for name, value := range b.cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	res, err := b.site.Test(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	for _, c := range res.Cookies() {
		if c.Value == "" {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c.Value
		}
	}
	return answer{res, string(body)}
}

func (b *browser) register(name string) {
	b.t.Helper()
	res := b.do("POST", "/register", url.Values{"name": {name}, "email": {name + "@example.com"},
		"password": {"secret12"}, "password_confirmation": {"secret12"}})
	b.want(res, http.StatusSeeOther)
}

func (b *browser) want(res answer, status int, contains ...string) {
	b.t.Helper()
	if res.StatusCode != status {
		b.t.Errorf("%s %s: status %d, want %d", res.Request.Method, res.Request.URL, res.StatusCode, status)
	}
	for _, s := range contains {
		if !strings.Contains(res.body, s) {
			b.t.Errorf("%s %s: no %q in:\n%s", res.Request.Method, res.Request.URL, s, res.body)
		}
	}
}

func TestSignedOut(t *testing.T) {
	b := newBrowser(t, newSite(t))
	b.want(b.do("GET", "/healthz", nil), http.StatusOK, "ok")
	b.want(b.do("GET", "/login", nil), http.StatusOK, "Se connecter")
	b.want(b.do("GET", "/nope", nil), http.StatusNotFound, "existe pas")
	for _, path := range []string{"/scenarios", "/account"} {
		if res := b.do("GET", path, nil); res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/login" {
			t.Errorf("GET %s: %d to %q, want the sign-in page", path, res.StatusCode, res.Header.Get("Location"))
		}
	}
	// htmx follows no 303: it gets a header instead.
	if res := b.do("GET", "/scenarios", nil, "HX-Request", "true"); res.Header.Get("HX-Redirect") != "/login" {
		t.Errorf("htmx: %d, HX-Redirect %q", res.StatusCode, res.Header.Get("HX-Redirect"))
	}
}

func TestAccount(t *testing.T) {
	site := newSite(t)
	b := newBrowser(t, site)
	b.want(b.do("POST", "/register", url.Values{"name": {"Ana"}, "email": {"nope"}, "password": {"secret12"}, "password_confirmation": {"secret12"}}),
		http.StatusUnprocessableEntity, "pas valide", `value="Ana"`)
	b.register("ana")
	b.want(b.do("GET", "/account", nil), http.StatusOK, "ana@example.com")

	// Another device is signed out by a password change; this one isn't.
	other := newBrowser(t, site)
	other.want(other.do("POST", "/login", url.Values{"email": {"ana@example.com"}, "password": {"secret12"}}), http.StatusSeeOther)
	other.want(other.do("GET", "/scenarios", nil), http.StatusOK)
	b.want(b.do("POST", "/account/password", url.Values{"current_password": {"secret12"}, "password": {"secret34"},
		"password_confirmation": {"secret34"}}), http.StatusSeeOther)
	b.want(b.do("GET", "/account", nil), http.StatusOK, "Mot de passe changé.")
	other.want(other.do("GET", "/scenarios", nil), http.StatusSeeOther)

	b.want(b.do("POST", "/logout", nil), http.StatusSeeOther)
	b.want(b.do("GET", "/scenarios", nil), http.StatusSeeOther)
}

func TestSimulator(t *testing.T) {
	b := newBrowser(t, newSite(t)) // no account needed
	htmx := []string{"HX-Request", "true"}

	b.want(b.do("GET", "/", nil), http.StatusOK, "<!doctype html>", euros(310_000_00), "Dès l'année 7", "Connectez-vous")
	b.want(b.do("GET", "/", nil), http.StatusOK, "il manque jusqu'à "+euros(20_000_00), euros(1_535_000_00))
	b.want(b.do("GET", "/?dividends=60000", nil), http.StatusOK, "sans autre apport")
	b.want(b.do("GET", "/?extra=2&reserve=20", nil), http.StatusOK, "en gardant au moins 20 % de cash", `name="reserve"`)
	b.want(b.do("GET", "/?payout=140000", nil), http.StatusOK, "Vous pouvez vous verser "+euros(140_000_00), "dès l'année 11", euros(1_400_000_00))
	b.want(b.do("GET", "/?payout=140000&payout_start=10", nil), http.StatusOK, "à découvert")
	b.want(b.do("GET", "/?payout=10000000", nil), http.StatusOK, "ne peut pas vous verser")
	b.want(b.do("GET", "/?dividends=0", nil), http.StatusOK, "Sans dividendes")
	b.want(b.do("GET", "/?dividends_end=3", nil), http.StatusOK, "par an jusqu&#39;à l&#39;année 3", euros(160_000_00), `name="dividends_end"`)
	b.want(b.do("GET", "/?dividends_end=99", nil), http.StatusUnprocessableEntity, "dernière année de dividendes")
	b.want(b.do("GET", "/?extra=1", nil), http.StatusOK, "peut prendre 34 millésimes", "dès l'année 7, 14 au total", euros(1_650_000_00), `value="1" selected`)
	res := b.do("GET", "/simulation?commitment=50+000&vintages=20&horizon=20&multiple=1%2C7&delay=0", nil, htmx...)
	b.want(res, http.StatusOK, euros(155_000_00), "<svg")
	if strings.Contains(res.body, "<html") {
		t.Error("htmx got a whole page")
	}
	if got := res.Header.Get("HX-Replace-Url"); !strings.HasPrefix(got, "/?commitment=50+000&") {
		t.Errorf("HX-Replace-Url %q", got)
	}
	// The address of a simulation opens as a page, for htmx going back too.
	b.want(b.do("GET", "/?vintages=1", nil, htmx...), http.StatusOK, "<html", "ne suffisent jamais")
	b.want(b.do("GET", "/simulation?vintages=1", nil), http.StatusSeeOther)

	res = b.do("GET", "/simulation?commitment=%3Cb%3E", nil, htmx...)
	b.want(res, http.StatusUnprocessableEntity, "entre 1 000 €")
	if res.Header.Get("HX-Replace-Url") != "" {
		t.Error("a wrong plan changed the address")
	}
	b.want(b.do("GET", "/?commitment=%3Cb%3E", nil), http.StatusUnprocessableEntity, `value="&lt;b&gt;"`, `aria-invalid="true"`)
}

// Every allowed plan draws finite charts.
func TestCharts(t *testing.T) {
	for _, p := range []domain.Plan{
		domain.DefaultPlan,
		{Commitment: domain.MinCommitment, Vintages: 1, Horizon: domain.MinHorizon, Multiple: domain.MinMultiple, Delay: domain.MaxDelay},
		{Commitment: domain.MaxCommitment, Vintages: domain.MaxHorizon, Horizon: domain.MaxHorizon, Multiple: domain.MaxMultiple},
	} {
		s := domain.Simulate(p)
		for _, c := range []chart{flowChart(s), wealthChart(s)} {
			if len(c.Ticks) < 3 || len(c.Ticks) > 9 || len(c.Bands) != p.Horizon {
				t.Errorf("%+v: %d ticks, %d bands", p, len(c.Ticks), len(c.Bands))
			}
			for _, shape := range append(c.Bars, c.Lines...) {
				if strings.Contains(shape.Path, "NaN") || strings.Contains(shape.Path, "Inf") {
					t.Errorf("%+v: path %s", p, shape.Path)
				}
			}
		}
	}
}

func TestEuros(t *testing.T) {
	for cents, want := range map[int64]string{0: "0 €", 99_950: "1_000 €", 310_000_00: "310_000 €", -1_234_567_00: "−1_234_567 €"} {
		want = strings.NewReplacer("_", narrowSpace, " ", hardSpace).Replace(want)
		if got := euros(cents); got != want {
			t.Errorf("euros(%d) = %q, want %q", cents, got, want)
		}
	}
	if got := shortEuros(-1_240_000_00); got != "−1,2"+hardSpace+"M€" {
		t.Errorf("shortEuros: %q", got)
	}
}

func TestScenarios(t *testing.T) {
	site := newSite(t)
	b := newBrowser(t, site)
	b.register("ana")
	htmx := []string{"HX-Request", "true"}
	scenario := url.Values{"name": {"<b>Retraite</b>"}, "commitment": {"200000"}, "dividends": {"70000"}, "extra": {"2"}, "dividends_end": {"12"}, "payout": {"1000"}, "payout_start": {"18"}, "reserve": {"5"}}

	b.want(b.do("GET", "/scenarios", nil), http.StatusOK, "Aucun scénario")
	b.want(b.do("POST", "/scenarios", scenario), http.StatusSeeOther)
	b.want(b.do("GET", "/scenarios", nil), http.StatusOK, "&lt;b&gt;Retraite&lt;/b&gt;", euros(200_000_00)+"</td>", "commitment=200000", "dividends=70000", "extra=2", "dividends_end=12", "payout=1000", "payout_start=18", "reserve=5", euros(3_000_00), "le maximum de millésimes", "Scénario enregistré.")

	if res := b.do("POST", "/scenarios", scenario, htmx...); res.Header.Get("HX-Redirect") != "/scenarios" {
		t.Errorf("htmx: %d, HX-Redirect %q", res.StatusCode, res.Header.Get("HX-Redirect"))
	}
	scenario.Set("name", " ")
	res := b.do("POST", "/scenarios", scenario, htmx...)
	b.want(res, http.StatusUnprocessableEntity, "Donnez un nom", `value="200000"`)
	if strings.Contains(res.body, "<html") {
		t.Error("htmx got a whole page")
	}
	b.want(b.do("POST", "/scenarios", scenario), http.StatusUnprocessableEntity, "<html", "Donnez un nom")

	// Someone else sees none of it.
	bob := newBrowser(t, site)
	bob.register("bob")
	bob.want(bob.do("GET", "/scenarios", nil), http.StatusOK, "Aucun scénario")
	bob.want(bob.do("DELETE", "/scenarios/1", nil, htmx...), http.StatusNotFound)

	b.want(b.do("DELETE", "/scenarios/x", nil, htmx...), http.StatusNotFound)
	b.want(b.do("DELETE", "/scenarios/1", nil, htmx...), http.StatusOK, "Retraite")
	b.want(b.do("DELETE", "/scenarios/2", nil, htmx...), http.StatusOK, "Aucun scénario")
}

func TestCSRF(t *testing.T) {
	b := newBrowser(t, newSite(t))
	b.register("ana")
	scenario := url.Values{"name": {"Forged"}}
	b.want(b.do("POST", "/scenarios", scenario, csrfHeader, ""), http.StatusForbidden)
	b.want(b.do("POST", "/scenarios", scenario, csrfHeader, "wrong"), http.StatusForbidden)
	// A form sent without JavaScript carries the token in a field.
	scenario.Set("_csrf", b.cookies[csrfCookie])
	b.want(b.do("POST", "/scenarios", scenario, csrfHeader, ""), http.StatusSeeOther)
}

func TestSecurityHeaders(t *testing.T) {
	b := newBrowser(t, newSite(t))
	res := b.do("GET", "/", nil)
	for name, want := range map[string]string{
		"Content-Security-Policy": contentSecurityPolicy, "X-Frame-Options": "DENY",
		"X-Content-Type-Options": "nosniff", "Cache-Control": "no-store",
	} {
		if got := res.Header.Get(name); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	// The policy forbids inline scripts and styles: the pages have none.
	for _, inline := range []string{"<script>", "<style", " style=", " onclick="} {
		if strings.Contains(res.body, inline) {
			t.Errorf("the page has an inline %q", inline)
		}
	}
}

func TestLoginIsLimited(t *testing.T) {
	b := newBrowser(t, newSite(t))
	guess := url.Values{"email": {"ana@example.com"}, "password": {"guess"}}
	for range 10 {
		b.want(b.do("POST", "/login", guess), http.StatusUnprocessableEntity)
	}
	b.want(b.do("POST", "/login", guess), http.StatusTooManyRequests, "Trop de tentatives.")
}
