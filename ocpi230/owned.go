package ocpi230

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	getSection    = "Invoice Reconciliation, Receiver Interface, GET Method"
	deleteSection = "Invoice Reconciliation, Receiver Interface, DELETE Method"

	idName         = "id"
	ciString36Type = "CiString(36)"
)

// target is the record that a request to the Receiver Interface names.
type target struct {
	owner request.Owner
	id    types.CiString36
}

// newTarget returns the target that fields name. It returns an error for each
// parameter that is empty.
func newTarget(section string, fields GetRecordFields) (target, error) {
	named := target{
		owner: request.Owner{
			CountryCode: fields.CountryCode, PartyId: fields.PartyId,
		},
		id: fields.Id,
	}

	err := request.Require(section, named.parameters()...)
	if err != nil {
		return target{}, err
	}

	return named, nil
}

// readTarget returns the target in segments, which are targetSegments.
func readTarget(section string, segments []string) (target, error) {
	owner, ownerErr := request.ReadOwner(section, segments)
	id, idErr := request.Read(
		section, idParameter(segments[request.OwnerSegments]),
		types.NewCiString36,
	)

	return target{owner: owner, id: id}, errors.Join(ownerErr, idErr)
}

// CountryCode returns the parameter country_code.
func (t target) CountryCode() types.CiString2 { return t.owner.CountryCode }

// PartyId returns the parameter party_id.
func (t target) PartyId() types.CiString3 { return t.owner.PartyId }

// Id returns the parameter id.
func (t target) Id() types.CiString36 { return t.id }

// URL returns the URL of the request. See [Request].
func (t target) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, t.parameters(), nil)
}

// parameters returns every segment of the URL.
func (t target) parameters() []request.Parameter {
	return append(t.owner.Parameters(), idParameter(t.id.Value()))
}

func (target) sealed() {}

// idParameter returns the parameter id.
func idParameter(value string) request.Parameter {
	return request.Parameter{
		Name: idName, Type: ciString36Type, Value: value,
	}
}

// GetRecordFields holds the fields of a [GetRecord].
type GetRecordFields struct {
	// CountryCode is country_code, required: "Country code of the CPO
	// requesting data from the eMSP system."
	CountryCode types.CiString2
	// PartyId is party_id, required: "Party ID (Provider ID) of the CPO
	// requesting data from the eMSP system."
	PartyId types.CiString3
	// Id is id, required: "Identifier of the InvoiceReconciliationRecord
	// object to retrieve."
	Id types.CiString36
}

// GetRecord is the request of a party for one of its
// InvoiceReconciliationRecords in the system of the other party, on the
// Receiver Interface.
//
// The tables of the spec name the CPO as the owner. With reverse billing it is
// the eMSP.
//
// Spec: OCPI 2.3.0 Edition 2, Invoice Reconciliation, Receiver Interface, GET
// Method.
type GetRecord struct {
	target
}

// NewGetRecord creates a [GetRecord]. It returns an error that joins one
// [*types.ValidationError] for each parameter that is empty, which wraps
// [types.ErrEmptyValue].
func NewGetRecord(fields GetRecordFields) (GetRecord, error) {
	named, err := newTarget(getSection, fields)

	return GetRecord{target: named}, err
}

// Method returns "GET".
func (GetRecord) Method() string { return http.MethodGet }

// Body returns nil: a GET request has no body.
func (GetRecord) Body() json.RawMessage { return nil }

// DeleteRecordFields holds the fields of a [DeleteRecord].
type DeleteRecordFields struct {
	// CountryCode is country_code, required: the country code of the party
	// that owns the record.
	CountryCode types.CiString2
	// PartyId is party_id, required: the party ID of the party that owns the
	// record.
	PartyId types.CiString3
	// Id is id, required: the identifier of the InvoiceReconciliationRecord to
	// delete.
	Id types.CiString36
}

// DeleteRecord is the request of a party to "Delete an existing
// InvoiceReconciliationRecord", on the Receiver Interface.
//
// It "indicates that the record itself was an error". To correct an error in
// the invoice or in the list of CDRs, send an updated record.
//
// Spec: OCPI 2.3.0 Edition 2, Invoice Reconciliation, Receiver Interface,
// DELETE Method.
type DeleteRecord struct {
	target
}

// NewDeleteRecord creates a [DeleteRecord]. It returns an error that joins one
// [*types.ValidationError] for each parameter that is empty, which wraps
// [types.ErrEmptyValue].
func NewDeleteRecord(fields DeleteRecordFields) (DeleteRecord, error) {
	named, err := newTarget(deleteSection, GetRecordFields(fields))

	return DeleteRecord{target: named}, err
}

// Method returns "DELETE".
func (DeleteRecord) Method() string { return http.MethodDelete }

// Body returns nil: a DELETE request has no body.
func (DeleteRecord) Body() json.RawMessage { return nil }
