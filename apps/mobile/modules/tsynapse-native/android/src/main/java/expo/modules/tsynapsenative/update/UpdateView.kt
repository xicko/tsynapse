package expo.modules.tsynapsenative.update

internal enum class UpdateStep(val value: String) {
  UNKNOWN("unknown"),
  HUB_AWAY("hub-away"),
  NOT_OFFERED("not-offered"),
  CURRENT("current"),
  TEST_BUILD("test-build"),
  OTHER_KEY("other-key"),
  SWITCHED_OFF("switched-off"),
  PUT_OFF("put-off"),
  WAITS_FOR_TRIAL("waits-for-trial"),
  WAITS_FOR_WIFI("waits-for-wifi"),
  DOWNLOADING("downloading"),
  WAITS_FOR_REST("waits-for-rest"),
  INSTALLING("installing"),
  CONFIRM("confirm"),
  PHONE_FULL("phone-full"),
  DAMAGED("damaged"),
  UNTRUSTED("untrusted"),
  REFUSED("refused"),
}

internal data class UpdateView(
  val step: UpdateStep = UpdateStep.UNKNOWN,
  val offer: OfferedApp? = null,
  val done: Long = 0,
  val detail: String? = null,
  val trial: Trial? = null,
) {
  fun toMap(): Map<String, Any?> = mapOf(
    "step" to step.value,
    "release" to offer?.release,
    "sizeBytes" to offer?.size?.toDouble(),
    "doneBytes" to done.toDouble(),
    "detail" to detail,
    "trial" to trial?.toMap(),
  )
}
