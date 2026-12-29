package expo.modules.tsynapsenative.shell

internal object Pty {
  init {
    System.loadLibrary("tsynapse-pty")
  }

  external fun start(
    words: Array<String>,
    environment: Array<String>,
    directory: String,
    columns: Int,
    rows: Int,
  ): IntArray

  external fun waitFor(process: Int): Int

  external fun resize(master: Int, columns: Int, rows: Int)
}
