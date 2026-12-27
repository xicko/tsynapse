package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.documents.ContentReader
import expo.modules.tsynapsenative.logFailure
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.update
import org.apache.hc.core5.http.ClassicHttpRequest
import org.apache.hc.core5.http.ClassicHttpResponse
import org.apache.hc.core5.http.ContentType
import org.apache.hc.core5.http.HeaderElements
import org.apache.hc.core5.http.HttpHeaders
import org.apache.hc.core5.http.HttpStatus
import org.apache.hc.core5.http.Method
import org.apache.hc.core5.http.io.HttpServerRequestHandler.ResponseTrigger
import org.apache.hc.core5.http.io.entity.AbstractHttpEntity
import org.apache.hc.core5.http.io.entity.StringEntity
import org.apache.hc.core5.http.message.BasicClassicHttpResponse
import org.apache.hc.core5.io.CloseMode
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.net.InetAddress
import java.net.InetSocketAddress
import java.security.MessageDigest
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicReference
import kotlin.time.ComparableTimeMark
import kotlin.time.Duration
import kotlin.time.TimeSource

private const val HANDING_BUFFER = 256 shl 10
private const val BEARER = "Bearer "

private val wantedPart = Regex("""^bytes=(\d{1,18})-$""")
private val problemType = ContentType.create("application/problem+json")

internal class Fetcher {
  val movedAt = MutableStateFlow<ComparableTimeMark?>(null)

  @Volatile
  var missedAt: ComparableTimeMark? = null
}

internal data class Visits(val begun: Int = 0, val ended: Int = 0)

internal class ReadyFile(
  val size: Long,
  val fetcher: Fetcher,
  private val sha256: String,
  @Volatile var terms: OfferTerms,
  private val open: () -> ContentReader,
  private val mayGoOn: () -> Boolean,
  private val progressed: (Long) -> Unit,
) {
  val visits = MutableStateFlow(Visits())
  private val offeredAt: ComparableTimeMark = TimeSource.Monotonic.markNow()
  private val latest = AtomicReference<Visitor?>()

  @Volatile
  var reached = 0L
    private set

  fun quietIn(waits: OfferWaits): Duration {
    val movedAt = fetcher.movedAt.value
    return when {
      movedAt != null && reached == size -> waits.settles - movedAt.elapsedNow()
      fetcher.missedAt?.let { it.elapsedNow() < waits.absent } == true -> Duration.ZERO
      movedAt != null && movedAt > offeredAt -> waits.silent - movedAt.elapsedNow()
      else -> waits.comes - offeredAt.elapsedNow()
    }
  }

  fun asksAgainIn(waits: OfferWaits): Duration = when {
    visits.value.let { it.begun > it.ended } -> waits.seldom
    reached == size -> waits.soon
    else -> waits.later
  }

  fun isFor(address: String?, key: String): Boolean =
    terms.recipientAddress == address && MessageDigest.isEqual(terms.fetchKey.toByteArray(), key.toByteArray())

  fun hangUp() {
    latest.getAndSet(null)?.close(CloseMode.IMMEDIATE)
  }

  fun handOut(request: ClassicHttpRequest, trigger: ResponseTrigger, visitor: Visitor) {
    latest.getAndSet(visitor)?.close(CloseMode.IMMEDIATE)
    visits.update { it.copy(begun = it.begun + 1) }
    try {
      trigger.submitResponse(answerTo(request, visitor))
    } finally {
      latest.compareAndSet(visitor, null)
      visits.update { it.copy(ended = it.ended + 1) }
    }
  }

  private fun answerTo(request: ClassicHttpRequest, visitor: Visitor): ClassicHttpResponse {
    val offset = request.getFirstHeader(HttpHeaders.RANGE)?.value?.let(wantedPart::find)?.groupValues?.get(1)?.toLong() ?: 0
    val answer = when {
      offset == 0L -> answerWith(HttpStatus.SC_OK)

      offset < size -> answerWith(HttpStatus.SC_PARTIAL_CONTENT).apply {
        setHeader(HttpHeaders.CONTENT_RANGE, "bytes $offset-${size - 1}/$size")
      }

      else -> refusal(HttpStatus.SC_REQUESTED_RANGE_NOT_SATISFIABLE).apply {
        setHeader(HttpHeaders.CONTENT_RANGE, "bytes */$size")
      }
    }
    if (offset < size) answer.entity = HandedOut(offset, visitor)
    answer.setHeader(RECEIVER, terms.proofKey)
    answer.setHeader(HttpHeaders.ETAG, "\"$sha256\"")
    answer.setHeader(HttpHeaders.ACCEPT_RANGES, "bytes")
    answer.setHeader(HttpHeaders.CACHE_CONTROL, "no-store")
    return answer
  }

  private fun handed(offset: Long) {
    reached = offset
    fetcher.missedAt = null
    fetcher.movedAt.value = TimeSource.Monotonic.markNow()
    progressed(offset)
  }

  private inner class HandedOut(private val offset: Long, private val visitor: Visitor) :
    AbstractHttpEntity(ContentType.APPLICATION_OCTET_STREAM, null) {
    override fun getContentLength() = size - offset

    override fun isStreaming() = true

    override fun getContent(): InputStream = throw UnsupportedOperationException("the content is written, not read")

    override fun close() = Unit

    override fun writeTo(target: OutputStream) = open().use { content ->
      val buffer = ByteArray(minOf(size - offset, HANDING_BUFFER.toLong()).toInt())
      var position = offset
      while (position < size) {
        if (latest.get() !== visitor) throw IOException("a newer request took over")
        if (!mayGoOn()) throw WifiNeededException()
        val wanted = minOf(size - position, buffer.size.toLong()).toInt()
        if (content.read(position, buffer, wanted) != wanted) throw ChangedFileException()
        target.write(buffer, 0, wanted)
        position += wanted
        handed(position)
      }
    }
  }
}

