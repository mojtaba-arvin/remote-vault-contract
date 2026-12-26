import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

struct AdapterFailure: Error, CustomStringConvertible {
    let description: String
}

let base = ProcessInfo.processInfo.environment["REMOTE_VAULT_BASE_URL"] ?? "http://127.0.0.1:8090"
let isLoopback = ["127.0.0.1", "localhost", "::1"].contains(URL(string: base)?.host?.lowercased() ?? "")
let liveServer = ProcessInfo.processInfo.environment["REMOTE_VAULT_LIVE_SERVER"]?.lowercased() == "true"
let allowMutatingLive = ProcessInfo.processInfo.environment["REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE"]?.lowercased() == "true"
let disposableIdentities = ProcessInfo.processInfo.environment["REMOTE_VAULT_DISPOSABLE_IDENTITIES"]?.lowercased() == "true"

func configuredToken(_ name: String, _ fallback: String) -> String {
    let supplied = ProcessInfo.processInfo.environment[name].flatMap { $0.isEmpty ? nil : $0 }
    if liveServer && supplied == nil {
        fatalError(name + " is required for live Ghif conformance")
    }
    if let value = supplied {
        return value
    }
    let host = URL(string: base)?.host?.lowercased()
    guard ["127.0.0.1", "localhost", "::1"].contains(host ?? "") else {
        fatalError(name + " is required when REMOTE_VAULT_BASE_URL is not loopback")
    }
    return fallback
}

let sessionOnly = ProcessInfo.processInfo.environment["REMOTE_VAULT_SESSION_ONLY"]?.lowercased() == "true"
let tokenA = sessionOnly ? "" : configuredToken("REMOTE_VAULT_TOKEN_A", "mock:adapter-swift-a")
let tokenB = sessionOnly ? "" : configuredToken("REMOTE_VAULT_TOKEN_B", "mock:adapter-swift-b")
let sessionTokenA = sessionOnly ? configuredToken("REMOTE_VAULT_SESSION_TOKEN_A", "mock:session-swift-a") : ""
let sessionTokenB = sessionOnly ? configuredToken("REMOTE_VAULT_SESSION_TOKEN_B", "mock:session-swift-b") : ""
let mockControlToken = ProcessInfo.processInfo.environment["REMOTE_VAULT_MOCK_CONTROL_TOKEN"] ?? ""
final class RejectRedirects: NSObject, URLSessionTaskDelegate {
    func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
                    newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) {
        completionHandler(nil)
    }
}
let redirectDelegate = RejectRedirects()
let session = URLSession(configuration: .ephemeral, delegate: redirectDelegate, delegateQueue: nil)

func request(_ method: String, _ path: String, token: String? = nil, body: String? = nil,
             raw: Data? = nil, headers: [String: String] = [:], autoIdempotency: Bool = true) async throws -> (Int, Data) {
    guard let url = URL(string: base + path) else { throw AdapterFailure(description: "invalid URL") }
    var req = URLRequest(url: url)
    req.httpMethod = method
    req.timeoutInterval = 5
    req.setValue("application/json", forHTTPHeaderField: "Accept")
    if let token { req.setValue("Bearer " + token, forHTTPHeaderField: "Authorization") }
    if method == "POST" && autoIdempotency { req.setValue("adapter-swift-key-0001", forHTTPHeaderField: "Idempotency-Key") }
    for (key, value) in headers { req.setValue(value, forHTTPHeaderField: key) }
    if let raw {
        // Upload-part bytes use the contract's octet-stream media type.
        req.httpBody = raw
        req.setValue("application/octet-stream", forHTTPHeaderField: "Content-Type")
    }
    if let body {
        req.httpBody = Data(body.utf8)
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
    }
    let (data, response) = try await session.data(for: req)
    guard let http = response as? HTTPURLResponse else { throw AdapterFailure(description: "non-HTTP response") }
    return (http.statusCode, data)
}

func requestWithHeaders(_ method: String, _ path: String, token: String? = nil, body: String? = nil,
                          headers: [String: String] = [:], autoIdempotency: Bool = true) async throws -> (Int, Data, [String: String]) {
    guard let url = URL(string: base + path) else { throw AdapterFailure(description: "invalid URL") }
    var req = URLRequest(url: url)
    req.httpMethod = method
    req.timeoutInterval = 5
    req.setValue("application/json", forHTTPHeaderField: "Accept")
    if let token { req.setValue("Bearer " + token, forHTTPHeaderField: "Authorization") }
    if method == "POST" && autoIdempotency { req.setValue("adapter-swift-key-0001", forHTTPHeaderField: "Idempotency-Key") }
    for (key, value) in headers { req.setValue(value, forHTTPHeaderField: key) }
    if let body {
        req.httpBody = Data(body.utf8)
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
    }
    let (data, response) = try await session.data(for: req)
    guard let http = response as? HTTPURLResponse else { throw AdapterFailure(description: "non-HTTP response") }
    var responseHeaders: [String: String] = [:]
    for (key, value) in http.allHeaderFields {
        if let key = key as? String { responseHeaders[key.lowercased()] = String(describing: value) }
    }
    return (http.statusCode, data, responseHeaders)
}

func downloadRequest(_ path: String, token: String? = nil, headers: [String: String] = [:]) async throws -> (Int, Data, [String: String]) {
    guard let url = URL(string: base + path) else { throw AdapterFailure(description: "invalid URL") }
    var req = URLRequest(url: url)
    req.httpMethod = "GET"
    req.timeoutInterval = 5
    req.setValue("application/octet-stream", forHTTPHeaderField: "Accept")
    if let token { req.setValue("Bearer " + token, forHTTPHeaderField: "Authorization") }
    for (key, value) in headers { req.setValue(value, forHTTPHeaderField: key) }
    let (data, response) = try await session.data(for: req)
    guard let http = response as? HTTPURLResponse else { throw AdapterFailure(description: "non-HTTP response") }
    var responseHeaders: [String: String] = [:]
    for (key, value) in http.allHeaderFields {
        if let key = key as? String {
            responseHeaders[key.lowercased()] = String(describing: value)
        }
    }
    return (http.statusCode, data, responseHeaders)
}

func expect(_ condition: Bool, _ message: String) throws {
    if !condition { throw AdapterFailure(description: "CONFORMANCE FAILURE: " + message) }
}

