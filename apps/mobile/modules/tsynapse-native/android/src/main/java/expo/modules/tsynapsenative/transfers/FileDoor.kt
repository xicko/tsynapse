package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.logFailure
import okio.AsyncTimeout
import org.apache.hc.core5.http.ClassicHttpRequest
import org.apache.hc.core5.http.ConnectionReuseStrategy
import org.apache.hc.core5.http.HttpException
import org.apache.hc.core5.http.URIScheme
import org.apache.hc.core5.http.config.Http1Config
import org.apache.hc.core5.http.impl.io.DefaultBHttpServerConnection
import org.apache.hc.core5.http.impl.io.HttpService
import org.apache.hc.core5.http.io.HttpServerRequestHandler.ResponseTrigger
import org.apache.hc.core5.http.protocol.DefaultHttpProcessor
import org.apache.hc.core5.http.protocol.HttpCoreContext
import org.apache.hc.core5.http.protocol.RequestConformance
import org.apache.hc.core5.http.protocol.RequestValidateHost
import org.apache.hc.core5.http.protocol.ResponseConformance
import org.apache.hc.core5.http.protocol.ResponseConnControl
import org.apache.hc.core5.http.protocol.ResponseContent
import org.apache.hc.core5.http.protocol.ResponseDate
import org.apache.hc.core5.http.protocol.ResponseServer
import org.apache.hc.core5.io.CloseMode
import java.io.Closeable
import java.io.IOException
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.Executors
import java.util.concurrent.RejectedExecutionException
import java.util.concurrent.TimeUnit

private const val MOST_CONNECTIONS = 16
private const val MOST_FROM_ONE = 6
private const val HEAD_TIMEOUT = 10_000
private const val LONGEST_LINE = 8 shl 10
private const val MOST_HEADERS = 64

private val untilClosedHere = ConnectionReuseStrategy { _, _, _ -> true }

private val manners = DefaultHttpProcessor(
  listOf(RequestValidateHost.INSTANCE, RequestConformance.INSTANCE),
  listOf(
    ResponseConformance.INSTANCE,
    ResponseDate.INSTANCE,
    ResponseServer("tsynapse"),
    ResponseContent.INSTANCE,
    ResponseConnControl.INSTANCE,
  ),
)

internal typealias Visitor = DefaultBHttpServerConnection

private class HeadDeadline(private val socket: Socket, millis: Int) : AsyncTimeout() {
  init {
    timeout(millis.toLong(), TimeUnit.MILLISECONDS)
  }

  override fun timedOut() = socket.close()
}

internal fun listenAt(address: InetAddress) = ServerSocket(0, MOST_CONNECTIONS, address)

internal class FileDoor(
  private val listener: ServerSocket,
  private val mayEnter: (InetAddress) -> Boolean,
  private val headTimeout: Int = HEAD_TIMEOUT,
  private val answer: (ClassicHttpRequest, ResponseTrigger, Visitor) -> Unit,
) : Closeable {
  private val visitors = ConcurrentHashMap.newKeySet<Visitor>()
  private val inside = ConcurrentHashMap<InetAddress, Int>()
  private val threads = Executors.newCachedThreadPool()
  private val limits = Http1Config.custom().setMaxLineLength(LONGEST_LINE).setMaxHeaderCount(MOST_HEADERS).build()

  val address: InetAddress = listener.inetAddress
  val port: Int = listener.localPort

  val isOpen: Boolean
    get() = !listener.isClosed

  init {
    threads.execute(::listen)
  }

  override fun close() {
    listener.close()
    threads.shutdown()
    visitors.forEach { it.close(CloseMode.IMMEDIATE) }
  }

  private fun listen() {
    try {
      while (true) welcome(listener.accept())
    } catch (failure: IOException) {
      if (!isOpen) return
      logFailure("listening for a phone", failure)
      listener.close()
    }
  }

  private fun welcome(socket: Socket) {
    val from = socket.inetAddress
    if (!mayEnter(from) || !hasRoomFor(from)) return socket.close()
    inside.merge(from, 1, Int::plus)
    try {
      threads.execute { serve(socket) }
    } catch (_: RejectedExecutionException) {
      leave(from)
      socket.close()
    }
  }

  private fun hasRoomFor(from: InetAddress) =
    inside.getOrDefault(from, 0) < MOST_FROM_ONE && inside.values.sum() < MOST_CONNECTIONS

  private fun leave(from: InetAddress) {
    inside.computeIfPresent(from) { _, here -> (here - 1).takeIf { it > 0 } }
  }

  private fun serve(socket: Socket) {
    val from = socket.inetAddress
    val visitor = Visitor(URIScheme.HTTP.id, limits)
    val head = HeadDeadline(socket, headTimeout)
    visitors += visitor
    try {
      socket.soTimeout = headTimeout
      socket.keepAlive = true
      visitor.bind(socket)
      head.enter()
      serviceFor(visitor, head).handleRequest(visitor, HttpCoreContext.create())
    } catch (failure: IOException) {
      logFailure("handing out a file", failure)
    } catch (failure: HttpException) {
      logFailure("understanding who wants a file", failure)
    } catch (failure: RuntimeException) {
      logFailure("answering who wants a file", failure)
    } finally {
      head.exit()
      visitor.close(CloseMode.GRACEFUL)
      visitors -= visitor
      leave(from)
    }
  }

  private fun serviceFor(visitor: Visitor, head: HeadDeadline) = HttpService(
    manners,
    { request, trigger, _ ->
      head.exit()
      answer(request, trigger, visitor)
    },
    limits,
    untilClosedHere,
    null,
  )
}
