package form

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/navingamage/mononym/internal/chrome"
	"github.com/navingamage/mononym/internal/demo"
)

func demos(t *testing.T) *demo.Server {
	t.Helper()
	if _, err := chrome.Find(); err != nil {
		t.Skip(err)
	}
	s, err := demo.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func dump(t *testing.T, r *Report) {
	for _, x := range r.Results {
		t.Logf("%-18s %-9s %s %v typed=%q kept=%q", x.Person.ID, x.Verdict, x.Where, x.Messages, x.Typed, x.Kept)
	}
}

func TestStrictForm(t *testing.T) {
	t.Parallel()
	r, err := Run(Options{URL: demos(t).Strict})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Verdict{
		"one-name": Refused, "apostrophe": Altered, "curly-apostrophe": Refused, "hyphen": Altered,
		"spaces": Altered, "particle": Altered, "inner-capital": Altered, "accents": Accepted,
		"vietnamese": Refused, "okina": Refused, "chinese": Refused, "arabic": Refused,
		"one-letter": Refused, "long": Altered, "null": Refused, "filter": Refused, "same-twice": Refused,
		"full-stop": Accepted, "no-postcode": Refused, "letters-postcode": Refused, "no-house-number": Refused,
		"devanagari": Refused, "turkish": Refused, "po-box": Accepted,
		"foreign-phone": Refused, "no-phone": Refused, "very-old": Refused, "leap-day": Accepted,
		"plus-email": Refused, "long-domain": Refused, "slash-address": Accepted,
		"apostrophe-email": Refused, "subdomain-email": Accepted,
	}
	for _, x := range r.Results {
		if x.Verdict != want[x.Person.ID] {
			t.Errorf("%s = %s, want %s", x.Person.ID, x.Verdict, want[x.Person.ID])
		}
		if x.Verdict == Refused && len(x.Messages) == 0 {
			t.Errorf("%s was refused with no reason recorded", x.Person.ID)
		}
	}
	for _, x := range r.Results {
		if x.Person.ID == "spaces" && !strings.Contains(x.Person.Fix, "capitals") {
			t.Errorf("only the capitals changed, but the advice was %q", x.Person.Fix)
		}
		if x.Person.ID == "no-postcode" && (len(x.Messages) != 2 || x.Messages[0].Field != "State or province") {
			t.Errorf("the menu's label is wrong: %q", x.Messages)
		}
	}
	if t.Failed() {
		dump(t, r)
	}
}

// The form that makes no assumptions has to let everybody in, or the tool is
// asking for the impossible.
func TestKindForm(t *testing.T) {
	t.Parallel()
	r, err := Run(Options{URL: demos(t).Kind})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range r.Results {
		if x.Verdict != Accepted {
			t.Errorf("%s = %s", x.Person.ID, x.Verdict)
		}
	}
	if !r.Echoed {
		t.Error("the name is shown back, and that was missed")
	}
	if t.Failed() {
		dump(t, r)
	}
}

// Many forms never reload. This one posts JSON and swaps the page itself.
func TestScriptedForm(t *testing.T) {
	t.Parallel()
	demos(t) // for the browser check
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if strings.Contains(r.FormValue("n"), "'") {
				w.WriteHeader(500)
				return
			}
			fmt.Fprint(w, "ok")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<title>Join</title><div id="app"><input id="who" placeholder="Your name"><button onclick="go()">Join</button><p id="out"></p></div><script>
async function go() {
  const res = await fetch('/', {method: 'POST', body: new URLSearchParams({n: who.value})});
  out.textContent = res.ok ? 'Thanks ' + who.value.slice(0, 40) + ', see you soon' : 'Something went wrong';
}</script>`)
	}))
	defer srv.Close()
	r, err := Run(Options{URL: srv.URL, Only: []string{"one-name", "apostrophe", "long", "no-phone"}})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Verdict{"one-name": Accepted, "apostrophe": Refused, "long": Altered, "no-phone": Skipped}
	for _, x := range r.Results {
		if x.Verdict != want[x.Person.ID] {
			t.Errorf("%s = %s, want %s", x.Person.ID, x.Verdict, want[x.Person.ID])
		}
		if x.Person.ID == "apostrophe" && !strings.Contains(x.Where, "500") {
			t.Errorf("the server error was not noticed: %q", x.Where)
		}
	}
	if t.Failed() {
		dump(t, r)
	}
}

func TestBaselineMustSucceed(t *testing.T) {
	t.Parallel()
	demos(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		msg := ""
		if r.Method == http.MethodPost {
			msg = `<p class="error">Closed for the holidays</p>`
		}
		fmt.Fprint(w, msg+`<form method="post"><label>Name <input name="name"></label><button>Go</button></form>`)
	}))
	defer srv.Close()
	_, err := Run(Options{URL: srv.URL})
	if err == nil || !strings.Contains(err.Error(), "Closed for the holidays") {
		t.Errorf("err = %v", err)
	}
}

func TestEcho(t *testing.T) {
	base := &outcome{names: []string{"Anna Smith", "Smith, Anna"}, shown: "Home\nSigned in as Smith, Anna (member)\nBye"}
	e := base.context()
	if e == nil || e.order != 1 {
		t.Fatalf("context = %+v", e)
	}
	got, ok := e.extract("Home\nSigned in as O\\'Brien, Nora (member)\nBye")
	if !ok || got != `O\'Brien, Nora` {
		t.Errorf("extract = %q, %v", got, ok)
	}
	if _, ok := (&echo{}).extract("anything"); ok {
		t.Error("a name with nothing around it cannot be located")
	}
}

