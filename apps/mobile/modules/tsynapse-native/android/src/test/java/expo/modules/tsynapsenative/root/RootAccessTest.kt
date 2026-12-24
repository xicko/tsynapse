package expo.modules.tsynapsenative.root

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class RootAccessTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val database = ServiceDatabase(context)
  private val memory = RootMemory(database)
  private val su by lazy { FakeSu(folder.root) }
  private val access by lazy { access() }

  private fun access(questionMillis: Long = 20_000) = RootAccess(su.shell(questionMillis), memory)

  @After
  fun close() = database.close()

  @Test
  fun `nothing runs before the owner said yes`() = runBlocking {
    su.agrees()
    assertEquals(RootUse.OFF, access.use)
    assertEquals(RootAnswer.Refused, access.run(RootCommand.hello))
    assertEquals(0, su.timesAsked)
    assertEquals(RootUse.OFF, access.use)
  }

  @Test
  fun `one yes of the owner and one of Magisk are enough`() = runBlocking {
    su.agrees()
    assertEquals(RootResult.DONE, RootResult.of(access.ask()))
    assertTrue(access.isOn)
    assertTrue(access().isOn)
    access.run(RootCommand.hello)
    assertEquals(1, su.timesAsked)
  }

  @Test
  fun `stays off when Magisk refuses, says nothing or gives a shell without root`() = runBlocking {
    su.refuses()
    assertEquals(RootAnswer.Refused, access.ask())
    su.saysNothing()
    assertEquals(RootAnswer.Silence, access(questionMillis = 200).ask())
    su.agrees()
    su.knows("id", "echo 2000")
    assertEquals(RootAnswer.Refused, access().ask())
    assertEquals(RootUse.OFF, access.use)
  }

  @Test
  fun `a no in the background is not asked again until the owner does`() = runBlocking {
    su.agrees()
    access.ask()
    val later = access()
    su.refuses()
    assertEquals(RootAnswer.Refused, later.run(RootCommand.hello))
    assertEquals(RootUse.REFUSED, later.use)
    val asked = su.timesAsked
    repeat(3) { assertEquals(RootAnswer.Refused, later.run(RootCommand.hello)) }
    assertEquals(asked, su.timesAsked)
    su.agrees()
    assertEquals(RootResult.DONE, RootResult.of(later.ask()))
    assertTrue(later.isOn)
  }

  @Test
  fun `an answer that comes too late is not a no`() = runBlocking {
    memory.choice = RootChoice.AGREED
    su.saysNothing()
    assertEquals(RootAnswer.Silence, access(questionMillis = 200).run(RootCommand.hello))
    assertEquals(RootUse.ON, access.use)
  }

  @Test
  fun `root that disappears is gone, and used again when it comes back`() = runBlocking {
    su.agrees()
    access.ask()
    su.isGone()
    val later = access()
    assertEquals(RootUse.GONE, later.use)
    assertEquals(RootAnswer.Refused, later.run(RootCommand.hello))
    su.agrees()
    assertEquals(RootUse.ON, later.use)
  }

  @Test
  fun `turned off means off`() = runBlocking {
    su.agrees()
    access.ask()
    access.stop()
    assertEquals(RootUse.OFF, access.use)
    assertFalse(access().isOn)
    assertEquals(RootAnswer.Refused, access.run(RootCommand.hello))
  }
}
