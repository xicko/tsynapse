package expo.modules.tsynapsenative.wireless

import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Test

class ShellWordsTest {
  private fun wordsSeenBy(command: String): List<String> {
    val process = ProcessBuilder("/bin/sh", "-c", command).redirectErrorStream(true).start()
    return process.inputStream.bufferedReader().readText().split('\u0000').dropLast(1)
  }

  @Test
  fun `the shell passes every word on as it was`() {
    val words = listOf(
      "plain",
      "",
      " two  words ",
      "it's",
      "'",
      "''",
      "'; reboot; '",
      "'\\''",
      "\\",
      "\\'",
      "\"quoted\"",
      "$(reboot)",
      "`reboot`",
      "\$PATH \${PATH}",
      "a; b && c || d | e & f",
      "> /data/file < /dev/null",
      "* ? [a-z] ~ {a,b}",
      "# not a comment",
      "first line\nsecond line\n",
      "\ttab\r",
      "-n",
      "!history",
      "naïve 日本語 🙂",
    )
    assertEquals(words, wordsSeenBy(shellCommand(listOf("printf", "%s\\0") + words)))
  }

  @Test
  fun `a null character does not cut a word short`() {
    assertThrows(IllegalArgumentException::class.java) { shellCommand(listOf("a\u0000b")) }
  }
}
