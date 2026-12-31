package ocpi230

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const putSection = "Invoice Reconciliation, Receiver Interface, PUT Method"

// PutRecord is the request of a party to "Update an existing
// InvoiceReconciliationRecord" in the system of the other party, on the
// Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Invoice Reconciliation, Receiver Interface, PUT
// Method.
type PutRecord struct {
	target

	object ocpi230http.Decoded[types.InvoiceReconciliationRecord]
	body   json.RawMessage
}

// NewPutRecord creates a [PutRecord]. The parameters of the URL come from the
// record, because each one names the same value.
//
// It returns an error that joins one [*types.ValidationError] for each
// parameter that is empty, which wraps [types.ErrEmptyValue], and the errors of
// ocpi230http.Encode for the record.
func NewPutRecord(
	record types.InvoiceReconciliationRecord,
) (PutRecord, error) {
	named, pathErr := newTarget(putSection, fieldsOf(record))
	body, bodyErr := ocpi230http.Encode(record)

	err := errors.Join(pathErr, bodyErr)
	if err != nil {
		return PutRecord{}, err
	}

	return PutRecord{
		target: named, body: body,
		object: ocpi230http.Decoded[types.InvoiceReconciliationRecord]{
			Value: record, Unknown: nil,
		},
	}, nil
}

// Method returns "PUT".
func (PutRecord) Method() string { return http.MethodPut }

// Record returns the InvoiceReconciliationRecord in the body.
func (p PutRecord) Record() types.InvoiceReconciliationRecord {
	return p.object.Value
}

// Unknown returns the fields of a received body that the spec does not name.
func (p PutRecord) Unknown() []ocpi230http.UnknownField {
	return request.CloneUnknown(p.object.Unknown)
}

// Body returns the JSON of the record. For a request that was received, it is
// the JSON as received.
func (p PutRecord) Body() json.RawMessage { return slices.Clone(p.body) }

// fieldsOf returns the parameters that name the record.
func fieldsOf(record types.InvoiceReconciliationRecord) GetRecordFields {
	return GetRecordFields{
		CountryCode: record.CountryCode(), PartyId: record.PartyId(),
		Id: record.Id(),
	}
}

// match returns an error for each segment that is not the same in the record.
func (t target) match(record types.InvoiceReconciliationRecord) error {
	return errors.Join(
		t.owner.Match(putSection, request.Owner{
			CountryCode: record.CountryCode(), PartyId: record.PartyId(),
		}),
		request.Match(
			idName, ciString36Type, putSection, t.id, record.Id(),
		),
	)
}

// readPutRecord creates a PutRecord from a request that was received.
func readPutRecord(
	segments []string, body json.RawMessage,
) (PutRecord, error) {
	named, pathErr := readTarget(putSection, segments)
	object, bodyErr := ocpi230http.
		Decode[types.InvoiceReconciliationRecord](body)

	var matchErr error

	// Without an object there is nothing to compare.
	if bodyErr == nil {
		matchErr = named.match(object.Value)
	}

	err := errors.Join(pathErr, bodyErr, matchErr)
	if err != nil {
		return PutRecord{}, err
	}

	return PutRecord{
		target: named, object: object, body: slices.Clone(body),
	}, nil
}
