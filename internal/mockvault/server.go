package mockvault

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxJSONBytes = 64 << 10
	maxPartBytes = 8 << 20
	maxObjectBytes = 100 << 20
	partSizeBytes = 512 << 10
)

type idempotencyEntry struct { fingerprint string; status int; body map[string]any }
type upload struct {
	value map[string]any
	subject string
	recordingID string
	expectedSize int64
	expectedSHA string
	parts map[int][]byte
	receipts map[int]map[string]any
	cleanupScheduled bool
}
type Server struct {
	mu sync.Mutex
	next uint64
	now func() time.Time
	testControlToken string
	devices map[string]map[string]any
	recordings map[string]map[string]any
	recordingBytes map[string][]byte
	uploads map[string]*upload
	deletions map[string]map[string]any
	deletionByReceipt map[string]map[string]any
	accountDeletionReceiptBySubject map[string]string
	receiptHashes map[string]string
	revokedSubjects map[string]bool
	revokedDevices map[string]bool
	idempotency map[string]idempotencyEntry
}

func New() *Server {
	return NewWithTestControlToken("")
}

// NewWithTestControlToken enables the loopback mock's test-only clock control when token is non-empty.
func NewWithTestControlToken(token string) *Server {
	return &Server{
		now: mockNow,
		testControlToken: strings.TrimSpace(token),
		devices: map[string]map[string]any{}, recordings: map[string]map[string]any{}, recordingBytes: map[string][]byte{},
		uploads: map[string]*upload{}, deletions: map[string]map[string]any{},
		deletionByReceipt: map[string]map[string]any{}, accountDeletionReceiptBySubject: map[string]string{},
		receiptHashes: map[string]string{}, revokedSubjects: map[string]bool{}, revokedDevices: map[string]bool{}, idempotency: map[string]idempotencyEntry{},
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { write(w, http.StatusOK, map[string]any{"status":"ok"}) })
	mux.HandleFunc("/", s.route)
	return mux
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/__test/deletion-state" {
		s.testDeletionState(w, r)
		return
	}
	if r.URL.Path == "/__test/redirect" {
		if s.testControlToken == "" || r.Header.Get("Authorization") != "Bearer "+s.testControlToken {
			writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED")
			return
		}
		w.Header().Set("Location", "https://redirect.invalid/capture")
		w.WriteHeader(http.StatusFound)
		return
	}
	if r.URL.Path == "/__test/clock" {
		s.testClock(w, r)
		return
	}
	if unsupportedMajorPath(r.URL.Path) {
		writeError(w, http.StatusBadRequest, "UNSUPPORTED_API_VERSION")
		return
	}
	subject := ""
	deviceID := ""
	if r.URL.Path != "/v1/account/deletions/status" {
		var ok bool
		subject, deviceID, ok = principal(r)
		if !ok { writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED"); return }
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expireDueUploads()
	if deviceID != "" {
		boundDevice := s.devices[deviceID]
		if boundDevice == nil || boundDevice["subject"] != subject {
			writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED")
			return
		}
	}
	if deviceID != "" && s.revokedDevices[deviceID] && !(r.URL.Path == "/v1/session" && r.Method == http.MethodGet) {
		writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED")
		return
	}
	if subject != "" && s.revokedSubjects[subject] {
		// A deletion receipt permits only an exact retry of the already accepted
		// account-deletion request. It cannot authorize a second deletion request.
		if r.URL.Path == "/v1/account/deletions" && r.Method == http.MethodPost {
			hash, valid := receiptHash(r.Header.Get("X-Deletion-Receipt"))
			if !valid {
				writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED")
				return
			}
			priorHash := s.accountDeletionReceiptBySubject[subject]
			if priorHash == hash && priorHash != "" {
				// Continue to the idempotency ledger below.
			} else if priorHash != "" {
				writeError(w, http.StatusConflict, "IDEMPOTENCY_CONFLICT")
				return
			} else {
				writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED")
				return
			}
		} else {
			writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED")
			return
		}
	}

	switch {
	case r.URL.Path == "/v1/session" && r.Method == http.MethodGet:
		var sessionDevice any
		active := true
		if deviceID != "" {
			sessionDevice = deviceID
			active = !s.revokedDevices[deviceID]
		}
		write(w, http.StatusOK, map[string]any{"session_id":"mock-session-"+subject,"device_id":sessionDevice,"expires_at":s.nowTime().Add(time.Hour),"active":active})
	case r.URL.Path == "/v1/session" && r.Method == http.MethodDelete:
		s.revokedSubjects[subject] = true
		w.WriteHeader(http.StatusNoContent)
	case r.URL.Path == "/v1/devices" && r.Method == http.MethodGet:
		items := make([]map[string]any,0)
		for _,v := range s.devices { if v["subject"]==subject && v["revoked"] != true { items=append(items,public(v)) } }
		write(w,http.StatusOK,map[string]any{"items":items})
	case r.URL.Path == "/v1/devices" && r.Method == http.MethodPost:
		var in map[string]any
		if !decode(w,r,&in) { return }
		if !onlyKeys(in,"client_device_id","display_name","platform") { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		clientID,_:=in["client_device_id"].(string)
		platform,_:=in["platform"].(string)
		if (platform!="" && platform!="android" && platform!="ios" && platform!="web" && platform!="desktop" && platform!="other") || strings.TrimSpace(clientID)=="" || len(clientID)>128 { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		if s.replay(w,subject,"device.create",r.Header.Get("Idempotency-Key"),in) { return }
		for _,v:=range s.devices {
			if v["subject"]==subject && v["client_device_id"]==clientID && v["revoked"] != true {
				body:=public(v); s.remember(subject,"device.create",r.Header.Get("Idempotency-Key"),in,http.StatusOK,body)
				write(w,http.StatusOK,body); return
			}
		}
		id:=s.id()
		v:=map[string]any{"device_id":id,"subject":subject,"client_device_id":clientID,"display_name":in["display_name"],"platform":in["platform"],"created_at":s.nowTime(),"revoked":false}
		s.devices[id]=v
		body:=public(v); s.remember(subject,"device.create",r.Header.Get("Idempotency-Key"),in,http.StatusCreated,body)
		write(w,http.StatusCreated,body)
	case strings.HasPrefix(r.URL.Path,"/v1/devices/") && r.Method==http.MethodDelete:
		id:=strings.TrimPrefix(r.URL.Path,"/v1/devices/")
		v:=s.devices[id]
		if v==nil || v["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		v["revoked"] = true
		s.revokedDevices[id] = true
		w.WriteHeader(http.StatusNoContent)
	case r.URL.Path=="/v1/recordings" && r.Method==http.MethodPost:
		var in map[string]any
		if !decode(w,r,&in) { return }
		if !onlyKeys(in,"recorded_at","duration_ms","content_type_hint","client_reference") { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		if s.replay(w,subject,"recording.create",r.Header.Get("Idempotency-Key"),in) { return }
		id:=s.id()
		v:=map[string]any{"recording_id":id,"subject":subject,"state":"created","recorded_at":in["recorded_at"],"duration_ms":in["duration_ms"],"content_type_hint":in["content_type_hint"],"created_at":s.nowTime(),"expected_size_bytes":nil,"size_bytes":nil,"sha256":nil,"content_type":nil}
		s.recordings[id]=v
		body:=public(v); s.remember(subject,"recording.create",r.Header.Get("Idempotency-Key"),in,http.StatusCreated,body)
		write(w,http.StatusCreated,body)
	case r.URL.Path=="/v1/recordings" && r.Method==http.MethodGet:
		s.listRecordings(w,r,subject)
	case strings.HasPrefix(r.URL.Path,"/v1/recordings/"):
		s.recordingRoute(w,r,subject)
	case strings.HasPrefix(r.URL.Path,"/v1/uploads/"):
		s.uploadRoute(w,r,subject)
	case strings.HasPrefix(r.URL.Path,"/v1/recording-deletions/") && r.Method==http.MethodGet:
		id:=strings.TrimPrefix(r.URL.Path,"/v1/recording-deletions/")
		v:=s.deletions[id]
		if v==nil || v["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		write(w,http.StatusOK,public(v))
	case r.URL.Path=="/v1/account/deletions" && r.Method==http.MethodPost:
		s.accountDelete(w,r,subject)
	case r.URL.Path=="/v1/account/deletions/status" && r.Method==http.MethodGet:
		receipt:=r.Header.Get("X-Deletion-Receipt")
		hash,ok:=receiptHash(receipt)
		if !ok { writeError(w,http.StatusUnauthorized,"INVALID_RECEIPT"); return }
		v:=s.deletionByReceipt[hash]
		if v==nil { writeError(w,http.StatusUnauthorized,"INVALID_RECEIPT"); return }
		write(w,http.StatusOK,public(v))
	default:
		writeError(w,http.StatusNotFound,"NOT_FOUND")
	}
}


// testDeletionState exposes deterministic deletion projections only to the loopback mock test controller.
func (s *Server) testDeletionState(w http.ResponseWriter, r *http.Request) {
	if s.testControlToken == "" || r.Method != http.MethodPost { writeError(w, http.StatusNotFound, "NOT_FOUND"); return }
	if r.Header.Get("Authorization") != "Bearer "+s.testControlToken { writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED"); return }
	var input struct {
		DeletionID string `json:"deletion_id"`
		LocalCleanupRemaining int64 `json:"local_cleanup_remaining"`
		ProviderErasurePending int64 `json:"provider_erasure_pending"`
		BackupRetentionPending json.RawMessage `json:"backup_retention_pending"`
		RetentionExceptionCount int64 `json:"retention_exception_count"`
		AbsenceVerified bool `json:"absence_verified"`
	}
	if !decode(w, r, &input) || strings.TrimSpace(input.DeletionID) == "" || input.LocalCleanupRemaining < 0 ||
		input.ProviderErasurePending < 0 || input.RetentionExceptionCount < 0 || len(input.BackupRetentionPending) == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST"); return
	}
	var backup *int64
	if string(input.BackupRetentionPending) != "null" {
		var count int64
		if json.Unmarshal(input.BackupRetentionPending, &count) != nil || count < 0 {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST"); return
		}
		backup = &count
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	deletion := s.deletions[input.DeletionID]
	if deletion == nil || deletion["provider_erasure_pending"] == nil { writeError(w, http.StatusNotFound, "NOT_FOUND"); return }
	deletion["local_cleanup_remaining"] = input.LocalCleanupRemaining
	deletion["provider_erasure_pending"] = input.ProviderErasurePending
	deletion["backup_retention_pending"] = nil
	if backup != nil { deletion["backup_retention_pending"] = *backup }
	deletion["retention_exception_count"] = input.RetentionExceptionCount
	deletion["state"] = deletionProjectionState(input.LocalCleanupRemaining, input.ProviderErasurePending,
		backup, input.RetentionExceptionCount, input.AbsenceVerified)
	if deletion["state"] == "completed" { deletion["completed_at"] = s.nowTime() } else { deletion["completed_at"] = nil }
	write(w, http.StatusOK, public(deletion))
}

// Local cleanup takes precedence over provider work, backup retention and
// approved exceptions. Zero counters alone never prove completion:
// all-copy absence must also be verified.
func deletionProjectionState(local, provider int64, backup *int64, exceptions int64, absenceVerified bool) string {
	switch {
	case local > 0: return "local_cleanup_pending"
	case provider > 0: return "provider_pending"
	case backup == nil || *backup > 0: return "backup_retention_pending"
	case exceptions > 0: return "retention_exception"
	case !absenceVerified: return "local_cleanup_pending"
	default: return "completed"
	}
}

func (s *Server) testClock(w http.ResponseWriter, r *http.Request) {
	if s.testControlToken == "" {
		writeError(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusNotFound, "NOT_FOUND")
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+s.testControlToken {
		writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED")
		return
	}
	var input struct {
		Now string `json:"now"`
	}
	if !decode(w, r, &input) {
		return
	}
	next, err := time.Parse(time.RFC3339Nano, input.Now)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if next.Before(s.nowTime()) {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST")
		return
	}
	s.now = func() time.Time { return next.UTC() }
	write(w, http.StatusOK, map[string]any{"now": s.nowTime()})
}

func (s *Server) recordingRoute(w http.ResponseWriter,r *http.Request,subject string) {
	parts:=strings.Split(strings.Trim(r.URL.Path,"/"),"/")
	if len(parts)==4 && parts[1]=="recordings" && parts[3]=="uploads" && r.Method==http.MethodPost {
		recordingID:=parts[2]; rec:=s.recordings[recordingID]
		if rec==nil || rec["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		var in map[string]any
		if !decode(w,r,&in) { return }
		if !onlyKeys(in,"expected_size_bytes","expected_sha256","content_type_hint","recorded_at","duration_ms") { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		expectedSize, sizeOK := numberInt64(in["expected_size_bytes"]); expectedSHA, _ := in["expected_sha256"].(string)
		if !sizeOK || expectedSize<1 || expectedSize>maxObjectBytes || !validSHA(expectedSHA) { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		fingerprint:=map[string]any{"recording_id":recordingID,"expected_size_bytes":expectedSize,"expected_sha256":strings.ToLower(expectedSHA)}
		if s.replay(w,subject,"upload.create",r.Header.Get("Idempotency-Key"),fingerprint) { return }
		id:=s.id(); count:=int((expectedSize+partSizeBytes-1)/partSizeBytes)
		v:=map[string]any{"upload_id":id,"recording_id":recordingID,"state":"open","part_size_bytes":partSizeBytes,"part_count":count,"expires_at":s.nowTime().Add(time.Hour),"received_parts":[]any{}}
		s.uploads[id]=&upload{value:v,subject:subject,recordingID:recordingID,expectedSize:expectedSize,expectedSHA:strings.ToLower(expectedSHA),parts:map[int][]byte{},receipts:map[int]map[string]any{}}
		rec["expected_size_bytes"]=expectedSize; rec["state"]="uploading"
		body:=public(v); s.remember(subject,"upload.create",r.Header.Get("Idempotency-Key"),fingerprint,http.StatusCreated,body)
		write(w,http.StatusCreated,body); return
	}
	if len(parts)==3 && parts[1]=="recordings" && r.Method==http.MethodGet {
		id:=parts[2]; v:=s.recordings[id]
		if v==nil || v["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		write(w,http.StatusOK,public(v)); return
	}
	if len(parts)==4 && parts[1]=="recordings" && parts[3]=="content" && r.Method==http.MethodGet {
		id:=parts[2]
		rec:=s.recordings[id]
		if rec==nil || rec["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		if rec["state"]!="available" {
			writeError(w,http.StatusConflict,"STATE_CONFLICT")
			return
		}
		data,ok:=s.recordingBytes[id]
		if !ok || int64(len(data))!=int64(rec["size_bytes"].(int)) {
			writeError(w,http.StatusServiceUnavailable,"SERVICE_UNAVAILABLE")
			return
		}
		fullDigest:=sha256.Sum256(data)
		etag := "\"sha256-" + hex.EncodeToString(fullDigest[:]) + "\""
		start,end:=int64(0),int64(len(data))-1
		status:=http.StatusOK
		if rawRange:=r.Header.Get("Range"); rawRange!="" {
			if ifRange:=r.Header.Get("If-Range"); ifRange!="" && ifRange!=etag {
				// A stale validator must never combine bytes from different versions.
			} else {
				var valid bool
				start,end,valid=parseSingleByteRange(rawRange,int64(len(data)))
				if !valid {
					w.Header().Set("Content-Range",fmt.Sprintf("bytes */%d",len(data)))
					writeError(w,http.StatusRequestedRangeNotSatisfiable,"RANGE_NOT_SATISFIABLE")
					return
				}
				if end-start+1>maxPartBytes {
					writeError(w,http.StatusRequestEntityTooLarge,"SIZE_LIMIT")
					return
				}
				status=http.StatusPartialContent
			}
		}
		payload:=data[start:end+1]
		bodyDigest:=sha256.Sum256(payload)
		w.Header().Set("Content-Type","application/octet-stream")
		w.Header().Set("Content-Length",strconv.Itoa(len(payload)))
		w.Header().Set("Accept-Ranges","bytes")
		w.Header().Set("ETag",etag)
		w.Header().Set("Content-Digest","sha-256=:"+base64.StdEncoding.EncodeToString(bodyDigest[:])+":")
		w.Header().Set("Cache-Control","private, no-store")
		if status==http.StatusPartialContent { w.Header().Set("Content-Range",fmt.Sprintf("bytes %d-%d/%d",start,end,len(data))) }
		w.WriteHeader(status)
		_,_=w.Write(payload)
		return
	}
	if len(parts)==3 && parts[1]=="recordings" && r.Method==http.MethodDelete {
		id:=parts[2]; v:=s.recordings[id]
		if v==nil || v["subject"]!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
		deletionID:="mock-delete-"+id
		if existing:=s.deletions[deletionID]; existing!=nil { write(w,http.StatusAccepted,public(existing)); return }
		if v["state"]=="created" {
			v["state"]="deleted"
			now:=s.nowTime()
			d:=map[string]any{"deletion_id":deletionID,"state":"completed","local_cleanup_remaining":0,"provider_erasure_pending":0,"requested_at":now,"completed_at":now,"subject":subject}
			s.deletions[deletionID]=d; write(w,http.StatusAccepted,public(d)); return
		}
		v["state"]="deletion_pending"
		d:=map[string]any{"deletion_id":deletionID,"state":"pending","local_cleanup_remaining":1,"provider_erasure_pending":0,"requested_at":s.nowTime(),"subject":subject}
		s.deletions[deletionID]=d; write(w,http.StatusAccepted,public(d)); return
	}
	writeError(w,http.StatusNotFound,"NOT_FOUND")
}

func (s *Server) uploadRoute(w http.ResponseWriter,r *http.Request,subject string) {
	parts:=strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path,"/v1/uploads/"),"/"),"/")
	id:=parts[0]; up:=s.uploads[id]
	if up==nil || up.subject!=subject { writeError(w,http.StatusNotFound,"NOT_FOUND"); return }
	if len(parts)==1 && r.Method==http.MethodGet { write(w,http.StatusOK,public(up.value)); return }
	if len(parts)==1 && r.Method==http.MethodDelete {
		if up.value["state"]=="expired" { w.WriteHeader(http.StatusAccepted); return }
		if up.value["state"]=="completed" { writeError(w,http.StatusConflict,"STATE_CONFLICT"); return }
		up.value["state"]="cancelled"; w.WriteHeader(http.StatusAccepted); return
	}
	if len(parts)==3 && parts[1]=="parts" && r.Method==http.MethodPut {
		if up.value["state"]=="expired" { writeError(w,http.StatusConflict,"STATE_CONFLICT"); return }
		n,err:=strconv.Atoi(parts[2]); if err!=nil || n<1 || n>int(up.value["part_count"].(int)) { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		data,readErr:=io.ReadAll(http.MaxBytesReader(w,r.Body,maxPartBytes))
		if readErr!=nil { writeError(w,http.StatusRequestEntityTooLarge,"SIZE_LIMIT"); return }
		start:=(int64(n)-1)*partSizeBytes; end:=start+int64(len(data))-1
		expectedEnd:=start+partSizeBytes-1; if expectedEnd>=up.expectedSize { expectedEnd=up.expectedSize-1 }
		rangeValue:=fmt.Sprintf("bytes %d-%d/%d",start,end,up.expectedSize)
		if len(data)==0 || int64(len(data))>partSizeBytes || (r.ContentLength>=0 && r.ContentLength!=int64(len(data))) || end!=expectedEnd || r.Header.Get("Content-Range")!=rangeValue {
			writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return
		}
		digest:=sha256.Sum256(data)
		providedDigest, validDigest := parseContentDigest(r.Header.Get("Content-Digest"))
		if !validDigest { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		if !bytes.Equal(providedDigest,digest[:]) { writeError(w,http.StatusUnprocessableEntity,"INTEGRITY_MISMATCH"); return }
		if prior,ok:=up.parts[n]; ok {
			if !bytes.Equal(prior,data) { writeError(w,http.StatusConflict,"PART_CONFLICT"); return }
			write(w,http.StatusOK,up.receipts[n]); return
		}
		up.parts[n]=append([]byte(nil),data...)
		receipt:=map[string]any{"part_number":n,"size_bytes":len(data),"sha256":hex.EncodeToString(digest[:]),"received_at":s.nowTime()}
		up.receipts[n]=receipt
		received:=make([]any,0,len(up.receipts)); for i:=1;i<=len(up.receipts);i++ { if item:=up.receipts[i]; item!=nil { received=append(received,item) } }
		up.value["received_parts"]=received
		write(w,http.StatusOK,receipt); return
	}
	if len(parts)==2 && parts[1]=="complete" && r.Method==http.MethodPost {
		if up.value["state"]=="expired" { writeError(w,http.StatusConflict,"STATE_CONFLICT"); return }
		if s.replay(w,subject,"upload.complete",r.Header.Get("Idempotency-Key"),map[string]any{"upload_id":id}) { return }
		if up.value["state"]=="completed" { rec:=public(s.recordings[up.recordingID]); s.remember(subject,"upload.complete",r.Header.Get("Idempotency-Key"),map[string]any{"upload_id":id},http.StatusOK,rec); write(w,http.StatusOK,rec); return }
		if len(up.parts)!=int(up.value["part_count"].(int)) { writeError(w,http.StatusConflict,"STATE_CONFLICT"); return }
		var combined bytes.Buffer
		for i:=1;i<=int(up.value["part_count"].(int));i++ { part,ok:=up.parts[i]; if !ok { writeError(w,http.StatusConflict,"STATE_CONFLICT"); return }; combined.Write(part) }
		sum:=sha256.Sum256(combined.Bytes())
		if int64(combined.Len())!=up.expectedSize || hex.EncodeToString(sum[:])!=up.expectedSHA {
			up.value["state"]="failed"
			s.recordings[up.recordingID]["state"]="failed"
			writeError(w,http.StatusUnprocessableEntity,"INTEGRITY_MISMATCH")
			return
		}
		up.value["state"]="completed"
		rec:=s.recordings[up.recordingID]; rec["state"]="available"; rec["size_bytes"]=combined.Len(); rec["sha256"]=hex.EncodeToString(sum[:]); rec["content_type"]="application/octet-stream"; s.recordingBytes[up.recordingID]=append([]byte(nil),combined.Bytes()...)
		body:=public(rec); s.remember(subject,"upload.complete",r.Header.Get("Idempotency-Key"),map[string]any{"upload_id":id},http.StatusOK,body); write(w,http.StatusOK,body); return
	}
	writeError(w,http.StatusNotFound,"NOT_FOUND")
}

func (s *Server) listRecordings(w http.ResponseWriter,r *http.Request,subject string) {
	limit:=20
	if raw:=r.URL.Query().Get("limit"); raw!="" { n,err:=strconv.Atoi(raw); if err!=nil || n<1 || n>100 { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }; limit=n }
	offset:=0
	if cursor:=r.URL.Query().Get("cursor"); cursor!="" {
		data,err:=base64.RawURLEncoding.DecodeString(cursor); if err!=nil { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		var decoded struct { Subject string `json:"subject"`; Offset int `json:"offset"` }
		if json.Unmarshal(data,&decoded)!=nil || decoded.Subject!=subject || decoded.Offset<0 { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
		offset=decoded.Offset
	}
	items:=make([]map[string]any,0)
	for _,v:=range s.recordings { if v["subject"]==subject { items=append(items,public(v)) } }
	sort.Slice(items, func(i, j int) bool {
		createdI := mockRecordingCreatedAt(items[i]["created_at"])
		createdJ := mockRecordingCreatedAt(items[j]["created_at"])
		if !createdI.Equal(createdJ) {
			return createdI.After(createdJ)
		}
		return items[i]["recording_id"].(string) > items[j]["recording_id"].(string)
	})
	if offset>len(items) { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
	end:=offset+limit; if end>len(items) { end=len(items) }
	next:=any(nil); if end<len(items) { b,_:=json.Marshal(map[string]any{"subject":subject,"offset":end}); next=base64.RawURLEncoding.EncodeToString(b) }
	write(w,http.StatusOK,map[string]any{"items":items[offset:end],"next_cursor":next,"limit":limit})
}

func mockRecordingCreatedAt(value any) time.Time {
	switch createdAt := value.(type) {
	case time.Time:
		return createdAt
	case string:
		parsed, _ := time.Parse(time.RFC3339Nano, createdAt)
		return parsed
	default:
		return time.Time{}
	}
}

func (s *Server) accountDelete(w http.ResponseWriter,r *http.Request,subject string) {
	var in struct { Confirm bool `json:"confirm"` }
	if !decode(w,r,&in) || !in.Confirm { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
	receipt:=r.Header.Get("X-Deletion-Receipt"); hash,ok:=receiptHash(receipt)
	if !ok { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return }
	fingerprint:=map[string]any{"confirm":true,"receipt_hash":hash}
	if s.replay(w,subject,"account.delete",r.Header.Get("Idempotency-Key"),fingerprint) { return }
	if priorHash:=s.accountDeletionReceiptBySubject[subject]; priorHash!="" && priorHash!=hash {
		writeError(w,http.StatusConflict,"IDEMPOTENCY_CONFLICT"); return
	}
	if prior:=s.deletionByReceipt[hash]; prior!=nil {
		if prior["subject"]!=subject { writeError(w,http.StatusConflict,"IDEMPOTENCY_CONFLICT"); return }
		body:=public(prior); s.remember(subject,"account.delete",r.Header.Get("Idempotency-Key"),fingerprint,http.StatusAccepted,body); write(w,http.StatusAccepted,body); return
	}
	id:=s.id(); v:=map[string]any{"deletion_id":id,"state":"provider_pending","requested_at":s.nowTime(),"local_cleanup_remaining":0,"provider_erasure_pending":1,"backup_retention_pending":0,"retention_exception_count":0,"completed_at":nil,"subject":subject}
	s.deletions[id]=v; s.deletionByReceipt[hash]=v; s.accountDeletionReceiptBySubject[subject]=hash
	s.receiptHashes[hash]=id; s.revokedSubjects[subject]=true
	body:=public(v); s.remember(subject,"account.delete",r.Header.Get("Idempotency-Key"),fingerprint,http.StatusAccepted,body); write(w,http.StatusAccepted,body)
}

func (s *Server) replay(w http.ResponseWriter,subject,operation,key string,payload any) bool {
	if !validIdempotencyKey(key) { writeError(w,http.StatusBadRequest,"INVALID_REQUEST"); return true }
	fingerprint,_:=json.Marshal(payload); entry,ok:=s.idempotency[subject+"\x00"+operation+"\x00"+key]
	if !ok { return false }
	if entry.fingerprint!=string(fingerprint) { writeError(w,http.StatusConflict,"IDEMPOTENCY_CONFLICT"); return true }
	status:=entry.status; if status==http.StatusCreated { status=http.StatusOK }; write(w,status,entry.body); return true
}
func (s *Server) remember(subject,operation,key string,payload any,status int,body map[string]any) {
	fingerprint,_:=json.Marshal(payload)
	s.idempotency[subject+"\x00"+operation+"\x00"+key]=idempotencyEntry{fingerprint:string(fingerprint),status:status,body:body}
}
func principal(r *http.Request) (string,string,bool) {
	header:=r.Header.Get("Authorization")
	if !strings.HasPrefix(header,"Bearer mock:") { return "","",false }
	raw:=strings.TrimSpace(strings.TrimPrefix(header,"Bearer mock:"))
	parts:=strings.SplitN(raw,":",2)
	subject:=strings.TrimSpace(parts[0])
	deviceID:=""
	if len(parts)==2 { deviceID=strings.TrimSpace(parts[1]) }
	return subject,deviceID,subject!="" && len(subject)<=128 && len(deviceID)<=128
}
func parseSingleByteRange(value string, size int64) (int64, int64, bool) {
	if size <= 0 || !strings.HasPrefix(value, "bytes=") || strings.Contains(value, ",") {
		return 0, 0, false
	}
	parts := strings.Split(strings.TrimPrefix(value, "bytes="), "-")
	if len(parts) != 2 {
		return 0, 0, false
	}
	if parts[0] == "" {
		suffix, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || suffix <= 0 { return 0, 0, false }
		if suffix > size { suffix = size }
		return size - suffix, size - 1, true
	}
	start, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || start < 0 || start >= size { return 0, 0, false }
	end := size - 1
	if parts[1] != "" {
		end, err = strconv.ParseInt(parts[1], 10, 64)
		if err != nil || end < start { return 0, 0, false }
		if end >= size { end = size - 1 }
	}
	return start, end, true
}

func parseContentDigest(value string) ([]byte, bool) {
	const prefix = "sha-256=:"
	if !strings.HasPrefix(value, prefix) || !strings.HasSuffix(value, ":") {
		return nil, false
	}
	encoded := strings.TrimSuffix(strings.TrimPrefix(value, prefix), ":")
	if encoded == "" {
		return nil, false
	}
	digest, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(digest) != sha256.Size || base64.StdEncoding.EncodeToString(digest) != encoded {
		return nil, false
	}
	return digest, true
}

func validIdempotencyKey(key string) bool {
	if len(key) < 16 || len(key) > 128 {
		return false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7e {
			return false
		}
	}
	return true
}
func receiptHash(receipt string) (string,bool) {
	if len(receipt)!=43 { return "",false }
	decoded,err:=base64.RawURLEncoding.DecodeString(receipt)
	if err!=nil || len(decoded)!=32 || base64.RawURLEncoding.EncodeToString(decoded)!=receipt { return "",false }
	sum:=sha256.Sum256(decoded); return hex.EncodeToString(sum[:]),true
}
func onlyKeys(value map[string]any, allowed ...string) bool { set:=make(map[string]bool,len(allowed)); for _,key:=range allowed { set[key]=true }; for key:=range value { if !set[key] { return false } }; return true }
func numberInt64(value any) (int64,bool) { switch v:=value.(type) { case float64: if v<0 || v!=float64(int64(v)) { return 0,false }; return int64(v),true; case int: return int64(v),true; case int64: return v,true }; return 0,false }
func validSHA(value string) bool { if len(value)!=64 { return false }; _,err:=hex.DecodeString(value); return err==nil }
func decode(w http.ResponseWriter,r *http.Request,dst any) bool {
	r.Body=http.MaxBytesReader(w,r.Body,maxJSONBytes)
	dec:=json.NewDecoder(r.Body); dec.DisallowUnknownFields()
	if err:=dec.Decode(dst); err!=nil {
		var maxErr *http.MaxBytesError
		if errors.As(err,&maxErr) { writeError(w,http.StatusRequestEntityTooLarge,"SIZE_LIMIT") } else { writeError(w,http.StatusBadRequest,"INVALID_REQUEST") }
		return false
	}
	var extra any
	if err:=dec.Decode(&extra); !errors.Is(err,io.EOF) {
		var maxErr *http.MaxBytesError
		if errors.As(err,&maxErr) { writeError(w,http.StatusRequestEntityTooLarge,"SIZE_LIMIT") } else { writeError(w,http.StatusBadRequest,"INVALID_REQUEST") }
		return false
	}
	return true
}
func public(v map[string]any) map[string]any { out:=map[string]any{}; for k,x:=range v { if k!="subject" { out[k]=x } }; return out }
func write(w http.ResponseWriter,status int,v any) { w.Header().Set("Content-Type","application/json"); w.Header().Set("Cache-Control","no-store"); w.WriteHeader(status); _=json.NewEncoder(w).Encode(v) }
func writeError(w http.ResponseWriter,status int,code string) { write(w,status,map[string]any{"error":map[string]any{"code":code,"message":code,"retryable":false,"request_id":"mock-request"}}) }
func (s *Server) id() string { s.next++; return fmt.Sprintf("mock-%08d",s.next) }
func mockNow() time.Time { return time.Date(2026,1,1,0,0,0,0,time.UTC) }

func (s *Server) nowTime() time.Time {
	if s.now == nil {
		return mockNow()
	}
	return s.now().UTC()
}

func (s *Server) expireDueUploads() {
	for _, up := range s.uploads {
		if up == nil || up.value["state"] != "open" {
			continue
		}
		expiresAt, ok := up.value["expires_at"].(time.Time)
		if ok && !s.nowTime().Before(expiresAt) {
			up.value["state"] = "expired"
			up.cleanupScheduled = true
		}
	}
}

 
// unsupportedMajorPath recognizes a syntactically valid versioned API path
// whose major version is not implemented by this draft server.
func unsupportedMajorPath(path string) bool {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || len(parts[0]) < 2 || parts[0][0] != 'v' {
		return false
	}
	major, err := strconv.Atoi(parts[0][1:])
	return err == nil && major > 0 && major != 1
}
