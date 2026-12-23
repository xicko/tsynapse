package expo.modules.tsynapsenative.transfers

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

private const val MIB = 1L shl 20

private fun waiting(id: String, size: Long, startedAt: Long = 0, state: State = State.RUNNABLE) =
  Transfer(id, Direction.UPLOAD, "http://hub.test", id, size, startedAt, state = state)

class LanesTest {
  private val lanes = Lanes()

  private fun next(waiting: List<Transfer>, running: List<Transfer> = emptyList()) =
    lanes.next(waiting, running).map { it.id }

  @Test
  fun `small files overtake large ones`() {
    val films = List(3) { waiting("film-$it", 900 * MIB, startedAt = it.toLong()) }
    val photos = List(4) { waiting("photo-$it", 4 * MIB, startedAt = 10L + it) }
    assertEquals(listOf("photo-0", "photo-1", "photo-2"), next(films + photos))
    assertEquals(listOf("photo-0"), next(photos, running = films.take(2)))
  }

  @Test
  fun `large files leave one lane free`() {
    val films = List(3) { waiting("film-$it", 900 * MIB, startedAt = it.toLong()) }
    assertEquals(listOf("film-0", "film-1"), next(films))
    assertEquals(emptyList<String>(), next(films.drop(2), running = films.take(2)))
  }

  @Test
  fun `what is thrown away waits for no lane`() {
    val running = List(3) { waiting("photo-$it", MIB) }
    val cancelled = waiting("old", 900 * MIB, state = State.CANCELLED)
    assertEquals(listOf("old"), next(listOf(cancelled, waiting("photo-9", MIB)), running))
  }
}

class WifiRuleTest {
  private var isMetered = true
  private var isSwitchedOff = false
  private val rule = WifiRule({ isMetered }, { isSwitchedOff })
  private val film = waiting("film", 900 * MIB)

  @Test
  fun `holds back what has more than 100 MB left on a metered network`() {
    assertTrue(rule.holdsBack(film))
    assertTrue(rule.holdsBack(film.copy(done = 800 * MIB - 1)))
    assertFalse(rule.holdsBack(film.copy(done = 800 * MIB)))
    assertFalse(rule.holdsBack(waiting("photo", 100 * MIB)))
    isMetered = false
    assertFalse(rule.holdsBack(film))
    assertTrue(rule.concerns(film))
  }

  @Test
  fun `holds nothing back that the owner allowed or stopped`() {
    assertFalse(rule.holdsBack(film.copy(usesMobileData = true)))
    assertFalse(rule.holdsBack(film.copy(state = State.PAUSED)))
    assertFalse(rule.holdsBack(film.copy(state = State.CANCELLED)))
    isSwitchedOff = true
    assertFalse(rule.holdsBack(film))
  }
}

class SpeedometerTest {
  private var now = 0L
  private val speedometer = Speedometer { now }

  @Test
  fun `measures the last seconds`() {
    speedometer.reached(0)
    assertNull(speedometer.bytesPerSecond())
    repeat(20) {
      now += 500
      speedometer.reached((it + 1) * 500_000L)
    }
    assertEquals(1_000_000L, speedometer.bytesPerSecond())
    repeat(20) {
      now += 500
      speedometer.reached(10_000_000L + (it + 1) * 50_000L)
    }
    assertEquals(100_000L, speedometer.bytesPerSecond())
  }

  @Test
  fun `falls when nothing moves and starts anew after a step back`() {
    speedometer.reached(0)
    now = 1_000
    speedometer.reached(1_000_000)
    now = 10_000
    assertEquals(100_000L, speedometer.bytesPerSecond())
    speedometer.reached(500_000)
    assertNull(speedometer.bytesPerSecond())
  }
}

class DirectHopeTest {
  private var now = 0L
  private val away = RefusedException(503, null)

  @Test
  fun `gives up at once when nothing arrived`() {
    assertFalse(DirectHope(0, 100 * MIB) { now }.isLeftAfter(UnreachableException("no answer"), 0))
  }

  @Test
  fun `waits ten minutes for the computer when a part of the file arrived`() {
    val hope = DirectHope(20 * MIB, 100 * MIB) { now }
    assertTrue(hope.isLeftAfter(away, 20 * MIB))
    now += 9 * 60_000
    assertTrue(hope.isLeftAfter(away, 20 * MIB))
    now += 2 * 60_000
    assertFalse(hope.isLeftAfter(away, 20 * MIB))
  }

  @Test
  fun `does not wait for a few bytes`() {
    assertFalse(DirectHope(MIB, 100 * MIB) { now }.isLeftAfter(away, MIB))
  }

  @Test
  fun `tries a way that brings nothing three times`() {
    val hope = DirectHope(0, 100 * MIB) { now }
    val failure = UnreachableException("no answer")
    assertTrue(hope.isLeftAfter(failure, MIB))
    repeat(2) { assertTrue(hope.isLeftAfter(failure, MIB)) }
    assertFalse(hope.isLeftAfter(failure, MIB))
    val refused = DirectHope(MIB, 100 * MIB) { now }
    assertFalse(refused.isLeftAfter(RefusedException(403, null), MIB))
  }
}

class BoardTest {
  private var now = 0L
  private val board = TransferBoard { now }

  @Test
  fun `only new bytes count as progress`() {
    board.show("a", Phase.MOVING, 1_000)
    now = 60_000
    board.show("a", Phase.WAITING, 0)
    board.show("a", Phase.MOVING, 0)
    board.show("a", Phase.MOVING, 900)
    assertEquals(60_000L, board.quietFor)
    board.show("a", Phase.MOVING, 1_001)
    assertEquals(0L, board.quietFor)
  }

  @Test
  fun `knows what hangs`() {
    board.show("a", Phase.MOVING, 1_000)
    now = 4_000
    assertFalse(board.hangsFor("a", 5_000))
    now = 5_000
    assertTrue(board.hangsFor("a", 5_000))
    board.show("a", Phase.MOVING, 2_000)
    assertFalse(board.hangsFor("a", 5_000))
  }
}
