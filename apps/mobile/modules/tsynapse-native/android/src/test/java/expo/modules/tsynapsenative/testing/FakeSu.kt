package expo.modules.tsynapsenative.testing

import java.io.File

internal class FakeSu(private val folder: File) {
  private val su = File(folder, "su")
  private val calls = File(folder, "calls")

  val searchPath: String
    get() = "/no/such/folder:${folder.path}"

  val commands: List<String>
    get() = if (calls.exists()) calls.readLines() else emptyList()

  fun answers(vararg lines: String) = does(
    """
    echo "${'$'}2" >>'${calls.path}'
    cat >/dev/null
    ${lines.joinToString("\n") { "echo '$it'" }}
    """.trimIndent()
  )

  fun does(script: String) {
    su.writeText("#!/bin/sh\n$script\n")
    su.setExecutable(true)
  }

  fun file(name: String) = File(folder, name)

  companion object {
    const val AS_ROOT = """[ "$1" = -c ] && exec /bin/sh -c "$2""""
  }
}