func runSessionOnly() async throws {
    let (unauthStatus, _) = try await request("GET", "/v1/session")
    try expect(unauthStatus == 401, "AUTH-001 missing bearer must be rejected")

    let (firstStatus, firstData) = try await request("GET", "/v1/session", token: sessionTokenA)
    try expect(firstStatus == 200, "SESS-001 first authenticated session projection")
    let firstID = try field(firstData, "session_id")
    let firstExpiry = try field(firstData, "expires_at")
    let fractional = ISO8601DateFormatter()
    fractional.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
    let standard = ISO8601DateFormatter()
    try expect(fractional.date(from: firstExpiry) != nil || standard.date(from: firstExpiry) != nil,
               "first expires_at must be RFC3339 date-time")
    let firstObject = try JSONSerialization.jsonObject(with: firstData) as? [String: Any]
    try expect(firstObject?["active"] as? Bool == true, "first session must be active")

    let (secondStatus, secondData) = try await request("GET", "/v1/session", token: sessionTokenB)
    try expect(secondStatus == 200, "SESS-001 second authenticated session projection")
    let secondID = try field(secondData, "session_id")
    let secondExpiry = try field(secondData, "expires_at")
    try expect(fractional.date(from: secondExpiry) != nil || standard.date(from: secondExpiry) != nil,
               "second expires_at must be RFC3339 date-time")
    let secondObject = try JSONSerialization.jsonObject(with: secondData) as? [String: Any]
    try expect(firstID != secondID, "session IDs must be isolated between identities")
    try expect(secondObject?["active"] as? Bool == true, "second session must be active")

    let (deleteStatus, _) = try await request("DELETE", "/v1/session", token: sessionTokenA)
    try expect(deleteStatus == 204, "SESS-002 owner can revoke the current session")
    let (revokedStatus, _) = try await request("GET", "/v1/session", token: sessionTokenA)
    try expect(revokedStatus == 401, "revoked session must be rejected")
    let (otherStatus, _) = try await request("GET", "/v1/session", token: sessionTokenB)
    try expect(otherStatus == 200, "revoking one session must not revoke another identity")
    print("Swift session-only adapter: AUTH-001, SESS-001/002 passed")
}

func field(_ data: Data, _ name: String) throws -> String {
    let value = try JSONSerialization.jsonObject(with: data) as? [String: Any]
    guard let result = value?[name] as? String else { throw AdapterFailure(description: "missing " + name) }
    return result
}

func errorField(_ data: Data, _ name: String) throws -> String {
    let value = try JSONSerialization.jsonObject(with: data) as? [String: Any]
    let error = value?["error"] as? [String: Any]
    guard let result = error?[name] as? String else { throw AdapterFailure(description: "missing error." + name) }
    return result
}

func integerField(_ data: Data, _ name: String) throws -> Int {
    let value = try JSONSerialization.jsonObject(with: data) as? [String: Any]
    guard let result = value?[name] as? Int else { throw AdapterFailure(description: "missing " + name) }
    return result
}

func sha256Digest(_ data: Data) throws -> Data {
    let process = Process()
    process.executableURL = URL(fileURLWithPath: "/usr/bin/openssl")
    process.arguments = ["dgst", "-sha256", "-binary"]
    let input = Pipe()
    let output = Pipe()
    process.standardInput = input
    process.standardOutput = output
    try process.run()
    try input.fileHandleForWriting.write(contentsOf: data)
    try input.fileHandleForWriting.close()
    let digest = output.fileHandleForReading.readDataToEndOfFile()
    process.waitUntilExit()
    guard process.terminationStatus == 0 && digest.count == 32 else {
        throw AdapterFailure(description: "could not compute SHA-256")
    }
    return digest
}

func digestHeader(_ data: Data) throws -> String {
    "sha-256=:" + (try sha256Digest(data)).base64EncodedString() + ":"
}

func sha256Hex(_ data: Data) throws -> String {
    try sha256Digest(data).map { String(format: "%02x", $0) }.joined()
}

func appendUInt16LE(_ value: UInt16, to data: inout Data) {
    data.append(UInt8(value & 0xff))
    data.append(UInt8((value >> 8) & 0xff))
}

func appendUInt32LE(_ value: UInt32, to data: inout Data) {
    data.append(UInt8(value & 0xff))
    data.append(UInt8((value >> 8) & 0xff))
    data.append(UInt8((value >> 16) & 0xff))
    data.append(UInt8((value >> 24) & 0xff))
}

func syntheticWAVPayload(size: Int) -> Data {
    precondition(size >= 44)
    var payload = Data()
    payload.append(contentsOf: "RIFF".utf8)
    appendUInt32LE(UInt32(size - 8), to: &payload)
    payload.append(contentsOf: "WAVEfmt ".utf8)
    appendUInt32LE(16, to: &payload)
    appendUInt16LE(1, to: &payload)
    appendUInt16LE(1, to: &payload)
    appendUInt32LE(8000, to: &payload)
    appendUInt32LE(16000, to: &payload)
    appendUInt16LE(2, to: &payload)
    appendUInt16LE(16, to: &payload)
    payload.append(contentsOf: "data".utf8)
    appendUInt32LE(UInt32(size - 44), to: &payload)
    payload.append(Data(repeating: 0, count: size - 44))
    payload[payload.count - 2] = 1
    payload[payload.count - 1] = 0
    return payload
}

