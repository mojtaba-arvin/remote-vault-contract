import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse
import java.time.Duration

private val client = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(3)).build()
private val base = System.getenv("REMOTE_VAULT_BASE_URL") ?: "http://127.0.0.1:8090"
private const val tokenA = "mock:adapter-kotlin-a"
private const val tokenB = "mock:adapter-kotlin-b"
private const val idem = "adapter-kotlin-key-0001"

private fun call(method: String, path: String, token: String? = null, body: String? = null): HttpResponse<String> {
    val builder = HttpRequest.newBuilder(URI.create(base + path)).timeout(Duration.ofSeconds(5))
        .header("Accept", "application/json")
    if (token != null) builder.header("Authorization", "Bearer $token")
    if (method == "POST") builder.header("Idempotency-Key", idem)
    if (body != null) builder.header("Content-Type", "application/json")
    val request = when (method) {
        "GET" -> builder.GET().build()
        "DELETE" -> builder.DELETE().build()
        "POST" -> builder.POST(HttpRequest.BodyPublishers.ofString(body ?: "")).build()
        else -> error("unsupported method $method")
    }
    return client.send(request, HttpResponse.BodyHandlers.ofString())
}

private fun expect(condition: Boolean, message: String) {
    check(condition) { "CONFORMANCE FAILURE: $message" }
}

fun main() {
    val health = call("GET", "/healthz")
    expect(health.statusCode() == 200 && health.body().contains("\"status\":\"ok\""), "mock health")

    val unauthenticated = call("GET", "/v1/session")
    expect(unauthenticated.statusCode() == 401, "missing bearer must be rejected")

    val session = call("GET", "/v1/session", tokenA)
    expect(session.statusCode() == 200 && session.body().contains("\"active\":true"), "authenticated session projection")

    val payload = """{"client_device_id":"kotlin-device-1","display_name":"Kotlin conformance","platform":"android"}"""
    val first = call("POST", "/v1/devices", tokenA, payload)
    val replay = call("POST", "/v1/devices", tokenA, payload)
    expect(first.statusCode() == 201 && replay.statusCode() == 200, "device registration replay")
    val firstId = Regex("\"id\":\"([^\"]+)\"").find(first.body())?.groupValues?.get(1)
    val replayId = Regex("\"id\":\"([^\"]+)\"").find(replay.body())?.groupValues?.get(1)
    expect(firstId != null && firstId == replayId, "device replay must return the same opaque ID")

    val crossTenant = call("DELETE", "/v1/devices/$firstId", tokenB)
    expect(crossTenant.statusCode() == 404, "cross-subject resources must be hidden as not found")

    println("Kotlin adapter: AUTH-001, SESS-001, DEV-001, AUTH-003 passed")
}
