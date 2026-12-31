//go:build !functional && !integration

package ocpi230_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpiinvoicereconciliation/ocpi230"
)

const (
	recordPath = "/NL/TNM/12"

	countryCodeName = "country_code"
	partyIdName     = "party_id"
	idName          = "id"
)

// getFields returns the fields that recordPath names.
func getFields(tb testing.TB) ocpi230.GetRecordFields {
	tb.Helper()

	return ocpi230.GetRecordFields{
		CountryCode: must[types.CiString2](tb)(types.NewCiString2("NL")),
		PartyId:     must[types.CiString3](tb)(types.NewCiString3("TNM")),
		Id:          must[types.CiString36](tb)(types.NewCiString36("12")),
	}
}

// ownedRequest is a request to the Receiver Interface.
type ownedRequest interface {
	ocpi230.Request
	CountryCode() types.CiString2
	PartyId() types.CiString3
	Id() types.CiString36
}

func TestOwnedRequests_RoundTrip(t *testing.T) {
	t.Parallel()

	fields := getFields(t)

	for method, sent := range map[string]ownedRequest{
		http.MethodGet: must[ocpi230.GetRecord](t)(
			ocpi230.NewGetRecord(fields),
		),
		http.MethodDelete: must[ocpi230.DeleteRecord](t)(
			ocpi230.NewDeleteRecord(
				ocpi230.DeleteRecordFields(fields),
			),
		),
	} {
		checkRequest(t, sent, method, recordPath, "")
		checkReceived(t, sent, recordPath)

		if sent.CountryCode() != fields.CountryCode ||
			sent.PartyId() != fields.PartyId ||
			sent.Id() != fields.Id {
			t.Errorf("got %v", sent)
		}
	}
}

// checkReceived checks that ParseReceiver reads want from path.
func checkReceived(
	t *testing.T, want ocpi230.Request, path string,
) {
	t.Helper()

	got, err := ocpi230.ParseReceiver(
		want.Method(), path, want.Body(),
	)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestReceiver_NeedsEachParameter(t *testing.T) {
	t.Parallel()

	var fields ocpi230.GetRecordFields

	_, getErr := ocpi230.NewGetRecord(fields)
	_, deleteErr := ocpi230.NewDeleteRecord(
		ocpi230.DeleteRecordFields(fields),
	)
	_, readErr := ocpi230.ParseReceiver(
		http.MethodGet, "///", nil,
	)

	for _, err := range []error{getErr, deleteErr, readErr} {
		checkFaults(
			t, err, types.ErrEmptyValue,
			countryCodeName, partyIdName, idName,
		)
	}
}

func TestParseReceiver_RefusesOtherRequests(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		method, path string
		want         error
	}{
		{http.MethodGet, "/NL", ocpi230http.ErrUnknownRequest},
		{http.MethodDelete, "/NL/TNM", ocpi230http.ErrUnknownRequest},
		{
			http.MethodDelete, recordPath + slash,
			ocpi230http.ErrUnknownRequest,
		},
		{http.MethodPost, recordPath, ocpi230http.ErrMethodNotAllowed},
		{http.MethodPatch, recordPath, ocpi230http.ErrMethodNotAllowed},
		{http.MethodDelete, "/NLD/TNM/12", types.ErrInvalidValue},
	} {
		got, err := ocpi230.ParseReceiver(
			test.method, test.path, nil,
		)
		checkRefused(t, got, err, test.want)
	}
}

func FuzzParseReceiver(f *testing.F) {
	f.Add(http.MethodGet, recordPath, "")
	f.Add(http.MethodGet, "/NL/TNM/..", "")
	f.Add(http.MethodPut, recordPath, recordJSON)
	f.Add(http.MethodPost, slash, recordJSON)
	f.Add(http.MethodDelete, "/nl/tnm/%2F%3F", "")

	f.Fuzz(checkReceiver)
}

// checkReceiver checks that ParseReceiver returns one of the errors that it
// lists, or a request that is the same after it is built and read.
func checkReceiver(t *testing.T, method, path, body string) {
	t.Helper()

	got, err := ocpi230.ParseReceiver(
		method, path, json.RawMessage(body),
	)
	if err != nil {
		checkListed(t, got, err)

		return
	}

	text, err := got.URL(must[types.URL](t)(types.NewURL(endpoint)))
	if err != nil {
		checkDots(t, err)

		return
	}

	checkReceived(t, got, strings.TrimPrefix(text, endpoint))
}

// checkDots checks that err is only about identifiers "." or "..", which can be
// read, but not sent.
func checkDots(t *testing.T, err error) {
	t.Helper()

	checkRefused[any](t, nil, err, types.ErrInvalidValue)

	if slices.ContainsFunc(
		types.ValidationErrors(err), func(fault *types.ValidationError) bool {
			return fault.Value != "." && fault.Value != ".."
		},
	) {
		t.Errorf("got %v, want only faults of dot segments", err)
	}
}
