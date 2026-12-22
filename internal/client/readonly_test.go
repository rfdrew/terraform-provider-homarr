package client

import (
	"context"
	"strings"
	"testing"
)

// Homarr 2.11.0 and newer refuse a read-only API key every mutation with this
// 403, which the error names in plain words.
func TestReadOnlyCredentialRefusalIsExplained(t *testing.T) {
	fake := newFakeHomarr()
	fake.reply("POST /api/apps", 403, `{"message":"This credential only permits read-only operations",`+
		`"code":"FORBIDDEN","data":{"code":"FORBIDDEN","httpStatus":403}}`)
	fake.reply("DELETE /api/apps/a1", 403, `{"message":"Forbidden","code":"FORBIDDEN"}`)
	c := fake.client(t)

	_, err := c.CreateApp(context.Background(), AppRequest{Name: "a", IconURL: "i"})
	if !IsReadOnlyCredential(err) || !IsForbidden(err) {
		t.Fatalf("err = %v, want a read-only refusal that is still a 403", err)
	}
	if !strings.HasPrefix(err.Error(), "the API key is read-only") {
		t.Fatalf("err = %q, want it to start by naming the read-only key", err)
	}

	err = c.DeleteApp(context.Background(), "a1")
	if IsReadOnlyCredential(err) || strings.Contains(err.Error(), "read-only") {
		t.Fatalf("err = %q, want an ordinary 403 left as it is", err)
	}
}
