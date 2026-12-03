package mockvault

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

const testReceipt = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func request(t *testing.T, h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if method == http.MethodPost {
		req.Header.Set("Idempotency-Key", "mock-idempotency-key-0001")
	}
	req.Header.Set("X-Deletion-Receipt", testReceipt)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, response *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode response: %v: %s", err, response.Body.String())
	}
	return value
}

func TestProtectedRoutesRejectMissingIdentity(t *testing.T) {
	h := New().Handler()
	for _, path := range []string{"/v1/session", "/v1/devices", "/v1/recordings"} {
		if got := request(t, h, http.MethodGet, path, "", "").Code; got != http.StatusUnauthorized {
			t.Fatalf("%s: got %d", path, got)
		}
	}
}

func TestDeviceOwnershipAndIdempotentRegistration(t *testing.T) {
	h := New().Handler()
	body := `{"client_device_id":"phone-a","display_name":"test","platform":"ios"}`
	first := request(t, h, http.MethodPost, "/v1/devices", "mock:user-a", body)
	second := request(t, h, http.MethodPost, "/v1/devices", "mock:user-a", body)
	if first.Code != http.StatusCreated || second.Code != http.StatusOK {
		t.Fatalf("device create/replay: %d / %d", first.Code, second.Code)
	}
	a, b := decodeBody(t, first), decodeBody(t, second)
	if a["device_id"] != b["device_id"] {
		t.Fatal("same subject/device registration must replay the original resource")
	}
	other := request(t, h, http.MethodDelete, "/v1/devices/"+a["device_id"].(string), "mock:user-b", "")
	if other.Code != http.StatusNotFound {
		t.Fatalf("cross-subject lookup must be hidden: %d", other.Code)
	}
}

func TestIdempotencyKeyRejectsChangedRequest(t *testing.T) {
	h := New().Handler()
	first := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", `{"duration_ms":1000}`)
	conflict := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", `{"duration_ms":2000}`)
	if first.Code != http.StatusCreated || conflict.Code != http.StatusConflict {
		t.Fatalf("expected create then idempotency conflict, got %d / %d", first.Code, conflict.Code)
	}
	if decodeBody(t, conflict)["error"].(map[string]any)["code"] != "IDEMPOTENCY_CONFLICT" {
		t.Fatal("conflicting key reuse must have stable IDEMPOTENCY_CONFLICT code")
	}
}

func TestRecordingUploadRequiresVerifiedPartsBeforeAvailable(t *testing.T) {
	h := New().Handler()
	created := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", `{"duration_ms":1000,"content_type_hint":"audio/wav"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("recording create: %d %s", created.Code, created.Body)
	}
	recordingID := decodeBody(t, created)["recording_id"].(string)
	data := []byte("0123456789")
	sum := sha256.Sum256(data)
	digestHex := hex.EncodeToString(sum[:])
	uploadBody := `{"expected_size_bytes":10,"expected_sha256":"` + digestHex + `"}`
	uploadResponse := request(t, h, http.MethodPost, "/v1/recordings/"+recordingID+"/uploads", "mock:user-a", uploadBody)
	if uploadResponse.Code != http.StatusCreated {
		t.Fatalf("upload create: %d %s", uploadResponse.Code, uploadResponse.Body)
	}
	uploadID := decodeBody(t, uploadResponse)["upload_id"].(string)

	incomplete := request(t, h, http.MethodPost, "/v1/uploads/"+uploadID+"/complete", "mock:user-a", `{}`)
	if incomplete.Code != http.StatusConflict {
		t.Fatalf("incomplete upload must not finalize: %d", incomplete.Code)
	}

	put := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewReader(data))
	put.Header.Set("Authorization", "Bearer mock:user-a")
	put.Header.Set("Content-Range", "bytes 0-9/10")
	put.Header.Set("Digest", "sha-256="+base64.StdEncoding.EncodeToString(sum[:]))
	partResponse := httptest.NewRecorder()
	h.ServeHTTP(partResponse, put)
	if partResponse.Code != http.StatusOK {
		t.Fatalf("valid part: %d %s", partResponse.Code, partResponse.Body)
	}
	duplicate := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewReader(data))
	duplicate.Header.Set("Authorization", "Bearer mock:user-a")
	duplicate.Header.Set("Content-Range", "bytes 0-9/10")
	duplicate.Header.Set("Digest", "sha-256="+base64.StdEncoding.EncodeToString(sum[:]))
	duplicateResponse := httptest.NewRecorder()
	h.ServeHTTP(duplicateResponse, duplicate)
	if duplicateResponse.Code != http.StatusOK {
		t.Fatalf("identical part replay: %d", duplicateResponse.Code)
	}

	finished := request(t, h, http.MethodPost, "/v1/uploads/"+uploadID+"/complete", "mock:user-a", `{}`)
	if finished.Code != http.StatusOK {
		t.Fatalf("complete: %d %s", finished.Code, finished.Body)
	}
	final := decodeBody(t, finished)
	if final["state"] != "available" || final["sha256"] != digestHex || final["size_bytes"] != float64(10) {
		t.Fatalf("recording not independently verified: %#v", final)
	}
}

func TestUploadRejectsBadDigestAndCrossTenantAccess(t *testing.T) {
	h := New().Handler()
	created := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", `{}`)
	recordingID := decodeBody(t, created)["recording_id"].(string)
	sum := sha256.Sum256([]byte("abc"))
	body := `{"expected_size_bytes":3,"expected_sha256":"` + hex.EncodeToString(sum[:]) + `"}`
	upload := request(t, h, http.MethodPost, "/v1/recordings/"+recordingID+"/uploads", "mock:user-a", body)
	uploadID := decodeBody(t, upload)["upload_id"].(string)
	cross := request(t, h, http.MethodGet, "/v1/uploads/"+uploadID, "mock:user-b", "")
	if cross.Code != http.StatusNotFound {
		t.Fatalf("cross-subject upload must be hidden: %d", cross.Code)
	}
	bad := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewBufferString("abc"))
	bad.Header.Set("Authorization", "Bearer mock:user-a")
	bad.Header.Set("Content-Range", "bytes 0-2/3")
	bad.Header.Set("Digest", "sha-256=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, bad)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad digest must fail integrity validation: %d", response.Code)
	}
}

func TestAccountDeletionReceiptRemainsUsableAfterRevocation(t *testing.T) {
	h := New().Handler()
	accepted := request(t, h, http.MethodPost, "/v1/account/deletions", "mock:user-a", `{"confirm":true}`)
	if accepted.Code != http.StatusAccepted {
		t.Fatalf("deletion request: %d %s", accepted.Code, accepted.Body)
	}
	if decodeBody(t, accepted)["state"] != "provider_pending" {
		t.Fatal("account deletion must not claim provider deletion")
	}
	devices := request(t, h, http.MethodGet, "/v1/devices", "mock:user-a", "")
	if devices.Code != http.StatusUnauthorized {
		t.Fatalf("account access must be revoked: %d", devices.Code)
	}
	status := request(t, h, http.MethodGet, "/v1/account/deletions/status", "", "")
	if status.Code != http.StatusOK {
		t.Fatalf("receipt polling must work without the revoked session: %d %s", status.Code, status.Body)
	}
}
