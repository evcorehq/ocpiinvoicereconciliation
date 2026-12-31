//go:build !unit && !integration

package ocpi230_test

import (
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpiinvoicereconciliation/ocpi230"
)

const (
	allExamples = -1
	moduleName  = "/invoicereconciliation"
)

// TestSpecURLs reads every example URL of the Sender Interface in the Invoice
// Reconciliation chapter and builds the same URL again.
func TestSpecURLs(t *testing.T) {
	t.Parallel()

	const (
		lists    = 4
		urlGroup = 1
	)

	chapter, err := os.ReadFile(
		"testdata/spec/mod_invoice_reconciliation.asciidoc",
	)
	if err != nil {
		t.Fatal(err)
	}

	sender, _, found := strings.Cut(
		string(chapter), "\n==== Receiver Interface\n",
	)
	if !found {
		t.Fatal("the chapter has no Receiver Interface")
	}

	examples := regexp.MustCompile("`\\+(https://.*)\\+`").
		FindAllStringSubmatch(sender, allExamples)
	if len(examples) != lists {
		t.Errorf("got %d examples, want %d", len(examples), lists)
	}

	for _, example := range examples {
		checkURL(t, example[urlGroup])
	}
}

// checkURL reads the example URL in text and builds it again. The parameters
// can be in another order, each date gets a "Z", and a "/" at the end of the
// path is not kept.
func checkURL(t *testing.T, text string) {
	t.Helper()

	want, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	_, path, _ := strings.Cut(want.EscapedPath(), moduleName)

	got, err := ocpi230.ParseSender(
		http.MethodGet, path, want.Query(),
	)
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}

	before, _, _ := strings.Cut(text, moduleName)

	endpoint, err := types.NewURL(before + moduleName)
	if err != nil {
		t.Fatal(err)
	}

	expected := endpoint.Value() + "?" + withZone(want.Query()).Encode()

	built, err := got.URL(endpoint)
	if err != nil || built != expected {
		t.Errorf("got %s, %v, want %s", built, err, expected)
	}
}

// withZone returns query with a "Z" at the end of each date.
func withZone(query url.Values) url.Values {
	for _, name := range []string{"date_from", "date_to"} {
		if query.Has(name) {
			query.Set(name, query.Get(name)+"Z")
		}
	}

	return query
}
