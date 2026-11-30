package s3

import (
	"net/url"
	"testing"
	"time"
)

// AWS Signature Version 4 test suite, "get-vanilla" (published vector).
func TestSigV4SuiteGetVanilla(t *testing.T) {
	tm := time.Date(2015, 8, 30, 12, 36, 0, 0, time.UTC)
	in := signInput{
		Method: "GET", Path: "/", Query: url.Values{},
		Headers:     map[string]string{"host": "example.amazonaws.com", "x-amz-date": tm.Format(amzDate)},
		SignedNames: []string{"host", "x-amz-date"}, PayloadHash: sha256Hex(nil),
		Time: tm, Region: "us-east-1", Service: "service", Secret: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY",
	}
	const want = "5fa00fa31553b73ebf1942676e86291e8372ff2a2260956d9b8aae1d763fbf31"
	if got := in.signature(); got != want {
		t.Fatalf("signature %s, want %s", got, want)
	}
}

// "get-vanilla-query-order-key-case": parameters sorted by name, then value.
func TestSigV4SuiteQueryOrder(t *testing.T) {
	tm := time.Date(2015, 8, 30, 12, 36, 0, 0, time.UTC)
	in := signInput{
		Method: "GET", Path: "/", Query: url.Values{"Param2": {"value2"}, "Param1": {"value1"}},
		Headers:     map[string]string{"host": "example.amazonaws.com", "x-amz-date": tm.Format(amzDate)},
		SignedNames: []string{"host", "x-amz-date"}, PayloadHash: sha256Hex(nil),
		Time: tm, Region: "us-east-1", Service: "service", Secret: "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY",
	}
	const want = "b97d918cfa904a5beff61c982a1b6f458b799221646efd99d3219ec94cdf2500"
	if got := in.signature(); got != want {
		t.Fatalf("signature %s, want %s", got, want)
	}
}

func TestUriEncode(t *testing.T) {
	if got := uriEncode("a b/c+d~é", true); got != "a%20b/c%2Bd~%C3%A9" {
		t.Fatal(got)
	}
	if got := uriEncode("a/b", false); got != "a%2Fb" {
		t.Fatal(got)
	}
}
