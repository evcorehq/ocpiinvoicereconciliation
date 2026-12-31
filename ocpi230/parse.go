package ocpi230

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
)

const (
	// noSegments is the number of segments of the path of a list, and of
	// a POST.
	noSegments = 0
	// targetSegments is the number of segments that name a record on the
	// Receiver Interface: the owner and the record.
	targetSegments = request.OwnerSegments + 1
)

// ParseSender reads a request to the Sender Interface, which is always a
// [GetList].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath. For the list it is empty or "/". The query is that of
// the URL.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrUnknownRequest] if the path is not that of the list.
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not GET.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, Invoice Reconciliation, Sender Interface.
func ParseSender(method, path string, query url.Values) (GetList, error) {
	if len(request.Segments(path)) != noSegments {
		return GetList{}, ocpi230http.ErrUnknownRequest
	}

	if method != http.MethodGet {
		return GetList{}, ocpi230http.ErrMethodNotAllowed
	}

	page, err := ocpi230http.ParsePageRequest(query)
	if err != nil {
		return GetList{}, err
	}

	return NewGetList(page), nil
}

// ParseReceiver reads a request to the Receiver Interface: a [GetRecord], a
// [PostRecord], a [PutRecord] or a [DeleteRecord].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. For a POST it is empty
// or "/". A GET or a DELETE request has no body, so its body is ignored.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrUnknownRequest] if the path has segments, but not
//     three.
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not POST for the
//     endpoint, or not GET, PUT or DELETE for a record.
//   - [ocpi230http.ErrInvalidJSON] if the body is not valid JSON.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter and field that is wrong. A
// country_code, a party_id or an id in the body of a PUT that is not the same
// as in the URL is wrong. The case makes no difference.
//
// Spec: OCPI 2.3.0 Edition 2, Invoice Reconciliation, Receiver Interface.
//
//nolint:ireturn // The method decides the type.
func ParseReceiver(
	method, path string, body json.RawMessage,
) (Request, error) {
	segments := request.Segments(path)

	switch len(segments) {
	case noSegments:
		return readEndpoint(method, body)
	case targetSegments:
		return readRecord(method, segments, body)
	default:
		return nil, ocpi230http.ErrUnknownRequest
	}
}

// readEndpoint reads a request to the endpoint itself.
//
//nolint:ireturn // ParseReceiver returns the interface.
func readEndpoint(method string, body json.RawMessage) (Request, error) {
	if method != http.MethodPost {
		return nil, ocpi230http.ErrMethodNotAllowed
	}

	found, err := readPostRecord(body)

	return resultOf(found, err)
}

// readRecord reads a request for the record that segments name.
//
//nolint:ireturn // The method decides the type.
func readRecord(
	method string, segments []string, body json.RawMessage,
) (Request, error) {
	switch method {
	case http.MethodGet:
		named, err := readTarget(getSection, segments)

		return resultOf(GetRecord{target: named}, err)
	case http.MethodPut:
		found, err := readPutRecord(segments, body)

		return resultOf(found, err)
	case http.MethodDelete:
		named, err := readTarget(deleteSection, segments)

		return resultOf(DeleteRecord{target: named}, err)
	default:
		return nil, ocpi230http.ErrMethodNotAllowed
	}
}

// resultOf returns found, or nil if there is an error.
//
//nolint:ireturn // ParseReceiver returns the interface.
func resultOf(found Request, err error) (Request, error) {
	if err != nil {
		return nil, err
	}

	return found, nil
}
