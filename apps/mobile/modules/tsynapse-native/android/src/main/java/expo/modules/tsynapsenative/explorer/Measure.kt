package expo.modules.tsynapsenative.explorer

import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.job
import java.io.IOException
import java.nio.file.FileVisitResult
import java.nio.file.Files
import java.nio.file.Path
import java.nio.file.SimpleFileVisitor
import java.nio.file.attribute.BasicFileAttributes

internal suspend fun measure(items: List<Path>, found: (Long) -> Unit) {
  val run = currentCoroutineContext().job
  val visitor = object : SimpleFileVisitor<Path>() {
    override fun preVisitDirectory(folder: Path, facts: BasicFileAttributes): FileVisitResult = goOn()

    override fun visitFile(file: Path, facts: BasicFileAttributes): FileVisitResult {
      found(if (facts.isRegularFile) facts.size() else 0)
      return goOn()
    }

    override fun visitFileFailed(file: Path, failure: IOException): FileVisitResult = goOn()

    override fun postVisitDirectory(folder: Path, failure: IOException?): FileVisitResult = goOn()

    private fun goOn(): FileVisitResult = if (run.isActive) FileVisitResult.CONTINUE else FileVisitResult.TERMINATE
  }
  items.forEach { Files.walkFileTree(it, visitor) }
}
