package expo.modules.tsynapsenative.explorer

import android.content.Context
import android.net.Uri
import android.util.Base64
import expo.modules.kotlin.exception.CodedException
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.kotlin.records.Field
import expo.modules.kotlin.records.Record
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.SystemScreens

private class RefusedException(refusal: ExplorerException) :
  CodedException("explorer.${refusal.trouble.code}", refusal.message, refusal.cause)

internal class FolderRequest : Record {
  @Field val placeId: String = ""

  @Field val path: String = ""

  @Field val sort: String = SortBy.NAME.word

  @Field val descending: Boolean = false

  @Field val hidden: Boolean = false

  @Field val search: String = ""

  @Field val limit: Int = 200

  @Field val cursor: String? = null

  fun toWish() = FolderWish(placeId, path, SortBy.of(sort) ?: SortBy.NAME, descending, hidden, search, limit, cursor)
}

class ExplorerModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val explorer: Explorer
    get() = Services.of(context).explorer

  private val thumbnails by lazy { ExplorerThumbnails(context.contentResolver) }

  override fun definition() = ModuleDefinition {
    Name("TsynapseExplorer")

    AsyncFunction("places") Coroutine { -> answered { explorer.places().map(Place::toMap) } }

    AsyncFunction("list") Coroutine { request: FolderRequest -> answered { explorer.list(request.toWish()).toMap() } }

    AsyncFunction("look") Coroutine { placeId: String, path: String -> answered { explorer.look(placeId, path).toMap() } }

    AsyncFunction("addressOf") Coroutine { placeId: String, path: String ->
      answered { Uri.fromFile(explorer.show(placeId, path).toFile()).toString() }
    }

    AsyncFunction("thumbnail") Coroutine { placeId: String, path: String -> answered { thumbnail(placeId, path) } }

    Function("openAllFilesAccess") { SystemScreens(context).openAllFilesAccess() }
  }

  private suspend fun thumbnail(placeId: String, path: String): String? {
    val file = explorer.find(placeId, path)
    val type = typeByEnding(file.fileName.toString()) ?: return null
    val packed = explorer.picture(placeId, path)
    val picture = (if (packed == null) thumbnails.draw(file, type) else thumbnails.draw(packed)) ?: return null
    return "data:image/jpeg;base64," + Base64.encodeToString(picture, Base64.NO_WRAP)
  }

  private suspend fun <T> answered(work: suspend () -> T): T = try {
    work()
  } catch (refusal: ExplorerException) {
    throw RefusedException(refusal)
  }
}
