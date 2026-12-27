package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.hub.answerWith
import expo.modules.tsynapsenative.hub.timestamp
import okhttp3.Call
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.io.IOException
import java.net.Proxy
import java.util.concurrent.TimeUnit

private const val LONGEST_ANSWER = 64L * 1024
private const val ANY_MEDIA_TYPE = "application/octet-stream"
private const val OFFSET = "Upload-Offset"
private const val TAKEN = "taken"
private const val CLOSED = "closed"
private const val GROUP = "body.group"
private const val SHELF = "body.shelf"

internal const val RECEIVER = "Upload-Receiver"

private val jsonType = "application/json".toMediaType()
private val pictureType = "image/jpeg".toMediaType()
private val mediaTypeShape = Regex("""^[\w!#$&^.+-]+/[\w!#$&^.+-]+$""")

internal data class Limits(
  val connect: Long = 10_000,
  val answer: Long = 20_000,
  val silence: Long = 30_000,
  val chunkAnswer: Long = 90_000,
)

internal data class Peer(val url: String, val senderKey: String? = null, val receiverKey: String? = null) {
  override fun toString() = "Peer($url)"
}

internal data class Upload(val id: String, val received: Long, val mostPerChunk: Long, val expiresAt: String?)

internal data class Introduction(val computer: Peer, val uploadId: String, val isShelved: Boolean = false)

internal data class OfferTerms(val recipientAddress: String, val fetchKey: String, val proofKey: String) {
  override fun toString() = "OfferTerms($recipientAddress)"
}

internal data class Offer(
  val id: String,
  val isTaken: Boolean = false,
  val isRefused: Boolean = false,
  val isClosed: Boolean = false,
  val terms: OfferTerms? = null,
)

internal data class Shelf(val kind: String, val takenAt: Long)

internal class FileApi(tailnetGuard: TailnetGuard, limits: Limits = Limits()) {
  private val client = OkHttpClient.Builder()
    .followRedirects(false)
    .proxy(Proxy.NO_PROXY)
    .connectTimeout(limits.connect, TimeUnit.MILLISECONDS)
    .readTimeout(limits.answer, TimeUnit.MILLISECONDS)
    .writeTimeout(limits.silence, TimeUnit.MILLISECONDS)
    .callTimeout(limits.answer, TimeUnit.MILLISECONDS)
    .addNetworkInterceptor(tailnetGuard)
    .build()
  private val sending = client.newBuilder()
    .callTimeout(0, TimeUnit.MILLISECONDS)
    .readTimeout(limits.chunkAnswer, TimeUnit.MILLISECONDS)
    .build()
  private val receiving = client.newBuilder()
    .callTimeout(0, TimeUnit.MILLISECONDS)
    .readTimeout(limits.silence, TimeUnit.MILLISECONDS)
    .build()

  fun forgetConnections() = client.connectionPool.evictAll()

  suspend fun create(transfer: Transfer): Upload = withGroup(transfer) { group ->
    val body = JSONObject()
      .put("name", transfer.name)
      .put("sizeBytes", transfer.size)
      .put("mediaType", mediaTypeOf(transfer))
      .putOpt("sha256", transfer.sha256)
      .putOpt("keepSeconds", transfer.keepSeconds)
      .putOpt("recipientId", transfer.recipient?.id)
      .putOpt("group", group)
    client.ask(Peer(transfer.hubUrl), "uploads") {
      transfer.idempotencyKey?.let { header("Idempotency-Key", it) }
      post(body.toString().toRequestBody(jsonType))
    }.let(::readUpload)
  }

  suspend fun find(peer: Peer, uploadId: String): Upload =
    client.ask(peer, "uploads", uploadId) { get() }.let(::readUpload)

  suspend fun append(peer: Peer, uploadId: String, offset: Long, piece: PieceBody): Long {
    val request = request(peer, "uploads", uploadId) { header(OFFSET, offset.toString()).patch(piece) }
    val reached = offset + piece.contentLength()
    return try {
      sending.newCall(request).answer(peer) { response ->
        if (response.header(OFFSET)?.toLongOrNull() != reached) {
          throw UnreachableException("the answer does not say that the whole chunk arrived")
        }
        reached
      }
    } catch (failure: TransferException) {
      throw piece.problemOfFile ?: failure
    }
  }

