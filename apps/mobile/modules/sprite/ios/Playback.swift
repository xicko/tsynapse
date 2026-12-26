import Foundation

struct Playback {
  let cells: [Int]
  let beat: TimeInterval
  let phase: Int

  var still: Int { cells.first ?? 0 }

  func cell(at now: TimeInterval) -> Int {
    cells.isEmpty ? still : cell(of: beats(at: now))
  }

  func untilChange(at now: TimeInterval) -> TimeInterval? {
    guard cells.count > 1 else { return nil }
    let beats = self.beats(at: now)
    let shown = cell(of: beats)
    guard let ahead = (1..<cells.count).first(where: { cell(of: beats + $0) != shown }) else {
      return nil
    }
    return TimeInterval(beats + ahead) * beat - now
  }

  private func beats(at now: TimeInterval) -> Int {
    Int((now / beat).rounded(.down))
  }

  private func cell(of beats: Int) -> Int {
    let place = (beats + phase) % cells.count
    return cells[place < 0 ? place + cells.count : place]
  }
}
