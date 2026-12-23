package expo.modules.tsynapsenative.storage

import expo.modules.tsynapsenative.testing.add
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.goBackTo
import expo.modules.tsynapsenative.testing.titles
import expo.modules.tsynapsenative.transfers.Direction
import expo.modules.tsynapsenative.transfers.Problem
import expo.modules.tsynapsenative.transfers.Recipient
import expo.modules.tsynapsenative.transfers.Source
import expo.modules.tsynapsenative.transfers.State
import expo.modules.tsynapsenative.transfers.Transfer
import expo.modules.tsynapsenative.transfers.Way
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class TransferTableTest {
  private val database = ServiceDatabase(context)
  private val table = TransferTable(database) { 500 }
  private val full = Transfer(
    id = "upload-1",
    direction = Direction.UPLOAD,
    hubUrl = "http://hub.test",
    name = "video.mp4",
    size = 10_000_000_000,
    startedAt = 400,
    mediaType = "video/mp4",
    sha256 = "abc",
    done = 5_000_000_000,
    state = State.STOPPED,
    problem = Problem.HUB_FULL,
    detail = "full",
    changedAt = 450,
    source = Source("content://documents.test/1", 10_000_000_000, 300),
    recipient = Recipient("computer-1", "Desk"),
    keepSeconds = 3_600,
    uploadId = "u",
    idempotencyKey = "i",
    directKey = "d",
    way = Way.HUB,
    discardedAt = "2026-01-02T03:04:05Z",
    isUnchecked = true,
    usesMobileData = true,
    fileId = "f",
    fileName = "video.mp4",
    savedUri = "content://media/external_primary/video/media/1",
  )

  @After
  fun close() = database.close()

  @Test
  fun `keeps everything about a transfer`() {
    val small = Transfer("download-1", Direction.DOWNLOAD, "http://hub.test", "a", 0, 100)
    assertTrue(table.add(full))
    assertTrue(table.add(small))
    assertFalse(table.add(full.copy(name = "other")))
    assertEquals(listOf(small, full), table.all())
    assertTrue(table.reads("content://documents.test/1"))
    assertFalse(table.reads("content://documents.test/2"))
  }

  @Test
  fun `changes and removes a transfer`() {
    table.add(full)
    assertEquals(full.copy(done = 1, changedAt = 500), table.change("upload-1") { it.copy(done = 1) })
    assertNull(table.change("unknown") { it })
    table.removeCancelled("upload-1")
    assertEquals(1, table.all().size)
    table.change("upload-1") { it.copy(state = State.CANCELLED) }
    assertEquals(1, table.withWork("http://hub.test").size)
    assertEquals(0, table.withWork("http://another.test").size)
    table.removeCancelled("upload-1")
    assertEquals(0, table.all().size)
  }

  @Test
  fun `an update keeps the queue of notifications and adds the table`() {
    ServiceSettings(database).useHub("http://hub.test")
    Outbox(database).add("waiting")
    database.goBackTo(version = 2) { it.execSQL("DROP TABLE transfers") }
    ServiceDatabase(context).use { updated ->
      assertEquals(listOf("waiting"), Outbox(updated).titles())
      assertTrue(TransferTable(updated).add(full))
    }
  }

  @Test
  fun `an update from the last version keeps the transfers, too`() {
    table.add(full)
    database.goBackTo(version = 5)
    ServiceDatabase(context).use { updated ->
      assertEquals(listOf(full.copy(savedUri = null)), TransferTable(updated).all())
    }
  }

  @Test
  fun `an update keeps the transfers that wait on this phone`() {
    table.add(full)
    database.goBackTo(version = 3) { it.execSQL("ALTER TABLE transfers DROP COLUMN uses_mobile_data") }
    ServiceDatabase(context).use { updated ->
      assertEquals(listOf(full.copy(usesMobileData = false, savedUri = null)), TransferTable(updated).all())
    }
  }
}
