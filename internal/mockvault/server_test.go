package mockvault

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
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

func TestExpiredUploadRejectsPartsAndFinalizeAndSchedulesCleanup(t *testing.T) {
	server := NewWithTestControlToken("mock:clock-control")
	handler := server.Handler()

	recording := request(t, handler, http.MethodPost, "/v1/recordings", "mock:user-a", `{}`)
	if recording.Code != http.StatusCreated {
		t.Fatalf("create metadata recording: %d %s", recording.Code, recording.Body.String())
	}
	recordingID, _ := decodeBody(t, recording)["recording_id"].(string)
	if recordingID == "" {
		t.Fatal("metadata recording ID missing")
	}

	partBytes := []byte("abc")
	partSHA := sha256.Sum256(partBytes)
	expectedSHA := hex.EncodeToString(partSHA[:])
	uploadBody := `{"expected_size_bytes":3,"expected_sha256":"` + expectedSHA + `"}`
	created := request(t, handler, http.MethodPost, "/v1/recordings/"+recordingID+"/uploads", "mock:user-a", uploadBody)
	if created.Code != http.StatusCreated {
		t.Fatalf("create upload: %d %s", created.Code, created.Body.String())
	}
	uploadID, _ := decodeBody(t, created)["upload_id"].(string)
	if uploadID == "" {
		t.Fatal("upload ID missing")
	}

	sendPart := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewReader(partBytes))
		req.Header.Set("Authorization", "Bearer mock:user-a")
		req.Header.Set("Content-Range", "bytes 0-2/3")
		req.Header.Set("Content-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(partSHA[:])+":")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response
	}
	if response := sendPart(); response.Code != http.StatusOK {
		t.Fatalf("store part before expiry: %d %s", response.Code, response.Body.String())
	}
	if len(server.uploads[uploadID].parts) != 1 {
		t.Fatal("expected one staged part before expiry")
	}

	clockRequest := httptest.NewRequest(http.MethodPost, "/__test/clock", bytes.NewBufferString(`{"now":"2026-01-01T01:00:00Z"}`))
	clockRequest.Header.Set("Authorization", "Bearer mock:clock-control")
	clockRequest.Header.Set("Content-Type", "application/json")
	clockResponse := httptest.NewRecorder()
	handler.ServeHTTP(clockResponse, clockRequest)
	if clockResponse.Code != http.StatusOK {
		t.Fatalf("advance mock clock: %d %s", clockResponse.Code, clockResponse.Body.String())
	}
	state := request(t, handler, http.MethodGet, "/v1/uploads/"+uploadID, "mock:user-a", "")
	if state.Code != http.StatusOK || decodeBody(t, state)["state"] != "expired" {
		t.Fatalf("UP-009 GET must expose expired state: %d %s", state.Code, state.Body.String())
	}
	if !server.uploads[uploadID].cleanupScheduled {
		t.Fatal("UP-009 expiry must mark cleanup as scheduled")
	}
	if len(server.uploads[uploadID].parts) != 1 {
		t.Fatal("expiry scheduling must not pretend asynchronous cleanup has already completed")
	}

	if response := sendPart(); response.Code != http.StatusConflict ||
		decodeBody(t, response)["error"].(map[string]any)["code"] != "STATE_CONFLICT" {
		t.Fatalf("UP-009 expired part upload must fail with STATE_CONFLICT: %d %s", response.Code, response.Body.String())
	}
	complete := request(t, handler, http.MethodPost, "/v1/uploads/"+uploadID+"/complete", "mock:user-a", `{}`)
	if complete.Code != http.StatusConflict ||
		decodeBody(t, complete)["error"].(map[string]any)["code"] != "STATE_CONFLICT" {
		t.Fatalf("UP-009 expired upload finalization must fail with STATE_CONFLICT: %d %s", complete.Code, complete.Body.String())
	}
}