  suspend fun addThumbnail(peer: Peer, uploadId: String, picture: ByteArray) {
    val request = request(peer, "files", uploadId, "thumbnail") { put(picture.toRequestBody(pictureType)) }
    client.newCall(request).answer(peer) { }
  }

  suspend fun discard(peer: Peer, uploadId: String) {
    client.newCall(request(peer, "uploads", uploadId) { delete() }).answer(peer) { }
  }

  suspend fun introduce(
    transfer: Transfer,
    recipientId: String,
    key: String,
    sha256: String,
    shelf: Shelf? = null,
  ): Introduction = withGroup(transfer) { group ->
    val body = JSONObject()
      .put("recipientId", recipientId)
      .put("name", transfer.name)
      .put("sizeBytes", transfer.size)
      .put("sha256", sha256)
      .putOpt("group", group)
      .putOpt("shelf", shelf?.let { JSONObject().put("kind", it.kind).put("takenAt", timestamp(it.takenAt)) })
    client.ask(Peer(transfer.hubUrl), "upload-introductions") {
      header("Idempotency-Key", key).post(body.toString().toRequestBody(jsonType))
    }.reading {
      val computer = Peer(getString("computerUrl"), getString("senderKey"), getString("receiverKey"))
      Introduction(computer, getString("uploadId"), isShelved = optBoolean("shelved"))
    }
  }

  suspend fun offer(transfer: Transfer, port: Int): Offer =
    withGroup(transfer) { group ->
      val body = JSONObject()
        .putOpt("recipientId", transfer.recipient?.id)
        .put("name", transfer.name)
        .put("mediaType", mediaTypeOf(transfer))
        .put("sizeBytes", transfer.size)
        .putOpt("sha256", transfer.sha256)
        .put("port", port)
        .putOpt("group", group)
      client.ask(Peer(transfer.hubUrl), "file-offers") {
        transfer.directKey?.let { header("Idempotency-Key", it) }
        post(body.toString().toRequestBody(jsonType))
      }.let(::readOffer)
    }

  suspend fun renewOffer(hubUrl: String, offerId: String): Offer =
    client.ask(Peer(hubUrl), "file-offers", offerId, "renewals") { post(ByteArray(0).toRequestBody()) }.let(::readOffer)

  suspend fun withdrawOffer(hubUrl: String, offerId: String) {
    val hub = Peer(hubUrl)
    client.newCall(request(hub, "file-offers", offerId) { delete() }).answer(hub) { }
  }

  suspend fun <T> download(from: Peer, fileId: String, offset: Long, read: (Response) -> T): T =
    receive(from, offset, read, "files", fileId, "content") { header("Accept-Encoding", "identity") }

  suspend fun senderOf(hubUrl: String, fileId: String): Peer? = try {
    val source = client.ask(Peer(hubUrl), "file-offers", fileId) { get() }.optJSONObject("source")
    source?.reading { Peer(getString("url"), getString("fetchKey"), getString("proofKey")) }
  } catch (refused: RefusedException) {
    if (refused.isGone) null else throw refused
  }

  suspend fun <T> downloadProgram(
    hubUrl: String,
    name: String,
    sha256: String,
    offset: Long,
    read: (Response) -> T,
  ): T = receive(Peer(hubUrl), offset, read, "programs", name) {
    if (offset > 0) header("If-Range", "\"$sha256\"") else this
  }

  private suspend fun <T> receive(
    peer: Peer,
    offset: Long,
    read: (Response) -> T,
    vararg path: String,
    prepare: Request.Builder.() -> Request.Builder,
  ): T {
    val request = request(peer, *path) {
      if (offset > 0) header("Range", "bytes=$offset-")
      prepare().get()
    }
    return receiving.newCall(request).answer(peer) { response ->
      if (offset > 0 && response.header("Content-Range")?.startsWith("bytes $offset-") != true) {
        throw UnreachableException("the answer is not the part that was asked for")
      }
      read(response)
    }
  }

