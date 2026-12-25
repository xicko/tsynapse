package expo.modules.tsynapsenative.bubble

import android.animation.ObjectAnimator
import android.transition.ChangeBounds
import android.transition.Fade
import android.transition.Transition
import android.transition.TransitionManager
import android.transition.TransitionSet
import android.view.View
import android.view.ViewGroup
import android.view.animation.PathInterpolator
import android.widget.ScrollView
import androidx.core.animation.doOnEnd

private const val DURATION = 200L
private val settle = PathInterpolator(0.23f, 1f, 0.32f, 1f)

private fun settling(): Transition = TransitionSet()
  .setOrdering(TransitionSet.ORDERING_TOGETHER)
  .addTransition(ChangeBounds())
  .addTransition(Fade())
  .setDuration(DURATION)
  .setInterpolator(settle)

internal fun ViewGroup.changeSmoothly(change: () -> Unit) {
  if (isLaidOut) TransitionManager.beginDelayedTransition(this, settling())
  change()
}

internal fun ScrollView.scrollSmoothly(end: Int, arrived: () -> Unit) {
  val moving = ObjectAnimator.ofInt(this, "scrollY", end).setDuration(DURATION)
  moving.interpolator = settle
  moving.doOnEnd { arrived() }
  moving.start()
}

internal fun View.fadeIn() {
  alpha = 0f
  animate().alpha(1f).setDuration(DURATION).setInterpolator(settle)
}

internal fun View.showIf(isShown: Boolean) {
  visibility = if (isShown) View.VISIBLE else View.GONE
}
