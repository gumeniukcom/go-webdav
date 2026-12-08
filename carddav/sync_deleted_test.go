package carddav

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A deleted resource in a sync-collection delta is a bare 404 response with no
// propstat — the RFC 6578 §3.6 shape. v0.8.0 mishandled it: Response.Err now
// returns a joined error, so the deleted-response type assertion always failed,
// and its shadowed variable — a typed nil *HTTPError — was appended instead,
// failing the whole SyncCollection call with an error that panics when
// printed. This pins the fix.
func TestSyncCollection_DeletedResponseIsADeletionNotAnError(t *testing.T) {
	xmlBody := `<?xml version="1.0" encoding="UTF-8"?>
<D:multistatus xmlns:D="DAV:">
 <D:response>
  <D:href>/dav/u@example.com/addressbooks/contacts/c1.vcf</D:href>
  <D:propstat>
   <D:prop><D:getetag>"abc"</D:getetag></D:prop>
   <D:status>HTTP/1.1 200 OK</D:status>
  </D:propstat>
 </D:response>
 <D:response>
  <D:href>/dav/u@example.com/addressbooks/contacts/c2.vcf</D:href>
  <D:status>HTTP/1.1 404 Not Found</D:status>
 </D:response>
</D:multistatus>`

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusMultiStatus)
		_, _ = w.Write([]byte(xmlBody))
	}))
	defer ts.Close()

	c, err := NewClient(nil, ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.SyncCollection(t.Context(), "/", &SyncQuery{SyncToken: "opaque:1"})
	if err != nil {
		t.Fatalf("SyncCollection failed: %v", err)
	}
	if len(resp.Deleted) != 1 {
		t.Fatalf("deleted = %v, want the 404 href", resp.Deleted)
	}
	if len(resp.Updated) != 1 {
		t.Fatalf("updated = %v, want the 200 href", resp.Updated)
	}
}