@main
struct SwiftConformance {
    static func main() async throws {
        guard liveServer ? (isLoopback && allowMutatingLive && disposableIdentities) : (isLoopback || (allowMutatingLive && disposableIdentities)) else {
            throw AdapterFailure(description: "non-loopback mutating conformance requires REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE=true and REMOTE_VAULT_DISPOSABLE_IDENTITIES=true")
        }
        if sessionOnly {
            try await runSessionOnly()
            return
        }
        let compatibilityFixture = try Data(contentsOf: URL(fileURLWithPath: "fixtures/compat-unknown-response-field.json"))
        let compatibilityObject = try JSONSerialization.jsonObject(with: compatibilityFixture) as? [String: Any]
        try expect(compatibilityObject?["session_id"] as? String == "fixture-session-001" &&
                   compatibilityObject?["active"] as? Bool == true,
                   "COMP-001 known response properties remain usable when unknown optional fields are present")
        let unsupportedVersion = try await request("GET", "/v2/session", token: tokenA)
        let unsupportedObject = try JSONSerialization.jsonObject(with: unsupportedVersion.1) as? [String: Any]
        let unsupportedError = unsupportedObject?["error"] as? [String: Any]
        try expect(unsupportedVersion.0 == 400 &&
                   unsupportedError?["code"] as? String == "UNSUPPORTED_API_VERSION" &&
                   unsupportedError?["retryable"] as? Bool == false,
                   "COMP-002 unsupported major fails closed; client does not retry or fall back")
        if !liveServer {
            let (healthStatus, healthData) = try await request("GET", "/healthz")
            let health = String(decoding: healthData, as: UTF8.self)
            try expect(healthStatus == 200 && health.contains("\"status\":\"ok\""), "mock health")
        }

        let (unauthStatus, _) = try await request("GET", "/v1/session")
        try expect(unauthStatus == 401, "AUTH-001 missing bearer must be rejected")

        let (sessionStatus, sessionData) = try await request("GET", "/v1/session", token: tokenA)
        let sessionBody = String(decoding: sessionData, as: UTF8.self)
        try expect(sessionStatus == 200 && sessionBody.contains("\"active\":true"), "SESS-001 authenticated session projection")

        let spoofed = try await request("POST", "/v1/devices", token: tokenA, body: #"{"client_device_id":"spoofed","platform":"ios","subject":"other-tenant"}"#,
            headers: ["Idempotency-Key": "adapter-swift-spoof-key-0001"])
        try expect(spoofed.0 == 400 && String(decoding: spoofed.1, as: UTF8.self).contains("INVALID_REQUEST"), "AUTH-002 unknown caller-supplied tenant field must be rejected")

        let payload = #"{"client_device_id":"swift-device-1","display_name":"Swift conformance","platform":"ios"}"#
        let (firstStatus, firstData) = try await request("POST", "/v1/devices", token: tokenA, body: payload)
        let (replayStatus, replayData) = try await request("POST", "/v1/devices", token: tokenA, body: payload)
        try expect(firstStatus == 201 && replayStatus == 200, "DEV-003/004 idempotent device registration")
        let deviceID = try field(firstData, "device_id")
        let replayDeviceID = try field(replayData, "device_id")
        try expect(deviceID == replayDeviceID, "device replay must return the same opaque ID")
        let (otherTenantStatus, otherTenantData) = try await request("GET", "/v1/devices", token: tokenB)
        try expect(otherTenantStatus == 200 && !String(decoding: otherTenantData, as: UTF8.self).contains(deviceID), "AUTH-002 registered device must not be visible to another tenant")
        let changedDevice = try await request("POST", "/v1/devices", token: tokenA,
            body: #"{"client_device_id":"different-device","display_name":"Swift conformance","platform":"ios"}"#)
        try expect(changedDevice.0 == 409, "DEV-005 same key with changed payload must conflict")
        let missingDeviceKey = try await request("POST", "/v1/devices", token: tokenA, body: payload, autoIdempotency: false)
        try expect(missingDeviceKey.0 == 400, "DEV-006 missing idempotency key must fail")
        let shortDeviceKey = try await request("POST", "/v1/devices", token: tokenA, body: payload,
            headers: ["Idempotency-Key": "short"], autoIdempotency: false)
        try expect(shortDeviceKey.0 == 400, "DEV-006 short idempotency key must fail")
        let longDeviceKey = try await request("POST", "/v1/devices", token: tokenA, body: payload,
            headers: ["Idempotency-Key": String(repeating: "x", count: 129)], autoIdempotency: false)
        try expect(longDeviceKey.0 == 400, "DEV-006 long idempotency key must fail")
        let paddedDeviceKey = try await request("POST", "/v1/devices", token: tokenA, body: payload,
            headers: ["Idempotency-Key": "adapter swift key 0001"], autoIdempotency: false)
        try expect(paddedDeviceKey.0 == 400, "DEV-006 whitespace-padded idempotency key must fail")
        let sameClientNewKey = try await request("POST", "/v1/devices", token: tokenA, body: payload,
            headers: ["Idempotency-Key": "adapter-swift-device-key-0002"])
        let sameClientDeviceID = try field(sameClientNewKey.1, "device_id")
        try expect(sameClientNewKey.0 == 200 && sameClientDeviceID == deviceID,
            "DEV-003 client_device_id is idempotent within subject")
        let otherSubject = try await request("POST", "/v1/devices", token: tokenB, body: payload,
            headers: ["Idempotency-Key": "adapter-swift-key-0001"])
        let otherSubjectDeviceID = try field(otherSubject.1, "device_id")
        try expect(otherSubject.0 == 201 && otherSubjectDeviceID != deviceID,
            "DEV-007 idempotency keys are subject-scoped")
        let (crossDeviceStatus, _) = try await request("DELETE", "/v1/devices/" + deviceID, token: tokenB)
        try expect(crossDeviceStatus == 404, "DEV-009 cross-subject device must be hidden")
        let (unknownDeviceStatus, _) = try await request("DELETE", "/v1/devices/not-a-device", token: tokenA)
        try expect(unknownDeviceStatus == 404, "DEV-009 unknown device must be hidden")
        if isLoopback && !liveServer {
            let boundToken = tokenA + ":" + deviceID
            let (beforeStatus, beforeData) = try await request("GET", "/v1/session", token: boundToken)
            let beforeObject = try JSONSerialization.jsonObject(with: beforeData) as? [String: Any]
            try expect(beforeStatus == 200 && beforeObject?["active"] as? Bool == true,
                "DEV-010 device-bound session starts active")
            try expect(beforeObject?["device_id"] as? String == deviceID,
                "DEV-010 session projection includes its device")
        }
        let (ownerRevokeStatus, _) = try await request("DELETE", "/v1/devices/" + deviceID, token: tokenA)
        try expect(ownerRevokeStatus == 204, "DEV-008 owner can revoke device")
        let (repeatRevokeStatus, _) = try await request("DELETE", "/v1/devices/" + deviceID, token: tokenA)
        try expect(repeatRevokeStatus == 204, "DEV-008 repeated device revocation is idempotent")
        if isLoopback && !liveServer {
            let boundToken = tokenA + ":" + deviceID
            let (afterStatus, afterData) = try await request("GET", "/v1/session", token: boundToken)
            let afterObject = try JSONSerialization.jsonObject(with: afterData) as? [String: Any]
            try expect(afterStatus == 200 && afterObject?["active"] as? Bool == false,
                "DEV-010 device revocation marks bound session inactive")
            let (rejectedStatus, _) = try await request("GET", "/v1/devices", token: boundToken)
            try expect(rejectedStatus == 401, "DEV-010 revoked device-bound session cannot authorize requests")
        }

        let (recordingStatus, recordingData) = try await request("POST", "/v1/recordings", token: tokenA, body: "{}")
        try expect(recordingStatus == 201, "recording metadata create")
        let metadataRecordingJSON = String(decoding: recordingData, as: UTF8.self)
        try expect(metadataRecordingJSON.contains("\"expected_size_bytes\":null"), "REC-001 metadata-only create must leave expected size unknown")
        let recordingID = try field(recordingData, "recording_id")
        let recordingReplay = try await request("POST", "/v1/recordings", token: tokenA, body: "{}")
        let replayedRecordingID = try field(recordingReplay.1, "recording_id")
        try expect(recordingReplay.0 == 200 && replayedRecordingID == recordingID,
                   "IDEM-001 identical create replay returns same resource")
        let changedReplay = try await requestWithHeaders("POST", "/v1/recordings", token: tokenA, body: #"{"duration_ms":2000}"#)
        try expect(changedReplay.0 == 409, "IDEM-002 changed payload with reused key must conflict")
        if liveServer {
            let errorBody = String(decoding: changedReplay.1, as: UTF8.self)
            let errorRequestID = try errorField(changedReplay.1, "request_id")
            let requestIDHeader = changedReplay.2["x-request-id"] ?? ""
            let retryableFalse = errorBody.range(of: #""retryable"\s*:\s*false"#, options: .regularExpression) != nil
            let safeErrorEnvelope = try errorField(changedReplay.1, "code") == "IDEMPOTENCY_CONFLICT" &&
                retryableFalse && !errorRequestID.isEmpty && errorRequestID.count <= 128 &&
                requestIDHeader == errorRequestID &&
                !errorBody.contains(tokenA) && !errorBody.contains(recordingID)
            try expect(safeErrorEnvelope, "ERR-001 error request ID matches X-Request-Id and exposes no credentials or other-user identifiers")
        }
        let secondRecording = try await request("POST", "/v1/recordings", token: tokenA, body: #"{"duration_ms":2000}"#,
            headers: ["Idempotency-Key": "adapter-swift-page-key-0002"])
        try expect(secondRecording.0 == 201, "second recording for pagination")
        let secondRecordingID = try field(secondRecording.1, "recording_id")
        let (pageStatus, pageData) = try await request("GET", "/v1/recordings?limit=1", token: tokenA)
        try expect(pageStatus == 200 && String(decoding: pageData, as: UTF8.self).contains(secondRecordingID), "PAGE-001 first page returns newest recording")
        let cursor = try field(pageData, "next_cursor")
        let (crossCursorStatus, _) = try await request("GET", "/v1/recordings?limit=1&cursor=" + cursor, token: tokenB)
        try expect(crossCursorStatus == 400, "PAGE-002/CRY-011 cursor must be subject-bound")
        let (pageTwoStatus, pageTwoData) = try await request("GET", "/v1/recordings?limit=1&cursor=" + cursor, token: tokenA)
        try expect(pageTwoStatus == 200 && !String(decoding: pageTwoData, as: UTF8.self).contains(secondRecordingID), "PAGE-001 pages must not repeat prior resources")
        if liveServer {
            let cursorParts = cursor.components(separatedBy: ".")
            try expect(cursorParts.count == 3, "CRY-014 cursor carries a version, key ID and ciphertext")
            let payload = cursorParts[2]
            let tamperedPayload = (payload.first == "A" ? "B" : "A") + String(payload.dropFirst())
            let tamperedCursor = cursorParts[0] + "." + cursorParts[1] + "." + tamperedPayload
            let (tamperedCursorStatus, _) = try await request("GET", "/v1/recordings?limit=1&cursor=" + tamperedCursor, token: tokenA)
            try expect(tamperedCursorStatus == 400, "CRY-009 tampered cursor ciphertext fails closed")
            let unknownKeyCursor = cursorParts[0] + ".unknown." + cursorParts[2]
            let (unknownKeyStatus, _) = try await request("GET", "/v1/recordings?limit=1&cursor=" + unknownKeyCursor, token: tokenA)
            try expect(unknownKeyStatus == 400, "CRY-014 unknown cursor key ID fails closed")
            let (changedLimitStatus, _) = try await request("GET", "/v1/recordings?limit=2&cursor=" + cursor, token: tokenA)
            try expect(changedLimitStatus == 400, "CRY-012 cursor is bound to the original page-size query")
            let (replayPageStatus, replayPageData) = try await request("GET", "/v1/recordings?limit=1&cursor=" + cursor, token: tokenA)
            try expect(replayPageStatus == 200 && replayPageData == pageTwoData,
                       "CRY-015 replaying the same cursor returns the same continuation page")
        }
        let (recordingDeleteStatus, recordingDeleteData) = try await request("DELETE", "/v1/recordings/" + secondRecordingID, token: tokenA)
        let recordingDeletionState = try field(recordingDeleteData, "state")
        try expect(recordingDeleteStatus == 202 && recordingDeletionState == "completed", "DEL-001 metadata-only deletion completes immediately; status=\(recordingDeleteStatus) state=\(recordingDeletionState)")
        let deletionID = try field(recordingDeleteData, "deletion_id")
        let (deletionRetryStatus, deletionRetryData) = try await request("DELETE", "/v1/recordings/" + secondRecordingID, token: tokenA)
        let retryDeletionID = try field(deletionRetryData, "deletion_id")
        try expect(deletionRetryStatus == 202 && retryDeletionID == deletionID, "DEL-002 deletion retry returns same operation")
        let (deletionStatusPoll, _) = try await request("GET", "/v1/recording-deletions/" + deletionID, token: tokenA)
        try expect(deletionStatusPoll == 200, "DEL-002 deletion status can be polled")
        let data = Data([
            0x52, 0x49, 0x46, 0x46, 0x26, 0x00, 0x00, 0x00, 0x57, 0x41, 0x56, 0x45,
            0x66, 0x6d, 0x74, 0x20, 0x10, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00,
            0x00, 0x20, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x02, 0x00, 0x10, 0x00,
            0x64, 0x61, 0x74, 0x61, 0x02, 0x00, 0x00, 0x00, 0x00, 0x00
        ])
        let expectedSHA = "6115a824ff3dae3e4e56deac3f4dcd71560c9ffb9d5ad6ecee4251f11a3a21e4"
        let uploadBody = "{\"expected_size_bytes\":46,\"expected_sha256\":\"" + expectedSHA + "\",\"content_type_hint\":\"audio/wav\"}"
        let (uploadStatus, uploadData) = try await request("POST", "/v1/recordings/" + recordingID + "/uploads",
                                                            token: tokenA, body: uploadBody)
        try expect(uploadStatus == 201, "upload session create")
        let uploadID = try field(uploadData, "upload_id")

        let (incompleteStatus, _) = try await request("POST", "/v1/uploads/" + uploadID + "/complete",
                                                       token: tokenA)
        try expect(incompleteStatus == 409, "UP-006 incomplete upload must not finalize")

        let abc = Data("abc".utf8)
        let digest = "sha-256=:YRWoJP89rj5OVt6sP03NcVYMn/udWtbs7kJR8Ro6IeQ=:"
        let (badRangeStatus, _) = try await request("PUT", "/v1/uploads/" + uploadID + "/parts/1", token: tokenA, raw: data,
            headers: ["Content-Range": "bytes 1-46/46", "Content-Digest": digest])
        try expect(badRangeStatus == 400, "UP-004 invalid content range must fail")
        let (missingDigestStatus, _) = try await request("PUT", "/v1/uploads/" + uploadID + "/parts/1", token: tokenA, raw: data,
            headers: ["Content-Range": "bytes 0-45/46"])
        try expect(missingDigestStatus == 400, "UP-010 missing Content-Digest must fail")
        let (malformedDigestStatus, _) = try await request("PUT", "/v1/uploads/" + uploadID + "/parts/1", token: tokenA, raw: data,
            headers: ["Content-Range": "bytes 0-45/46", "Content-Digest": "sha-256=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="])
        try expect(malformedDigestStatus == 400, "UP-011 malformed Content-Digest must fail")
        let (legacyDigestStatus, _) = try await request("PUT", "/v1/uploads/" + uploadID + "/parts/1", token: tokenA, raw: data,
            headers: ["Content-Range": "bytes 0-45/46", "Digest": digest])
        try expect(legacyDigestStatus == 400, "UP-011 legacy Digest header must fail")
        let (digestProbeRecordingStatus, digestProbeRecordingData) = try await request(
            "POST", "/v1/recordings", token: tokenA, body: "{}",
            headers: ["Idempotency-Key": "adapter-swift-key-0002"])
        try expect(digestProbeRecordingStatus == 201, "UP-005 digest probe metadata create")
        let digestProbeRecordingID = try field(digestProbeRecordingData, "recording_id")
        let digestProbeData = Data("RIFF0000WAVEdata".utf8)
        let digestProbeSHA = "615a9a6638c1fc1c5e81432c87c62f9bd01c2252ae1383ee98ebb066d165dc9c"
        let digestProbeBody = #"{ "expected_size_bytes": 16, "expected_sha256": "\#(digestProbeSHA)" }"#
        let (digestProbeStatus, digestProbeResponse) = try await request(
            "POST", "/v1/recordings/" + digestProbeRecordingID + "/uploads",
            token: tokenA, body: digestProbeBody,
            headers: ["Idempotency-Key": "adapter-swift-key-0003"])
        try expect(digestProbeStatus == 201, "UP-005 digest probe upload create")
        let digestProbeID = try field(digestProbeResponse, "upload_id")
        let (badDigestStatus, badDigestData) = try await request(
            "PUT", "/v1/uploads/" + digestProbeID + "/parts/1",
            token: tokenA, raw: digestProbeData,
            headers: ["Content-Range": "bytes 0-15/16",
                      "Content-Digest": "sha-256=:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=:"])
        try expect(badDigestStatus == 422,
                   "UP-005 invalid part digest must fail: " + String(badDigestStatus) + " " + String(decoding: badDigestData, as: UTF8.self))
        let (digestProbeCancelStatus, _) = try await request(
            "DELETE", "/v1/uploads/" + digestProbeID, token: tokenA)
        try expect(digestProbeCancelStatus == 202, "UP-005 digest probe upload is cancelled")
        let rangeHeaders = ["Content-Range": "bytes 0-45/46", "Content-Digest": digest]
        let (partStatus, _) = try await request("PUT", "/v1/uploads/" + uploadID + "/parts/1",
                                                token: tokenA, raw: data, headers: rangeHeaders)
        try expect(partStatus == 200, "UP-001 valid part receipt")
        // Deliberately ignore the PUT result as if the response were lost after the write.
        let (recoveredStatus, recoveredData) = try await request("GET", "/v1/uploads/" + uploadID, token: tokenA)
        try expect(recoveredStatus == 200 && String(decoding: recoveredData, as: UTF8.self).contains("\"part_number\":1"),
                   "UP-008 GET recovers a part after a lost PUT response")
        let (duplicateStatus, _) = try await request("PUT", "/v1/uploads/" + uploadID + "/parts/1",
                                                     token: tokenA, raw: data, headers: rangeHeaders)
        try expect(duplicateStatus == 200, "UP-002 identical part replay")
        let (conflictStatus, _) = try await request("PUT", "/v1/uploads/" + uploadID + "/parts/1",
                                                    token: tokenA, raw: Data([
                                                        0x52, 0x49, 0x46, 0x46, 0x26, 0x00, 0x00, 0x00, 0x57, 0x41, 0x56, 0x45,
                                                        0x66, 0x6d, 0x74, 0x20, 0x10, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00,
                                                        0x00, 0x20, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x02, 0x00, 0x10, 0x00,
                                                        0x64, 0x61, 0x74, 0x61, 0x02, 0x00, 0x00, 0x00, 0x00, 0x01
                                                    ]),
                                                    headers: ["Content-Range": "bytes 0-45/46",
                                                              "Content-Digest": "sha-256=:1XyHdHeGw40FlSxWJ4aWFkONN8xFMAfHvgUabb9M6cA=:"])
        try expect(conflictStatus == 409, "UP-003 conflicting bytes for a received part")
        let (completeStatus, completeData) = try await request("POST", "/v1/uploads/" + uploadID + "/complete",
                                                                token: tokenA)
        let completeBody = String(decoding: completeData, as: UTF8.self)
        try expect(completeStatus == 200 && completeBody.contains("\"state\":\"available\""),
                   "UP-007 independently verified full-object digest: " + String(completeStatus) + " " + completeBody)

        let fullDownload = try await downloadRequest("/v1/recordings/" + recordingID + "/content", token: tokenA)
        let fullETag = fullDownload.2["etag"] ?? ""
        try expect(fullDownload.0 == 200 && fullDownload.1 == data &&
                   (fullETag == "\"" + expectedSHA + "\"" || fullETag == "\"sha256-" + expectedSHA + "\"") &&
                   fullDownload.2["content-length"] == "46" &&
                   fullDownload.2["accept-ranges"] == "bytes" &&
                   fullDownload.2["content-digest"] == digest,
                   "DL-001 full download carries verified bytes, size, ETag and Content-Digest")
        let rangeDownload = try await downloadRequest("/v1/recordings/" + recordingID + "/content", token: tokenA,
            headers: ["Range": "bytes=1-45", "If-Range": fullETag])
        try expect(rangeDownload.0 == 206 && rangeDownload.1 == Data(data.dropFirst()) &&
                   rangeDownload.2["content-range"] == "bytes 1-45/46" &&
                   rangeDownload.2["etag"] == fullETag &&
                   rangeDownload.2["content-digest"] == "sha-256=:alDcMU0BiaNEqjY9uRbyrtPy6G2HJNyQ6+PTCu9zzos=:",
                   "DL-004 range download and resume validators")
        let staleRange = try await request("GET", "/v1/recordings/" + recordingID + "/content", token: tokenA,
            headers: ["Range": "bytes=1-2", "If-Range": "\"stale\""])
        try expect(staleRange.0 == 200 && staleRange.1 == data,
                   "DL-005 stale If-Range restarts from full representation")
        var assembled = Data([data[0]])
        assembled.append(rangeDownload.1)
        try expect(assembled == fullDownload.1 && assembled == data && assembled.count == 46 &&
                   expectedSHA == "6115a824ff3dae3e4e56deac3f4dcd71560c9ffb9d5ad6ecee4251f11a3a21e4",
                   "DL-007 resumed bytes match the known complete byte count and SHA-256 fixture")
        let crossDownload = try await request("GET", "/v1/recordings/" + recordingID + "/content", token: tokenB)
        try expect(crossDownload.0 == 404, "DL-003 cross-subject download is hidden")
        let unauthDownload = try await request("GET", "/v1/recordings/" + recordingID + "/content")
        try expect(unauthDownload.0 == 401, "DL-002 missing bearer is rejected")
        if !liveServer {
            let revokeDownloadToken = try await request("DELETE", "/v1/session", token: "mock:download-revoked")
            try expect(revokeDownloadToken.0 == 204, "DL-002 test identity is revoked")
            let revokedDownload = try await request("GET", "/v1/recordings/" + recordingID + "/content", token: "mock:download-revoked")
            try expect(revokedDownload.0 == 401, "DL-002 revoked bearer is rejected on range/download retry")
        }
        let invalidRange = try await request("GET", "/v1/recordings/" + recordingID + "/content", token: tokenA,
            headers: ["Range": "bytes=0-1,2-2"])
        try expect(invalidRange.0 == 416, "DL-006 multiple ranges are rejected: " + String(invalidRange.0) + " " + String(decoding: invalidRange.1, as: UTF8.self))
        let malformedRange = try await request("GET", "/v1/recordings/" + recordingID + "/content", token: tokenA,
            headers: ["Range": "bytes=bad"])
        try expect(malformedRange.0 == 416, "DL-006 malformed ranges are rejected")
        let unsatisfiableRange = try await request("GET", "/v1/recordings/" + recordingID + "/content", token: tokenA,
            headers: ["Range": "bytes=46-47"])
        try expect(unsatisfiableRange.0 == 416, "DL-006 unsatisfiable ranges are rejected")
        let unavailableRecording = try await request("POST", "/v1/recordings", token: tokenA, body: "{}",
            headers: ["Idempotency-Key": "adapter-swift-download-unavailable-0001"])
        let unavailableID = try field(unavailableRecording.1, "recording_id")
        let unavailableDownload = try await request("GET", "/v1/recordings/" + unavailableID + "/content", token: tokenA)
        try expect(unavailableDownload.0 == 409, "DL-008 unavailable recording cannot be downloaded")
        if isLoopback && !liveServer {
            let redirect = try await request("GET", "/__test/redirect", token: mockControlToken)
            try expect(redirect.0 == 302, "DL-009 authenticated client refuses cross-origin redirects")
        }
        let deleteForDownloadRetry = try await request("DELETE", "/v1/recordings/" + recordingID, token: tokenA)
        try expect(deleteForDownloadRetry.0 == 202, "DL-008 deletion request is accepted before media restore retry")
        let deletedDownload = try await request("GET", "/v1/recordings/" + recordingID + "/content", token: tokenA)
        try expect(deletedDownload.0 == 409, "DL-008 deletion-pending recording cannot be downloaded")

        let oversizedRangeSize = 8 * 1024 * 1024 + 1
        let oversizedRangeRecordingSize = oversizedRangeSize + 1
        let oversizedRangePayload = syntheticWAVPayload(size: oversizedRangeRecordingSize)
        let oversizedRangeRecording = try await request("POST", "/v1/recordings", token: tokenA, body: "{}",
            headers: ["Idempotency-Key": "adapter-swift-dl010-recording-0001"])
        try expect(oversizedRangeRecording.0 == 201, "DL-010 oversized-range recording create")
        let oversizedRangeRecordingID = try field(oversizedRangeRecording.1, "recording_id")
        let oversizedRangeUploadBody = "{\"expected_size_bytes\":\(oversizedRangeRecordingSize),\"expected_sha256\":\"\(try sha256Hex(oversizedRangePayload))\",\"content_type_hint\":\"audio/wav\"}"
        let oversizedRangeUpload = try await request("POST", "/v1/recordings/" + oversizedRangeRecordingID + "/uploads",
            token: tokenA, body: oversizedRangeUploadBody,
            headers: ["Idempotency-Key": "adapter-swift-dl010-upload-0001"])
        try expect(oversizedRangeUpload.0 == 201, "DL-010 oversized-range upload create")
        let oversizedRangeUploadID = try field(oversizedRangeUpload.1, "upload_id")
        let uploadPartSize = try integerField(oversizedRangeUpload.1, "part_size_bytes")
        try expect(uploadPartSize > 0, "DL-010 server advertises a positive part size")
        var offset = 0
        var partNumber = 1
        while offset < oversizedRangeRecordingSize {
            let partLength = min(uploadPartSize, oversizedRangeRecordingSize - offset)
            let part = oversizedRangePayload.subdata(in: offset..<(offset + partLength))
            let end = offset + partLength - 1
            let partResult = try await request("PUT", "/v1/uploads/" + oversizedRangeUploadID + "/parts/" + String(partNumber),
                token: tokenA, raw: part,
                headers: ["Content-Range": "bytes " + String(offset) + "-" + String(end) + "/" + String(oversizedRangeRecordingSize),
                          "Content-Digest": try digestHeader(part)])
            try expect(partResult.0 == 200, "DL-010 advertised-size fixture part " + String(partNumber) + " accepted")
            offset += partLength
            partNumber += 1
        }
        let oversizedRangeComplete = try await request("POST", "/v1/uploads/" + oversizedRangeUploadID + "/complete",
            token: tokenA, headers: ["Idempotency-Key": "adapter-swift-dl010-complete-0001"])
        let oversizedRangeCompleteBody = String(decoding: oversizedRangeComplete.1, as: UTF8.self)
        let completionValidationDiagnostics: String
        if liveServer && (oversizedRangeComplete.0 != 200 || !oversizedRangeCompleteBody.contains("\"state\":\"available\"")) {
            let validation = try await request("GET", "/v1/recording-validations/" + oversizedRangeRecordingID, token: tokenA)
            completionValidationDiagnostics = String(decoding: validation.1, as: UTF8.self)
        } else {
            completionValidationDiagnostics = ""
        }
        try expect(oversizedRangeComplete.0 == 200 &&
                   oversizedRangeCompleteBody.contains("\"state\":\"available\""),
                   "DL-010 fixture must be available before range request: \(oversizedRangeComplete.0) \(oversizedRangeCompleteBody) validation=\(completionValidationDiagnostics)")
        let oversizedRangeResponse = try await downloadRequest("/v1/recordings/" + oversizedRangeRecordingID + "/content",
            token: tokenA, headers: ["Range": "bytes=0-8388608"])
        let oversizedRangeBody = String(decoding: oversizedRangeResponse.1, as: UTF8.self)
        try expect(oversizedRangeResponse.0 == 413 && oversizedRangeBody.contains("SIZE_LIMIT") &&
                   oversizedRangeResponse.2["content-range"] == nil &&
                   (oversizedRangeResponse.2["content-type"] ?? "").contains("application/json") &&
                   oversizedRangeResponse.1.count < oversizedRangeSize,
                   "DL-010 range larger than 8 MiB returns 413 SIZE_LIMIT without partial media bytes")

        let (mismatchRecordingStatus, mismatchRecordingData) = try await request("POST", "/v1/recordings", token: tokenA, body: "{}",
            headers: ["Idempotency-Key": "adapter-swift-mismatch-recording-0001"])
        try expect(mismatchRecordingStatus == 201, "mismatch recording create")
        let mismatchRecordingID = try field(mismatchRecordingData, "recording_id")
        let mismatchUploadBody = #"{ "expected_size_bytes": 16, "expected_sha256": "3608bca1e44ea6c4d268eb6db02260269892c0b42b86bbf1e77a6fa16c3c9282", "content_type_hint": "audio/wav" }"#
        let (mismatchUploadStatus, mismatchUploadData) = try await request("POST", "/v1/recordings/" + mismatchRecordingID + "/uploads",
            token: tokenA, body: mismatchUploadBody,
            headers: ["Idempotency-Key": "adapter-swift-mismatch-upload-0001"])
        try expect(mismatchUploadStatus == 201, "mismatch upload create")
        let mismatchUploadID = try field(mismatchUploadData, "upload_id")
        let (mismatchPartStatus, _) = try await request("PUT", "/v1/uploads/" + mismatchUploadID + "/parts/1",
            token: tokenA, raw: digestProbeData,
            headers: ["Content-Range": "bytes 0-15/16",
                      "Content-Digest": "sha-256=:YVqaZjjB/BxegUMsh8Yvm9AcIlKuE4PumOuwZtFl3Jw=:"])
        try expect(mismatchPartStatus == 200, "valid part with mismatched whole-object declaration")
        let (mismatchCompleteStatus, mismatchCompleteData) = try await request("POST", "/v1/uploads/" + mismatchUploadID + "/complete",
            token: tokenA, headers: ["Idempotency-Key": "adapter-swift-mismatch-complete-0001"])
        try expect(mismatchCompleteStatus == 422, "UP-007 mismatched full-object digest must fail: " + String(decoding: mismatchCompleteData, as: UTF8.self))
        let (mismatchGetStatus, mismatchGetData) = try await request("GET", "/v1/recordings/" + mismatchRecordingID, token: tokenA)
        let mismatchState = String(decoding: mismatchGetData, as: UTF8.self)
        try expect(mismatchGetStatus == 200 && mismatchState.contains("\"state\":\"failed\""),
                   "failed integrity check remains unpublished and terminal")

        let (crossRecordingStatus, _) = try await request("GET", "/v1/recordings/" + recordingID, token: tokenB)
        try expect(crossRecordingStatus == 404, "recording ownership isolation")

        let receipt = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
        let (deletionStatus, deletionData) = try await request("POST", "/v1/account/deletions", token: tokenB,
            body: #"{"confirm":true}"#,
            headers: ["Idempotency-Key": "adapter-swift-account-delete-0001", "X-Deletion-Receipt": receipt])
        let deletionBody = String(decoding: deletionData, as: UTF8.self)
        let deletionState = try? field(deletionData, "state")
        let validLiveDeletionState = ["provider_pending", "backup_retention_pending", "retention_exception"].contains(deletionState ?? "")
        try expect(deletionStatus == 202 &&
                   (liveServer ? validLiveDeletionState : deletionBody.contains("\"provider_pending\"")),
                   "ACCDEL-001 deletion remains pending until provider/backup evidence is verified")
        let accountDeletionID = try field(deletionData, "deletion_id")
        let (accountReplayStatus, accountReplayData) = try await request("POST", "/v1/account/deletions", token: tokenB,
            body: #"{"confirm":true}"#,
            headers: ["Idempotency-Key": "adapter-swift-account-delete-0001", "X-Deletion-Receipt": receipt])
        let replayedAccountDeletionID = try field(accountReplayData, "deletion_id")
        try expect(accountReplayStatus == 202 && replayedAccountDeletionID == accountDeletionID,
                   "ACCDEL-004 same receipt and key replay after revocation")
        let (accountConflictReceiptStatus, _) = try await request("POST", "/v1/account/deletions", token: tokenB,
            body: #"{"confirm":true}"#,
            headers: ["Idempotency-Key": "adapter-swift-account-delete-0002",
                      "X-Deletion-Receipt": "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE"])
        try expect(accountConflictReceiptStatus == 409, "ACCDEL-005 different receipt cannot create a second deletion")
        let (statusCode, _) = try await request("GET", "/v1/account/deletions/status", headers: ["X-Deletion-Receipt": receipt])
        try expect(statusCode == 200, "ACCDEL-002 receipt polling after session revocation")
        let (invalidReceiptStatus, invalidReceiptData) = try await request("GET", "/v1/account/deletions/status", headers: ["X-Deletion-Receipt": "invalid"])
        try expect(invalidReceiptStatus == 401, "ACCDEL-003 invalid receipt must be rejected")
        if liveServer {
            let unknownReceipt = String(repeating: "B", count: 43)
            let (unknownReceiptStatus, unknownReceiptData) = try await request("GET", "/v1/account/deletions/status", headers: ["X-Deletion-Receipt": unknownReceipt])
            try expect(invalidReceiptStatus == 401 && unknownReceiptStatus == 401 &&
                       (try? field(invalidReceiptData, "code")) == (try? field(unknownReceiptData, "code")),
                       "CRY-002/003/004 malformed and unknown canonical receipts have uniform rejection")
            let (crossSubjectReceiptStatus, _) = try await request("POST", "/v1/account/deletions", token: tokenA,
                body: #"{"confirm":true}"#,
                headers: ["Idempotency-Key": "adapter-swift-account-delete-cross-subject-0001", "X-Deletion-Receipt": receipt])
            try expect(crossSubjectReceiptStatus == 401, "CRY-005 a receipt cannot be rebound to a different subject")
        }

        if isLoopback && !liveServer {
            func projectDeletionState(provider: Int, backup: Int?, exceptions: Int, absenceVerified: Bool, local: Int = 0) async throws -> String {
                let backupJSON = backup.map { String($0) } ?? "null"
                let controlBody = "{\"deletion_id\":\""+accountDeletionID+"\",\"local_cleanup_remaining\":\(local),\"provider_erasure_pending\":\(provider),\"backup_retention_pending\":\(backupJSON),\"retention_exception_count\":\(exceptions),\"absence_verified\":\(absenceVerified)}"
                let (controlStatus, controlData) = try await request("POST", "/__test/deletion-state", token: mockControlToken, body: controlBody, autoIdempotency: false)
                try expect(controlStatus == 200, "deletion-state fixture control: " + String(decoding: controlData, as: UTF8.self))
                let (statusCode, statusData) = try await request("GET", "/v1/account/deletions/status", headers: ["X-Deletion-Receipt": receipt])
                try expect(statusCode == 200, "deletion status remains pollable after account revocation")
                return String(decoding: statusData, as: UTF8.self)
            }
            let providerPending = try await projectDeletionState(provider: 1, backup: 0, exceptions: 0, absenceVerified: false)
            try expect(providerPending.contains("\"state\":\"provider_pending\"") && providerPending.contains("\"provider_erasure_pending\":1"), "DEL-004 provider copy prevents completion")
            let backupPending = try await projectDeletionState(provider: 0, backup: 2, exceptions: 0, absenceVerified: false)
            try expect(backupPending.contains("\"state\":\"backup_retention_pending\"") && backupPending.contains("\"backup_retention_pending\":2"), "DEL-005 retained backup prevents completion")
            let legalHold = try await projectDeletionState(provider: 0, backup: 0, exceptions: 1, absenceVerified: false)
            try expect(legalHold.contains("\"state\":\"retention_exception\"") && legalHold.contains("\"retention_exception_count\":1"), "DEL-006 legal hold is explicit and non-complete")
            let releasedHold = try await projectDeletionState(provider: 0, backup: 0, exceptions: 0, absenceVerified: false)
            try expect(releasedHold.contains("\"state\":\"local_cleanup_pending\""), "DEL-007 release/expiry does not claim completion before absence verification")
            let verified = try await projectDeletionState(provider: 0, backup: 0, exceptions: 0, absenceVerified: true)
            try expect(verified.contains("\"state\":\"completed\"") && verified.contains("\"completed_at\""), "DEL-007 completion requires verified absence")
            let combined = try await projectDeletionState(provider: 2, backup: 3, exceptions: 0, absenceVerified: false)
            try expect(combined.contains("\"state\":\"provider_pending\"") && combined.contains("\"provider_erasure_pending\":2") && combined.contains("\"backup_retention_pending\":3"), "DEL-008 precedence preserves both aggregate counts")
            let restored = try await projectDeletionState(provider: 0, backup: 1, exceptions: 0, absenceVerified: false)
            try expect(restored.contains("\"state\":\"backup_retention_pending\""), "DEL-009 restored backup remains outstanding pending tombstone reapplication and erasure")

            let unknownBackup = try await projectDeletionState(provider: 0, backup: nil, exceptions: 0, absenceVerified: true)
            try expect(unknownBackup.contains("\"backup_retention_pending\":null") &&
                       unknownBackup.contains("\"state\":\"backup_retention_pending\"") &&
                       unknownBackup.contains("\"completed_at\":null"),
                       "DEL-010 unknown backup inventory remains pending and never becomes zero")
            let knownZeroBackup = try await projectDeletionState(provider: 0, backup: 0, exceptions: 0, absenceVerified: true)
            try expect(knownZeroBackup.contains("\"backup_retention_pending\":0") &&
                       knownZeroBackup.contains("\"state\":\"completed\"") &&
                       !knownZeroBackup.contains("\"completed_at\":null"),
                       "DEL-011 known zero plus verified absence permits completion")
            let positiveBackup = try await projectDeletionState(provider: 0, backup: 2, exceptions: 0, absenceVerified: false)
            try expect(positiveBackup.contains("\"backup_retention_pending\":2") &&
                       positiveBackup.contains("\"state\":\"backup_retention_pending\""),
                       "DEL-012 positive backup inventory remains pending")
            let localPrecedence = try await projectDeletionState(provider: 2, backup: 3, exceptions: 4, absenceVerified: false, local: 1)
            try expect(localPrecedence.contains("\"state\":\"local_cleanup_pending\"") && localPrecedence.contains("\"provider_erasure_pending\":2") && localPrecedence.contains("\"backup_retention_pending\":3") && localPrecedence.contains("\"retention_exception_count\":4"), "local cleanup has highest precedence without hiding external counters")
            let invalidControl = try await request("POST", "/__test/deletion-state", token: mockControlToken,
                body: "{\"deletion_id\":\""+accountDeletionID+"\",\"provider_erasure_pending\":-1}", autoIdempotency: false)
            try expect(invalidControl.0 == 400, "negative synthetic retention counters fail closed")
    
    
        }

        let oversizedBody = #"{"client_reference":""# + String(repeating: "x", count: 70_000) + #""}"#
        let (oversizedStatus, oversizedData) = try await request("POST", "/v1/recordings", token: tokenA,
            body: oversizedBody, headers: ["Idempotency-Key": "adapter-swift-size-limit-0001"])
        try expect(oversizedStatus == 413 && String(decoding: oversizedData, as: UTF8.self).contains("SIZE_LIMIT"),
                   "SIZE-001 oversized JSON is rejected before buffering")

        if !liveServer {
        let expiryData = abc
        let expirySHA = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
        let expiryRangeHeaders = ["Content-Range": "bytes 0-2/3", "Content-Digest": "sha-256=:ungWv48Bz+pBQUDeXa4iI7ADYaOWF3qctBD/YfIAFa0=:"]
        let (expiryRecordingStatus, expiryRecordingData) = try await request("POST", "/v1/recordings", token: tokenA,
            body: "{}", headers: ["Idempotency-Key": "adapter-swift-expiry-recording-0001"])
        try expect(expiryRecordingStatus == 201, "UP-009 expiry recording create")
        let expiryRecordingID = try field(expiryRecordingData, "recording_id")
        let expiryUploadBody = "{\"expected_size_bytes\":3,\"expected_sha256\":\"" + expirySHA + "\"}"
        let (expiryUploadStatus, expiryUploadData) = try await request("POST", "/v1/recordings/" + expiryRecordingID + "/uploads",
            token: tokenA, body: expiryUploadBody, headers: ["Idempotency-Key": "adapter-swift-expiry-upload-0001"])
        try expect(expiryUploadStatus == 201, "UP-009 expiry upload create")
        let expiryUploadID = try field(expiryUploadData, "upload_id")
        let (expiryPartStatus, _) = try await request("PUT", "/v1/uploads/" + expiryUploadID + "/parts/1",
            token: tokenA, raw: expiryData, headers: expiryRangeHeaders)
        try expect(expiryPartStatus == 200, "UP-009 part staged before expiry")
        try expect(!mockControlToken.isEmpty, "UP-009 mock clock control token must be configured")
        let (clockStatus, clockData) = try await request("POST", "/__test/clock", token: mockControlToken,
            body: "{\"now\":\"2026-01-01T01:00:00Z\"}", autoIdempotency: false)
        try expect(clockStatus == 200, "UP-009 advance mock clock to expires_at: " + String(decoding: clockData, as: UTF8.self))
        let (expiredStatus, expiredData) = try await request("GET", "/v1/uploads/" + expiryUploadID, token: tokenA)
        let expiredBody = String(decoding: expiredData, as: UTF8.self)
        try expect(expiredStatus == 200 && expiredBody.contains("\"state\":\"expired\"") &&
                   expiredBody.contains("\"part_number\":1"), "UP-009 GET exposes expired state and staged receipt")
        let (expiredPartStatus, expiredPartData) = try await request("PUT", "/v1/uploads/" + expiryUploadID + "/parts/1",
            token: tokenA, raw: expiryData, headers: expiryRangeHeaders)
        try expect(expiredPartStatus == 409 && String(decoding: expiredPartData, as: UTF8.self).contains("STATE_CONFLICT"),
                   "UP-009 expired upload rejects part writes")
        let (expiredCompleteStatus, expiredCompleteData) = try await request("POST", "/v1/uploads/" + expiryUploadID + "/complete",
            token: tokenA, headers: ["Idempotency-Key": "adapter-swift-expiry-complete-0001"])
        try expect(expiredCompleteStatus == 409 && String(decoding: expiredCompleteData, as: UTF8.self).contains("STATE_CONFLICT"),
                   "UP-009 expired upload rejects finalization")
        }

        let (sessionDeleteStatus, _) = try await request("DELETE", "/v1/session", token: tokenA)
        let (revokedSessionStatus, _) = try await request("GET", "/v1/session", token: tokenA)
        try expect(sessionDeleteStatus == 204 && revokedSessionStatus == 401, "SESS-002 revoked session must be rejected")

        if liveServer {
            var invalidReceiptRateLimited = false
            for _ in 0..<15 {
                let (rateStatus, _) = try await request("GET", "/v1/account/deletions/status", headers: ["X-Deletion-Receipt": "invalid"])
                if rateStatus == 429 { invalidReceiptRateLimited = true; break }
            }
            try expect(invalidReceiptRateLimited, "CRY-006 invalid receipt polling is rate limited")
            if let canaryPath = ProcessInfo.processInfo.environment["GHIF_CONFORMANCE_LOG_CANARY_PATH"] {
                try Data([receipt, cursor].joined(separator: "\n").utf8)
                    .write(to: URL(fileURLWithPath: canaryPath), options: .atomic)
            }
        }

        let crySummary = liveServer ? "ERR-001 and CRY-002/003/004/005/006/009/011/012/014/015 passed; CRY-016 canary emitted" : "live-only CRY vectors deferred to disposable Ghif mode"
        print("Swift adapter: AUTH-001/002/003, SESS-001/002, DEV-001/002/003/004/005/006/007/008/009/010, IDEM-001/002, PAGE-001/002, " + crySummary + ", DEL-001/002, UP-001/002/003/004/005/006/007/008/009/010/011, COMP-001/002, DL-001..010, SIZE-001, ACCDEL-001/002/003/004/005 passed")
    }
}
