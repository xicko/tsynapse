package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.logFailure
import org.apache.hc.core5.http.ClassicHttpRequest
import org.apache.hc.core5.http.ConnectionReuseStrategy
import org.apache.hc.core5.http.HttpException
import org.apache.hc.core5.http.URIScheme
import org.apache.hc.core5.http.config.Http1Config
import org.apache.hc.core5.http.impl.HttpProcessors
import org.apache.hc.core5.http.impl.io.DefaultBHttpServerConnection
import org.apache.hc.core5.http.impl.io.HttpService
import org.apache.hc.core5.http.io.HttpServerRequestHandler.ResponseTrigger
import org.apache.hc.core5.http.protocol.HttpCoreContext
import org.apache.hc.core5.io.CloseMode
import java.io.Closeable
import java.io.IOException
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.Executors
import java.util.concurrent.RejectedExecutionException

private const val MOST_CONNECTIONS = 16
private const val HEAD_TIMEOUT = 10_000
private const val LONGEST_LINE = 8 shl 10
private const val MOST_HEADERS = 64

private val untilClosedHere = ConnectionReuseStrategy { _, _, _ -> true }

internal typealias Visitor = DefaultBHttpServerConnection

internal class FileDoor(
  address: InetAddress,
  private val mayEnter: (InetAddress) -> Boolean,
  private val answer: (ClassicHttpRequest, ResponseTrigger, Visitor) -> Unit,
) : Closeable {
  private val listener = ServerSocket(0, MOST_CONNECTIONS, address)
  private val visitors = ConcurrentHashMap.newKeySet<Visitor>()
  private val threads = Executors.newCachedThreadPool()
  private val limits = Http1Config.custom().setMaxLineLength(LONGEST_LINE).setMaxHeaderCount(MOST_HEADERS).build()

  val port: Int = listener.localPort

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
      if (!listener.isClosed) logFailure("listening for a phone", failure)
    }
  }

  private fun welcome(socket: Socket) {
    if (!mayEnter(socket.inetAddress) || visitors.size >= MOST_CONNECTIONS) return socket.close()
    try {
      threads.execute { serve(socket) }
    } catch (_: RejectedExecutionException) {
      socket.close()
    }
  }

  private fun serve(socket: Socket) {
    val visitor = Visitor(URIScheme.HTTP.id, limits)
    visitors += visitor
    try {
      socket.soTimeout = HEAD_TIMEOUT
      socket.keepAlive = true
      visitor.bind(socket)
      serviceFor(visitor).handleRequest(visitor, HttpCoreContext.create())
    } catch (failure: IOException) {
      logFailure("handing out a file", failure)
    } catch (failure: HttpException) {
      logFailure("understanding who wants a file", failure)
    } catch (failure: RuntimeException) {
      logFailure("answering who wants a file", failure)
    } finally {
      visitor.close(CloseMode.GRACEFUL)
      visitors -= visitor
    }
  }

  private fun serviceFor(visitor: Visitor) = HttpService(
    HttpProcessors.server("tsynapse"),
    { request, trigger, _ -> answer(request, trigger, visitor) },
    limits,
    untilClosedHere,
    null,
  )
}
