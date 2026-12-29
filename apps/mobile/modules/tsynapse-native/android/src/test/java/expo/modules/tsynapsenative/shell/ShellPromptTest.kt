package expo.modules.tsynapsenative.shell

import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

class ShellPromptTest {
  @get:Rule
  val folder = TemporaryFolder()

  @Test
  fun `writes its start file again when it was changed`() {
    val file = File(shortPrompt(folder.root).getValue("ENV"))
    val whole = file.readText()
    file.writeText("PS1=")
    shortPrompt(folder.root)
    assertEquals(whole, file.readText())
  }

  @Test
  fun `leaves the prompt to Android when nothing can be written`() {
    assertEquals(emptyMap<String, String>(), shortPrompt(File(folder.root, "missing")))
  }
}
