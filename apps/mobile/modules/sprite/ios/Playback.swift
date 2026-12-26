import Foundation

struct Playback {
  let cells: [Int]
  let beat: TimeInterval
  let offset: Int

  var still: Int { cells.first ?? 0 }

  static func beats(at now: TimeInterval, beat: TimeInterval) -> Int {
    Int((now / beat).rounded(.down))
  }

  func cell(at now: TimeInterval) -> Int {
    cells.isEmpty ? still : cell(of: Self.beats(at: now, beat: beat))
  }

  func untilChange(at now: TimeInterval) -> TimeInterval? {
    guard cells.count > 1 else { return nil }
    let beats = Self.beats(at: now, beat: beat)
    let shown = cell(of: beats)
    guard let ahead = (1..<cells.count).first(where: { cell(of: beats + $0) != shown }) else {
      return nil
    }
    return TimeInterval(beats + ahead) * beat - now
  }

  private func cell(of beats: Int) -> Int {
    let place = (beats + offset) % cells.count
    return cells[place < 0 ? place + cells.count : place]
  }
}
