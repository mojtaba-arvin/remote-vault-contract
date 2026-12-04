import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse
import java.security.MessageDigest
import java.time.Duration
import java.util.Base64

private val client = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(3)).build()
private val base = System.getenv("REMOTE_VAULT_BASE_URL") ?: "http://127.0.0.1:8090"
private fun configuredToken(name: String, fallback: String): String {
    System.getenv(name)?.takeIf { it.isNotBlank() }?.let { return it }
    val host = URI(base).host?.trim('[', ']')?.toLowerCase()
    require(host in setOf("127.0.0.1", "localhost", "::1")) {
        "$name is required when REMOTE_VAULT_BASE_URL is not loopback"
    }
    return fallback
}

private val sessionOnly = System.getenv("REMOTE_VAULT_SESSION_ONLY")?.equals("true", ignoreCase = true) == true
private val tokenA = if (sessionOnly) "" else configuredToken("REMOTE_VAULT_TOKEN_A", "mock:adapter-kotlin-a")
private val tokenB = if (sessionOnly) "" else configuredToken("REMOTE_VAULT_TOKEN_B", "mock:adapter-kotlin-b")
private val sessionTokenA = if (sessionOnly) configuredToken("REMOTE_VAULT_SESSION_TOKEN_A", "mock:session-kotlin-a") else ""
private val sessionTokenB = if (sessionOnly) configuredToken("REMOTE_VAULT_SESSION_TOKEN_B", "mock:session-kotlin-b") else ""
private const val idem = "adapter-kotlin-key-0001"

private fun sha256(bytes: ByteArray): ByteArray = MessageDigest.getInstance("SHA-256").digest(bytes)
private fun hex(bytes: ByteArray): String = bytes.joinToString("") { "%02x".format(it) }
private fun digestHeader(bytes: ByteArray): String = "sha-256=:" + Base64.getEncoder().encodeToString(sha256(bytes)) + ":"
private fun call(method: String, path: String, token: String? = null, body: ByteArray? = null, headers: Map<String, String> = emptyMap()): HttpResponse<String> {
    val builder = HttpRequest.newBuilder(URI.create(base + path)).timeout(Duration.ofSeconds(5))
        .header("Accept", "application/json")
    if (token != null) builder.header("Authorization", "Bearer $token")
    if (method == "POST") builder.header("Idempotency-Key", idem)
    headers.forEach { (key, value) -> builder.setHeader(key, value) }
    if (body != null && method != "PUT") builder.header("Content-Type", "application/json")
    val publisher = body?.let { HttpRequest.BodyPublishers.ofByteArray(it) } ?: HttpRequest.BodyPublishers.noBody()
    val request = when (method) {
        "GET" -> builder.GET().build()
        "DELETE" -> builder.DELETE().build()
        "POST" -> builder.POST(publisher).build()
        "PUT" -> builder.PUT(publisher).build()
        else -> error("unsupported method $method")
    }
    return client.send(request, HttpResponse.BodyHandlers.ofString())
}

private fun json(value: String) = value.toByteArray(Charsets.UTF_8)
private fun field(body: String, name: String): String? =
    Regex("\"" + Regex.escape(name) + "\"\\s*:\\s*\"([^\"]+)\"").find(body)?.groupValues?.get(1)
private fun expect(condition: Boolean, message: String) {
    check(condition) { "CONFORMANCE FAILURE: $message" }
}

private fun runSessionOnly() {
    val unauthenticated = call("GET", "/v1/session")
    expect(unauthenticated.statusCode() == 401, "AUTH-001 missing bearer must be rejected")

    val first = call("GET", "/v1/session", sessionTokenA)
    expect(first.statusCode() == 200, "SESS-001 first authenticated session projection")
    val firstID = field(first.body(), "session_id") ?: error("missing first session_id")
    val firstExpiry = field(first.body(), "expires_at") ?: error("missing first expires_at")
    java.time.OffsetDateTime.parse(firstExpiry)
    expect(Regex("\"active\"\\s*:\\s*true").containsMatchIn(first.body()), "first session must be active")

    val second = call("GET", "/v1/session", sessionTokenB)
    expect(second.statusCode() == 200, "SESS-001 second authenticated session projection")
    val secondID = field(second.body(), "session_id") ?: error("missing second session_id")
    val secondExpiry = field(second.body(), "expires_at") ?: error("missing second expires_at")
    java.time.OffsetDateTime.parse(secondExpiry)
    expect(firstID != secondID, "session IDs must be isolated between identities")
    expect(Regex("\"active\"\\s*:\\s*true").containsMatchIn(second.body()), "second session must be active")

    expect(call("DELETE", "/v1/session", sessionTokenA).statusCode() == 204, "SESS-002 owner can revoke the current session")
    expect(call("GET", "/v1/session", sessionTokenA).statusCode() == 401, "revoked session must be rejected")
    expect(call("GET", "/v1/session", sessionTokenB).statusCode() == 200, "revoking one session must not revoke another identity")
    println("Kotlin session-only adapter: AUTH-001, SESS-001/002 passed")
}

