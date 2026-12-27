import ExpoModulesCore

public final class SpriteModule: Module {
  public func definition() -> ModuleDefinition {
    Name("TsynapseSprite")

    View(SpriteView.self) {
      Prop("uri") { (view: SpriteView, uri: URL?) in view.uri = uri }
      Prop("columns") { (view: SpriteView, columns: Int) in view.columns = max(1, columns) }
      Prop("rows") { (view: SpriteView, rows: Int) in view.rows = max(1, rows) }
      Prop("cells") { (view: SpriteView, cells: [Int]) in view.cells = cells }
      Prop("beat") { (view: SpriteView, beat: Int) in
        view.beat = TimeInterval(max(1, beat)) / 1000
      }
      Prop("phase") { (view: SpriteView, phase: Int) in view.phase = phase }
      Prop("smooth") { (view: SpriteView, smooth: Bool) in view.smooth = smooth }
      Prop("moves") { (view: SpriteView, moves: Bool) in view.moves = moves }

      OnViewDidUpdateProps { (view: SpriteView) in view.refresh() }
    }
  }
}
