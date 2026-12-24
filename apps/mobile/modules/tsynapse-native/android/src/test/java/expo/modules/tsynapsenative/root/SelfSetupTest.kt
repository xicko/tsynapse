package expo.modules.tsynapsenative.root

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File
import java.util.concurrent.TimeUnit

private class FakePlaces(private val folder: File) : SetupPlaces {
  private val app = AppOnPhone("com.example.app", 10_354)
  override var build = "1"
  val unwanted = mutableSetOf<SetupStep>()
  val accepted = mutableListOf<SetupStep>()

  override fun isWanted(step: SetupStep) = step !in unwanted

  override fun isInPlace(step: SetupStep) = File(folder, "place-${step.value}").exists()

  override fun commandFor(step: SetupStep) = RootCommand.wirelessAdb(script(step).toByteArray(), listOf(step.value))

  private fun script(step: SetupStep) =
    "[ ! -e '$folder/broken-${step.value}' ] || exit 1; echo ${step.value} >>'$folder/done'; : >'$folder/place-${step.value}'"

  override fun wasAccepted(step: SetupStep) {
    accepted += step
  }

  fun take(step: SetupStep) = File(folder, "place-${step.value}").delete()

  fun breaks(step: SetupStep) = File(folder, "broken-${step.value}").createNewFile()

  fun mend(step: SetupStep) = File(folder, "broken-${step.value}").delete()

  fun done(): List<String> {
    val list = File(folder, "done")
    return (if (list.exists()) list.readLines() else emptyList()).also { list.delete() }
  }
}

@RunWith(RobolectricTestRunner::class)
class SelfSetupTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val database = ServiceDatabase(context)
  private var clock = 1_800_000_000_000
  private val memory = RootMemory(database) { clock }
  private val su by lazy { FakeSu(folder.root) }
  private val places by lazy { FakePlaces(folder.root) }
  private val root by lazy { RootAccess(su.shell(), memory) }
  private val setup by lazy { SelfSetup(root, memory, places) { clock } }

  private val every = SetupStep.entries.map { it.value }

  @Before
  fun agree() {
    su.agrees()
    memory.choice = RootChoice.AGREED
  }

  @After
  fun close() = database.close()

  private fun check() = runBlocking { setup.check() }

  private fun later(days: Long = 0) {
    clock += TimeUnit.DAYS.toMillis(days) + 60_000
  }

  @Test
  fun `sets everything up after one yes and then leaves root alone`() {
    check()
    assertEquals(every, places.done())
    assertEquals(SetupStep.entries, places.accepted)
    assertEquals(SetupStep.entries.map { it.deed }, memory.done.map { it.deed })
    assertEquals(SetupStep.entries.toSet(), memory.setup.inPlace)
    val calm = SelfSetup(RootAccess(su.shell(), memory), memory, places) { clock }
    runBlocking { repeat(3) { calm.check() } }
    assertEquals(1, su.timesAsked)
    assertEquals(emptyList<String>(), places.done())
  }

  @Test
  fun `does only what is missing and what the owner wants`() {
    places.unwanted += SetupStep.CODES
    File(folder.root, "place-battery").createNewFile()
    check()
    assertEquals(every - "codes" - "battery", places.done())
    places.unwanted.clear()
    check()
    assertEquals(listOf("codes"), places.done())
  }

  @Test
  fun `does nothing without a yes`() {
    memory.choice = null
    check()
    runBlocking {
      setup.again()
      assertFalse(setup.put(SetupStep.BATTERY))
    }
    assertEquals(emptyList<String>(), places.done())
    assertEquals(0, su.timesAsked)
    assertEquals(SetupRecord(), memory.setup)
  }

  @Test
  fun `what the owner takes away by hand stays away until the owner asks for it here`() {
    check()
    places.done()
    later()
    places.take(SetupStep.BATTERY)
    check()
    assertEquals(setOf(SetupStep.BATTERY), memory.setup.leftAlone)
    later(days = 30)
    places.build = "2"
    check()
    assertEquals(emptyList<String>(), places.done())
    assertEquals(setOf(SetupStep.BATTERY), memory.setup.leftAlone)
    assertTrue(runBlocking { setup.put(SetupStep.BATTERY) })
    assertEquals(listOf("battery"), places.done())
    assertEquals(emptySet<SetupStep>(), memory.setup.leftAlone)
  }

  @Test
  fun `what the owner gives back by hand is looked after again`() {
    check()
    places.take(SetupStep.BATTERY)
    check()
    File(folder.root, "place-battery").createNewFile()
    check()
    assertEquals(emptySet<SetupStep>(), memory.setup.leftAlone)
    assertTrue(SetupStep.BATTERY in memory.setup.inPlace)
  }

  @Test
  fun `what an update took away is put back`() {
    check()
    places.done()
    places.take(SetupStep.ACCESS)
    places.build = "2"
    check()
    assertEquals(listOf("access"), places.done())
    assertEquals(DoneWithRoot(RootDeed.ACCESS, clock, "again"), memory.done.last())
  }

  @Test
  fun `what is missing after a long time without a look is put back`() {
    check()
    places.done()
    places.take(SetupStep.UNUSED)
    later(days = 8)
    check()
    assertEquals(listOf("unused"), places.done())
  }

  @Test
  fun `a step that fails does not stop the others and is tried again after a day`() {
    places.breaks(SetupStep.MESSAGES)
    check()
    assertEquals(every - "messages", places.done())
    assertEquals(setOf(SetupStep.MESSAGES), memory.setup.failed.keys)
    assertEquals(setOf(SetupStep.MESSAGES), SetupStep.entries.toSet() - places.accepted.toSet())
    places.mend(SetupStep.MESSAGES)
    later()
    check()
    assertEquals(emptyList<String>(), places.done())
    later(days = 1)
    check()
    assertEquals(listOf("messages"), places.done())
    assertEquals(emptySet<SetupStep>(), memory.setup.failed.keys)
  }

  @Test
  fun `a failed step is tried at once when the owner asks or after an update`() {
    places.breaks(SetupStep.MESSAGES)
    check()
    places.done()
    assertFalse(runBlocking { setup.put(SetupStep.MESSAGES) })
    places.mend(SetupStep.MESSAGES)
    assertTrue(runBlocking { setup.put(SetupStep.MESSAGES) })
    places.done()
    places.breaks(SetupStep.CODES)
    places.take(SetupStep.CODES)
    places.build = "2"
    check()
    places.mend(SetupStep.CODES)
    places.build = "3"
    check()
    assertEquals(listOf("codes"), places.done())
  }

  @Test
  fun `a question that nobody answers is asked once and not for every step`() {
    su.saysNothing()
    val impatient = SelfSetup(RootAccess(su.shell(questionMillis = 200), memory), memory, places) { clock }
    runBlocking { repeat(2) { impatient.check() } }
    assertEquals(1, su.timesAsked)
    assertEquals(SetupStep.entries.toSet(), memory.setup.failed.keys)
    assertTrue(root.isOn)
  }

  @Test
  fun `a refusal in the middle ends the work and nothing counts as taken by hand`() {
    su.refuses()
    check()
    assertEquals(RootUse.REFUSED, root.use)
    assertEquals(1, su.timesAsked)
    assertEquals(SetupRecord(), memory.setup)
    su.agrees()
    memory.choice = RootChoice.AGREED
    check()
    assertEquals(every, places.done())
  }
}
