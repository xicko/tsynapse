package expo.modules.tsynapsenative.explorer

import android.app.AppOpsManager
import android.os.Environment
import android.os.Process
import android.os.storage.StorageManager
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.RuntimeEnvironment
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadows.StorageVolumeBuilder
import java.io.File
import java.nio.file.Path

@RunWith(RobolectricTestRunner::class)
class PhoneStorageTest {
  @get:Rule val disk = TemporaryFolder()

  private val context = RuntimeEnvironment.getApplication()
  private val storage = PhoneStorage(context)

  private fun volume(folder: File, isPrimary: Boolean, uuid: String?) {
    val built = StorageVolumeBuilder(folder.name, folder, "Holiday", Process.myUserHandle(), Environment.MEDIA_MOUNTED)
      .setIsPrimary(isPrimary)
      .setFsUuid(uuid)
      .build()
    shadowOf(context.getSystemService(StorageManager::class.java)).addStorageVolume(built)
  }

  private fun allow(mode: Int) = shadowOf(context.getSystemService(AppOpsManager::class.java))
    .setMode("android:manage_external_storage", Process.myUid(), context.packageName, mode)

  @Before
  fun putCardIn() {
    shadowOf(context.getSystemService(StorageManager::class.java)).resetStorageVolumeList()
    volume(disk.newFolder("inside"), isPrimary = true, uuid = null)
    volume(disk.newFolder("card"), isPrimary = false, uuid = "1A2B-3C4D")
    File(disk.root, "inside/${Environment.DIRECTORY_DOWNLOADS}").mkdir()
  }

  @Test
  fun `asks for the right before it shows a folder`() {
    allow(AppOpsManager.MODE_ERRORED)
    val states = storage.all().map { it.id to it.state }
    assertEquals(listOf("storage" to PlaceState.NEEDS_RIGHT, "card:1A2B-3C4D" to PlaceState.NEEDS_RIGHT), states)
  }

  @Test
  fun `shows the storage, the folders that are there and the card`() {
    allow(AppOpsManager.MODE_ALLOWED)
    val places = storage.all()
    assertEquals(listOf("storage", "downloads", "card:1A2B-3C4D"), places.map(Place::id))
    assertEquals(setOf(PlaceState.READY), places.map(Place::state).toSet())
    assertEquals(listOf(null, null, "Holiday"), places.map(Place::name))
    assertEquals(File(disk.root, "inside/${Environment.DIRECTORY_DOWNLOADS}").toPath(), places[1].root)
  }

  @Test
  fun `shows a trash where there is one`() {
    allow(AppOpsManager.MODE_ALLOWED)
    File(disk.root, "inside/.Trash/files").mkdirs()
    File(disk.root, "card/.Trash/files").mkdirs()
    val trash = storage.all().filter { it.kind == PlaceKind.TRASH }
    assertEquals(listOf("trash" to null, "trash:card:1A2B-3C4D" to "Holiday"), trash.map { it.id to it.name })
    assertEquals(listOf("write", "thumbnails"), trash.first().toMap()["can"])
    val item = trash.first().root.resolve("a.jpg")
    assertEquals(trash.first().root, storage.all().trashOf(item)?.files)
  }

  @Test
  fun `closes the folders of this app on every volume`() {
    val closed = storage.closed().map(Path::toString)
    val name = context.packageName
    for (folder in listOf("inside/Android/data/$name", "card/Android/data/$name", "card/Android/media/$name")) {
      assertTrue(folder, closed.any { it.endsWith(folder) })
    }
    assertTrue(context.dataDir.path in closed)
  }

  @Test
  @Config(sdk = [29])
  fun `has no place before Android 11`() {
    assertEquals(emptyList<Place>(), storage.all())
  }
}
