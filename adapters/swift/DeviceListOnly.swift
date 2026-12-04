import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

struct DeviceListFailure: Error, CustomStringConvertible {
    let description: String
}

let base = ProcessInfo.processInfo.environment["REMOTE_VAULT_BASE_URL"] ?? "http://127.0.0.1:8090"
let host = URL(string: base)?.host?.lowercased() ?? ""
let loopback = ["127.0.0.1", "localhost", "::1"].contains(host)
let session = URLSession(configuration: .ephemeral)

func required(_ name: String, _ fallback: String) throws -> String {
    if let value = ProcessInfo.processInfo.environment[name], !value.isEmpty {
        return value
    }
    guard loopback else {
        throw DeviceListFailure(description: name + " is required for a non-loopback device-list check")
    }
    return fallback
}

func get(_ path: String, token: String? = nil) async throws -> (Int, Data) {
    guard let url = URL(string: base + path) else {
        throw DeviceListFailure(description: "invalid URL")
    }
    var request = URLRequest(url: url)
    request.httpMethod = "GET"
    request.timeoutInterval = 5
    request.setValue("application/json", forHTTPHeaderField: "Accept")
    if let token {
        request.setValue("Bearer " + token, forHTTPHeaderField: "Authorization")
    }
    let (data, response) = try await session.data(for: request)
    guard let http = response as? HTTPURLResponse else {
        throw DeviceListFailure(description: "non-HTTP response")
    }
    return (http.statusCode, data)
}

func expect(_ condition: Bool, _ message: String) throws {
    if !condition {
        throw DeviceListFailure(description: "CONFORMANCE FAILURE: " + message)
    }
}

func parseItems(_ data: Data) throws -> [[String: Any]] {
    guard let object = try JSONSerialization.jsonObject(with: data) as? [String: Any],
          let items = object["items"] as? [[String: Any]] else {
        throw DeviceListFailure(description: "device response must contain an items array")
    }
    return items
}

func validate(_ items: [[String: Any]]) throws {
    let formatter = ISO8601DateFormatter()
    formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
    let standard = ISO8601DateFormatter()
    for item in items {
        try expect(item["device_id"] as? String != nil, "device_id must be a string")
        try expect(item["client_device_id"] as? String != nil, "client_device_id must be a string")
        try expect(item["platform"] as? String != nil, "platform must be a string")
        try expect(item["revoked"] as? Bool == false, "active device list must expose only revoked:false devices")
        guard let createdAt = item["created_at"] as? String else {
            throw DeviceListFailure(description: "created_at must be a string")
        }
        try expect(formatter.date(from: createdAt) != nil || standard.date(from: createdAt) != nil,
                   "created_at must be RFC3339 date-time")
        try expect(item["subject"] == nil, "device projection must not expose subject")
    }
}

@main
struct SwiftDeviceListOnly {
    static func main() async throws {
        let tokenA = try required("REMOTE_VAULT_SESSION_TOKEN_A", "mock:device-list-a")
        let tokenB = try required("REMOTE_VAULT_SESSION_TOKEN_B", "mock:device-list-b")
        let expectedA = try required("REMOTE_VAULT_DEVICE_LIST_CLIENT_DEVICE_ID_A", "device-list-a-active")
        let expectedB = try required("REMOTE_VAULT_DEVICE_LIST_CLIENT_DEVICE_ID_B", "device-list-b-active")
        let expectedRevokedA = try required("REMOTE_VAULT_DEVICE_LIST_REVOKED_CLIENT_DEVICE_ID_A", "device-list-a-revoked")

        let (unauthenticatedStatus, _) = try await get("/v1/devices")
        try expect(unauthenticatedStatus == 401, "AUTH-001 unauthenticated device list must be rejected")

        let (statusA, dataA) = try await get("/v1/devices", token: tokenA)
        let (statusB, dataB) = try await get("/v1/devices", token: tokenB)
        try expect(statusA == 200 && statusB == 200,
                   "DEV-003 both authenticated identities must receive a device-list response")

        let itemsA = try parseItems(dataA)
        let itemsB = try parseItems(dataB)
        let idsA = Set(itemsA.compactMap { $0["client_device_id"] as? String })
        let idsB = Set(itemsB.compactMap { $0["client_device_id"] as? String })
        try expect(idsA.contains(expectedA), "DEV-003 identity A does not see its expected synthetic device")
        try expect(idsB.contains(expectedB), "DEV-003 identity B does not see its expected synthetic device")
        try expect(!idsA.contains(expectedB) && !idsB.contains(expectedA),
                   "AUTH-003 device lists must be isolated by authenticated subject")
        try expect(!idsA.contains(expectedRevokedA),
                   "DEV-009 revoked devices must be hidden from the active list")

        try validate(itemsA + itemsB)
        if loopback {
            try expect(itemsA.count == 1 && !idsA.contains(expectedRevokedA),
                       "mock fixture must hide the revoked device from identity A's active list")
            try expect(itemsB.count == 1,
                       "mock fixture must expose only identity B's active device")
        }

        print("Swift device-list-only adapter: AUTH-001, DEV-003, AUTH-003, DEV-009 active-only projection passed")
    }
}
