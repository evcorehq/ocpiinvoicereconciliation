//go:build !functional && !integration

package ocpi230_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpiinvoicereconciliation/ocpi230"
)

const (
	recordJSON = `{"country_code":"NL","party_id":"TNM","id":"12",` +
		`"invoice_id":"2024-03","cdrs":["1","2"],` +
		`"last_updated":"2024-04-02T09:00:00Z"}`

	once = 1
)

// newRecord returns the InvoiceReconciliationRecord in text.
func newRecord(
	tb testing.TB, text string,
) types.InvoiceReconciliationRecord {
	tb.Helper()

	return must[ocpi230http.Decoded[types.InvoiceReconciliationRecord]](tb)(
		ocpi230http.Decode[types.InvoiceReconciliationRecord](
			json.RawMessage(text),
		),
	).Value
}

func TestPostRecord_RoundTrips(t *testing.T) {
	t.Parallel()

	sent := must[ocpi230.PostRecord](t)(
		ocpi230.NewPostRecord(newRecord(t, recordJSON)),
	)
	checkRequest(t, sent, http.MethodPost, "", string(sent.Body()))
	checkReceived(t, sent, "")
	checkReceived(t, sent, slash)

	if !reflect.DeepEqual(
		newRecord(t, string(sent.Body())), newRecord(t, recordJSON),
	) {
		t.Errorf("got %s", sent.Body())
	}
}

func TestPostRecord_KeepsTheReceivedBody(t *testing.T) {
	t.Parallel()

	body := strings.Replace(recordJSON, `{`, `{ "vendor": 1, `, once)

	received := must[ocpi230.Request](t)(
		ocpi230.ParseReceiver(
			http.MethodPost, slash, []byte(body),
		),
	)
	checkRequest(t, received, http.MethodPost, "", body)

	got, isPost := received.(ocpi230.PostRecord)
	if !isPost || !reflect.DeepEqual(got.Record(), newRecord(t, recordJSON)) {
		t.Errorf("got %v", received)
	}

	checkUnknownCopied(t, got.Unknown)
}

func TestPostRecord_NeedsAValidRecord(t *testing.T) {
	t.Parallel()

	sent, err := ocpi230.NewPostRecord(
		types.InvoiceReconciliationRecord{},
	)
	checkRefused(t, sent, err, types.ErrEmptyValue)

	for body, want := range map[string]error{
		"":   ocpi230http.ErrInvalidJSON,
		`{}`: types.ErrEmptyValue,
	} {
		got, err := ocpi230.ParseReceiver(
			http.MethodPost, "", []byte(body),
		)
		checkRefused(t, got, err, want)
	}
}

// Only a POST uses the URL of the endpoint itself.
func TestParseReceiver_RefusesOtherMethodsWithoutARecord(t *testing.T) {
	t.Parallel()

	for _, method := range []string{
		http.MethodGet, http.MethodPut, http.MethodPatch, http.MethodDelete,
	} {
		got, err := ocpi230.ParseReceiver(
			method, slash, []byte(recordJSON),
		)
		checkRefused(t, got, err, ocpi230http.ErrMethodNotAllowed)
	}
}

// checkUnknownCopied fails the test unless a request returns the one unknown
// field vendor, and keeps it when a caller changes the result.
func checkUnknownCopied(
	t *testing.T, unknown func() []ocpi230http.UnknownField,
) {
	t.Helper()

	const twice = 2

	want := []ocpi230http.UnknownField{
		{Path: "vendor", Value: json.RawMessage("1")},
	}

	for range twice {
		got := unknown()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}

		for _, field := range got {
			clear(field.Value)
		}
	}
}
