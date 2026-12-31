# ocpi230

```go
import "github.com/evcorehq/ocpiinvoicereconciliation/ocpi230"
```

Package ocpi230 has the requests of the Invoice Reconciliation module of OCPI
2.3.0 Edition 2: their method, URL, parameters and body. With the package
message of ocpi230http it reads and writes complete HTTP messages.

The CPO owns the records, or the eMSP if it sends the invoices: the spec calls
that reverse billing.

It opens no connection. Use it with any HTTP client or server.

The package reference also explains:

- [Sending a request](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#hdr-Sending_a_request)
- [Receiving a request](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#hdr-Receiving_a_request)
- [Responses](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#hdr-Responses)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#hdr-Errors)

## Example

A CPO deletes one of its records from the system of an eMSP.

```go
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
```

Output:

```text
DELETE https://ocpi.server.com/2.3.0/invoicereconciliation/NL/TNM/12 <nil>
```

## DeleteRecordFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: the country code of the party that owns the record. |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: the party ID of the party that owns the record. |
| `Id` | `types.CiString36` | Id is id, required: the identifier of the InvoiceReconciliationRecord to delete. |

## GetRecordFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: "Country code of the CPO requesting data from the eMSP system." |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: "Party ID (Provider ID) of the CPO requesting data from the eMSP system." |
| `Id` | `types.CiString36` | Id is id, required: "Identifier of the InvoiceReconciliationRecord object to retrieve." |

## Reference

| Name | What it is |
| --- | --- |
| [`DeleteRecord`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#DeleteRecord) | DeleteRecord is the request of a party to "Delete an existing InvoiceReconciliationRecord", on the Receiver Interface. |
| [`NewDeleteRecord`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#NewDeleteRecord) | NewDeleteRecord creates a DeleteRecord. |
| [`DeleteRecordFields`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#DeleteRecordFields) | DeleteRecordFields holds the fields of a DeleteRecord. |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#GetList) | GetList is the request for a page of the InvoiceReconciliationRecords of a party, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`ReadSenderRequest`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#ReadSenderRequest) | ReadSenderRequest reads an HTTP request to the Sender Interface with ParseSender. |
| [`GetRecord`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#GetRecord) | GetRecord is the request of a party for one of its InvoiceReconciliationRecords in the system of the other party, on the Receiver Interface. |
| [`NewGetRecord`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#NewGetRecord) | NewGetRecord creates a GetRecord. |
| [`GetRecordFields`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#GetRecordFields) | GetRecordFields holds the fields of a GetRecord. |
| [`PostRecord`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#PostRecord) | PostRecord is the request of a party that "Creates a new InvoiceReconciliationRecord" in the system of the other party, on the Receiver Interface. |
| [`NewPostRecord`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#NewPostRecord) | NewPostRecord creates a PostRecord. |
| [`PutRecord`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#PutRecord) | PutRecord is the request of a party to "Update an existing InvoiceReconciliationRecord" in the system of the other party, on the Receiver Interface. |
| [`NewPutRecord`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#NewPutRecord) | NewPutRecord creates a PutRecord. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#Request) | Request is a request of the Invoice Reconciliation module. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface: a GetRecord, a PostRecord, a PutRecord or a DeleteRecord. |
| [`ReadReceiverRequest`](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230#ReadReceiverRequest) | ReadReceiverRequest reads an HTTP request to the Receiver Interface with ParseReceiver. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpiinvoicereconciliation/ocpi230).
This package is part of [`ocpiinvoicereconciliation`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
