package mockvault

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Server struct {
	mu sync.Mutex
	next uint64
	devices map[string]map[string]any
	recordings map[string]map[string]any
	uploads map[string]map[string]any
	deletions map[string]map[string]any
	deletionByReceipt map[string]map[string]any
	revokedSubjects map[string]bool
}

func New() *Server {
	return &Server{devices: map[string]map[string]any{}, recordings: map[string]map[string]any{}, uploads: map[string]map[string]any{}, deletions: map[string]map[string]any{}, deletionByReceipt: map[string]map[string]any{}, revokedSubjects: map[string]bool{}}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { write(w, http.StatusOK, map[string]string{"status":"ok"}) })
	mux.HandleFunc("/", s.route)
	return mux
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	subject := ""
	if r.URL.Path != "/v1/account/deletions/status" {
		var ok bool
		subject, ok = principal(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED")
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if subject != "" && s.revokedSubjects[subject] {
		writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED")
		return
	}

	switch {
	case r.URL.Path == "/v1/session" && r.Method == http.MethodGet:
		write(w, http.StatusOK, map[string]any{"session_id":"mock-session-"+subject,"device_id":nil,"expires_at":mockNow().Add(time.Hour),"active":true})
	case r.URL.Path == "/v1/session" && r.Method == http.MethodDelete:
		s.revokedSubjects[subject] = true
		w.WriteHeader(http.StatusNoContent)
	case r.URL.Path == "/v1/devices" && r.Method == http.MethodGet:
		items:=make([]map[string]any,0)
		for _,v:=range s.devices { if v["subject"]==subject { items=append(items,public(v)) } }
		write(w,http.StatusOK,map[string]any{"items":items})
	case r.URL.Path == "/v1/devices" && r.Method == http.MethodPost:
		if !validIdempotencyKey(r) { writeError(w,http.StatusBadRequest,"IDEMPOTENCY_KEY_REQUIRED"); return }
		var in struct { ClientDeviceID string `json:"client_device_id"`; DisplayName string `json:"display_name"`; Platform string `json:"platform"` }
		if !decode(w,r,&in) || strings.TrimSpace(in.ClientDeviceID)=="" { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		for _,v:=range s.devices { if v["subject"]==subject && v["client_device_id"]==in.ClientDeviceID { write(w,http.StatusOK,public(v)); return } }
		id:=s.id()
		v:=map[string]any{"id":id,"subject":subject,"client_device_id":in.ClientDeviceID,"display_name":in.DisplayName,"platform":in.Platform,"created_at":mockNow()}
		s.devices[id]=v
		write(w,http.StatusCreated,public(v))
	case strings.HasPrefix(r.URL.Path,"/v1/devices/") && r.Method==http.MethodDelete:
		id:=strings.TrimPrefix(r.URL.Path,"/v1/devices/")
		v:=s.devices[id]
		if v==nil || v["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		delete(s.devices,id); w.WriteHeader(http.StatusNoContent)
	case r.URL.Path=="/v1/recordings" && r.Method==http.MethodPost:
		if !validIdempotencyKey(r) { writeError(w,http.StatusBadRequest,"IDEMPOTENCY_KEY_REQUIRED"); return }
		var in map[string]any
		if !decode(w,r,&in) { return }
		id:=s.id()
		v:=map[string]any{"recording_id":id,"subject":subject,"state":"created","recorded_at":in["recorded_at"],"duration_ms":in["duration_ms"],"content_type_hint":in["content_type_hint"],"created_at":mockNow()}
		s.recordings[id]=v
		write(w,http.StatusCreated,public(v))
	case r.URL.Path=="/v1/recordings" && r.Method==http.MethodGet:
		items:=make([]map[string]any,0)
		for _,v:=range s.recordings { if v["subject"]==subject { items=append(items,public(v)) } }
		write(w,http.StatusOK,map[string]any{"items":items,"next_cursor":nil,"limit":20})
	case strings.HasPrefix(r.URL.Path,"/v1/recordings/") && r.Method==http.MethodGet && !strings.Contains(r.URL.Path,"/uploads"):
		id:=strings.TrimPrefix(r.URL.Path,"/v1/recordings/")
		v:=s.recordings[id]
		if v==nil || v["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		write(w,http.StatusOK,public(v))
	case strings.HasPrefix(r.URL.Path,"/v1/recordings/") && r.Method==http.MethodDelete:
		id:=strings.TrimPrefix(r.URL.Path,"/v1/recordings/")
		v:=s.recordings[id]
		if v==nil || v["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		v["state"]="deletion_pending"
		deletionID:="mock-delete-"+id
		deletion:=map[string]any{"deletion_id":deletionID,"state":"deletion_pending","local_cleanup_remaining":1,"provider_erasure_pending":0,"subject":subject}
		s.deletions[deletionID]=deletion
		write(w,http.StatusAccepted,public(deletion))
	case strings.HasPrefix(r.URL.Path,"/v1/recordings/") && strings.HasSuffix(r.URL.Path,"/uploads") && r.Method==http.MethodPost:
		if !validIdempotencyKey(r) { writeError(w,http.StatusBadRequest,"IDEMPOTENCY_KEY_REQUIRED"); return }
		parts:=strings.Split(strings.Trim(r.URL.Path,"/"),"/")
		if len(parts)!=4 { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		recordingID:=parts[2]; rec:=s.recordings[recordingID]
		if rec==nil || rec["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		var in map[string]any
		if !decode(w,r,&in) { return }
		id:=s.id()
		v:=map[string]any{"upload_id":id,"recording_id":recordingID,"subject":subject,"state":"open","part_size_bytes":524288,"part_count":1,"expires_at":mockNow().Add(time.Hour),"received_parts":[]any{},"expected_size_bytes":in["expected_size_bytes"],"expected_sha256":in["expected_sha256"]}
		s.uploads[id]=v
		rec["state"]="uploading"
		write(w,http.StatusCreated,public(v))
	case strings.HasPrefix(r.URL.Path,"/v1/uploads/"):
		s.handleUpload(w,r,subject)
	case strings.HasPrefix(r.URL.Path,"/v1/recording-deletions/") && r.Method==http.MethodGet:
		id:=strings.TrimPrefix(r.URL.Path,"/v1/recording-deletions/")
		v:=s.deletions[id]
		if v==nil || v["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		write(w,http.StatusOK,public(v))
	case r.URL.Path=="/v1/account/deletions" && r.Method==http.MethodPost:
		if !validIdempotencyKey(r) { writeError(w,http.StatusBadRequest,"IDEMPOTENCY_KEY_REQUIRED"); return }
		var in struct { Confirm bool `json:"confirm"` }
		if !decode(w,r,&in) || !in.Confirm { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		receipt:=r.Header.Get("X-Deletion-Receipt")
		if len(receipt)!=43 { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		if existing:=s.deletionByReceipt[receipt]; existing!=nil { write(w,http.StatusAccepted,public(existing)); return }
		id:=s.id()
		v:=map[string]any{"deletion_id":id,"state":"provider_pending","requested_at":mockNow(),"local_cleanup_remaining":0,"provider_erasure_pending":1,"subject":subject}
		s.deletions[id]=v; s.deletionByReceipt[receipt]=v; s.revokedSubjects[subject]=true
		write(w,http.StatusAccepted,public(v))
	case r.URL.Path=="/v1/account/deletions/status" && r.Method==http.MethodGet:
		receipt:=r.Header.Get("X-Deletion-Receipt"); v:=s.deletionByReceipt[receipt]
		if receipt=="" || v==nil { writeError(w,http.StatusUnauthorized,"INVALID_RECEIPT"); return }
		write(w,http.StatusOK,public(v))
	default:
		writeError(w,http.StatusNotFound,"NOT_FOUND")
	}
}

func (s *Server) handleUpload(w http.ResponseWriter,r *http.Request,subject string) {
	path:=strings.TrimPrefix(r.URL.Path,"/v1/uploads/")
	parts:=strings.Split(path,"/")
	id:=parts[0]; v:=s.uploads[id]
	if v==nil || v["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
	if len(parts)==1 && r.Method==http.MethodGet { write(w,http.StatusOK,public(v)); return }
	if len(parts)==1 && r.Method==http.MethodDelete { v["state"]="cancelled"; write(w,http.StatusAccepted,map[string]any{"state":"cancelled"}); return }
	if len(parts)==3 && parts[1]=="parts" && r.Method==http.MethodPut {
		n,err:=strconv.Atoi(parts[2]); if err!=nil || n<1 { writeError(w,http.StatusBadRequest,"INVALID_PART"); return }
		data,readErr:=io.ReadAll(http.MaxBytesReader(w,r.Body,8<<20)); if readErr!=nil { writeError(w,http.StatusRequestEntityTooLarge,"PAYLOAD_TOO_LARGE"); return }
		v["received_parts"]=append(v["received_parts"].([]any),map[string]any{"part_number":n,"size_bytes":len(data),"sha256":digestHex(data)})
		write(w,http.StatusOK,map[string]any{"part_number":n,"durable":true}); return
	}
	if len(parts)==2 && parts[1]=="complete" && r.Method==http.MethodPost {
		if !validIdempotencyKey(r) { writeError(w,http.StatusBadRequest,"IDEMPOTENCY_KEY_REQUIRED"); return }
		v["state"]="completed"
		rec:=s.recordings[v["recording_id"].(string)]; rec["state"]="available"
		write(w,http.StatusOK,public(rec)); return
	}
	writeError(w,http.StatusNotFound,"NOT_FOUND")
}

func principal(r *http.Request) (string,bool) {
	token:=strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "))
	if !strings.HasPrefix(token,"mock:") || len(token)<=5 { return "",false }
	return strings.TrimPrefix(token,"mock:"),true
}
func validIdempotencyKey(r *http.Request) bool { key:=strings.TrimSpace(r.Header.Get("Idempotency-Key")); return len(key)>=16 && len(key)<=128 }
func decode(w http.ResponseWriter,r *http.Request,dst any) bool {
	r.Body=http.MaxBytesReader(w,r.Body,64<<10)
	dec:=json.NewDecoder(r.Body); dec.DisallowUnknownFields()
	if err:=dec.Decode(dst); err!=nil { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return false }
	var extra any
	if err:=dec.Decode(&extra); !errors.Is(err,io.EOF) { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return false }
	return true
}
func public(v map[string]any) map[string]any { out:=map[string]any{}; for k,x:=range v { if k!="subject" { out[k]=x } }; return out }
func write(w http.ResponseWriter,status int,v any) { w.Header().Set("Content-Type","application/json"); w.Header().Set("Cache-Control","no-store"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(v) }
func writeError(w http.ResponseWriter,status int,code string) { write(w,status,map[string]any{"error":map[string]string{"code":code,"message":code,"retryable":false}}) }
func (s *Server) id() string { s.next++; return fmt.Sprintf("mock-%08d",s.next) }
func digestHex(data []byte) string { sum:=sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func mockNow() time.Time { return time.Date(2026,1,1,0,0,0,0,time.UTC) }
