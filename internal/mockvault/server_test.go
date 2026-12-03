package mockvault

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func request(t *testing.T,h http.Handler,method,path,token,body string)*httptest.ResponseRecorder {
	t.Helper(); req:=httptest.NewRequest(method,path,bytes.NewBufferString(body)); if method==http.MethodPost { req.Header.Set("Idempotency-Key","mock-idempotency-key-0001") }; req.Header.Set("X-Deletion-Receipt","AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"); if token!="" { req.Header.Set("Authorization","Bearer "+token) }; rec:=httptest.NewRecorder(); h.ServeHTTP(rec,req); return rec
}

func TestProtectedRoutesRejectMissingIdentity(t *testing.T) {
	h:=New().Handler()
	for _,path:=range []string{"/v1/session","/v1/devices","/v1/recordings"} {
		if got:=request(t,h,http.MethodGet,path,"","").Code; got!=http.StatusUnauthorized { t.Fatalf("%s: got %d",path,got) }
	}
}

func TestDeviceOwnershipAndIdempotentRegistration(t *testing.T) {
	h:=New().Handler()
	body:=`{"client_device_id":"phone-a","display_name":"test","platform":"ios"}`
	first:=request(t,h,http.MethodPost,"/v1/devices","mock:user-a",body)
	if first.Code!=http.StatusCreated { t.Fatalf("create: %d %s",first.Code,first.Body) }
	second:=request(t,h,http.MethodPost,"/v1/devices","mock:user-a",body)
	if second.Code!=http.StatusOK { t.Fatalf("replay: %d",second.Code) }
	var a,b map[string]any
	_ = json.Unmarshal(first.Body.Bytes(),&a); _ = json.Unmarshal(second.Body.Bytes(),&b)
	if a["id"]!=b["id"] { t.Fatal("same subject/device registration must replay the original resource") }
	other:=request(t,h,http.MethodDelete,"/v1/devices/"+a["id"].(string),"mock:user-b","")
	if other.Code!=http.StatusNotFound { t.Fatalf("cross-subject lookup must be hidden: %d",other.Code) }
}

func TestRecordingUploadLifecycle(t *testing.T) {
	h:=New().Handler()
	created:=request(t,h,http.MethodPost,"/v1/recordings","mock:user-a",`{"duration_ms":1000,"content_type_hint":"audio/wav"}`)
	if created.Code!=http.StatusCreated { t.Fatalf("recording create: %d %s",created.Code,created.Body) }
	var rec map[string]any; _=json.Unmarshal(created.Body.Bytes(),&rec)
	upload:=request(t,h,http.MethodPost,"/v1/recordings/"+rec["recording_id"].(string)+"/uploads","mock:user-a",`{"expected_size_bytes":10,"expected_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`)
	if upload.Code!=http.StatusCreated { t.Fatalf("upload create: %d %s",upload.Code,upload.Body) }
	var up map[string]any; _=json.Unmarshal(upload.Body.Bytes(),&up)
	finished:=request(t,h,http.MethodPost,"/v1/uploads/"+up["upload_id"].(string)+"/complete","mock:user-a",`{}`)
	if finished.Code!=http.StatusOK { t.Fatalf("complete: %d %s",finished.Code,finished.Body) }
	var final map[string]any; _=json.Unmarshal(finished.Body.Bytes(),&final)
	if final["state"]!="available" { t.Fatalf("recording not available after mock completion: %#v",final) }
}

func TestAccountDeletionReceiptRemainsUsableAfterRevocation(t *testing.T) {
	h:=New().Handler()
	accepted:=request(t,h,http.MethodPost,"/v1/account/deletions","mock:user-a",`{"confirm":true}`)
	if accepted.Code!=http.StatusAccepted { t.Fatalf("deletion request: %d %s",accepted.Code,accepted.Body) }
	devices:=request(t,h,http.MethodGet,"/v1/devices","mock:user-a","")
	if devices.Code!=http.StatusUnauthorized { t.Fatalf("account access must be revoked: %d",devices.Code) }
	status:=request(t,h,http.MethodGet,"/v1/account/deletions/status","","")
	if status.Code!=http.StatusOK { t.Fatalf("receipt polling must work without the revoked session: %d %s",status.Code,status.Body) }
}
