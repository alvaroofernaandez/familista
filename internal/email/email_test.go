package email

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

const (
	sentinelReserver = "ZZ-Tía Pepa-ZZ"
	sentinelWish     = "ZZ-Bicicleta reservada-ZZ"
)

func fixtures() map[Kind]Data {
	return map[Kind]Data{
		KindWelcome:      Welcome{Name: "Lucía", CartaURL: "https://familista.test/carta"},
		KindFamilyInvite: FamilyInvite{InviterName: "Marta", FamilyName: "familia Ruiz", InviteURL: "https://familista.test/i/abc"},
		KindMemberJoined: MemberJoined{AdminName: "Marta", MemberName: "Pablo", FamilyName: "familia Ruiz", FamilyURL: "https://familista.test/f"},
		KindReservationConfirmed: ReservationConfirmation{
			ReserverName: sentinelReserver, HolderName: "Lucía",
			Wish:      Wish{Title: sentinelWish, Note: "Talla 38, color azul", Price: "49,90 €", StoreURL: "https://tienda.test/p/1"},
			FamilyURL: "https://familista.test/f",
		},
		KindReservedWishRemoved: ReservedWishRemoved{ReserverName: sentinelReserver, HolderName: "Lucía", WishTitle: sentinelWish, FamilyURL: "https://familista.test/f"},
		KindOccasionReminder:    OccasionReminder{Name: "Lucía", OccasionName: "Reyes Magos", OccasionDate: time.Date(2027, 1, 6, 0, 0, 0, 0, time.UTC), DaysLeft: 10, FamilyURL: "https://familista.test/f"},
		KindSuggestionReceived:  SuggestionReceived{Name: "Lucía", SuggestionTitle: "Poder añadir fotos a los deseos"},
		KindSuggestionShipped:   SuggestionShipped{Name: "Lucía", SuggestionTitle: "Poder añadir fotos a los deseos", AppURL: "https://familista.test"},
		KindVerificationCode:    VerificationCode{Code: "482913", Minutes: 10},
		KindAccountDeleted:      AccountDeleted{Name: "Lucía"},
		KindMagicLink:           MagicLink{EntryURL: "https://familista.test/entrar/xyz", Minutes: 15},
	}
}

var (
	markerRe      = regexp.MustCompile(`\{\{|\}\}|<no value>|%!|&lt;no value|<nil>`)
	technicalRe   = regexp.MustCompile(`(?i)\b(token|null|undefined|nan|servidor|base de datos|api|json|request|endpoint|cache|caché|timeout|backend|query|payload|webhook|cookies?|parámetro|excepción|sesión expirada|debug|log|uuid|html|smtp|error \d+|erro?r_)\b`)
	forbiddenTerm = regexp.MustCompile(`(?i)\b(wishlist|lista de deseos|usuarios?|login|URL|link)\b`)
	stripTags     = regexp.MustCompile(`(?s)<style.*?</style>|<[^>]*>`)
)

func TestFixturesCoverEveryKind(t *testing.T) {
	fx := fixtures()
	for _, k := range Kinds() {
		d, ok := fx[k]
		if !ok {
			t.Errorf("no fixture for %s", k)
			continue
		}
		if d.Kind() != k {
			t.Errorf("fixture for %s reports kind %s", k, d.Kind())
		}
	}
}

func TestRenderEveryTemplate(t *testing.T) {
	for _, k := range Kinds() {
		t.Run(string(k), func(t *testing.T) {
			m, err := Render(k, fixtures()[k])
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			for name, v := range map[string]string{"subject": m.Subject, "preview": m.Preview, "html": m.HTML, "text": m.Text} {
				if strings.TrimSpace(v) == "" {
					t.Errorf("%s is empty", name)
				}
				if markerRe.MatchString(v) {
					t.Errorf("%s has an unexecuted marker: %q", name, markerRe.FindString(v))
				}
			}
			if strings.ContainsAny(m.Subject, "\r\n") {
				t.Errorf("subject has a line break")
			}
			if len([]rune(m.Subject)) > 70 {
				t.Errorf("subject too long: %q", m.Subject)
			}
			if !strings.Contains(m.HTML, `name="color-scheme"`) || !strings.Contains(m.HTML, `lang="es"`) {
				t.Errorf("html misses color-scheme meta or lang")
			}
			if !strings.Contains(m.HTML, m.Preview) {
				t.Errorf("html does not carry the preview text")
			}
			if !strings.Contains(m.HTML, "<img") || !strings.Contains(m.HTML, `alt="Familista"`) {
				t.Errorf("html misses the logo")
			}
			// The logo travels inside the message: a URL would be unreachable behind a login.
			if !strings.Contains(m.HTML, `src="cid:`+LogoCID+`"`) || strings.Contains(m.HTML, "logo.png") {
				t.Errorf("html does not reference the embedded logo by cid")
			}
		})
	}
}

func TestNoTechnicalWordsOrForbiddenTerms(t *testing.T) {
	for _, k := range Kinds() {
		m, err := Render(k, fixtures()[k])
		if err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		visible := stripTags.ReplaceAllString(m.HTML, " ")
		for name, v := range map[string]string{"subject": m.Subject, "preview": m.Preview, "html": visible, "text": m.Text} {
			if w := technicalRe.FindString(v); w != "" {
				t.Errorf("%s %s contains technical word %q", k, name, w)
			}
			if w := forbiddenTerm.FindString(v); w != "" {
				t.Errorf("%s %s contains forbidden term %q", k, name, w)
			}
		}
		if n := strings.Count(m.Text, "!"); n > 2 { // pairs of ¡ !
			t.Errorf("%s: too many exclamations", k)
		}
	}
}

