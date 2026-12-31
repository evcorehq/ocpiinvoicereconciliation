//go:build !unit && !integration

package ocpi230_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/evcorehq/ocpiinvoicereconciliation/ocpi230"
)

// A party reads the requests of the party that sends the invoices.
// http.StripPrefix removes the path of the endpoint URL.
func ExampleReadReceiverRequest() {
	const (
		maxBody      = 1 << 20
		endpointPath = "/ocpi/2.3.0/invoicereconciliation"
	)

	handler := http.StripPrefix(endpointPath, http.HandlerFunc(
		func(writer http.ResponseWriter, received *http.Request) {
			received.Body = http.MaxBytesReader(writer, received.Body, maxBody)

			request, err := ocpi230.ReadReceiverRequest(received)
			if err != nil {
				fmt.Println(err)

				return
			}

			if request, ok := request.(ocpi230.DeleteRecord); ok {
				fmt.Println(
					"delete", request.PartyId(), request.Id(),
				)
			}
		},
	))

	received := httptest.NewRequestWithContext(
		context.Background(), http.MethodDelete,
		endpointPath+"/BE/BEC/12", nil,
	)
	received.Header.Set("Content-Type", "application/json")

	handler.ServeHTTP(httptest.NewRecorder(), received)
	// Output:
	// delete BEC 12
}
