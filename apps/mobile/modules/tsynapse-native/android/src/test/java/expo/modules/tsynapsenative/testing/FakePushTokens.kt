package expo.modules.tsynapsenative.testing

import expo.modules.tsynapsenative.push.PushTokens
import java.io.IOException

internal class FakePushTokens : PushTokens {
  override var isSetUp = true
  var token = "push-token-1"
  var failure: IOException? = null
  var replaced = 0
  var beforeAnswer: suspend () -> Unit = {}

  override suspend fun current(): String {
    beforeAnswer()
    failure?.let { throw it }
    return token
  }

  override suspend fun replace() {
    failure?.let { throw it }
    replaced++
    token = "replacement-$replaced"
  }
}