func TestPlainTextHasLinksAndNoTags(t *testing.T) {
	for _, k := range Kinds() {
		m, _ := Render(k, fixtures()[k])
		if strings.Contains(m.Text, "<") {
			t.Errorf("%s text contains markup", k)
		}
		if !strings.Contains(m.Text, "Familista") {
			t.Errorf("%s text misses sign-off", k)
		}
	}
}

func TestRenderRejectsMismatchedData(t *testing.T) {
	if _, err := Render(KindWelcome, MagicLink{EntryURL: "x"}); err == nil {
		t.Fatal("expected an error for mismatched data")
	}
	if _, err := Render(Kind("nope"), Welcome{}); err == nil {
		t.Fatal("expected an error for unknown kind")
	}
}

func TestHTMLEscapesUserText(t *testing.T) {
	m, err := Render(KindWelcome, Welcome{Name: `<script>alert(1)</script>`, CartaURL: "https://familista.test/carta"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(m.HTML, "<script>") {
		t.Fatal("name not escaped")
	}
}

func TestReserverEmailsCarryReservationData(t *testing.T) {
	// Control for the privacy test: the sentinels are visible where they belong.
	for _, k := range []Kind{KindReservationConfirmed, KindReservedWishRemoved} {
		m, err := Render(k, fixtures()[k])
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(m.HTML, sentinelWish) || !strings.Contains(m.Text, sentinelWish) {
			t.Errorf("%s should show the wish", k)
		}
	}
}

func TestHolderFacingEmailsLeakNoReservation(t *testing.T) {
	reservationWords := regexp.MustCompile(`(?i)reserv|apartad|ZZ-`)
	var checked int
	for _, k := range Kinds() {
		if !HolderFacing(k) {
			continue
		}
		checked++
		d := fixtures()[k]
		assertNoReservationFields(t, reflect.TypeOf(d), "")
		m, err := Render(k, d)
		if err != nil {
			t.Fatal(err)
		}
		for name, v := range map[string]string{"subject": m.Subject, "preview": m.Preview, "html": m.HTML, "text": m.Text} {
			for _, s := range []string{sentinelReserver, sentinelWish} {
				if strings.Contains(v, s) {
					t.Errorf("%s %s leaks %q", k, name, s)
				}
			}
			if w := reservationWords.FindString(v); w != "" {
				t.Errorf("%s %s mentions reservations: %q", k, name, w)
			}
		}
	}
	if checked != 9 {
		t.Fatalf("expected 9 holder-facing kinds, got %d", checked)
	}
	if HolderFacing(KindReservationConfirmed) || HolderFacing(KindReservedWishRemoved) {
		t.Fatal("reserver emails must not be classified as holder-facing")
	}
}

func TestTemplateSourcesOfHolderFacingKindsHaveNoReservationWords(t *testing.T) {
	for _, k := range Kinds() {
		if !HolderFacing(k) {
			continue
		}
		for _, ext := range []string{"html", "txt", "meta"} {
			b, err := templateFS.ReadFile(fmt.Sprintf("templates/%s.%s.tmpl", k, ext))
			if err != nil {
				t.Fatalf("%s.%s: %v", k, ext, err)
			}
			if regexp.MustCompile(`(?i)reserv|apartad`).Match(b) {
				t.Errorf("%s.%s mentions reservations", k, ext)
			}
		}
	}
}

func assertNoReservationFields(t *testing.T, ty reflect.Type, path string) {
	t.Helper()
	if ty.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < ty.NumField(); i++ {
		f := ty.Field(i)
		if strings.Contains(strings.ToLower(f.Name), "reserv") {
			t.Errorf("%s%s.%s: holder-facing data has a reservation field", path, ty.Name(), f.Name)
		}
		assertNoReservationFields(t, f.Type, path+ty.Name()+".")
	}
}

func TestDateInWords(t *testing.T) {
	m, _ := Render(KindOccasionReminder, fixtures()[KindOccasionReminder])
	if !strings.Contains(m.Text, "6 de enero de 2027") || !strings.Contains(m.Text, "10 días") {
		t.Errorf("reminder lacks date in words: %s", m.Text)
	}
	one, _ := Render(KindOccasionReminder, OccasionReminder{Name: "A", OccasionName: "Navidad", OccasionDate: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), DaysLeft: 1, FamilyURL: "https://x.test"})
	if !strings.Contains(one.Text, "Falta 1 día") {
		t.Errorf("singular not handled: %s", one.Text)
	}
}

func TestMagicLinkCarriesCodeFallback(t *testing.T) {
	with, err := Render(KindMagicLink, MagicLink{EntryURL: "https://familista.test/entrar/enlace?t=x", Code: "482913", Minutes: 15})
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]string{"html": with.HTML, "text": with.Text} {
		if !strings.Contains(v, "482913") {
			t.Errorf("%s lacks the code", name)
		}
	}
	without, err := Render(KindMagicLink, MagicLink{EntryURL: "https://familista.test/entrar/enlace?t=x", Minutes: 15})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(without.Text, "código") {
		t.Error("text mentions a code although none was given")
	}
}
