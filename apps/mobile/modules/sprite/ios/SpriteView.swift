import ExpoModulesCore
import UIKit

final class SpriteView: ExpoView {
  var uri: URL?
  var columns = 1
  var rows = 1
  var cells: [Int] = []
  var beat: TimeInterval = 1
  var phase = 0
  var moves = false
  var smooth = false

  private static let pictures = NSMapTable<NSURL, UIImage>.strongToWeakObjects()

  private let sheet = CALayer()
  private var picture: UIImage?
  private var loadedUri: URL?
  private var playback = Playback(cells: [], beat: 1, phase: 0)
  private var turn: Timer?
  private var isInForeground = true

  required init(appContext: AppContext? = nil) {
    super.init(appContext: appContext)
    layer.addSublayer(sheet)
    observe(UIApplication.didEnterBackgroundNotification, #selector(leave))
    observe(UIApplication.willEnterForegroundNotification, #selector(comeBack))
    observe(UIAccessibility.reduceMotionStatusDidChangeNotification, #selector(play))
    observe(.NSProcessInfoPowerStateDidChange, #selector(powerChanged))
  }

  func refresh() {
    load()
    sheet.magnificationFilter = smooth ? .linear : .nearest
    playback = Playback(cells: cells, beat: beat, phase: phase)
    play()
  }

  override func layoutSubviews() {
    super.layoutSubviews()
    atOnce { sheet.frame = bounds }
  }

  override func didMoveToWindow() {
    super.didMoveToWindow()
    play()
  }

  private var mayMove: Bool {
    moves && window != nil && isInForeground && !UIAccessibility.isReduceMotionEnabled
      && !ProcessInfo.processInfo.isLowPowerModeEnabled
  }

  private var isSeen: Bool {
    guard let window else { return false }
    return convert(bounds, to: window).intersects(window.bounds)
  }

  private func observe(_ name: Notification.Name, _ action: Selector) {
    NotificationCenter.default.addObserver(self, selector: action, name: name, object: nil)
  }

  @objc private func leave() {
    isInForeground = false
    play()
  }

  @objc private func comeBack() {
    isInForeground = true
    play()
  }

  @objc private func powerChanged() {
    DispatchQueue.main.async { [weak self] in self?.play() }
  }

  private func load() {
    guard uri != loadedUri else { return }
    loadedUri = uri
    guard let wanted = uri else {
      show(nil)
      return
    }
    if let shared = Self.pictures.object(forKey: wanted as NSURL) {
      show(shared)
      return
    }
    DispatchQueue.global(qos: .userInitiated).async { [weak self] in
      let loaded = UIImage(contentsOfFile: wanted.path)
      DispatchQueue.main.async {
        guard let self, self.loadedUri == wanted else { return }
        let shared = Self.pictures.object(forKey: wanted as NSURL) ?? loaded
        if let shared { Self.pictures.setObject(shared, forKey: wanted as NSURL) }
        self.show(shared)
      }
    }
  }

  private func show(_ picture: UIImage?) {
    self.picture = picture
    atOnce { sheet.contents = picture?.cgImage }
  }

  @objc private func play() {
    turn?.invalidate()
    turn = nil
    let now = ProcessInfo.processInfo.systemUptime
    let moving = mayMove
    show(moving && isSeen ? playback.cell(at: now) : playback.still)
    guard moving, let wait = playback.untilChange(at: now) else { return }
    let next = Timer(timeInterval: wait, repeats: false) { [weak self] _ in self?.play() }
    next.tolerance = beat / 10
    RunLoop.main.add(next, forMode: .common)
    turn = next
  }

  private func show(_ cell: Int) {
    let width = 1 / CGFloat(columns)
    let height = 1 / CGFloat(rows)
    let part = CGRect(
      x: CGFloat(cell % columns) * width,
      y: CGFloat(cell / columns) * height,
      width: width,
      height: height
    )
    if sheet.contentsRect != part { atOnce { sheet.contentsRect = part } }
  }

  private func atOnce(_ change: () -> Void) {
    CATransaction.begin()
    CATransaction.setDisableActions(true)
    change()
    CATransaction.commit()
  }
}
