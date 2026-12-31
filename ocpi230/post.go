package ocpi230

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

// PostRecord is the request of a party that "Creates a new
// InvoiceReconciliationRecord" in the system of the other party, on the
// Receiver Interface. Its URL is the endpoint, without the identifiers.
//
// Spec: OCPI 2.3.0 Edition 2, Invoice Reconciliation, Receiver Interface, POST
// Method.
type PostRecord struct {
	object ocpi230http.Decoded[types.InvoiceReconciliationRecord]
	body   json.RawMessage
}

// NewPostRecord creates a [PostRecord]. It returns the errors of
// ocpi230http.Encode for the record, such as those of a record that was never
// set.
func NewPostRecord(
	record types.InvoiceReconciliationRecord,
) (PostRecord, error) {
	body, err := ocpi230http.Encode(record)
	if err != nil {
		return PostRecord{}, err
	}

	return PostRecord{
		object: ocpi230http.Decoded[types.InvoiceReconciliationRecord]{
			Value: record, Unknown: nil,
		},
		body: body,
	}, nil
}

// Method returns "POST".
func (PostRecord) Method() string { return http.MethodPost }

// Record returns the InvoiceReconciliationRecord in the body.
func (p PostRecord) Record() types.InvoiceReconciliationRecord {
	return p.object.Value
}

// Unknown returns the fields of a received body that the spec does not name.
func (p PostRecord) Unknown() []ocpi230http.UnknownField {
	return request.CloneUnknown(p.object.Unknown)
}

// URL returns the URL of the request, which is the endpoint. See [Request].
func (PostRecord) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, nil, nil)
}

// Body returns the JSON of the record. For a request that was received, it is
// the JSON as received.
func (p PostRecord) Body() json.RawMessage { return slices.Clone(p.body) }

func (PostRecord) sealed() {}

// readPostRecord creates a PostRecord from a request that was received.
func readPostRecord(body json.RawMessage) (PostRecord, error) {
	object, err := ocpi230http.Decode[types.InvoiceReconciliationRecord](body)
	if err != nil {
		return PostRecord{}, err
	}

	return PostRecord{object: object, body: slices.Clone(body)}, nil
}
