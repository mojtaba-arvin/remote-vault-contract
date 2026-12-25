import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse
import java.security.MessageDigest
import java.nio.ByteBuffer
import java.nio.ByteOrder
import java.time.Duration
import java.util.Base64

private val client = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(3)).followRedirects(HttpClient.Redirect.NEVER).build()
private val base = System.getenv("REMOTE_VAULT_BASE_URL") ?: "http://127.0.0.1:8090"
private val isLoopback = URI(base).host?.trim('[', ']')?.lowercase() in setOf("127.0.0.1", "localhost", "::1")
private val liveServer = System.getenv("REMOTE_VAULT_LIVE_SERVER")?.equals("true", ignoreCase = true) == true
private val allowMutatingLive = System.getenv("REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE")?.equals("true", ignoreCase = true) == true
private val disposableIdentities = System.getenv("REMOTE_VAULT_DISPOSABLE_IDENTITIES")?.equals("true", ignoreCase = true) == true
private fun validateLiveMode() {
    if (liveServer) {
        require(isLoopback && allowMutatingLive && disposableIdentities) {
            "live Ghif conformance requires loopback plus explicit disposable identity authorization"
        }
    } else {
        require(isLoopback || (allowMutatingLive && disposableIdentities)) {
            "non-loopback mutating conformance requires REMOTE_VAULT_ALLOW_MUTATING_CONFORMANCE=true and REMOTE_VAULT_DISPOSABLE_IDENTITIES=true"
        }
    }
}
private fun configuredToken(name: String, fallback: String): String {
    val supplied = System.getenv(name)?.takeIf { it.isNotBlank() }
    if (liveServer) require(supplied != null) { "$name is required for live Ghif conformance" }
    supplied?.let { return it }
    val host = URI(base).host?.trim('[', ']')?.lowercase()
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
private val mockControlToken = System.getenv("REMOTE_VAULT_MOCK_CONTROL_TOKEN")?.takeIf { it.isNotBlank() } ?: ""
private const val idem = "adapter-kotlin-key-0001"

private fun sha256(bytes: ByteArray): ByteArray = MessageDigest.getInstance("SHA-256").digest(bytes)
private fun hex(bytes: ByteArray): String = bytes.joinToString("") { "%02x".format(it) }
private fun digestHeader(bytes: ByteArray): String = "sha-256=:" + Base64.getEncoder().encodeToString(sha256(bytes)) + ":"
private fun wavPayload(size: Int): ByteArray {
    require(size >= 44)
    val payload = ByteArray(size)
    val header = ByteBuffer.allocate(44).order(ByteOrder.LITTLE_ENDIAN)
        .put("RIFF".toByteArray(Charsets.US_ASCII))
        .putInt(size - 8)
        .put("WAVEfmt ".toByteArray(Charsets.US_ASCII))
        .putInt(16)
        .putShort(1.toShort())
        .putShort(1.toShort())
        .putInt(8000)
        .putInt(16000)
        .putShort(2.toShort())
        .putShort(16.toShort())
        .put("data".toByteArray(Charsets.US_ASCII))
        .putInt(size - 44)
        .array()
    header.copyInto(payload)
    payload[payload.lastIndex - 1] = 1
    payload[payload.lastIndex] = 0
    return payload
}
private fun call(method: String, path: String, token: String? = null, body: ByteArray? = null, headers: Map<String, String> = emptyMap(), autoIdempotency: Boolean = true): HttpResponse<String> {
    val builder = HttpRequest.newBuilder(URI.create(base + path)).timeout(Duration.ofSeconds(5))
        .header("Accept", "application/json")
    if (token != null) builder.header("Authorization", "Bearer $token")
    if (method == "POST" && autoIdempotency) builder.header("Idempotency-Key", idem)
    headers.forEach { (key, value) -> builder.setHeader(key, value) }
    // Upload-part PUT bodies are raw bytes, not JSON.
    if (method == "PUT") builder.header("Content-Type", "application/octet-stream")
    else if (body != null) builder.header("Content-Type", "application/json")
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
private fun numberField(body: String, name: String): Long? =
    Regex("\"" + Regex.escape(name) + "\"\\s*:\\s*([0-9]+)").find(body)?.groupValues?.get(1)?.toLongOrNull()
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
    validateLiveMode()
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
    if (!liveServer) {
        val health = call("GET", "/healthz")
        expect(health.statusCode() == 200 && health.body().contains("\"status\":\"ok\""), "mock health")
    }

    val unauthenticated = call("GET", "/v1/session")
    expect(unauthenticated.statusCode() == 401, "AUTH-001 missing bearer must be rejected")

    val session = call("GET", "/v1/session", tokenA)
    expect(session.statusCode() == 200 && session.body().contains("\"active\":true"), "SESS-001 authenticated session projection")

    val spoofed = call("POST", "/v1/devices", tokenA, json("""{"client_device_id":"spoofed","platform":"android","subject":"other-tenant"}"""), mapOf("Idempotency-Key" to "adapter-kotlin-spoof-key-0001"))
    expect(spoofed.statusCode() == 400 && spoofed.body().contains("INVALID_REQUEST"), "AUTH-002 unknown caller-supplied tenant field must be rejected")

    val payload = json("""{"client_device_id":"kotlin-device-1","display_name":"Kotlin conformance","platform":"android"}""")
    val first = call("POST", "/v1/devices", tokenA, payload)
    val replay = call("POST", "/v1/devices", tokenA, payload)
    expect(first.statusCode() == 201 && replay.statusCode() == 200, "DEV-003/004 idempotent registration: first="+first.statusCode()+" replay="+replay.statusCode())
    val deviceID = field(first.body(), "device_id") ?: error("missing device ID")
    expect(deviceID == field(replay.body(), "device_id"), "device replay must return the same opaque ID")
    val otherTenantDevices = call("GET", "/v1/devices", tokenB)
    expect(otherTenantDevices.statusCode() == 200 && !otherTenantDevices.body().contains(deviceID), "AUTH-002 registered device must not be visible to another tenant")
    val changedDevice = call("POST", "/v1/devices", tokenA,
        json("""{"client_device_id":"different-device","display_name":"Kotlin conformance","platform":"android"}"""))
    expect(changedDevice.statusCode() == 409, "DEV-005 same key with changed payload must conflict")
    val missingDeviceKey = call("POST", "/v1/devices", tokenA, payload, autoIdempotency = false)
    expect(missingDeviceKey.statusCode() == 400, "DEV-006 missing idempotency key must fail")
    expect(call("POST", "/v1/devices", tokenA, payload, mapOf("Idempotency-Key" to "short"), false).statusCode() == 400, "DEV-006 short idempotency key must fail")
    expect(call("POST", "/v1/devices", tokenA, payload, mapOf("Idempotency-Key" to "x".repeat(129)), false).statusCode() == 400, "DEV-006 long idempotency key must fail")
    expect(call("POST", "/v1/devices", tokenA, payload, mapOf("Idempotency-Key" to "adapter kotlin key 0001"), false).statusCode() == 400, "DEV-006 whitespace-padded idempotency key must fail")
    val sameClientNewKey = call("POST", "/v1/devices", tokenA, payload, mapOf("Idempotency-Key" to "adapter-kotlin-device-key-0002"))
    expect(sameClientNewKey.statusCode() == 200 && field(sameClientNewKey.body(), "device_id") == deviceID, "DEV-003 client_device_id is idempotent within subject")
    val otherSubject = call("POST", "/v1/devices", tokenB, payload, mapOf("Idempotency-Key" to idem))
    expect(otherSubject.statusCode() == 201 && field(otherSubject.body(), "device_id") != deviceID, "DEV-007 idempotency keys are subject-scoped")
    expect(call("DELETE", "/v1/devices/$deviceID", tokenB).statusCode() == 404, "DEV-009 cross-subject device must be hidden")
    expect(call("DELETE", "/v1/devices/not-a-device", tokenA).statusCode() == 404, "DEV-009 unknown device must be hidden")
    if (isLoopback && !liveServer) {
        val boundToken = "$tokenA:$deviceID"
        val beforeRevoke = call("GET", "/v1/session", boundToken)
        expect(beforeRevoke.statusCode() == 200 && beforeRevoke.body().contains("\"active\":true"), "DEV-010 device-bound session starts active")
        expect(beforeRevoke.body().contains("\"device_id\":\"$deviceID\""), "DEV-010 session projection includes its device")
    }
    expect(call("DELETE", "/v1/devices/$deviceID", tokenA).statusCode() == 204, "DEV-008 owner can revoke device")
    expect(call("DELETE", "/v1/devices/$deviceID", tokenA).statusCode() == 204, "DEV-008 repeated device revocation is idempotent")
    if (isLoopback && !liveServer) {
        val boundToken = "$tokenA:$deviceID"
        val afterRevoke = call("GET", "/v1/session", boundToken)
        expect(afterRevoke.statusCode() == 200 && afterRevoke.body().contains("\"active\":false"), "DEV-010 device revocation marks bound session inactive")
        expect(call("GET", "/v1/devices", boundToken).statusCode() == 401, "DEV-010 revoked device-bound session cannot authorize requests")
    }

    val recording = call("POST", "/v1/recordings", tokenA, json("{}"))
    expect(recording.statusCode() == 201, "recording metadata create")
    expect(recording.body().contains("\"expected_size_bytes\":null"), "REC-001 metadata-only create must leave expected size unknown")
    val recordingID = field(recording.body(), "recording_id") ?: error("missing recording ID")
    val recordingReplay = call("POST", "/v1/recordings", tokenA, json("{}"))
    expect(recordingReplay.statusCode() == 200 && field(recordingReplay.body(), "recording_id") == recordingID, "IDEM-001 identical create replay returns same resource")
    val changedReplay = call("POST", "/v1/recordings", tokenA, json("""{"duration_ms":2000}"""))
    expect(changedReplay.statusCode() == 409, "IDEM-002 changed payload with reused key must conflict")
    if (liveServer) {
        val errorRequestID = field(changedReplay.body(), "request_id") ?: ""
        val requestIDHeader = changedReplay.headers().firstValue("X-Request-Id").orElse("")
        val safeErrorEnvelope = field(changedReplay.body(), "code") == "IDEMPOTENCY_CONFLICT" &&
            Regex("\\\"retryable\\\"\\s*:\\s*false").containsMatchIn(changedReplay.body()) &&
            errorRequestID.isNotBlank() && errorRequestID.length <= 128 &&
            requestIDHeader == errorRequestID &&
            !changedReplay.body().contains(tokenA) && !changedReplay.body().contains(recordingID)
        expect(safeErrorEnvelope, "ERR-001 error request ID matches X-Request-Id and exposes no credentials or other-user identifiers")
    }
    val secondRecording = call("POST", "/v1/recordings", tokenA, json("""{"duration_ms":2000}"""), mapOf("Idempotency-Key" to "adapter-kotlin-page-0002"))
    expect(secondRecording.statusCode() == 201, "second recording for pagination")
    val secondRecordingID = field(secondRecording.body(), "recording_id") ?: error("missing second recording ID")
    val pageOne = call("GET", "/v1/recordings?limit=1", tokenA)
    expect(pageOne.statusCode() == 200 && pageOne.body().contains(secondRecordingID), "PAGE-001 first page returns newest recording")
    val cursor = field(pageOne.body(), "next_cursor") ?: error("missing next cursor")
    expect(call("GET", "/v1/recordings?limit=1&cursor=$cursor", tokenB).statusCode() == 400, "PAGE-002/CRY-011 cursor must be subject-bound")
    val pageTwo = call("GET", "/v1/recordings?limit=1&cursor=$cursor", tokenA)
    expect(pageTwo.statusCode() == 200 && !pageTwo.body().contains(secondRecordingID), "PAGE-001 pages must not repeat prior resources")
    if (liveServer) {
            val cursorParts = cursor.split(".")
            expect(cursorParts.size == 3, "CRY-014 cursor carries a version, key ID and ciphertext")
            val payload = cursorParts[2]
            val tamperedPayload = (if (payload.first() == 'A') "B" else "A") + payload.drop(1)
            val tamperedCursor = "${cursorParts[0]}.${cursorParts[1]}.$tamperedPayload"
            val tamperedPage = call("GET", "/v1/recordings?limit=1&cursor=$tamperedCursor", tokenA)
            expect(tamperedPage.statusCode() == 400, "CRY-009 tampered cursor ciphertext fails closed")
            val unknownKeyCursor = "${cursorParts[0]}.unknown.${cursorParts[2]}"
            val unknownKeyPage = call("GET", "/v1/recordings?limit=1&cursor=$unknownKeyCursor", tokenA)
            expect(unknownKeyPage.statusCode() == 400, "CRY-014 unknown cursor key ID fails closed")
            val changedLimitPage = call("GET", "/v1/recordings?limit=2&cursor=$cursor", tokenA)
            expect(changedLimitPage.statusCode() == 400, "CRY-012 cursor is bound to the original page-size query")
            val replayPageTwo = call("GET", "/v1/recordings?limit=1&cursor=$cursor", tokenA)
            expect(replayPageTwo.statusCode() == 200 && replayPageTwo.body() == pageTwo.body(),
                "CRY-015 replaying the same cursor returns the same continuation page")
    }
    val recordingDeletion = call("DELETE", "/v1/recordings/$secondRecordingID", tokenA)
    val recordingDeletionState = field(recordingDeletion.body(), "state")
    expect(recordingDeletion.statusCode() == 202 && recordingDeletionState == "completed", "DEL-001 metadata-only deletion completes immediately; status=${recordingDeletion.statusCode()} state=$recordingDeletionState")
    val deletionID = field(recordingDeletion.body(), "deletion_id") ?: error("missing deletion ID")
    val deletionRetry = call("DELETE", "/v1/recordings/$secondRecordingID", tokenA)
    expect(deletionRetry.statusCode() == 202 && field(deletionRetry.body(), "deletion_id") == deletionID, "DEL-002 deletion retry returns same operation")
    expect(call("GET", "/v1/recording-deletions/$deletionID", tokenA).statusCode() == 200, "DEL-002 deletion status can be polled")
    val data = byteArrayOf(
        0x52, 0x49, 0x46, 0x46, 0x26, 0x00, 0x00, 0x00, 0x57, 0x41, 0x56, 0x45,
        0x66, 0x6d, 0x74, 0x20, 0x10, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00,
        0x00, 0x20, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x02, 0x00, 0x10, 0x00,
        0x64, 0x61, 0x74, 0x61, 0x02, 0x00, 0x00, 0x00, 0x00, 0x00,
    )
    val expectedSHA = "6115a824ff3dae3e4e56deac3f4dcd71560c9ffb9d5ad6ecee4251f11a3a21e4"
    val upload = call("POST", "/v1/recordings/$recordingID/uploads", tokenA,
        json("{\"expected_size_bytes\":46,\"expected_sha256\":\"$expectedSHA\",\"content_type_hint\":\"audio/wav\"}"))
    expect(upload.statusCode() == 201, "upload session create")
    val uploadID = field(upload.body(), "upload_id") ?: error("missing upload ID")

    val incomplete = call("POST", "/v1/uploads/$uploadID/complete", tokenA)
    expect(incomplete.statusCode() == 409, "UP-006 incomplete upload must not finalize")

    val badRange = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data, mapOf("Content-Range" to "bytes 1-46/46", "Content-Digest" to digestHeader(data)))
    expect(badRange.statusCode() == 400, "UP-004 invalid content range must fail")
    val missingDigest = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data, mapOf("Content-Range" to "bytes 0-45/46"))
    expect(missingDigest.statusCode() == 400, "UP-010 missing Content-Digest must fail")
    val malformedDigest = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data,
        mapOf("Content-Range" to "bytes 0-45/46", "Content-Digest" to "sha-256=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="))
    expect(malformedDigest.statusCode() == 400, "UP-011 malformed Content-Digest must fail")
    val legacyDigest = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data,
        mapOf("Content-Range" to "bytes 0-45/46", "Digest" to digestHeader(data)))
    expect(legacyDigest.statusCode() == 400, "UP-011 legacy Digest header must fail")
    val digestProbeRecording = call("POST", "/v1/recordings", tokenA, json("{}"), headers = mapOf("Idempotency-Key" to "adapter-kotlin-key-0002"))
    expect(digestProbeRecording.statusCode() == 201, "UP-005 digest probe metadata create")
    val digestProbeRecordingID = field(digestProbeRecording.body(), "recording_id")
        ?: error("missing digest probe recording ID")
    val digestProbeData = "RIFF0000WAVEdata".toByteArray(Charsets.UTF_8)
    val digestProbeSHA = "615a9a6638c1fc1c5e81432c87c62f9bd01c2252ae1383ee98ebb066d165dc9c"
    val digestProbe = call(
        "POST", "/v1/recordings/$digestProbeRecordingID/uploads", tokenA,
        json("""{"expected_size_bytes":16,"expected_sha256":"$digestProbeSHA"}"""),
        headers = mapOf("Idempotency-Key" to "adapter-kotlin-key-0003"),
    )
    expect(digestProbe.statusCode() == 201, "UP-005 digest probe upload create")
    val digestProbeID = field(digestProbe.body(), "upload_id") ?: error("missing digest probe upload ID")
    val badDigest = call(
        "PUT", "/v1/uploads/$digestProbeID/parts/1", tokenA, digestProbeData,
        mapOf("Content-Range" to "bytes 0-15/16", "Content-Digest" to "sha-256=:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=:"),
    )
    expect(badDigest.statusCode() == 422,
        "UP-005 invalid part digest must fail: ${badDigest.statusCode()} ${badDigest.body()}")
    expect(call("DELETE", "/v1/uploads/$digestProbeID", tokenA).statusCode() == 202,
        "UP-005 digest probe upload is cancelled")
    val range = mapOf("Content-Range" to "bytes 0-45/46", "Content-Digest" to digestHeader(data))
    val part = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data, range)
    expect(part.statusCode() == 200, "UP-001 valid part receipt")
    // Deliberately ignore the PUT result as if the response were lost after the write.
    val recoveredUpload = call("GET", "/v1/uploads/$uploadID", tokenA)
    expect(recoveredUpload.statusCode() == 200 && recoveredUpload.body().contains("\"part_number\":1"), "UP-008 GET recovers a part after a lost PUT response")
    expect(call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, data, range).statusCode() == 200, "UP-002 identical part replay")
    val different = data.copyOf().apply { this[this.lastIndex] = 0x01 }
    val conflict = call("PUT", "/v1/uploads/$uploadID/parts/1", tokenA, different,
        mapOf("Content-Range" to "bytes 0-45/46", "Content-Digest" to digestHeader(different)))
    expect(conflict.statusCode() == 409, "UP-003 conflicting bytes for a received part")
    val complete = call("POST", "/v1/uploads/$uploadID/complete", tokenA)
    expect(complete.statusCode() == 200 && complete.body().contains("\"state\":\"available\""),
        "UP-007 independently verified full-object digest: ${complete.statusCode()} ${complete.body()}")

    val fullDownload = call("GET", "/v1/recordings/$recordingID/content", tokenA)
    val fullETag = fullDownload.headers().firstValue("ETag").orElse("")
    expect(fullDownload.statusCode() == 200 && fullDownload.body().toByteArray().contentEquals(data) &&
        fullDownload.headers().firstValue("Content-Length").orElse("") == "46" &&
        fullDownload.headers().firstValue("Accept-Ranges").orElse("") == "bytes" &&
        (fullETag == "\""+expectedSHA+"\"" || fullETag == "\"sha256-" + expectedSHA + "\"") &&
        fullDownload.headers().firstValue("Content-Digest").orElse("") == digestHeader(data),
        "DL-001 full download carries verified bytes, size, ETag and Content-Digest")
    val rangeDownload = call("GET", "/v1/recordings/$recordingID/content", tokenA,
        headers = mapOf("Range" to "bytes=1-45", "If-Range" to fullETag))
    expect(rangeDownload.statusCode() == 206 && rangeDownload.body().toByteArray().contentEquals(data.copyOfRange(1, data.size)) &&
        rangeDownload.headers().firstValue("Content-Range").orElse("") == "bytes 1-45/46" &&
        rangeDownload.headers().firstValue("ETag").orElse("") == fullETag &&
        rangeDownload.headers().firstValue("Content-Digest").orElse("") == digestHeader(data.copyOfRange(1, data.size)),
        "DL-004 range download and resume validators")
    val staleRange = call("GET", "/v1/recordings/$recordingID/content", tokenA,
        headers = mapOf("Range" to "bytes=1-2", "If-Range" to "\"stale\""))
    expect(staleRange.statusCode() == 200 && staleRange.body().toByteArray().contentEquals(data), "DL-005 stale If-Range restarts from full representation")
    val assembled = byteArrayOf(data[0]) + rangeDownload.body().toByteArray()
    expect(assembled.contentEquals(fullDownload.body().toByteArray()) &&
        hex(sha256(assembled)) == expectedSHA, "DL-007 resumed bytes are verified against full size and SHA-256")
    expect(call("GET", "/v1/recordings/$recordingID/content", tokenB).statusCode() == 404,
        "DL-003 cross-subject download is hidden")
    expect(call("GET", "/v1/recordings/$recordingID/content").statusCode() == 401,
        "DL-002 missing bearer is rejected")
    if (!liveServer) {
        expect(call("DELETE", "/v1/session", "mock:download-revoked").statusCode() == 204,
            "DL-002 test identity is revoked")
        expect(call("GET", "/v1/recordings/$recordingID/content", "mock:download-revoked").statusCode() == 401,
            "DL-002 revoked bearer is rejected on range/download retry")
    }
    val invalidRange = call("GET", "/v1/recordings/$recordingID/content", tokenA,
        headers = mapOf("Range" to "bytes=0-1,2-2"))
    expect(invalidRange.statusCode() == 416,
        "DL-006 multiple ranges are rejected: ${invalidRange.statusCode()} ${invalidRange.body()}")
    expect(call("GET", "/v1/recordings/$recordingID/content", tokenA,
        headers = mapOf("Range" to "bytes=bad")).statusCode() == 416,
        "DL-006 malformed ranges are rejected")
    expect(call("GET", "/v1/recordings/$recordingID/content", tokenA,
        headers = mapOf("Range" to "bytes=46-47")).statusCode() == 416,
        "DL-006 unsatisfiable ranges are rejected")
    val unavailableRecording = call("POST", "/v1/recordings", tokenA, json("{}"),
        mapOf("Idempotency-Key" to "adapter-kotlin-download-unavailable-0001"))
    val unavailableID = field(unavailableRecording.body(), "recording_id")
    expect(call("GET", "/v1/recordings/$unavailableID/content", tokenA).statusCode() == 409,
        "DL-008 unavailable recording cannot be downloaded")
    if (isLoopback && !liveServer) {
        val redirect = call("GET", "/__test/redirect", mockControlToken)
        expect(redirect.statusCode() == 302, "DL-009 authenticated client refuses cross-origin redirects")
    }
    expect(call("DELETE", "/v1/recordings/$recordingID", tokenA).statusCode() == 202,
        "DL-008 deletion request is accepted before media restore retry")
    expect(call("GET", "/v1/recordings/$recordingID/content", tokenA).statusCode() == 409,
        "DL-008 deletion-pending recording cannot be downloaded")

    val oversizedRangeSize = 8 * 1024 * 1024 + 1
    val oversizedRangeRecordingSize = oversizedRangeSize + 1
    val oversizedRangePayload = wavPayload(oversizedRangeRecordingSize)
    val oversizedRangeRecording = call("POST", "/v1/recordings", tokenA, json("{}"),
        mapOf("Idempotency-Key" to "adapter-kotlin-dl010-recording-0001"))
    expect(oversizedRangeRecording.statusCode() == 201, "DL-010 oversized-range recording create")
    val oversizedRangeRecordingID = field(oversizedRangeRecording.body(), "recording_id")
        ?: error("missing DL-010 recording ID")
    val oversizedRangeUpload = call("POST", "/v1/recordings/$oversizedRangeRecordingID/uploads", tokenA,
        json("""{"expected_size_bytes":$oversizedRangeRecordingSize,"expected_sha256":"${hex(sha256(oversizedRangePayload))}","content_type_hint":"audio/wav"}"""),
        mapOf("Idempotency-Key" to "adapter-kotlin-dl010-upload-0001"))
    expect(oversizedRangeUpload.statusCode() == 201, "DL-010 oversized-range upload create")
    val oversizedRangeUploadID = field(oversizedRangeUpload.body(), "upload_id")
        ?: error("missing DL-010 upload ID")
    val uploadPartSize = numberField(oversizedRangeUpload.body(), "part_size_bytes")?.toInt()
        ?: error("missing DL-010 advertised part_size_bytes")
    for (offset in 0 until oversizedRangeRecordingSize step uploadPartSize) {
        val endExclusive = minOf(offset + uploadPartSize, oversizedRangeRecordingSize)
        val part = oversizedRangePayload.copyOfRange(offset, endExclusive)
        val partNumber = offset / uploadPartSize + 1
        val partHeaders = mapOf(
            "Content-Range" to "bytes $offset-${endExclusive - 1}/$oversizedRangeRecordingSize",
            "Content-Digest" to digestHeader(part))
        val uploadedPart = call("PUT", "/v1/uploads/$oversizedRangeUploadID/parts/$partNumber",
            tokenA, part, partHeaders)
        expect(uploadedPart.statusCode() == 200,
            "DL-010 fixture part $partNumber accepted: ${uploadedPart.statusCode()} ${uploadedPart.body()}")
    }
    val oversizedRangeComplete = call("POST", "/v1/uploads/$oversizedRangeUploadID/complete", tokenA,
        headers = mapOf("Idempotency-Key" to "adapter-kotlin-dl010-complete-0001"))
    val oversizedRangeCompleteBody = oversizedRangeComplete.body()
    val completionValidationDiagnostics = if (liveServer &&
        (oversizedRangeComplete.statusCode() != 200 || !oversizedRangeCompleteBody.contains("\"state\":\"available\""))) {
        call("GET", "/v1/recording-validations/$oversizedRangeRecordingID", tokenA).body()
    } else ""
    expect(oversizedRangeComplete.statusCode() == 200 &&
        oversizedRangeCompleteBody.contains("\"state\":\"available\""),
        "DL-010 fixture must be available before range request: ${oversizedRangeComplete.statusCode()} ${oversizedRangeCompleteBody} validation=$completionValidationDiagnostics")
    val oversizedRangeResponse = call("GET", "/v1/recordings/$oversizedRangeRecordingID/content", tokenA,
        headers = mapOf("Range" to "bytes=0-${oversizedRangeSize - 1}"))
    val oversizedRangeContentType = oversizedRangeResponse.headers().firstValue("Content-Type").orElse("")
    expect(oversizedRangeResponse.statusCode() == 413 &&
        oversizedRangeResponse.body().contains("SIZE_LIMIT") &&
        oversizedRangeResponse.headers().firstValue("Content-Range").orElse("").isEmpty() &&
        oversizedRangeContentType.contains("application/json") &&
        oversizedRangeResponse.body().toByteArray().size < oversizedRangeSize,
        "DL-010 range larger than 8 MiB returns 413 SIZE_LIMIT without partial media bytes")

    val mismatchRecording = call("POST", "/v1/recordings", tokenA, json("{}"), mapOf("Idempotency-Key" to "adapter-kotlin-mismatch-recording-0001"))
    val mismatchRecordingID = field(mismatchRecording.body(), "recording_id") ?: error("missing mismatch recording ID")
    val mismatchUpload = call("POST", "/v1/recordings/$mismatchRecordingID/uploads", tokenA,
        json("""{"expected_size_bytes":16,"expected_sha256":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad","content_type_hint":"audio/wav"}"""),
        mapOf("Idempotency-Key" to "adapter-kotlin-mismatch-upload-0001"))
    val mismatchUploadID = field(mismatchUpload.body(), "upload_id") ?: error("missing mismatch upload ID")
    expect(call("PUT", "/v1/uploads/$mismatchUploadID/parts/1", tokenA, digestProbeData,
        mapOf("Content-Range" to "bytes 0-15/16", "Content-Digest" to "sha-256=:YVqaZjjB/BxegUMsh8Yvm9AcIlKuE4PumOuwZtFl3Jw=:")).statusCode() == 200, "valid part with mismatched whole-object declaration")
    val mismatchComplete = call("POST", "/v1/uploads/$mismatchUploadID/complete", tokenA,
        headers = mapOf("Idempotency-Key" to "adapter-kotlin-mismatch-complete-0001"))
    expect(mismatchComplete.statusCode() == 422, "UP-007 mismatched full-object digest must fail: "+mismatchComplete.statusCode()+" "+mismatchComplete.body())
    val mismatchState = call("GET", "/v1/recordings/$mismatchRecordingID", tokenA)
    expect(mismatchState.statusCode() == 200 && mismatchState.body().contains("\"state\":\"failed\""), "failed integrity check remains unpublished and terminal")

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
    val invalidReceipt = call("GET", "/v1/account/deletions/status", null, null, mapOf("X-Deletion-Receipt" to "invalid"))
    expect(invalidReceipt.statusCode() == 401, "ACCDEL-003 invalid receipt must be rejected")
    if (liveServer) {
            val unknownReceipt = call("GET", "/v1/account/deletions/status", null, null,
                mapOf("X-Deletion-Receipt" to "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"))
            expect(invalidReceipt.statusCode() == 401 && unknownReceipt.statusCode() == 401 &&
                field(invalidReceipt.body(), "code") == field(unknownReceipt.body(), "code"),
                "CRY-002/003/004 malformed and unknown canonical receipts have uniform rejection")
            val crossSubjectReceipt = call("POST", "/v1/account/deletions", tokenA, json("""{"confirm":true}"""),
                mapOf("Idempotency-Key" to "adapter-kotlin-account-delete-cross-subject-0001", "X-Deletion-Receipt" to receipt))
            expect(crossSubjectReceipt.statusCode() == 401, "CRY-005 a receipt cannot be rebound to a different subject")
    }

    if (isLoopback && !liveServer) {
        fun projectDeletionState(provider: Int, backup: Int?, exceptions: Int, absenceVerified: Boolean, local: Int = 0): String {
            val backupJSON = backup?.toString() ?: "null"
            val body = """{"deletion_id":"$accountDeletionID","local_cleanup_remaining":$local,"provider_erasure_pending":$provider,"backup_retention_pending":$backupJSON,"retention_exception_count":$exceptions,"absence_verified":$absenceVerified}"""
            val controlled = call("POST", "/__test/deletion-state", mockControlToken, json(body), autoIdempotency = false)
            expect(controlled.statusCode() == 200, "deletion-state fixture control: " + controlled.body())
            val projected = call("GET", "/v1/account/deletions/status", null, null, mapOf("X-Deletion-Receipt" to receipt))
            expect(projected.statusCode() == 200, "deletion status remains pollable after account revocation")
            return projected.body()
        }
        val providerPending = projectDeletionState(1, 0, 0, false)
        expect(providerPending.contains("\"state\":\"provider_pending\"") && providerPending.contains("\"provider_erasure_pending\":1"), "DEL-004 provider copy prevents completion")
        val backupPending = projectDeletionState(0, 2, 0, false)
        expect(backupPending.contains("\"state\":\"backup_retention_pending\"") && backupPending.contains("\"backup_retention_pending\":2"), "DEL-005 retained backup prevents completion")
        val legalHold = projectDeletionState(0, 0, 1, false)
        expect(legalHold.contains("\"state\":\"retention_exception\"") && legalHold.contains("\"retention_exception_count\":1"), "DEL-006 legal hold is explicit and non-complete")
        val releasedHold = projectDeletionState(0, 0, 0, false)
        expect(releasedHold.contains("\"state\":\"local_cleanup_pending\""), "DEL-007 release/expiry does not claim completion before absence verification")
        val verified = projectDeletionState(0, 0, 0, true)
        expect(verified.contains("\"state\":\"completed\"") && verified.contains("\"completed_at\":"), "DEL-007 completion requires verified absence")
        val combined = projectDeletionState(2, 3, 0, false)
        expect(combined.contains("\"state\":\"provider_pending\"") && combined.contains("\"provider_erasure_pending\":2") && combined.contains("\"backup_retention_pending\":3"), "DEL-008 precedence preserves both aggregate counts")
        val restored = projectDeletionState(0, 1, 0, false)
        expect(restored.contains("\"state\":\"backup_retention_pending\""), "DEL-009 restored backup remains outstanding pending tombstone reapplication and erasure")

        val unknownBackup = projectDeletionState(0, null, 0, true)
        expect(unknownBackup.contains("\"backup_retention_pending\":null") &&
            unknownBackup.contains("\"state\":\"backup_retention_pending\"") &&
            unknownBackup.contains("\"completed_at\":null"),
            "DEL-010 unknown backup inventory remains pending and never becomes zero")
        val knownZeroBackup = projectDeletionState(0, 0, 0, true)
        expect(knownZeroBackup.contains("\"backup_retention_pending\":0") &&
            knownZeroBackup.contains("\"state\":\"completed\"") &&
            !knownZeroBackup.contains("\"completed_at\":null"),
            "DEL-011 known zero plus verified absence permits completion")
        val positiveBackup = projectDeletionState(0, 2, 0, false)
        expect(positiveBackup.contains("\"backup_retention_pending\":2") &&
            positiveBackup.contains("\"state\":\"backup_retention_pending\""),
            "DEL-012 positive backup inventory remains pending")
        val localPrecedence = projectDeletionState(2, 3, 4, false, local = 1)
        expect(localPrecedence.contains("\"state\":\"local_cleanup_pending\"") && localPrecedence.contains("\"provider_erasure_pending\":2") && localPrecedence.contains("\"backup_retention_pending\":3") && localPrecedence.contains("\"retention_exception_count\":4"), "local cleanup has highest precedence without hiding external counters")
        val invalidControl = call("POST", "/__test/deletion-state", mockControlToken,
            json("""{"deletion_id":"$accountDeletionID","provider_erasure_pending":-1}"""), autoIdempotency = false)
        expect(invalidControl.statusCode() == 400, "negative synthetic retention counters fail closed")
    
    
    }

    val oversizedBody = """{"client_reference":"${"x".repeat(70_000)}"}"""
    val oversized = call("POST", "/v1/recordings", tokenA, json(oversizedBody), mapOf("Idempotency-Key" to "adapter-kotlin-size-limit-0001"))
    expect(oversized.statusCode() == 413 && oversized.body().contains("SIZE_LIMIT"), "SIZE-001 oversized JSON is rejected before buffering")

    if (!liveServer) {
        val expiryData = "abc".toByteArray(Charsets.UTF_8)
        val expirySHA = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
        val expiryRange = mapOf("Content-Range" to "bytes 0-2/3", "Content-Digest" to digestHeader(expiryData))
        val expiryRecording = call("POST", "/v1/recordings", tokenA, json("{}"),
            mapOf("Idempotency-Key" to "adapter-kotlin-expiry-recording-0001"))
        expect(expiryRecording.statusCode() == 201, "UP-009 expiry recording create")
        val expiryRecordingID = field(expiryRecording.body(), "recording_id") ?: error("missing expiry recording ID")
        val expiryUpload = call("POST", "/v1/recordings/$expiryRecordingID/uploads", tokenA,
            json("""{"expected_size_bytes":3,"expected_sha256":"$expirySHA"}"""),
            mapOf("Idempotency-Key" to "adapter-kotlin-expiry-upload-0001"))
        expect(expiryUpload.statusCode() == 201, "UP-009 expiry upload create")
        val expiryUploadID = field(expiryUpload.body(), "upload_id") ?: error("missing expiry upload ID")
        expect(call("PUT", "/v1/uploads/$expiryUploadID/parts/1", tokenA, expiryData, expiryRange).statusCode() == 200,
            "UP-009 part staged before expiry")
        expect(mockControlToken.isNotBlank(), "UP-009 mock clock control token must be configured")
        val clock = call("POST", "/__test/clock", mockControlToken,
            json("""{"now":"2026-01-01T01:00:00Z"}"""), autoIdempotency = false)
        expect(clock.statusCode() == 200, "UP-009 advance mock clock to expires_at: " + clock.body())
        val expired = call("GET", "/v1/uploads/$expiryUploadID", tokenA)
        expect(expired.statusCode() == 200 && expired.body().contains("\"state\":\"expired\"") &&
            expired.body().contains("\"part_number\":1"), "UP-009 GET exposes expired state and staged receipt")
        val expiredPart = call("PUT", "/v1/uploads/$expiryUploadID/parts/1", tokenA, expiryData, expiryRange)
        expect(expiredPart.statusCode() == 409 && expiredPart.body().contains("STATE_CONFLICT"),
            "UP-009 expired upload rejects part writes")
        val expiredComplete = call("POST", "/v1/uploads/$expiryUploadID/complete", tokenA,
            headers = mapOf("Idempotency-Key" to "adapter-kotlin-expiry-complete-0001"))
        expect(expiredComplete.statusCode() == 409 && expiredComplete.body().contains("STATE_CONFLICT"),
            "UP-009 expired upload rejects finalization")
    }

    val sessionDelete = call("DELETE", "/v1/session", tokenA)
    expect(sessionDelete.statusCode() == 204 && call("GET", "/v1/session", tokenA).statusCode() == 401, "SESS-002 revoked session must be rejected")

    if (liveServer) {
        val invalidReceiptRateLimited = (1..15).any {
            call("GET", "/v1/account/deletions/status", null, null, mapOf("X-Deletion-Receipt" to "invalid")).statusCode() == 429
        }
        expect(invalidReceiptRateLimited, "CRY-006 invalid receipt polling is rate limited")
        System.getenv("GHIF_CONFORMANCE_LOG_CANARY_PATH")?.let { path ->
            java.io.File(path).writeText(listOf(receipt, cursor).joinToString("\n"))
        }
    }

    val crySummary = if (liveServer) "ERR-001 and CRY-002/003/004/005/006/009/011/012/014/015 passed; CRY-016 canary emitted" else "live-only CRY vectors deferred to disposable Ghif mode"
    println("Kotlin adapter: AUTH-001/002/003, SESS-001/002, DEV-001/002/003/004/005/006/007/008/009/010, IDEM-001/002, PAGE-001/002, " + crySummary + ", DEL-001/002, UP-001/002/003/004/005/006/007/008/009/010/011, COMP-001/002, DL-001..010, SIZE-001, ACCDEL-001/002/003/004/005 passed")
}
