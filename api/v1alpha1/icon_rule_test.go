package v1alpha1

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The CEL rule on spec.icon uses RE2, as Go's regexp does: compile the pattern
// out of the generated CRD and check what it refuses.
func TestIconRuleRefusesActiveContent(t *testing.T) {
	raw, err := os.ReadFile("../../config/crd/bases/dashboard.homelab.io_dashboardapps.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`rule: '!self\.matches\(''(.*)''\)'`).FindSubmatch(raw)
	if m == nil {
		t.Fatal("icon rule not found in the generated CRD")
	}
	re := regexp.MustCompile(strings.ReplaceAll(string(m[1]), `\\`, `\`))

	for _, bad := range []string{
		`<svg onload=alert(1)>`, `<svg/onload=alert(1)>`, `<svg x="1"onload=alert(1)>`,
		`<SCRIPT>x</SCRIPT>`, `<a href="JavaScript:x">`, "<svg\nonclick = x>",
	} {
		if !re.MatchString(bad) {
			t.Errorf("rule lets %q through", bad)
		}
	}
	for _, good := range []string{
		`<svg/>`, `<svg font-family="x" stroke-linejoin="round" xmlns:xlink="u"><path d="M0 0"/></svg>`,
		`<svg viewBox="0 0 1 1" data-icon="on" preserveAspectRatio="none"/>`,
	} {
		if re.MatchString(good) {
			t.Errorf("rule refuses %q", good)
		}
	}
}
