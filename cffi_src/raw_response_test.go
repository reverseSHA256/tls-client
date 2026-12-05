package tls_client_cffi_src

import (
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"

	http "github.com/bogdanfinn/fhttp"
)

func TestBuildRawResponseHeadHTTP1(t *testing.T) {
	resp := &http.Response{
		Proto:  "HTTP/1.1",
		Status: "200 OK",
		Header: http.Header{
			"Set-Cookie":   {"a", "b"},
			"Content-Type": {"text/html"},
		},
	}
	want := "HTTP/1.1 200 OK\r\nContent-Type: text/html\r\nSet-Cookie: a\r\nSet-Cookie: b\r\n\r\n"
	if got := buildRawResponseHead(resp); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestBuildRawResponseHeadHTTP2(t *testing.T) {
	resp := &http.Response{Proto: "HTTP/2.0", Status: "404 Not Found", Header: http.Header{}}
	if got := buildRawResponseHead(resp); !strings.HasPrefix(got, "HTTP/2.0 404 Not Found\r\n") || !strings.HasSuffix(got, "\r\n\r\n") {
		t.Fatalf("got %q", got)
	}
}

func TestBuildRawResponseHeadStatusOnlyCode(t *testing.T) {
	resp := &http.Response{Proto: "HTTP/1.1", Status: "200", Header: http.Header{}}
	if got := buildRawResponseHead(resp); got != "HTTP/1.1 200\r\n\r\n" {
		t.Fatalf("got %q", got)
	}
}

func newTestResponse() *http.Response {
	return &http.Response{
		Proto:        "HTTP/1.1",
		Status:       "200 OK",
		StatusCode:   200,
		Header:       http.Header{"Content-Type": {"text/plain"}},
		Body:         io.NopCloser(strings.NewReader("hello")),
		Uncompressed: true,
	}
}

func TestBuildResponseRawFlag(t *testing.T) {
	off, cErr := BuildResponse("", false, newTestResponse(), nil, RequestInput{})
	if cErr != nil {
		t.Fatal(cErr)
	}
	if off.RawResponse != "" {
		t.Fatalf("rawResponse set without the flag: %q", off.RawResponse)
	}

	on, cErr := BuildResponse("", false, newTestResponse(), nil, RequestInput{WithRawResponse: true})
	if cErr != nil {
		t.Fatal(cErr)
	}
	if on.RawResponse != "HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n\r\n" {
		t.Fatalf("rawResponse = %q", on.RawResponse)
	}
	if on.Body != "hello" || off.Body != "hello" {
		t.Fatalf("body changed: %q / %q", on.Body, off.Body)
	}
}

func TestBuildRawResponseHeadUsesRawHeadersInWireOrder(t *testing.T) {
	resp := &http.Response{
		Proto:  "HTTP/1.1",
		Status: "200 OK",
		Header: http.Header{"X-Lower": {"1", "3"}, "Content-Type": {"text/plain"}},
		RawHeaders: []http.RawHeader{
			{Name: "x-lower", Value: "1"},
			{Name: "Content-Type", Value: "text/plain"},
			{Name: "x-lower", Value: "3"},
		},
	}
	want := "HTTP/1.1 200 OK\r\nx-lower: 1\r\nContent-Type: text/plain\r\nx-lower: 3\r\n\r\n"
	if got := buildRawResponseHead(resp); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

func TestBuildResponseRawHeaders(t *testing.T) {
	resp := newTestResponse()
	resp.RawHeaders = []http.RawHeader{{Name: "content-type", Value: "text/plain"}, {Name: "X-A", Value: "1"}}
	out, cErr := BuildResponse("", false, resp, nil, RequestInput{})
	if cErr != nil {
		t.Fatal(cErr)
	}
	want := [][2]string{{"content-type", "text/plain"}, {"X-A", "1"}}
	if !reflect.DeepEqual(out.RawHeaders, want) {
		t.Fatalf("RawHeaders = %v, want %v", out.RawHeaders, want)
	}

	none, cErr := BuildResponse("", false, newTestResponse(), nil, RequestInput{})
	if cErr != nil {
		t.Fatal(cErr)
	}
	if none.RawHeaders != nil {
		t.Fatalf("RawHeaders = %v without capture", none.RawHeaders)
	}
}

func TestBuildTlsClientTransportHeaderOptions(t *testing.T) {
	var in RequestInput
	if err := json.Unmarshal([]byte(`{"transportOptions":{"lenientResponseHeaders":true,"captureRawResponseHeaders":true}}`), &in); err != nil {
		t.Fatal(err)
	}
	if !in.TransportOptions.LenientResponseHeaders || !in.TransportOptions.CaptureRawResponseHeaders {
		t.Fatalf("transportOptions = %+v", in.TransportOptions)
	}
}
