package expo.modules.tsynapsenative.upkeep

import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.root.SetupStep

class RootModule : Module() {
  private val services: Services
    get() = Services.of(appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost())

  private val root: PhoneRoot
    get() = services.phoneRoot

  override fun definition() = ModuleDefinition {
    Name("TsynapseRoot")

    AsyncFunction("turnOn") Coroutine { -> root.use().value.also { services.mirror.sendNow() } }
    AsyncFunction("turnOff") Coroutine { -> root.stop().value }
    AsyncFunction("sendCodes") Coroutine { enabled: Boolean -> root.sendCodes(enabled).value.also { services.mirror.sendNow() } }
    AsyncFunction("setUp") Coroutine { step: String -> SetupStep.of(step)?.let { root.setUp(it) } ?: false }
  }
}
