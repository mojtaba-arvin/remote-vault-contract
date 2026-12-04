import java.net.URI
import java.util.Locale
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse
import java.time.Duration
import java.time.OffsetDateTime

private val base = System.getenv("REMOTE_VAULT_BASE_URL") ?: "http://127.0.0.1:8090"
private val client = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(3)).build()
private val host = URI(base).host?.trim('[', ']')?.toLowerCase(Locale.ROOT)
private val loopback = host in setOf("127.0.0.1", "localhost", "::1")

private fun required(name: String, fallback: String): String {
    System.getenv(name)?.takeIf { it.isNotBlank() }?.let { return it }
    require(loopback) { "$name is required for a non-loopback device-list check" }
    return fallback
}

private fun get(path: String, token: String? = null): HttpResponse<String> {
    val builder = HttpRequest.newBuilder(URI.create(base + path))
        .timeout(Duration.ofSeconds(5))
        .header("Accept", "application/json")
    if (token != null) builder.header("Authorization", "Bearer $token")
    return client.send(builder.GET().build(), HttpResponse.BodyHandlers.ofString())
}

private fun items(body: String): List<String> {
    val array = Regex("\"items\"\\s*:\\s*\\[(.*?)]", RegexOption.DOT_MATCHES_ALL)
        .find(body)?.groupValues?.get(1) ?: error("device response has no items array")
    return Regex("\\{[^{}]*}").findAll(array).map { it.value }.toList()
}

private fun field(item: String, name: String): String =
    Regex("\"" + Regex.escape(name) + "\"\\s*:\\s*\"([^\"]+)\"")
        .find(item)?.groupValues?.get(1) ?: error("device item is missing $name")

private fun revoked(item: String): Boolean {
    val match = Regex("\"revoked\"\\s*:\\s*(true|false)").find(item)
        ?: error("device item is missing revoked")
    return match.groupValues[1] == "true"
}

fun main() {
    val tokenA = required("REMOTE_VAULT_SESSION_TOKEN_A", "mock:device-list-a")
    val tokenB = required("REMOTE_VAULT_SESSION_TOKEN_B", "mock:device-list-b")
    val expectedA = required("REMOTE_VAULT_DEVICE_LIST_CLIENT_DEVICE_ID_A", "device-list-a-active")
    val expectedB = required("REMOTE_VAULT_DEVICE_LIST_CLIENT_DEVICE_ID_B", "device-list-b-active")
    val expectedRevokedA = required("REMOTE_VAULT_DEVICE_LIST_REVOKED_CLIENT_DEVICE_ID_A", "device-list-a-revoked")

    check(get("/v1/devices").statusCode() == 401) { "AUTH-001 unauthenticated device list must be rejected" }
    val responseA = get("/v1/devices", tokenA)
    val responseB = get("/v1/devices", tokenB)
    check(responseA.statusCode() == 200 && responseB.statusCode() == 200) {
        "DEV-003 both authenticated identities must receive a device-list response"
    }

    val itemsA = items(responseA.body())
    val itemsB = items(responseB.body())
    check(itemsA.any { field(it, "client_device_id") == expectedA }) {
        "DEV-003 identity A does not see its expected synthetic device"
    }
    check(itemsB.any { field(it, "client_device_id") == expectedB }) {
        "DEV-003 identity B does not see its expected synthetic device"
    }
    check(itemsA.none { field(it, "client_device_id") == expectedB } &&
          itemsB.none { field(it, "client_device_id") == expectedA }) {
        "AUTH-003 device lists must be isolated by authenticated subject"
    }
    check(itemsA.none { field(it, "client_device_id") == expectedRevokedA }) {
        "DEV-009 revoked devices must be hidden from the active list"
    }

    for (item in itemsA + itemsB) {
        field(item, "device_id")
        field(item, "client_device_id")
        field(item, "platform")
        OffsetDateTime.parse(field(item, "created_at"))
        check(!revoked(item)) { "active device list must not include revoked devices" }
        check(!item.contains("\"subject\"")) { "device projection must not expose subject" }
    }

    if (loopback) {
        check(itemsA.size == 1 && itemsA.none { field(it, "client_device_id") == expectedRevokedA }) {
            "mock fixture must hide the revoked device from identity A's active list"
        }
        check(itemsB.size == 1) {
            "mock fixture must expose only identity B's active device"
        }
    }

    println("Kotlin device-list-only adapter: AUTH-001, DEV-003, AUTH-003, DEV-009 active-only projection passed")
}