  private suspend fun <T> withGroup(transfer: Transfer, ask: suspend (JSONObject?) -> T): T {
    val group = transfer.group?.let {
      JSONObject().put("key", it.key).put("name", it.name).put("count", it.count).putOpt("folder", transfer.folder)
    }
    return try {
      ask(group)
    } catch (refused: RefusedException) {
      if (group == null || !refused.isAboutGroups) throw refused
      ask(null)
    }
  }

  private suspend fun OkHttpClient.ask(
    peer: Peer,
    vararg path: String,
    prepare: Request.Builder.() -> Request.Builder,
  ): JSONObject = newCall(request(peer, *path, prepare = prepare)).answer(peer) { response ->
    try {
      JSONObject(response.peekBody(LONGEST_ANSWER).string())
    } catch (failure: JSONException) {
      throw UnreachableException("the answer is not from a hub", IOException(failure))
    }
  }

  private fun request(peer: Peer, vararg path: String, prepare: Request.Builder.() -> Request.Builder): Request {
    val address = address(peer.url, path) ?: throw UnreachableException("the address is not valid")
    val request = Request.Builder().url(address)
    peer.senderKey?.let { request.header("Authorization", "Bearer $it") }
    return request.prepare().build()
  }

  private fun address(url: String, path: Array<out String>): HttpUrl? {
    val address = url.toHttpUrlOrNull()?.newBuilder()?.addPathSegments("api/v1") ?: return null
    path.forEach { address.addPathSegment(it) }
    return address.build()
  }

  private suspend fun <T> Call.answer(peer: Peer, read: (Response) -> T): T = try {
    answerWith { response ->
      if (peer.receiverKey != null && response.header(RECEIVER) != peer.receiverKey) throw AnotherComputerException()
      if (!response.isSuccessful) throw refusal(response)
      read(response)
    }
  } catch (known: TransferException) {
    throw known
  } catch (failure: IOException) {
    throw UnreachableException("no answer", failure)
  }

  private fun refusal(response: Response): IOException {
    val type = response.body?.contentType()?.let { "${it.type}/${it.subtype}" }
    if (type != "application/problem+json") return UnreachableException("something else answers with ${response.code}")
    val problem = runCatching { JSONObject(response.peekBody(LONGEST_ANSWER).string()) }.getOrDefault(JSONObject())
    val errors = problem.optJSONArray("errors") ?: JSONArray()
    val places = List(errors.length()) { errors.optJSONObject(it)?.optString("location") }
    return RefusedException(
      status = response.code,
      detail = problem.optString("detail").ifBlank { problem.optString("title") }.ifBlank { null },
      offset = response.header(OFFSET)?.toLongOrNull(),
      isAboutTheRequest = places.isNotEmpty(),
      isAboutGroups = GROUP in places,
      isAboutShelves = SHELF in places,
    )
  }

  private fun mediaTypeOf(transfer: Transfer): String =
    transfer.mediaType?.takeIf(mediaTypeShape::matches) ?: ANY_MEDIA_TYPE

  private fun readOffer(answer: JSONObject): Offer = answer.reading {
    val address = optString("recipientAddress").ifBlank { null }
    Offer(
      id = getString("id"),
      isTaken = getString("state") == TAKEN,
      isRefused = has("problem"),
      isClosed = getString("state") == CLOSED && !has("problem"),
      terms = address?.let { OfferTerms(it, getString("fetchKey"), getString("proofKey")) },
    )
  }

  private fun readUpload(answer: JSONObject): Upload = answer.reading {
    Upload(
      id = getString("id"),
      received = getLong("receivedBytes"),
      mostPerChunk = getLong("maxChunkBytes"),
      expiresAt = optString("expiresAt").ifBlank { null },
    )
  }

  private fun <T> JSONObject.reading(read: JSONObject.() -> T): T = try {
    read()
  } catch (failure: JSONException) {
    throw UnreachableException("the answer is not complete", IOException(failure))
  }
}