func TestRecordingDownloadRangeResumeAndAuthorization(t *testing.T) {
	server := New()
	h := server.Handler()
	recording := request(t, h, http.MethodPost, "/v1/recordings", "mock:download-owner", `{}`)
	if recording.Code != http.StatusCreated { t.Fatalf("create recording: %d %s", recording.Code, recording.Body) }
	recordingID := decodeBody(t, recording)["recording_id"].(string)
	content := []byte("abc")
	sum := sha256.Sum256(content)
	upload := request(t, h, http.MethodPost, "/v1/recordings/"+recordingID+"/uploads", "mock:download-owner",
		`{"expected_size_bytes":3,"expected_sha256":"`+hex.EncodeToString(sum[:])+`"}`)
	if upload.Code != http.StatusCreated { t.Fatalf("create upload: %d %s", upload.Code, upload.Body) }
	uploadID := decodeBody(t, upload)["upload_id"].(string)
	part := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewReader(content))
	part.Header.Set("Authorization", "Bearer mock:download-owner")
	part.Header.Set("Content-Range", "bytes 0-2/3")
	part.Header.Set("Content-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(sum[:])+":")
	partResponse := httptest.NewRecorder(); h.ServeHTTP(partResponse, part)
	if partResponse.Code != http.StatusOK { t.Fatalf("upload part: %d %s", partResponse.Code, partResponse.Body) }
	complete := request(t, h, http.MethodPost, "/v1/uploads/"+uploadID+"/complete", "mock:download-owner", `{}`)
	if complete.Code != http.StatusOK { t.Fatalf("complete upload: %d %s", complete.Code, complete.Body) }

	fullReq := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	fullReq.Header.Set("Authorization", "Bearer mock:download-owner")
	full := httptest.NewRecorder(); h.ServeHTTP(full, fullReq)
	if full.Code != http.StatusOK || full.Body.String() != "abc" || full.Header().Get("Content-Length") != "3" ||
		full.Header().Get("Accept-Ranges") != "bytes" || full.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("DL-001 full download mismatch: %d headers=%v body=%q", full.Code, full.Header(), full.Body.String())
	}
	etag := full.Header().Get("ETag")
	if etag == "" || etag != `"sha256-`+hex.EncodeToString(sum[:])+`"` { t.Fatalf("expected immutable strong SHA-256 ETag, got %q", etag) }
	if full.Header().Get("Content-Digest") != "sha-256=:"+base64.StdEncoding.EncodeToString(sum[:])+":" {
		t.Fatalf("full Content-Digest mismatch: %q", full.Header().Get("Content-Digest"))
	}

	rangeReq := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	rangeReq.Header.Set("Authorization", "Bearer mock:download-owner")
	rangeReq.Header.Set("Range", "bytes=1-2")
	rangeReq.Header.Set("If-Range", etag)
	ranged := httptest.NewRecorder(); h.ServeHTTP(ranged, rangeReq)
	rangeDigest := sha256.Sum256([]byte("bc"))
	if ranged.Code != http.StatusPartialContent || ranged.Body.String() != "bc" ||
		ranged.Header().Get("Content-Range") != "bytes 1-2/3" ||
		ranged.Header().Get("ETag") != etag ||
		ranged.Header().Get("Content-Digest") != "sha-256=:"+base64.StdEncoding.EncodeToString(rangeDigest[:])+":" {
		t.Fatalf("DL-004 range response mismatch: %d headers=%v body=%q", ranged.Code, ranged.Header(), ranged.Body.String())
	}

	staleReq := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	staleReq.Header.Set("Authorization", "Bearer mock:download-owner")
	staleReq.Header.Set("Range", "bytes=1-2")
	staleReq.Header.Set("If-Range", `"stale"`)
	stale := httptest.NewRecorder(); h.ServeHTTP(stale, staleReq)
	if stale.Code != http.StatusOK || stale.Body.String() != "abc" { t.Fatalf("DL-005 stale If-Range must return full representation: %d %q", stale.Code, stale.Body.String()) }

	cross := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	cross.Header.Set("Authorization", "Bearer mock:other-subject")
	crossResponse := httptest.NewRecorder(); h.ServeHTTP(crossResponse, cross)
	if crossResponse.Code != http.StatusNotFound { t.Fatalf("DL-003 cross-subject download must be hidden: %d", crossResponse.Code) }
	unauth := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	unauthResponse := httptest.NewRecorder(); h.ServeHTTP(unauthResponse, unauth)
	if unauthResponse.Code != http.StatusUnauthorized { t.Fatalf("DL-002 missing bearer must fail: %d", unauthResponse.Code) }
	revoked := request(t, h, http.MethodDelete, "/v1/session", "mock:download-revoked", "")
	if revoked.Code != http.StatusNoContent { t.Fatalf("revoke download token: %d", revoked.Code) }
	revokedDownload := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	revokedDownload.Header.Set("Authorization", "Bearer mock:download-revoked")
	revokedResponse := httptest.NewRecorder(); h.ServeHTTP(revokedResponse, revokedDownload)
	if revokedResponse.Code != http.StatusUnauthorized { t.Fatalf("DL-002 revoked bearer must fail: %d", revokedResponse.Code) }

	for _, raw := range []string{"bytes=0-1,2-2", "bytes=8-9", "bytes=bogus"} {
		invalid := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
		invalid.Header.Set("Authorization", "Bearer mock:download-owner")
		invalid.Header.Set("Range", raw)
		response := httptest.NewRecorder(); h.ServeHTTP(response, invalid)
		if response.Code != http.StatusRequestedRangeNotSatisfiable || response.Header().Get("Content-Range") != "bytes */3" {
			t.Fatalf("DL-006 invalid range %q: %d headers=%v", raw, response.Code, response.Header())
		}
	}
	server.recordings[recordingID]["size_bytes"] = maxPartBytes + 1
	server.recordingBytes[recordingID] = make([]byte, maxPartBytes+1)
	large := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	large.Header.Set("Authorization", "Bearer mock:download-owner")
	large.Header.Set("Range", "bytes=0-8388608")
	largeResponse := httptest.NewRecorder(); h.ServeHTTP(largeResponse, large)
	if largeResponse.Code != http.StatusRequestEntityTooLarge { t.Fatalf("DL-010 oversized range must fail: %d", largeResponse.Code) }

	if got := request(t, h, http.MethodGet, "/v1/recordings/"+recordingID+"/content", "mock:other-subject", "").Code; got != http.StatusNotFound {
		t.Fatalf("download must not disclose recording existence: %d", got)
	}
}