func page(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	if _, err := chrome.Find(); err != nil {
		t.Skip(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		h(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func verdicts(t *testing.T, o Options, want map[string]Verdict) map[string]Result {
	t.Helper()
	for id := range want {
		o.Only = append(o.Only, id)
	}
	r, err := Run(o)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Result{}
	for _, x := range r.Results {
		got[x.Person.ID] = x
		if x.Verdict != want[x.Person.ID] {
			t.Errorf("%s = %s, want %s", x.Person.ID, x.Verdict, want[x.Person.ID])
		}
	}
	if t.Failed() {
		dump(t, r)
	}
	return got
}

// Three steps, in Spanish and behind a sign-in, with Back before Next and the
// birthday in three boxes. The second step refuses without marking its reason.
func TestSteps(t *testing.T) {
	t.Parallel()
	url := page(t, func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("s"); err != nil || c.Value != "1" {
			fmt.Fprint(w, "<h1>Entrar</h1>")
			return
		}
		names := `<title>1</title><form method="post" action="/2"><label>Nombre <input name="n1" required></label><label>Apellidos <input name="n2" required></label><button type="button">Atrás</button><button>Siguiente</button></form>`
		born := `<form method="post" action="/3"><fieldset><legend>Fecha de nacimiento</legend><label>Día <input name="d"></label><label>Mes <select name="m"><option value="">-</option>`
		for i := range 12 {
			born += fmt.Sprintf(`<option value="%d">m%d</option>`, i+1, i+1)
		}
		born += `</select></label><label>Año <input name="y"></label></fieldset><button type="button">Atrás</button><button>Siguiente</button></form>`
		switch {
		case r.URL.Path == "/2":
			fmt.Fprint(w, born)
		case r.URL.Path == "/3" && r.FormValue("y") < "1930":
			fmt.Fprint(w, "<p>Revise el año</p>"+born)
		case r.URL.Path == "/3" && r.FormValue("d") == "29" && r.FormValue("m") == "2":
			w.WriteHeader(500)
		case r.URL.Path == "/3":
			fmt.Fprint(w, `<form method="post" action="/4"><label>Correo <input name="mail"></label><button>Enviar</button></form>`)
		case r.URL.Path == "/4" && strings.Contains(r.FormValue("mail"), "+"):
			fmt.Fprint(w, `<p role="alert">Correo no válido</p>`)
		case r.URL.Path == "/4":
			fmt.Fprint(w, "<h1>Listo</h1>")
		default:
			fmt.Fprint(w, names)
		}
	})
	o := Options{URL: url, Cookies: []string{"s=1"}, Steps: 3, Pictures: true}
	got := verdicts(t, o, map[string]Verdict{
		"one-name": Refused, "very-old": Refused, "leap-day": Refused, "plus-email": Refused, "arabic": Accepted, "no-postcode": Skipped,
	})
	if x := got["very-old"]; !strings.HasSuffix(x.Where, "at step 2") || len(x.Messages) == 0 || x.Messages[0].Text != "Revise el año" || len(x.Picture) == 0 {
		t.Errorf("very-old: %s %v", x.Where, x.Messages)
	}
	if x := got["plus-email"]; !strings.HasSuffix(x.Where, "at step 3") {
		t.Errorf("plus-email: %s", x.Where)
	}
	if _, err := Run(Options{URL: url}); err == nil || !strings.Contains(err.Error(), "--cookie") {
		t.Errorf("without the cookie: %v", err)
	}
	o.Steps = 1
	o.Only = []string{"arabic"}
	r, err := Run(o)
	if err != nil || !r.More {
		t.Errorf("a second form follows, and that was missed: %v", err)
	}
}

// An old form that complains with alert(), says nothing at all to some, and
// wants its dates the German way.
func TestAlertsSilenceAndDates(t *testing.T) {
	t.Parallel()
	url := page(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			fmt.Fprint(w, "<h1>Danke</h1>")
			return
		}
		fmt.Fprint(w, `<form method="post" onsubmit="return ok(this)"><label>Vorname <input name="a"></label><label>Name <input name="b"></label>
<label>Geburtsdatum (TT.MM.JJJJ) <input name="c"></label><button>Weiter</button></form><script>
function ok(f) {
  if (!/^\d\d\.\d\d\.\d{4}$/.test(f.c.value) || +f.c.value.slice(3, 5) > 12) { alert('Datum?'); return false }
  if (f.c.value.startsWith('29.02')) { return false }
  if (/'/.test(f.b.value)) { alert('Name ungültig'); return false }
}</script>`)
	})
	got := verdicts(t, Options{URL: url}, map[string]Verdict{"apostrophe": Refused, "leap-day": Refused, "accents": Accepted})
	if x := got["apostrophe"]; len(x.Messages) != 1 || x.Messages[0].Text != "Name ungültig" {
		t.Errorf("the alert was not recorded: %v", x.Messages)
	}
}

func TestDateLayout(t *testing.T) {
	for hint, want := range map[string]string{
		"DD/MM/YYYY": "02/01/2006", "Date of birth (yyyy-mm-dd)": "2006-01-02", "m/d/yy": "01/02/06",
		"TT.MM.JJJJ": "02.01.2006", "JJ/MM/AAAA": "02/01/2006", "dd - mm - yyyy": "02 - 01 - 2006",
		"Date of birth": "", "dd/dd/yyyy": "", "": "",
	} {
		if got := dateLayout(hint); got != want {
			t.Errorf("dateLayout(%q) = %q, want %q", hint, got, want)
		}
	}
}
