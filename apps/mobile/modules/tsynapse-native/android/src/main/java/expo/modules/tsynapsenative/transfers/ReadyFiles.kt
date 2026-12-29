package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.logFailure
import org.apache.hc.core5.http.ClassicHttpRequest
import org.apache.hc.core5.http.HttpHeaders
import org.apache.hc.core5.http.HttpStatus
import org.apache.hc.core5.http.Method
import org.apache.hc.core5.http.io.HttpServerRequestHandler.ResponseTrigger
import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.util.concurrent.ConcurrentHashMap

private const val BEARER = "Bearer "

internal class ReadyFiles(
  private val listen: (InetAddress) -> ServerSocket = ::listenAt,
  private val ownAddress: () -> InetAddress?,
) {
  private val files = ConcurrentHashMap<String, ReadyFile>()
  private val fetchers = ConcurrentHashMap<String, Fetcher>()
  private val users = HashMap<FileDoor, Int>()
  private var door: FileDoor? = null

  fun fetcher(recipientId: String): Fetcher = fetchers.getOrPut(recipientId, ::Fetcher)

  @Synchronized
  fun openDoor(): FileDoor? {
    val address = ownAddress() ?: return null
    val open = door?.takeIf { it.isOpen && it.address == address } ?: openAt(address) ?: return null
    door = open
    users.merge(open, 1, Int::plus)
    return open
  }

  @Synchronized
  fun leave(open: FileDoor) {
    if (users.computeIfPresent(open) { _, here -> (here - 1).takeIf { it > 0 } } != null) return
    open.close()
    if (door === open) door = null
  }

  fun isStillAt(open: FileDoor): Boolean = open.isOpen && ownAddress().let { it == null || it == open.address }

  fun put(id: String, file: ReadyFile) {
    files[pathOf(id)] = file
  }

  fun remove(id: String) {
    files.remove(pathOf(id))?.hangUp()
  }

  private fun openAt(address: InetAddress): FileDoor? = try {
    FileDoor(listen(address), mayEnter = ::isExpected) { request, trigger, visitor ->
      answer(request, trigger, visitor, address)
    }
  } catch (failure: IOException) {
    logFailure("opening a port for a phone", failure)
    null
  }

  private fun isExpected(address: InetAddress) = files.values.any { it.mayFetch(address.hostAddress) }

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
