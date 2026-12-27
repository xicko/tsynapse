package expo.modules.tsynapsenative.testing

import android.net.Uri
import org.robolectric.Shadows.shadowOf
import java.io.File

internal val animalFiles: List<File>
  get() = checkNotNull(File("../../../assets/characters").listFiles()).filter { it.extension == "png" }

internal fun installAnimals() = animalFiles.forEach { file ->
  val resource = "assets_characters_${file.nameWithoutExtension.replace("-", "")}"
  val address = Uri.parse("android.resource://${context.packageName}/drawable/$resource")
  shadowOf(context.contentResolver).registerInputStreamSupplier(address, file::inputStream)
}
