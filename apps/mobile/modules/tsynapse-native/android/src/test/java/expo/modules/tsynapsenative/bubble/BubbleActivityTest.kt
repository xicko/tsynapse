package expo.modules.tsynapsenative.bubble

import android.Manifest
import android.app.Application
import android.app.KeyguardManager
import android.app.NotificationManager
import android.content.Intent
import android.net.Uri
import android.os.Looper
import android.view.View
import android.view.ViewGroup
import android.widget.Button
import android.widget.EditText
import android.widget.TextView
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.look.AppColor
import expo.modules.tsynapsenative.testing.BubblyNotifications
import expo.modules.tsynapsenative.testing.FakeSessions
import expo.modules.tsynapsenative.testing.LongLivedShortcuts
import expo.modules.tsynapsenative.testing.REQUEST
import expo.modules.tsynapsenative.testing.SESSION
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installAppScreen
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.android.controller.ActivityController
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowSystemClock
import java.time.Duration
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

private const val PATIENCE = 30_000L

@RunWith(RobolectricTestRunner::class)
@Config(shadows = [BubblyNotifications::class, LongLivedShortcuts::class])
class BubbleActivityTest {
  private val services = TestServices()
  private val sessions = FakeSessions(services.hub)
  private var current: ActivityController<BubbleActivity>? = null

  @Before
  fun allow() {
    BubblyNotifications.startOver()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    installAppScreen()
    services.current.settings.useHub(services.hub.url)
    services.current.appLock.use(null)
  }

  @After
  fun close() {
    collapse()
    services.close()
  }

  private fun expand(): BubbleActivity {
    val intent = Intent(context, BubbleActivity::class.java).setData(Uri.fromParts("session", SESSION, null))
    val controller = Robolectric.buildActivity(BubbleActivity::class.java, intent).setup()
    current = controller
    return controller.get()
  }

  private fun collapse() {
    current?.pause()?.stop()?.destroy()
    current = null
  }

  private fun eventually(description: String, passing: Duration = Duration.ZERO, isTrue: () -> Boolean) {
    val end = System.currentTimeMillis() + PATIENCE
    while (!isTrue()) {
      check(System.currentTimeMillis() < end) { "waited too long until $description" }
      Thread.sleep(10)
      shadowOf(Looper.getMainLooper()).idleFor(passing)
    }
  }

  private fun textsIn(view: View): List<String> = when {
    view.visibility != View.VISIBLE -> emptyList()
    view is TextView -> listOf(view.text.toString()).filter { it.isNotEmpty() }
    view is ViewGroup -> List(view.childCount) { textsIn(view.getChildAt(it)) }.flatten()
    else -> emptyList()
  }

  private fun BubbleActivity.shows(text: String) = text in textsIn(findViewById(R.id.tsynapse_bubble))

  private fun BubbleActivity.press(text: String) {
    fun find(view: View): Button? = when {
      view.visibility != View.VISIBLE -> null
      view is Button && view.text.toString() == text -> view
      view is ViewGroup -> (0 until view.childCount).firstNotNullOfOrNull { find(view.getChildAt(it)) }
      else -> null
    }
    val button = checkNotNull(find(findViewById(R.id.tsynapse_bubble))) { "there is no button $text" }
    check(button.isEnabled) { "$text cannot be pressed" }
    button.performClick()
  }

  private val BubbleActivity.field: EditText
    get() = findViewById(R.id.tsynapse_bubble_message)

  @Test
  @Config(qualifiers = "night")
  fun `wears the color of the app, also one that was chosen while it was closed`() {
    val wordsOnButton = { current?.get()?.findViewById<Button>(R.id.tsynapse_bubble_unlock)?.currentTextColor }
    AppColor.keep(context, "graphite")
    expand()
    assertEquals(context.getColor(R.color.tsynapse_on_graphite), wordsOnButton())
    current?.pause()?.stop()
    AppColor.keep(context, "green")
    current?.restart()?.start()?.resume()
    assertEquals(context.getColor(R.color.tsynapse_on_green), wordsOnButton())
  }

  @Test
  fun `shows the newest messages and says that they were seen`() {
    sessions.says("prompt", "fix it").says("message", "Done \u202Eall")
    val mayAnswer = CountDownLatch(1)
    sessions.disturb = {
      mayAnswer.await(PATIENCE, TimeUnit.MILLISECONDS)
      null
    }
    val bubble = expand()
    assertTrue(bubble.shows("Loading"))
    mayAnswer.countDown()
    eventually("the messages are there") { bubble.shows("Done \\u{202E}all") }
    assertTrue(bubble.shows("fix it") && bubble.shows("You"))
    assertTrue(bubble.shows("Fix the tests") && bubble.shows("Finished, your turn"))
    eventually("the hub knows it") { sessions.asked("PUT", "/seen").size == 1 }
  }

  @Test
  fun `asks the hub for nothing more once it is closed`() {
    sessions.says("message", "Done")
    val bubble = expand()
    eventually("the message is there") { bubble.shows("Done") }
    collapse()
    val asked = services.hub.requests.size
    ShadowSystemClock.advanceBy(Duration.ofMinutes(5))
    shadowOf(Looper.getMainLooper()).idle()
    Thread.sleep(100)
    assertEquals(asked, services.hub.requests.size)
  }

  @Test
  fun `follows an agent that works`() {
    sessions.says("prompt", "fix it")
    sessions.state = "working"
    val bubble = expand()
    eventually("the prompt is there") { bubble.shows("fix it") && bubble.shows("Working") }
    sessions.says("message", "Half of it")
    eventually("the news are there", passing = Duration.ofMillis(500)) { bubble.shows("Half of it") }
  }

