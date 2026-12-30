package expo.modules.tsynapsenative.explorer

import android.content.Context
import android.os.Build
import android.os.Environment
import android.os.storage.StorageManager
import android.os.storage.StorageVolume
import androidx.annotation.RequiresApi
import java.io.File
import java.nio.file.Path

private val foldersOfApps = listOf("data", "media", "obb")
private const val WHERE_STICKS_ARE = "/mnt/media_rw/"

private val folders = mapOf(
  PlaceKind.DOWNLOADS to Environment.DIRECTORY_DOWNLOADS,
  PlaceKind.PICTURES to Environment.DIRECTORY_PICTURES,
  PlaceKind.VIDEOS to Environment.DIRECTORY_MOVIES,
  PlaceKind.MUSIC to Environment.DIRECTORY_MUSIC,
  PlaceKind.DOCUMENTS to Environment.DIRECTORY_DOCUMENTS,
)

internal class PhoneStorage(private val context: Context) : Places {
  private val storage = context.getSystemService(StorageManager::class.java)

  override fun all(): List<Place> {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) return emptyList()
    return storage.storageVolumes.flatMap { volume ->
      val root = volume.directory
      when {
        root == null -> emptyList()
        volume.isPrimary -> listOf(whole(root, "storage", PlaceKind.STORAGE)) + insideOf(root) + trashOf(root, "trash")
        else -> comesAndGoes(volume, root).let { listOf(it) + trashOf(root, "trash:${it.id}", it.name) }
      }
    }
  }

  override fun closed(): List<Path> {
    val own = listOf(context, context.createDeviceProtectedStorageContext()).map { it.dataDir.toPath() }
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) return own
    val volumes = storage.storageVolumes.mapNotNull { it.directory?.toPath() }
    return own + volumes.flatMap { root -> foldersOfApps.map { root.resolve("Android/$it/${context.packageName}") } }
  }

  @RequiresApi(Build.VERSION_CODES.R)
  private fun comesAndGoes(volume: StorageVolume, root: File): Place {
    val kind = if (root.path.startsWith(WHERE_STICKS_ARE)) PlaceKind.DISK else PlaceKind.CARD
    return whole(root, "${kind.word}:${volume.uuid ?: root.name}", kind).copy(name = volume.getDescription(context))
  }

  @RequiresApi(Build.VERSION_CODES.R)
  private fun trashOf(root: File, id: String, name: String? = null): List<Place> {
    val files = Trash(root.toPath()).files
    if (!Environment.isExternalStorageManager(root) || !files.toFile().isDirectory) return emptyList()
    return listOf(Place(id, PlaceKind.TRASH, files, name))
  }

  @RequiresApi(Build.VERSION_CODES.R)
  private fun whole(root: File, id: String, kind: PlaceKind): Place {
    if (!Environment.isExternalStorageManager(root)) return Place(id, kind, root.toPath(), state = PlaceState.NEEDS_RIGHT)
    return Place(id, kind, root.toPath(), freeBytes = root.usableSpace, totalBytes = root.totalSpace)
  }

  @RequiresApi(Build.VERSION_CODES.R)
  private fun insideOf(root: File): List<Place> {
    if (!Environment.isExternalStorageManager(root)) return emptyList()
    return folders.map { (kind, name) -> Place(kind.word, kind, File(root, name).toPath()) }.filter { it.root.toFile().isDirectory }
  }
}
