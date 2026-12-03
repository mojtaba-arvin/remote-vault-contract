import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

struct AdapterFailure: Error, CustomStringConvertible {
    let description: String
}

let base = ProcessInfo.processInfo.environment["REMOTE_VAULT_BASE_URL"] ?? "http://127.0.0.1:8090"
let session = URLSession(configuration: .ephemeral)

func request(_ method: String, _ path: String, token: String? = nil, body: String? = nil) async throws -> (Int, Data) {
    guard let url = URL(string: base + path) else { throw AdapterFailure(description: "invalid URL") }
    var req = URLRequest(url: url)
    req.httpMethod = method
    req.timeoutInterval = 5
    req.setValue("application/json", forHTTPHeaderField: "Accept")
    if let token { req.setValue("Bearer " + token, forHTTPHeaderField: "Authorization") }
    if method == "POST" {
        req.setValue("adapter-swift-key-0001", forHTTPHeaderField: "Idempotency-Key")
    }
    if let body {
        req.httpBody = Data(body.utf8)
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
    }
    let (data, response) = try await session.data(for: req)
    guard let http = response as? HTTPURLResponse else { throw AdapterFailure(description: "non-HTTP response") }
    return (http.statusCode, data)
}

func expect(_ condition: Bool, _ message: String) throws {
    if !condition { throw AdapterFailure(description: "CONFORMANCE FAILURE: " + message) }
}

@main
struct SwiftConformance {
    static func main() async throws {
        let (healthStatus, healthData) = try await request("GET", "/healthz")
        let health = String(decoding: healthData, as: UTF8.self)
        try expect(healthStatus == 200 && health.contains("\"status\":\"ok\""), "mock health")

        let (unauthStatus, _) = try await request("GET", "/v1/session")
        try expect(unauthStatus == 401, "missing bearer must be rejected")

        let (sessionStatus, sessionData) = try await request("GET", "/v1/session", token: "mock:adapter-swift-a")
        let sessionBody = String(decoding: sessionData, as: UTF8.self)
        try expect(sessionStatus == 200 && sessionBody.contains("\"active\":true"), "authenticated session projection")

        let payload = #"{"client_device_id":"swift-device-1","display_name":"Swift conformance","platform":"ios"}"#
        let (firstStatus, firstData) = try await request("POST", "/v1/devices", token: "mock:adapter-swift-a", body: payload)
        let (replayStatus, replayData) = try await request("POST", "/v1/devices", token: "mock:adapter-swift-a", body: payload)
        try expect(firstStatus == 201 && replayStatus == 200, "device registration replay")
        let first = try JSONSerialization.jsonObject(with: firstData) as? [String: Any]
        let replay = try JSONSerialization.jsonObject(with: replayData) as? [String: Any]
        guard let deviceID = first?["id"] as? String else { throw AdapterFailure(description: "missing device ID") }
        try expect(deviceID == (replay?["id"] as? String), "device replay must return the same opaque ID")

        let (crossStatus, _) = try await request("DELETE", "/v1/devices/" + deviceID, token: "mock:adapter-swift-b")
        try expect(crossStatus == 404, "cross-subject resources must be hidden as not found")

        print("Swift adapter: AUTH-001, SESS-001, DEV-001, AUTH-003 passed")
    }
}
