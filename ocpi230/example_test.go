//go:build !functional && !integration

package ocpi230_test

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpiinvoicereconciliation/ocpi230"
)

const (
	// noOffset asks for the first page.
	noOffset = 0
	pageSize = 100
)

// An eMSP asks a CPO for all its records, 100 at a time.
func ExampleNewGetList() {
	endpoint, _ := types.NewURL(
		"https://www.server.com/ocpi/2.3.0/invoicereconciliation",
	)
	limit := pageSize

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
	})
	request := ocpi230.NewGetList(page)

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/invoicereconciliation?limit=100 <nil>
}

// A CPO reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := ocpi230.ParseSender(
		http.MethodGet, "/", url.Values{"offset": {"50"}},
	)
	fmt.Println(request.Page().Offset(), err)
	// Output:
	// 50 <nil>
}

// A CPO deletes one of its records from the system of an eMSP.
func ExampleNewDeleteRecord() {
	endpoint, _ := types.NewURL(
		"https://ocpi.server.com/2.3.0/invoicereconciliation",
	)
	countryCode, _ := types.NewCiString2("NL")
	partyId, _ := types.NewCiString3("TNM")
	id, _ := types.NewCiString36("12")

	request, err := ocpi230.NewDeleteRecord(
		ocpi230.DeleteRecordFields{
			CountryCode: countryCode, PartyId: partyId, Id: id,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// DELETE https://ocpi.server.com/2.3.0/invoicereconciliation/NL/TNM/12 <nil>
}

// A CPO asks an eMSP for one of its records, to check it.
func ExampleNewGetRecord() {
	endpoint, _ := types.NewURL(
		"https://ocpi.server.com/2.3.0/invoicereconciliation",
	)
	countryCode, _ := types.NewCiString2("NL")
	partyId, _ := types.NewCiString3("TNM")
	id, _ := types.NewCiString36("12")

	request, err := ocpi230.NewGetRecord(
		ocpi230.GetRecordFields{
			CountryCode: countryCode, PartyId: partyId, Id: id,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://ocpi.server.com/2.3.0/invoicereconciliation/NL/TNM/12 <nil>
}

// A CPO sends the record of a new invoice to an eMSP. The URL has no
// identifiers.
func ExampleNewPostRecord() {
	endpoint, _ := types.NewURL(
		"https://ocpi.server.com/2.3.0/invoicereconciliation",
	)

	record, err := ocpi230http.Decode[types.InvoiceReconciliationRecord](
		[]byte(`{
			"country_code": "NL", "party_id": "TNM", "id": "12",
			"invoice_id": "2024-03", "cdrs": ["1", "2"],
			"last_updated": "2024-04-02T09:00:00Z"
		}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpi230.NewPostRecord(record.Value)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// POST https://ocpi.server.com/2.3.0/invoicereconciliation <nil>
}

// A CPO corrects a record that it sent to an eMSP. The URL comes from the
// record.
func ExampleNewPutRecord() {
	endpoint, _ := types.NewURL(
		"https://ocpi.server.com/2.3.0/invoicereconciliation",
	)

	record, err := ocpi230http.Decode[types.InvoiceReconciliationRecord](
		[]byte(`{
			"country_code": "NL", "party_id": "TNM", "id": "12",
			"invoice_id": "2024-03", "cdrs": ["1", "3"],
			"last_updated": "2024-04-02T09:00:00Z"
		}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpi230.NewPutRecord(record.Value)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// PUT https://ocpi.server.com/2.3.0/invoicereconciliation/NL/TNM/12 <nil>
}

// An eMSP reads a request. The path is the part of the URL after its own
// endpoint URL.
func ExampleParseReceiver() {
	request, err := ocpi230.ParseReceiver(
		http.MethodDelete, "/NL/TNM/12", nil,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch request := request.(type) {
	case ocpi230.GetRecord:
		fmt.Println("retrieve", request.Id())
	case ocpi230.PostRecord:
		fmt.Println("create", request.Record().Id())
	case ocpi230.PutRecord:
		fmt.Println("update", request.Record().Id())
	case ocpi230.DeleteRecord:
		fmt.Println("delete", request.Id())
	default:
		fmt.Println(request.Method())
	}
	// Output:
	// delete 12
}
