package expo.modules.tsynapsenative.root

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.saveSetting
import expo.modules.tsynapsenative.testing.context
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class RootMemoryTest {
  private val database = ServiceDatabase(context)
  private var clock = 1_000L
  private val memory = RootMemory(database) { clock }

  @After
  fun close() = database.close()

  @Test
  fun `remembers what was done, but not forever`() {
    repeat(40) { number ->
      clock = number.toLong()
      memory.note(RootDeed.ADB_OPENED, "$number")
    }
    assertEquals((10..39).map { DoneWithRoot(RootDeed.ADB_OPENED, it.toLong(), "$it") }, memory.done)
  }

  @Test
  fun `takes back what did not happen`() {
    memory.note(RootDeed.BATTERY)
    val noted = memory.note(RootDeed.APP_INSTALLED, "1.2.3")
    memory.takeBack(noted)
    assertEquals(listOf(DoneWithRoot(RootDeed.BATTERY, 1_000, null)), memory.done)
  }

  @Test
  fun `the setup is read as it was written`() {
    assertEquals(SetupRecord(), memory.setup)
    val record = SetupRecord(
      build = "7 phone",
      lookedAt = 5,
      inPlace = setOf(SetupStep.ACCESS, SetupStep.CODES),
      leftAlone = setOf(SetupStep.BATTERY),
      failed = mapOf(SetupStep.UNUSED to 4),
    )
    memory.setup = record
    assertEquals(record, memory.setup)
  }

  @Test
  fun `a damaged memory is an empty one`() {
    for (name in listOf(SettingName.ROOT_SETUP, SettingName.ROOT_LOG, SettingName.ROOT_USE)) {
      database.writableDatabase.saveSetting(name, "{[")
    }
    assertEquals(SetupRecord(), memory.setup)
    assertEquals(emptyList<DoneWithRoot>(), memory.done)
    assertEquals(null, memory.choice)
  }
}
