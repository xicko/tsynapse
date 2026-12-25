package expo.modules.tsynapsenative.bubble

import android.content.Context
import android.util.AttributeSet
import android.widget.ScrollView

private const val MOST_OF_THE_ROOM = 0.55f

internal class LimitedScrollView(context: Context, attributes: AttributeSet?) : ScrollView(context, attributes) {
  override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
    val room = MeasureSpec.getSize(heightMeasureSpec)
    if (MeasureSpec.getMode(heightMeasureSpec) == MeasureSpec.UNSPECIFIED) {
      return super.onMeasure(widthMeasureSpec, heightMeasureSpec)
    }
    val most = MeasureSpec.makeMeasureSpec((room * MOST_OF_THE_ROOM).toInt(), MeasureSpec.AT_MOST)
    super.onMeasure(widthMeasureSpec, most)
  }
}
