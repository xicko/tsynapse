package expo.modules.tsynapsenative.hub

import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.Response

internal const val PROBLEM = "application/problem+json"

internal fun addressOnHub(hubUrl: String, path: List<String>, query: Map<String, String> = emptyMap()): HttpUrl? {
  val address = hubUrl.toHttpUrlOrNull()?.newBuilder()?.addPathSegments("api/v1") ?: return null
  path.forEach { address.addPathSegment(it) }
  query.forEach { (name, value) -> address.addQueryParameter(name, value) }
  return address.build()
}

internal val Response.mediaType: String?
  get() = body?.contentType()?.let { "${it.type}/${it.subtype}" }