  @Test
  fun `an answer that is being typed survives, goes out once and leaves the field`() {
    expand().field.setText("run them")
    collapse()
    val bubble = expand()
    assertEquals("run them", bubble.field.text.toString())
    bubble.press("Send")
    assertFalse(bubble.field.isEnabled)
    eventually("it is sent") { bubble.shows("Sent") && bubble.field.text.isEmpty() }
    collapse()
    assertEquals(listOf("run them"), sessions.answers)
    assertEquals("", expand().field.text.toString())
  }

  @Test
  fun `an answer is sent to the end although the bubble closes at once`() {
    val bubble = expand()
    bubble.field.setText("go on")
    bubble.press("Send")
    collapse()
    eventually("it arrived") { sessions.answers == listOf("go on") }
    eventually("its text is gone") { services.current.answers.draft(AnswerPlace(SESSION)).isEmpty() }
  }

  @Test
  fun `an answer that was not taken stays in the field`() {
    sessions.disturb = { if (it.path.endsWith("/messages")) TestHub.problem(503) else null }
    val bubble = expand()
    bubble.field.setText("go on")
    bubble.press("Send")
    eventually("it says so") { bubble.shows(context.getString(R.string.tsynapse_bubble_not_sent)) }
    assertEquals("go on", bubble.field.text.toString())
    assertTrue(bubble.field.isEnabled)
  }

  @Test
  fun `a request can be refused here and allowed only in the app`() {
    sessions.says("prompt", "clean up").asks(summary = "rm -rf build\u202E")
    val bubble = expand()
    eventually("the request is there") { bubble.shows("Wants to use Bash") }
    assertTrue(bubble.shows("rm -rf build\\u{202E}"))
    val buttons = textsIn(bubble.findViewById(R.id.tsynapse_bubble_requests)).takeLast(2)
    assertEquals(listOf("Deny", "Allow in the app"), buttons)
    bubble.press("Allow in the app")
    val opened = shadowOf(bubble).nextStartedActivity
    assertEquals(REQUEST, opened.getStringExtra("approvalId"))
    assertTrue("nothing was decided", sessions.asked("POST", "/decision").isEmpty())
    bubble.press("Deny")
    Thread.sleep(100)
    assertTrue("too soon after it appeared", sessions.asked("POST", "/decision").isEmpty())
    ShadowSystemClock.advanceBy(Duration.ofSeconds(1))
    bubble.press("Deny")
    eventually("it is denied") { bubble.shows("Denied") && !bubble.shows("Wants to use Bash") }
    val decision = sessions.asked("POST", "/decision").single()
    assertEquals("deny", decision.json.getString("decision"))
  }

  @Test
  fun `a question or a plan is answered in the app`() {
    sessions.asks(kind = "question", summary = "Which one?")
    sessions.asks(id = "0197a000-0000-7000-8000-000000000102", kind = "plan", summary = "First this")
    val bubble = expand()
    eventually("both are there") { bubble.shows("Asks you something") && bubble.shows("Has a plan for you to read") }
    val texts = textsIn(bubble.findViewById(R.id.tsynapse_bubble_requests))
    assertFalse("Deny" in texts)
    assertTrue("Answer in the app" in texts && "Read it in the app" in texts)
  }

  @Test
  fun `with the app lock nothing is shown or read before the owner is recognised`() {
    services.current.appLock.use(5)
    shadowOf(context.getSystemService(KeyguardManager::class.java)).setIsDeviceSecure(true)
    sessions.says("message", "secret")
    val bubble = expand()
    Thread.sleep(100)
    shadowOf(Looper.getMainLooper()).idle()
    val shown = textsIn(bubble.findViewById(R.id.tsynapse_bubble))
    assertEquals(listOf("Agent session", "Open in the app", "Unlock to read this session", "Unlock"), shown)
    assertTrue(services.hub.requests.isEmpty())
  }

  @Test
  fun `an open bubble hides its session when another device locks the app`() {
    shadowOf(context.getSystemService(KeyguardManager::class.java)).setIsDeviceSecure(true)
    sessions.says("message", "secret")
    val bubble = expand()
    eventually("the message is there") { bubble.shows("secret") }
    services.current.lockFromElsewhere.carryOut()
    eventually("it asks") { current?.get()?.shows("Unlock to read this session") == true }
    assertFalse(checkNotNull(current).get().shows("secret"))
  }

  @Test
  fun `a deleted session says so and its bubble and its draft go`() {
    runBlocking { services.current.bubbles.open(SESSION, "Fix the tests") }
    sessions.says("message", "Done")
    val bubble = expand()
    eventually("the message is there") { bubble.shows("Done") }
    bubble.field.setText("too late")
    sessions.gone += SESSION
    eventually("it says so", passing = Duration.ofMillis(500)) { bubble.shows("This session was deleted") }
    val notifications = context.getSystemService(NotificationManager::class.java)
    eventually("the bubble is gone") { notifications.activeNotifications.isEmpty() }
    collapse()
    assertEquals("", services.current.answers.draft(AnswerPlace(SESSION)))
  }

  @Test
  fun `keeps trying while the hub is away`() {
    sessions.disturb = { TestHub.problem(500) }
    val bubble = expand()
    eventually("it says so") { bubble.shows("The hub cannot be reached. Trying again.") }
    sessions.says("message", "Back")
    sessions.disturb = { null }
    eventually("the message is there", passing = Duration.ofMillis(500)) { bubble.shows("Back") }
  }

  @Test
  fun `opens for a session only`() {
    val intent = Intent(context, BubbleActivity::class.java).setData(Uri.fromParts("session", "../me", null))
    assertTrue(Robolectric.buildActivity(BubbleActivity::class.java, intent).create().get().isFinishing)
  }
}
