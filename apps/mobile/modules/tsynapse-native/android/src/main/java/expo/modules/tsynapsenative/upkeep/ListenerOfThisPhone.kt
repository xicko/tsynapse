package expo.modules.tsynapsenative.upkeep

import android.content.Context
import expo.modules.tsynapsenative.mirror.MirrorListener
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootMemory

internal fun listenerCareOf(
  context: Context,
  app: AppOnPhone,
  root: RootAccess,
  memory: RootMemory,
  restoreAccess: suspend () -> Unit,
) = ListenerCare(
  root = root,
  memory = memory,
  bindAgain = RootCommand.bindListenerAgain(app, MirrorListener::class.java.name),
  isAllowed = { MirrorListener.isAllowed(context) },
  isConnected = MirrorListener::isConnected,
  askAndroid = { MirrorListener.bindIfAway(context) },
  restoreAccess = restoreAccess,
)
