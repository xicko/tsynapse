package expo.modules.sprite

import android.net.Uri
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition

class SpriteModule : Module() {
  override fun definition() = ModuleDefinition {
    Name("TsynapseSprite")

    View(SpriteView::class) {
      Prop("uri") { view: SpriteView, uri: Uri? -> view.path = uri?.path }
      Prop("columns") { view: SpriteView, columns: Int -> view.columns = columns.coerceAtLeast(1) }
      Prop("rows") { view: SpriteView, rows: Int -> view.rows = rows.coerceAtLeast(1) }
      Prop("cells") { view: SpriteView, cells: List<Int> -> view.cells = cells }
      Prop("beat") { view: SpriteView, beat: Long -> view.beat = beat.coerceAtLeast(1) }
      Prop("start") { view: SpriteView, start: Long -> view.start = start }
      Prop("moves") { view: SpriteView, moves: Boolean -> view.moves = moves }

      OnViewDidUpdateProps { view: SpriteView -> view.refresh() }
      OnViewDestroys { view: SpriteView -> view.release() }
    }
  }
}