internal class ReadyFiles(private val ownAddress: () -> InetAddress?) {
  private val files = ConcurrentHashMap<String, ReadyFile>()
  private val fetchers = ConcurrentHashMap<String, Fetcher>()
  private var door: FileDoor? = null
  private var users = 0

  fun fetcher(recipientId: String): Fetcher = fetchers.getOrPut(recipientId, ::Fetcher)

  @Synchronized
  fun openDoor(): Int? {
    val open = door ?: openAt(ownAddress() ?: return null) ?: return null
    door = open
    users += 1
    return open.port
  }

  @Synchronized
  fun leave() {
    users -= 1
    if (users > 0) return
    door?.close()
    door = null
  }

  fun put(id: String, file: ReadyFile) {
    files[pathOf(id)] = file
  }

  fun remove(id: String) {
    files.remove(pathOf(id))?.hangUp()
  }

  private fun openAt(address: InetAddress): FileDoor? = try {
    FileDoor(address, mayEnter = ::isExpected) { request, trigger, visitor -> answer(request, trigger, visitor, address) }
  } catch (failure: IOException) {
    logFailure("opening a port for a phone", failure)
    null
  }

  private fun isExpected(address: InetAddress) = files.values.any { it.terms.recipientAddress == address.hostAddress }

  private fun answer(request: ClassicHttpRequest, trigger: ResponseTrigger, visitor: Visitor, address: InetAddress) {
    val host = request.authority
    val isHere = host != null && host.hostName == address.hostAddress && host.port == visitor.port
    if (!isHere) return trigger.submitResponse(refusal(HttpStatus.SC_MISDIRECTED_REQUEST))
    val key = request.getFirstHeader(HttpHeaders.AUTHORIZATION)?.value?.takeIf { it.startsWith(BEARER) }?.removePrefix(BEARER)
    val file = files[request.path]?.takeIf { Method.GET.isSame(request.method) }
    val isWelcome = file != null && key != null && file.isFor(visitor.address, key)
    if (isWelcome) file.handOut(request, trigger, visitor) else trigger.submitResponse(refusal(HttpStatus.SC_NOT_FOUND))
  }

  private fun pathOf(id: String) = "/api/v1/files/$id/content"
}

private val Visitor.address: String?
  get() = (remoteAddress as? InetSocketAddress)?.address?.hostAddress

private val Visitor.port: Int?
  get() = (localAddress as? InetSocketAddress)?.port

private fun answerWith(status: Int) = BasicClassicHttpResponse(status).apply {
  setHeader(HttpHeaders.CONNECTION, HeaderElements.CLOSE)
}

private fun refusal(status: Int) = answerWith(status).apply {
  entity = StringEntity("""{"status":$status}""", problemType)
}