func TestRecordingDownloadRejectsUnavailableAndRedirect(t *testing.T) {
	server := NewWithTestControlToken("mock:redirect-control")
	h := server.Handler()
	recording := request(t, h, http.MethodPost, "/v1/recordings", "mock:download-owner", `{}`)
	recordingID := decodeBody(t, recording)["recording_id"].(string)
	unavailable := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	unavailable.Header.Set("Authorization", "Bearer mock:download-owner")
	unavailableResponse := httptest.NewRecorder(); h.ServeHTTP(unavailableResponse, unavailable)
	if unavailableResponse.Code != http.StatusConflict || decodeBody(t, unavailableResponse)["error"].(map[string]any)["code"] != "STATE_CONFLICT" {
		t.Fatalf("DL-008 unavailable recording must fail closed: %d %s", unavailableResponse.Code, unavailableResponse.Body)
	}
	redirect := httptest.NewRequest(http.MethodGet, "/__test/redirect", nil)
	redirect.Header.Set("Authorization", "Bearer mock:redirect-control")
	redirectResponse := httptest.NewRecorder(); h.ServeHTTP(redirectResponse, redirect)
	if redirectResponse.Code != http.StatusFound || redirectResponse.Header().Get("Location") != "https://redirect.invalid/capture" {
		t.Fatalf("DL-009 redirect test fixture: %d %v", redirectResponse.Code, redirectResponse.Header())
	}
	if deleted := request(t, h, http.MethodDelete, "/v1/recordings/"+recordingID, "mock:download-owner", ""); deleted.Code != http.StatusAccepted {
		t.Fatalf("delete recording before download retry: %d %s", deleted.Code, deleted.Body)
	}
	deletedDownload := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	deletedDownload.Header.Set("Authorization", "Bearer mock:download-owner")
	deletedResponse := httptest.NewRecorder(); h.ServeHTTP(deletedResponse, deletedDownload)
	if deletedResponse.Code != http.StatusConflict || decodeBody(t, deletedResponse)["error"].(map[string]any)["code"] != "STATE_CONFLICT" {
		t.Fatalf("DL-008 deletion-pending recording must not be downloaded: %d %s", deletedResponse.Code, deletedResponse.Body)
	}
}

func TestRetentionHeldAccountCannotDownload(t *testing.T) {
	server := NewWithTestControlToken("mock:retention-control")
	h := server.Handler()
	owner := "mock:retention-download-owner"
	recording := request(t, h, http.MethodPost, "/v1/recordings", owner, `{}`)
	recordingID := decodeBody(t, recording)["recording_id"].(string)
	server.recordings[recordingID]["state"] = "available"
	server.recordings[recordingID]["size_bytes"] = 3
	server.recordingBytes[recordingID] = []byte("abc")

	receipt := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	deleteReq := httptest.NewRequest(http.MethodPost, "/v1/account/deletions", bytes.NewBufferString(`{"confirm":true}`))
	deleteReq.Header.Set("Authorization", "Bearer "+owner)
	deleteReq.Header.Set("Idempotency-Key", "retention-account-delete-0001")
	deleteReq.Header.Set("X-Deletion-Receipt", receipt)
	deleteResponse := httptest.NewRecorder(); h.ServeHTTP(deleteResponse, deleteReq)
	if deleteResponse.Code != http.StatusAccepted { t.Fatalf("account deletion request: %d %s", deleteResponse.Code, deleteResponse.Body) }
	deletionID := decodeBody(t, deleteResponse)["deletion_id"].(string)

	controlBody := fmt.Sprintf(`{"deletion_id":%q,"local_cleanup_remaining":0,"provider_erasure_pending":0,"backup_retention_pending":2,"retention_exception_count":0,"absence_verified":false}`, deletionID)
	control := request(t, h, http.MethodPost, "/__test/deletion-state", "mock:retention-control", controlBody)
	if control.Code != http.StatusOK || decodeBody(t, control)["state"] != "backup_retention_pending" {
		t.Fatalf("DL-011 retention projection: %d %s", control.Code, control.Body)
	}
	download := httptest.NewRequest(http.MethodGet, "/v1/recordings/"+recordingID+"/content", nil)
	download.Header.Set("Authorization", "Bearer "+owner)
	downloadResponse := httptest.NewRecorder(); h.ServeHTTP(downloadResponse, download)
	if downloadResponse.Code != http.StatusUnauthorized || downloadResponse.Body.Len() == 0 && downloadResponse.Code == http.StatusOK {
		t.Fatalf("DL-011 retention-held account must not regain download access: %d %s", downloadResponse.Code, downloadResponse.Body)
	}
}