fun main() {
    if (sessionOnly) {
        runSessionOnly()
        return
    }
    val compatibilityFixture = java.io.File("fixtures/compat-unknown-response-field.json").readText()
    expect(field(compatibilityFixture, "session_id") == "fixture-session-001" &&
        Regex("\"active\"\\s*:\\s*true").containsMatchIn(compatibilityFixture), "COMP-001 known response properties remain usable when unknown optional fields are present")
    val unsupportedVersion = call("GET", "/v2/session", tokenA)
    expect(unsupportedVersion.statusCode() == 400 &&
        Regex("\"code\":\"UNSUPPORTED_API_VERSION\"").containsMatchIn(unsupportedVersion.body()) &&
        Regex("\"retryable\":false").containsMatchIn(unsupportedVersion.body()),
        "COMP-002 unsupported major fails closed; client does not retry or fall back") 
    val health = call("GET", "/healthz")
    expect(health.statusCode() == 200 && health.body().contains("\"status\":\"ok\""), "mock health")

    val unauthenticated = call("GET", "/v1/session")
    expect(unauthenticated.statusCode() == 401, "AUTH-001 missing bearer must be rejected")

    val session = call("GET", "/v1/session", tokenA)
    expect(session.statusCode() == 200 && session.body().contains("\"active\":true"), "SESS-001 authenticated session projection")

    val spoofed = call("POST", "/v1/devices", tokenA, json("""{"client_device_id":"spoofed","platform":"android","subject":"other-tenant"}"""), mapOf("Idempotency-Key" to "adapter-kotlin-spoof-key-0001"))
    expect(spoofed.statusCode() == 201 && !spoofed.body().contains("other-tenant"), "AUTH-002 caller-supplied tenant identity must be ignored")

    val payload = json("""{"client_device_id":"kotlin-device-1","display_name":"Kotlin conformance","platform":"android"}""")
    val first = call("POST", "/v1/devices", tokenA, payload)
    val replay = call("POST", "/v1/devices", tokenA, payload)
    expect(first.statusCode() == 201 && replay.statusCode() == 200, "DEV-001 idempotent device registration: first="+first.statusCode()+" replay="+replay.statusCode()+" firstBody="+first.body()+" replayBody="+replay.body())
    val deviceID = field(first.body(), "device_id")
    expect(deviceID != null && deviceID == field(replay.body(), "device_id"), "device replay must return the same opaque ID")
    expect(call("DELETE", "/v1/devices/$deviceID", tokenB).statusCode() == 404, "AUTH-003 cross-subject device must be hidden")
    expect(call("DELETE", "/v1/devices/$deviceID", tokenA).statusCode() == 204, "DEV-002 owner can revoke device")

    val recording = call("POST", "/v1/recordings", tokenA, json("{}"))
    expect(recording.statusCode() == 201, "recording metadata create")
    val recordingID = field(recording.body(), "recording_id") ?: error("missing recording ID")
    val recordingReplay = call("POST", "/v1/recordings", tokenA, json("{}"))
    expect(recordingReplay.statusCode() == 200 && field(recordingReplay.body(), "recording_id") == recordingID, "IDEM-001 identical create replay returns same resource")
    val changedReplay = call("POST", "/v1/recordings", tokenA, json("""{"duration_ms":2000}"""))
    expect(changedReplay.statusCode() == 409, "IDEM-002 changed payload with reused key must conflict")
    val secondRecording = call("POST", "/v1/recordings", tokenA, json("""{"duration_ms":2000}"""), mapOf("Idempotency-Key" to "adapter-kotlin-page-0002"))
    expect(secondRecording.statusCode() == 201, "second recording for pagination")
    val secondRecordingID = field(secondRecording.body(), "recording_id") ?: error("missing second recording ID")
    val pageOne = call("GET", "/v1/recordings?limit=1", tokenA)
    val cursor = field(pageOne.body(), "next_cursor") ?: error("missing next cursor")
    expect(call("GET", "/v1/recordings?limit=1&cursor=$cursor", tokenB).statusCode() == 400, "PAGE-002 cursor must be subject-bound")
    val pageTwo = call("GET", "/v1/recordings?limit=1&cursor=$cursor", tokenA)
    expect(pageTwo.statusCode() == 200 && !pageTwo.body().contains(recordingID), "PAGE-001 pages must not repeat prior resources")
    val recordingDeletion = call("DELETE", "/v1/recordings/$secondRecordingID", tokenA)
    expect(recordingDeletion.statusCode() == 202 && recordingDeletion.body().contains("deletion_pending"), "DEL-001 deletion must remain pending")
    val deletionID = field(recordingDeletion.body(), "deletion_id") ?: error("missing deletion ID")
    val deletionRetry = call("DELETE", "/v1/recordings/$secondRecordingID", tokenA)
    expect(deletionRetry.statusCode() == 202 && field(deletionRetry.body(), "deletion_id") == deletionID, "DEL-002 deletion retry returns same operation")
    expect(call("GET", "/v1/recording-deletions/$deletionID", tokenA).statusCode() == 200, "DEL-002 deletion status can be polled")
    val data = "abc".toByteArray(Charsets.UTF_8)
    val expectedSHA = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
    val upload = call("POST", "/v1/recordings/$recordingID/uploads", tokenA,
        json("{\"expected_size_bytes\":3,\"expected_sha256\":\"$expectedSHA\"}"))
    expect(upload.statusCode() == 201, "upload session create")
    val uploadID = field(upload.body(), "upload_id") ?: error("missing upload ID")

    val incomplete = call("POST", "/v1/uploads/$uploadID/complete", tokenA, json("{}"))
    expect(incomplete.statusCode() == 409, "UP-006 incomplete upload must not finalize")

    val badRange = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data, mapOf("Content-Range" to "bytes 1-3/3", "Content-Digest" to digestHeader(data)))
    expect(badRange.statusCode() == 400, "UP-004 invalid content range must fail")
    val missingDigest = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data, mapOf("Content-Range" to "bytes 0-2/3"))
    expect(missingDigest.statusCode() == 400, "UP-010 missing Content-Digest must fail")
    val malformedDigest = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data,
        mapOf("Content-Range" to "bytes 0-2/3", "Content-Digest" to "sha-256=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="))
    expect(malformedDigest.statusCode() == 400, "UP-011 malformed Content-Digest must fail")
    val legacyDigest = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data,
        mapOf("Content-Range" to "bytes 0-2/3", "Digest" to digestHeader(data)))
    expect(legacyDigest.statusCode() == 400, "UP-011 legacy Digest header must fail")
    val badDigest = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data, mapOf("Content-Range" to "bytes 0-2/3", "Content-Digest" to "sha-256=:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=:"))
    expect(badDigest.statusCode() == 422, "UP-005 invalid part digest must fail")
    val range = mapOf("Content-Range" to "bytes 0-2/3", "Content-Digest" to digestHeader(data))
    val part = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data, range)
    expect(part.statusCode() == 200, "UP-001 valid part receipt")
    // Deliberately ignore the PUT result as if the response were lost after the write.
    val recoveredUpload = call("GET", "/v1/uploads/$uploadID", tokenA)
    expect(recoveredUpload.statusCode() == 200 && recoveredUpload.body().contains("\"part_number\":1"), "UP-008 GET recovers a part after a lost PUT response")
    expect(call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data, range).statusCode() == 200, "UP-002 identical part replay")
    val different = "abd".toByteArray(Charsets.UTF_8)
    val conflict = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, different,
        mapOf("Content-Range" to "bytes 0-2/3", "Content-Digest" to digestHeader(different)))
    expect(conflict.statusCode() == 409, "UP-003 conflicting bytes for a received part")
    val complete = call("POST", "/v1/uploads/$uploadID/complete", tokenA, json("{}"))
    expect(complete.statusCode() == 200 && complete.body().contains("\"state\":\"available\""), "UP-007 independently verified full-object digest")

    val mismatchRecording = call("POST", "/v1/recordings", tokenA, json("{}"), mapOf("Idempotency-Key" to "adapter-kotlin-mismatch-recording-0001"))
    val mismatchRecordingID = field(mismatchRecording.body(), "recording_id") ?: error("missing mismatch recording ID")
    val mismatchUpload = call("POST", "/v1/recordings/$mismatchRecordingID/uploads", tokenA,
        json("""{"expected_size_bytes":3,"expected_sha256":"3608bca1e44ea6c4d268eb6db02260269892c0b42b86bbf1e77a6fa16c3c9282"}"""),
        mapOf("Idempotency-Key" to "adapter-kotlin-mismatch-upload-0001"))
    val mismatchUploadID = field(mismatchUpload.body(), "upload_id") ?: error("missing mismatch upload ID")
    expect(call("PUT", "/v1/uploads/$mismatchUploadID/parts/1", tokenA, data, range).statusCode() == 200, "valid part with mismatched whole-object declaration")
    val mismatchComplete = call("POST", "/v1/uploads/$mismatchUploadID/complete", tokenA, json("{}"), mapOf("Idempotency-Key" to "adapter-kotlin-mismatch-complete-0001"))
    expect(mismatchComplete.statusCode() == 422, "UP-007 mismatched full-object digest must fail: "+mismatchComplete.statusCode()+" "+mismatchComplete.body())
    expect(call("GET", "/v1/recordings/$mismatchRecordingID", tokenA).body().contains("uploading"), "failed integrity check must not publish recording")

    val otherRecording = call("GET", "/v1/recordings/$recordingID", tokenB)
    expect(otherRecording.statusCode() == 404, "recording ownership isolation")

    val receipt = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
    val accountDelete = HttpRequest.newBuilder(URI.create(base + "/v1/account/deletions"))
        .timeout(Duration.ofSeconds(5)).header("Authorization", "Bearer $tokenB")
        .header("Idempotency-Key", "adapter-kotlin-account-delete-0001")
        .header("X-Deletion-Receipt", receipt).header("Content-Type", "application/json")
        .POST(HttpRequest.BodyPublishers.ofString("{\"confirm\":true}")).build()
    val accountDeletionResponse = client.send(accountDelete, HttpResponse.BodyHandlers.ofString())
    expect(accountDeletionResponse.statusCode() == 202 && accountDeletionResponse.body().contains("provider_pending"), "ACCDEL-001 deletion remains provider_pending")
    val accountDeletionID = field(accountDeletionResponse.body(), "deletion_id") ?: error("missing account deletion ID")
    val replayDeletion = call("POST", "/v1/account/deletions", tokenB, json("""{"confirm":true}"""),
        mapOf("Idempotency-Key" to "adapter-kotlin-account-delete-0001", "X-Deletion-Receipt" to receipt))
    expect(replayDeletion.statusCode() == 202 && field(replayDeletion.body(), "deletion_id") == accountDeletionID, "ACCDEL-004 same receipt and key replay after revocation")
    val conflictingReceipt = call("POST", "/v1/account/deletions", tokenB, json("""{"confirm":true}"""),
        mapOf("Idempotency-Key" to "adapter-kotlin-account-delete-0002", "X-Deletion-Receipt" to "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE"))
    expect(conflictingReceipt.statusCode() == 409, "ACCDEL-005 different receipt cannot create a second deletion")
    val status = call("GET", "/v1/account/deletions/status", null, null, mapOf("X-Deletion-Receipt" to receipt))
    expect(status.statusCode() == 200, "ACCDEL-002 receipt polling after session revocation")
    expect(call("GET", "/v1/account/deletions/status", null, null, mapOf("X-Deletion-Receipt" to "invalid")).statusCode() == 401, "ACCDEL-003 invalid receipt must be rejected")

    val oversizedBody = """{"client_reference":"${"x".repeat(70_000)}"}"""
    val oversized = call("POST", "/v1/recordings", tokenA, json(oversizedBody), mapOf("Idempotency-Key" to "adapter-kotlin-size-limit-0001"))
    expect(oversized.statusCode() == 413 && oversized.body().contains("SIZE_LIMIT"), "SIZE-001 oversized JSON is rejected before buffering")

    val sessionDelete = call("DELETE", "/v1/session", tokenA)
    expect(sessionDelete.statusCode() == 204 && call("GET", "/v1/session", tokenA).statusCode() == 401, "SESS-002 revoked session must be rejected")

    println("Kotlin adapter: AUTH-001/002/003, SESS-001/002, DEV-001/002, IDEM-001/002, PAGE-001/002, DEL-001/002, UP-001/002/003/004/005/006/007/008/010/011, COMP-001/002, SIZE-001, ACCDEL-001/002/003/004/005 passed")
}