func TestProtectedRoutesRejectMissingIdentity(t *testing.T) {
	h := New().Handler()
	for _, path := range []string{"/v1/session", "/v1/devices", "/v1/recordings"} {
		if got := request(t, h, http.MethodGet, path, "", "").Code; got != http.StatusUnauthorized {
			t.Fatalf("%s: got %d", path, got)
		}
	}
	session := request(t, h, http.MethodGet, "/v1/session", "mock:session-user", "")
	if session.Code != http.StatusOK || !bytes.Contains(session.Body.Bytes(), []byte(`"active":true`)) {
		t.Fatalf("authenticated session projection: %d %s", session.Code, session.Body)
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
	owner := request(t, h, http.MethodDelete, "/v1/devices/"+a["device_id"].(string), "mock:user-a", "")
	if owner.Code != http.StatusNoContent { t.Fatalf("device owner must be able to revoke: %d", owner.Code) }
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

func TestIdempotencySameRequestReturnsSameResource(t *testing.T) {
	h := New().Handler()
	body := `{"duration_ms":1000}`
	first := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", body)
	replay := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", body)
	if first.Code != http.StatusCreated || replay.Code != http.StatusOK {
		t.Fatalf("same request replay: %d / %d", first.Code, replay.Code)
	}
	if decodeBody(t, first)["recording_id"] != decodeBody(t, replay)["recording_id"] {
		t.Fatal("IDEM-001 must return the same resource for an identical replay")
	}
}

func TestMetadataOnlyRecordingLeavesExpectedSizeUnknown(t *testing.T) {
	server := New()
	response := request(t, server.Handler(), http.MethodPost, "/v1/recordings", "mock:user-a", `{"recorded_at":"2026-12-05T12:00:00Z","duration_ms":1000,"content_type_hint":"audio/wav"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("metadata-only recording create: %d %s", response.Code, response.Body)
	}
	body := decodeBody(t, response)
	expectedSize, exists := body["expected_size_bytes"]
	if body["state"] != "created" || !exists || expectedSize != nil ||
		body["size_bytes"] != nil || body["sha256"] != nil || body["content_type"] != nil {
		t.Fatalf("REC-001 metadata-only response must not invent verified media facts: %#v", body)
	}
	if len(server.uploads) != 0 {
		t.Fatalf("REC-001 metadata creation must not create an upload session: %d", len(server.uploads))
	}
}

func TestAccountDeletionReplayAndReceiptConflictAfterRevocation(t *testing.T) {
	h := New().Handler()
	first := request(t, h, http.MethodPost, "/v1/account/deletions", "mock:user-a", `{"confirm":true}`)
	if first.Code != http.StatusAccepted {
		t.Fatalf("first deletion: %d %s", first.Code, first.Body)
	}
	firstID := decodeBody(t, first)["deletion_id"]
	replay := request(t, h, http.MethodPost, "/v1/account/deletions", "mock:user-a", `{"confirm":true}`)
	if replay.Code != http.StatusAccepted || decodeBody(t, replay)["deletion_id"] != firstID {
		t.Fatalf("ACCDEL-004 exact replay after revocation: %d %s", replay.Code, replay.Body)
	}

	different := httptest.NewRequest(http.MethodPost, "/v1/account/deletions", bytes.NewBufferString(`{"confirm":true}`))
	different.Header.Set("Authorization", "Bearer mock:user-a")
	different.Header.Set("Idempotency-Key", "different-account-delete-key-0002")
	different.Header.Set("X-Deletion-Receipt", "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, different)
	if response.Code != http.StatusConflict || decodeBody(t, response)["error"].(map[string]any)["code"] != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("ACCDEL-005 different receipt must conflict: %d %s", response.Code, response.Body)
	}
}

func TestDeletionRetentionStateProjections(t *testing.T) {
	server := NewWithTestControlToken("mock:clock-control")
	h := server.Handler()
	created := request(t, h, http.MethodPost, "/v1/account/deletions", "mock:retention-user", `{"confirm":true}`)
	if created.Code != http.StatusAccepted { t.Fatalf("create account deletion: %d %s", created.Code, created.Body) }
	deletionID, _ := decodeBody(t, created)["deletion_id"].(string)
	if deletionID == "" { t.Fatal("missing deletion ID") }
	project := func(local, provider, backup, exceptions int, absenceVerified bool) map[string]any {
		t.Helper()
		body := fmt.Sprintf(`{"deletion_id":%q,"local_cleanup_remaining":%d,"provider_erasure_pending":%d,"backup_retention_pending":%d,"retention_exception_count":%d,"absence_verified":%t}`, deletionID, local, provider, backup, exceptions, absenceVerified)
		req := httptest.NewRequest(http.MethodPost, "/__test/deletion-state", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer mock:clock-control")
		response := httptest.NewRecorder(); h.ServeHTTP(response, req)
		if response.Code != http.StatusOK { t.Fatalf("set synthetic deletion state: %d %s", response.Code, response.Body) }
		status := httptest.NewRequest(http.MethodGet, "/v1/account/deletions/status", nil)
		status.Header.Set("X-Deletion-Receipt", testReceipt)
		statusResponse := httptest.NewRecorder(); h.ServeHTTP(statusResponse, status)
		if statusResponse.Code != http.StatusOK { t.Fatalf("poll deletion state: %d %s", statusResponse.Code, statusResponse.Body) }
		return decodeBody(t, statusResponse)
	}
	assert := func(value map[string]any, state string, provider, backup, exceptions int) {
		t.Helper()
		if value["state"] != state { t.Fatalf("expected state %s, got %#v", state, value["state"]) }
		if value["provider_erasure_pending"] != float64(provider) || value["backup_retention_pending"] != float64(backup) ||
			value["retention_exception_count"] != float64(exceptions) { t.Fatalf("unexpected aggregate counters: %#v", value) }
	}
	assert(project(0, 1, 0, 0, false), "provider_pending", 1, 0, 0) // DEL-004
	assert(project(0, 0, 2, 0, false), "backup_retention_pending", 0, 2, 0) // DEL-005
	assert(project(0, 0, 0, 1, false), "retention_exception", 0, 0, 1) // DEL-006
	assert(project(0, 0, 0, 0, false), "local_cleanup_pending", 0, 0, 0) // DEL-007
	completed := project(0, 0, 0, 0, true); assert(completed, "completed", 0, 0, 0)
	if completed["completed_at"] == nil { t.Fatal("completed state requires completed_at") }
	assert(project(0, 2, 3, 0, false), "provider_pending", 2, 3, 0) // DEL-008
	assert(project(1, 2, 3, 4, false), "local_cleanup_pending", 2, 3, 4) // local precedence preserves all counters
	assert(project(0, 0, 1, 0, false), "backup_retention_pending", 0, 1, 0) // DEL-009
	unknownBody := fmt.Sprintf(`{"deletion_id":%q,"local_cleanup_remaining":0,"provider_erasure_pending":0,"backup_retention_pending":null,"retention_exception_count":0,"absence_verified":true}`, deletionID)
	unknownReq := httptest.NewRequest(http.MethodPost, "/__test/deletion-state", bytes.NewBufferString(unknownBody))
	unknownReq.Header.Set("Authorization", "Bearer mock:clock-control")
	unknownResponse := httptest.NewRecorder(); h.ServeHTTP(unknownResponse, unknownReq)
	if unknownResponse.Code != http.StatusOK { t.Fatalf("unknown backup inventory projection: %d %s", unknownResponse.Code, unknownResponse.Body) }
	unknownStatus := decodeBody(t, unknownResponse)
	if unknownStatus["backup_retention_pending"] != nil || unknownStatus["state"] != "backup_retention_pending" || unknownStatus["completed_at"] != nil {
		t.Fatalf("DEL-010 null backup inventory must fail closed: %#v", unknownStatus)
	}
	assert(project(0, 0, 0, 0, true), "completed", 0, 0, 0) // DEL-011 known zero + verified absence
	assert(project(0, 0, 2, 0, false), "backup_retention_pending", 0, 2, 0) // DEL-012 positive authoritative count
	invalid := httptest.NewRequest(http.MethodPost, "/__test/deletion-state", bytes.NewBufferString(fmt.Sprintf(`{"deletion_id":%q,"provider_erasure_pending":-1}`, deletionID)))
	invalid.Header.Set("Authorization", "Bearer mock:clock-control")
	invalidResponse := httptest.NewRecorder(); h.ServeHTTP(invalidResponse, invalid)
	if invalidResponse.Code != http.StatusBadRequest { t.Fatalf("negative counters must fail closed: %d %s", invalidResponse.Code, invalidResponse.Body) }
	unauthorized := httptest.NewRequest(http.MethodPost, "/__test/deletion-state", bytes.NewBufferString(`{}`))
	unauthorizedResponse := httptest.NewRecorder(); h.ServeHTTP(unauthorizedResponse, unauthorized)
	if unauthorizedResponse.Code != http.StatusUnauthorized { t.Fatalf("test control endpoint must require its token: %d", unauthorizedResponse.Code) }
}

func TestOversizedJSONRequestReturnsSizeLimit(t *testing.T) {
	h := New().Handler()
	body := `{"client_reference":"` + strings.Repeat("x", maxJSONBytes) + `"}`
	response := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", body)
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("SIZE-001 oversized JSON must return 413, got %d: %s", response.Code, response.Body)
	}
	if decodeBody(t, response)["error"].(map[string]any)["code"] != "SIZE_LIMIT" {
		t.Fatal("SIZE-001 must return stable SIZE_LIMIT code")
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

	badRange := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewReader(data))
	badRange.Header.Set("Authorization", "Bearer mock:user-a")
	badRange.Header.Set("Content-Range", "bytes 1-3/3")
	badRange.Header.Set("Content-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(sum[:])+":")
	badRangeResponse := httptest.NewRecorder()
	h.ServeHTTP(badRangeResponse, badRange)
	if badRangeResponse.Code != http.StatusBadRequest { t.Fatalf("invalid range must fail: %d", badRangeResponse.Code) }

	put := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewReader(data))
	put.Header.Set("Authorization", "Bearer mock:user-a")
	put.Header.Set("Content-Range", "bytes 0-9/10")
	put.Header.Set("Content-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(sum[:])+":")
	partResponse := httptest.NewRecorder()
	h.ServeHTTP(partResponse, put)
	if partResponse.Code != http.StatusOK {
		t.Fatalf("valid part: %d %s", partResponse.Code, partResponse.Body)
	}
	duplicate := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewReader(data))
	duplicate.Header.Set("Authorization", "Bearer mock:user-a")
	duplicate.Header.Set("Content-Range", "bytes 0-9/10")
	duplicate.Header.Set("Content-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(sum[:])+":")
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

func TestUploadCanBeRecoveredAfterLostPartResponse(t *testing.T) {
	h := New().Handler()
	created := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", `{}`)
	recordingID := decodeBody(t, created)["recording_id"].(string)
	data := []byte("recoverable")
	sum := sha256.Sum256(data)
	uploadBody := `{"expected_size_bytes":11,"expected_sha256":"` + hex.EncodeToString(sum[:]) + `"}`
	uploadResponse := request(t, h, http.MethodPost, "/v1/recordings/"+recordingID+"/uploads", "mock:user-a", uploadBody)
	uploadID := decodeBody(t, uploadResponse)["upload_id"].(string)

	// The server accepts and stores the part, but the client discards the response.
	put := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewReader(data))
	put.Header.Set("Authorization", "Bearer mock:user-a")
	put.Header.Set("Content-Range", "bytes 0-10/11")
	put.Header.Set("Content-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(sum[:])+":")
	ignored := httptest.NewRecorder()
	h.ServeHTTP(ignored, put)

	recovered := request(t, h, http.MethodGet, "/v1/uploads/"+uploadID, "mock:user-a", "")
	if recovered.Code != http.StatusOK {
		t.Fatalf("UP-008 upload state must be recoverable: %d %s", recovered.Code, recovered.Body)
	}
	parts, ok := decodeBody(t, recovered)["received_parts"].([]any)
	if !ok || len(parts) != 1 || parts[0].(map[string]any)["part_number"] != float64(1) {
		t.Fatalf("UP-008 lost response must not make client guess: %#v", decodeBody(t, recovered))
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
	missing := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewBufferString("abc"))
	missing.Header.Set("Authorization", "Bearer mock:user-a")
	missing.Header.Set("Content-Range", "bytes 0-2/3")
	missingResponse := httptest.NewRecorder()
	h.ServeHTTP(missingResponse, missing)
	if missingResponse.Code != http.StatusBadRequest {
		t.Fatalf("missing Content-Digest must be invalid request: %d", missingResponse.Code)
	}

	malformed := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewBufferString("abc"))
	malformed.Header.Set("Authorization", "Bearer mock:user-a")
	malformed.Header.Set("Content-Range", "bytes 0-2/3")
	malformed.Header.Set("Content-Digest", "sha-256=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	malformedResponse := httptest.NewRecorder()
	h.ServeHTTP(malformedResponse, malformed)
	if malformedResponse.Code != http.StatusBadRequest {
		t.Fatalf("malformed Content-Digest must be invalid request: %d", malformedResponse.Code)
	}

	legacy := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewBufferString("abc"))
	legacy.Header.Set("Authorization", "Bearer mock:user-a")
	legacy.Header.Set("Content-Range", "bytes 0-2/3")
	legacy.Header.Set("Digest", "sha-256="+base64.StdEncoding.EncodeToString(sum[:]))
	legacyResponse := httptest.NewRecorder()
	h.ServeHTTP(legacyResponse, legacy)
	if legacyResponse.Code != http.StatusBadRequest {
		t.Fatalf("legacy Digest header must not be accepted: %d", legacyResponse.Code)
	}

	bad := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewBufferString("abc"))
	bad.Header.Set("Authorization", "Bearer mock:user-a")
	bad.Header.Set("Content-Range", "bytes 0-2/3")
	bad.Header.Set("Content-Digest", "sha-256=:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=:")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, bad)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("validly encoded wrong digest must fail integrity validation: %d", response.Code)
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

func TestCallerCannotChooseTenantAndRevokedSessionIsRejected(t *testing.T) {
	h := New().Handler()
	spoof := request(t, h, http.MethodPost, "/v1/devices", "mock:user-a",
		`{"client_device_id":"spoof","platform":"ios","subject":"user-b"}`)
	if spoof.Code != http.StatusBadRequest || !bytes.Contains(spoof.Body.Bytes(), []byte("INVALID_REQUEST")) {
		t.Fatalf("unknown caller-supplied tenant field must be rejected: %d %s", spoof.Code, spoof.Body)
	}
	if got := request(t, h, http.MethodDelete, "/v1/session", "mock:session-user", "").Code; got != http.StatusNoContent {
		t.Fatalf("session revocation: %d", got)
	}
	if got := request(t, h, http.MethodGet, "/v1/session", "mock:session-user", "").Code; got != http.StatusUnauthorized {
		t.Fatalf("revoked session must be rejected: %d", got)
	}
}

func TestPaginationCursorIsSubjectBoundAndRecordingDeletionIsPollable(t *testing.T) {
	h := New().Handler()
	first := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", `{}`)
	if first.Code != http.StatusCreated { t.Fatalf("first recording: %d", first.Code) }

	secondRequest := httptest.NewRequest(http.MethodPost, "/v1/recordings", bytes.NewBufferString(`{"duration_ms":1000}`))
	secondRequest.Header.Set("Authorization", "Bearer mock:user-a")
	secondRequest.Header.Set("Idempotency-Key", "pagination-second-recording-0001")
	secondResponse := httptest.NewRecorder()
	h.ServeHTTP(secondResponse, secondRequest)
	if secondResponse.Code != http.StatusCreated { t.Fatalf("second recording: %d %s", secondResponse.Code, secondResponse.Body) }
	secondID := decodeBody(t, secondResponse)["recording_id"].(string)

	page := request(t, h, http.MethodGet, "/v1/recordings?limit=1", "mock:user-a", "")
	if page.Code != http.StatusOK { t.Fatalf("first page: %d", page.Code) }
	firstItems, ok := decodeBody(t, page)["items"].([]any)
	if !ok || len(firstItems) != 1 || firstItems[0].(map[string]any)["recording_id"] != secondID {
		t.Fatalf("PAGE-001 first page must contain the newest recording exactly once: %#v", decodeBody(t, page))
	}
	cursor, ok := decodeBody(t, page)["next_cursor"].(string)
	if !ok || cursor == "" { t.Fatal("expected opaque next cursor") }
	crossTenant := request(t, h, http.MethodGet, "/v1/recordings?limit=1&cursor="+cursor, "mock:user-b", "")
	if crossTenant.Code != http.StatusBadRequest { t.Fatalf("cross-subject cursor must be rejected: %d", crossTenant.Code) }
	secondPage := request(t, h, http.MethodGet, "/v1/recordings?limit=1&cursor="+cursor, "mock:user-a", "")
	if secondPage.Code != http.StatusOK { t.Fatalf("second page: %d", secondPage.Code) }
	secondItems, ok := decodeBody(t, secondPage)["items"].([]any)
	if !ok || len(secondItems) != 1 || secondItems[0].(map[string]any)["recording_id"] != decodeBody(t, first)["recording_id"] {
		t.Fatalf("PAGE-001 second page must contain the earlier recording without omission or duplication: %#v", decodeBody(t, secondPage))
	}

	deleted := request(t, h, http.MethodDelete, "/v1/recordings/"+secondID, "mock:user-a", "")
	if deleted.Code != http.StatusAccepted { t.Fatalf("recording deletion must remain pending: %d", deleted.Code) }
	deletionID := decodeBody(t, deleted)["deletion_id"].(string)
	retried := request(t, h, http.MethodDelete, "/v1/recordings/"+secondID, "mock:user-a", "")
	if retried.Code != http.StatusAccepted || decodeBody(t, retried)["deletion_id"] != deletionID { t.Fatalf("deletion retry must return same operation: %d %s", retried.Code, retried.Body) }
	polled := request(t, h, http.MethodGet, "/v1/recording-deletions/"+deletionID, "mock:user-a", "")
	if polled.Code != http.StatusOK { t.Fatalf("deletion status poll: %d", polled.Code) }
}

func TestInvalidAccountDeletionReceiptIsRejected(t *testing.T) {
	h := New().Handler()
	req := httptest.NewRequest(http.MethodGet, "/v1/account/deletions/status", nil)
	req.Header.Set("X-Deletion-Receipt", "not-a-receipt")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, req)
	if response.Code != http.StatusUnauthorized { t.Fatalf("invalid receipt must be rejected: %d", response.Code) }
}

func TestFullObjectDigestMismatchNeverMakesRecordingAvailable(t *testing.T) {
	h := New().Handler()
	created := request(t, h, http.MethodPost, "/v1/recordings", "mock:user-a", `{}`)
	recordingID := decodeBody(t, created)["recording_id"].(string)
	// The declared digest is for "xyz", while the uploaded bytes are "abc".
	uploadBody := `{"expected_size_bytes":3,"expected_sha256":"3608bca1e44ea6c4d268eb6db02260269892c0b42b86bbf1e77a6fa16c3c9282"}`
	uploadResponse := request(t, h, http.MethodPost, "/v1/recordings/"+recordingID+"/uploads", "mock:user-a", uploadBody)
	uploadID := decodeBody(t, uploadResponse)["upload_id"].(string)
	data := []byte("abc")
	sum := sha256.Sum256(data)
	put := httptest.NewRequest(http.MethodPut, "/v1/uploads/"+uploadID+"/parts/1", bytes.NewReader(data))
	put.Header.Set("Authorization", "Bearer mock:user-a")
	put.Header.Set("Content-Range", "bytes 0-2/3")
	put.Header.Set("Content-Digest", "sha-256=:"+base64.StdEncoding.EncodeToString(sum[:])+":")
	putResponse := httptest.NewRecorder()
	h.ServeHTTP(putResponse, put)
	if putResponse.Code != http.StatusOK { t.Fatalf("valid part should be accepted: %d", putResponse.Code) }
	complete := request(t, h, http.MethodPost, "/v1/uploads/"+uploadID+"/complete", "mock:user-a", `{}`)
	if complete.Code != http.StatusUnprocessableEntity { t.Fatalf("wrong full-object digest must fail: %d", complete.Code) }
	recording := request(t, h, http.MethodGet, "/v1/recordings/"+recordingID, "mock:user-a", "")
	if recording.Code != http.StatusOK || decodeBody(t, recording)["state"] == "available" {
		t.Fatalf("recording must not become available after integrity failure: %d %s", recording.Code, recording.Body)
	}
}

 
func TestCompatibilityVectors(t *testing.T) {
	// Go's standard JSON decoder ignores unknown object properties while
	// preserving the known projection, as required by COMP-001.
	var session struct {
		SessionID string `json:"session_id"`
		Active bool `json:"active"`
	}
	fixture, err := os.ReadFile("../../fixtures/compat-unknown-response-field.json")
	if err != nil {
		t.Fatalf("read COMP-001 shared fixture: %v", err)
	}
	if err := json.Unmarshal(fixture, &session); err != nil {
		t.Fatalf("COMP-001 unknown optional response property must be ignored: %v", err)
	}
	if session.SessionID != "fixture-session-001" || !session.Active {
		t.Fatalf("COMP-001 known session properties must remain usable: %#v", session)
	}

	h := New().Handler()
	unsupported := request(t, h, http.MethodGet, "/v2/session", "mock:compat-user", "")
	body := decodeBody(t, unsupported)
	errObject, ok := body["error"].(map[string]any)
	if unsupported.Code != http.StatusBadRequest || !ok || errObject["code"] != "UNSUPPORTED_API_VERSION" || errObject["retryable"] != false {
		t.Fatalf("COMP-002 unsupported major must fail closed with stable error: %d %#v", unsupported.Code, body)
	}
}


func TestDeviceWriteIdempotencyAndRevocation(t *testing.T) {
	h := New().Handler()
	validKey := "device-write-idempotency-0001"

	call := func(method, path, subject, deviceID, key string, payload map[string]any) *httptest.ResponseRecorder {
		var body []byte
		if payload != nil {
			var err error
			body, err = json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer mock:"+subject)
		if deviceID != "" {
			req.Header.Set("Authorization", "Bearer mock:"+subject+":"+deviceID)
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		response := httptest.NewRecorder()
		h.ServeHTTP(response, req)
		return response
	}
	register := func(subject, key, clientID string) *httptest.ResponseRecorder {
		return call(http.MethodPost, "/v1/devices", subject, "", key, map[string]any{
			"client_device_id": clientID,
			"display_name": "Conformance device",
			"platform": "android",
		})
	}
	deviceID := func(t *testing.T, response *httptest.ResponseRecorder) string {
		t.Helper()
		var body map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode device response: %v", err)
		}
		id, _ := body["device_id"].(string)
		if id == "" {
			t.Fatalf("device_id missing from response: %s", response.Body.String())
		}
		return id
	}

	first := register("user-a", validKey, "client-device-a")
	if first.Code != http.StatusCreated {
		t.Fatalf("DEV-003 first registration: got %d body=%s", first.Code, first.Body.String())
	}
	firstID := deviceID(t, first)

	replay := register("user-a", validKey, "client-device-a")
	if replay.Code != http.StatusOK || deviceID(t, replay) != firstID {
		t.Fatalf("DEV-004 same-key replay must return original device: %d %s", replay.Code, replay.Body.String())
	}

	conflict := register("user-a", validKey, "different-client-device")
	if conflict.Code != http.StatusConflict {
		t.Fatalf("DEV-005 same key with changed body must conflict: %d %s", conflict.Code, conflict.Body.String())
	}

	if got := register("user-a", "", "missing-key-device").Code; got != http.StatusBadRequest {
		t.Fatalf("DEV-006 missing idempotency key: got %d", got)
	}
	if got := register("user-a", "short", "short-key-device").Code; got != http.StatusBadRequest {
		t.Fatalf("DEV-006 short idempotency key: got %d", got)
	}
	if got := register("user-a", strings.Repeat("x", 129), "long-key-device").Code; got != http.StatusBadRequest {
		t.Fatalf("DEV-006 long idempotency key: got %d", got)
	}
	if got := register("user-a", " "+validKey, "padded-key-device").Code; got != http.StatusBadRequest {
		t.Fatalf("DEV-006 whitespace-padded idempotency key: got %d", got)
	}

	otherSubject := register("user-b", validKey, "client-device-a")
	if otherSubject.Code != http.StatusCreated || deviceID(t, otherSubject) == firstID {
		t.Fatalf("DEV-007 idempotency keys must be subject-scoped: %d %s", otherSubject.Code, otherSubject.Body.String())
	}

	crossSubjectDelete := call(http.MethodDelete, "/v1/devices/"+firstID, "user-b", "", "", nil)
	if crossSubjectDelete.Code != http.StatusNotFound {
		t.Fatalf("DEV-009 cross-subject device must be hidden: got %d", crossSubjectDelete.Code)
	}
	unknownDelete := call(http.MethodDelete, "/v1/devices/not-a-device", "user-a", "", "", nil)
	if unknownDelete.Code != http.StatusNotFound {
		t.Fatalf("DEV-009 unknown device must be not found: got %d", unknownDelete.Code)
	}

	boundTokenSession := call(http.MethodGet, "/v1/session", "user-a", firstID, "", nil)
	if boundTokenSession.Code != http.StatusOK || !strings.Contains(boundTokenSession.Body.String(), "\"active\":true") {
		t.Fatalf("DEV-010 device-bound session should begin active: %d %s", boundTokenSession.Code, boundTokenSession.Body.String())
	}

	firstDelete := call(http.MethodDelete, "/v1/devices/"+firstID, "user-a", "", "", nil)
	if firstDelete.Code != http.StatusNoContent {
		t.Fatalf("DEV-008 owner revoke: got %d", firstDelete.Code)
	}
	repeatedDelete := call(http.MethodDelete, "/v1/devices/"+firstID, "user-a", "", "", nil)
	if repeatedDelete.Code != http.StatusNoContent {
		t.Fatalf("DEV-008 repeated owner revoke must remain idempotent: got %d", repeatedDelete.Code)
	}

	revokedSession := call(http.MethodGet, "/v1/session", "user-a", firstID, "", nil)
	if revokedSession.Code != http.StatusOK || !strings.Contains(revokedSession.Body.String(), "\"active\":false") {
		t.Fatalf("DEV-010 revoked session projection: %d %s", revokedSession.Code, revokedSession.Body.String())
	}
	rejectedBoundSession := call(http.MethodGet, "/v1/devices", "user-a", firstID, "", nil)
	if rejectedBoundSession.Code != http.StatusUnauthorized {
		t.Fatalf("DEV-010 revoked device-bound session must not authorize requests: got %d", rejectedBoundSession.Code)
	}

	reRegistered := register("user-a", "device-write-idempotency-0002", "client-device-a")
	if reRegistered.Code != http.StatusCreated {
		t.Fatalf("re-registering a revoked client device must create a new opaque device: %d %s", reRegistered.Code, reRegistered.Body.String())
	}
	reRegisteredID := deviceID(t, reRegistered)
	if reRegisteredID == firstID {
		t.Fatalf("re-registering a revoked client device must allocate a new device ID: %s", reRegisteredID)
	}
	activeList := call(http.MethodGet, "/v1/devices", "user-a", "", "", nil)
	if activeList.Code != http.StatusOK || strings.Contains(activeList.Body.String(), firstID) ||
		!strings.Contains(activeList.Body.String(), reRegisteredID) ||
		strings.Contains(activeList.Body.String(), "\"revoked\":true") ||
		!strings.Contains(activeList.Body.String(), "\"revoked\":false") {
		t.Fatalf("active list must show only the re-registered device and hide revoked records: %d %s", activeList.Code, activeList.Body.String())
	}
}


func TestMockClockControlIsDisabledByDefault(t *testing.T) {
	response := request(t, New().Handler(), http.MethodPost, "/__test/clock", "mock:clock-control", `{"now":"2026-01-01T01:00:00Z"}`)
	if response.Code != http.StatusNotFound {
		t.Fatalf("test clock control must be disabled by default: %d %s", response.Code, response.Body.String())
	}
}

func TestMockClockControlRequiresExactTokenAndRejectsBackwardTime(t *testing.T) {
	handler := NewWithTestControlToken("mock:clock-control").Handler()
	wrongToken := request(t, handler, http.MethodPost, "/__test/clock", "mock:wrong-control", `{"now":"2026-01-01T01:00:00Z"}`)
	if wrongToken.Code != http.StatusUnauthorized {
		t.Fatalf("wrong clock-control token: %d %s", wrongToken.Code, wrongToken.Body.String())
	}
	backward := request(t, handler, http.MethodPost, "/__test/clock", "mock:clock-control", `{"now":"2025-12-31T23:59:59Z"}`)
	if backward.Code != http.StatusBadRequest {
		t.Fatalf("clock must not move backwards: %d %s", backward.Code, backward.Body.String())
	}
	advanced := request(t, handler, http.MethodPost, "/__test/clock", "mock:clock-control", `{"now":"2026-01-01T01:00:00Z"}`)
	if advanced.Code != http.StatusOK || !strings.Contains(advanced.Body.String(), "2026-01-01T01:00:00Z") {
		t.Fatalf("valid clock advance: %d %s", advanced.Code, advanced.Body.String())
	}
}
