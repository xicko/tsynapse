package expo.modules.tsynapsenative.root

import expo.modules.tsynapsenative.clipboard.ClipboardTask
import expo.modules.tsynapsenative.clipboard.CopyListenerProvider
import expo.modules.tsynapsenative.clipboard.ShellClipboard
import java.io.File

private const val USUAL_PATIENCE = 15_000L
private const val LONG_PATIENCE = 120_000L
private const val LONGEST_INSTALL = 300_000L

private const val LAST_PORT = 65_535
private const val ALL_CONVERSATIONS = "1"

private val packageShape = Regex("^[A-Za-z][A-Za-z0-9_]*(\\.[A-Za-z][A-Za-z0-9_]*)+$")
private val digestShape = Regex("^[0-9a-f]{64}$")
private val addressShape = Regex("^((25[0-5]|2[0-4][0-9]|1?[0-9]{1,2})\\.){3}(25[0-5]|2[0-4][0-9]|1?[0-9]{1,2})$")
private val interfaceShape = Regex("^[a-z][a-z0-9_]{0,14}$")

private const val BIND_AGAIN = """cmd notification disallow_listener "$@"; cmd notification allow_listener "$@""""

private const val KEEP_AWAKE = """cmd appops set --user "$1" "$2" RUN_ANY_IN_BACKGROUND allow && cmd deviceidle whitelist "+$2""""

private const val START_AGAIN = """
  am force-stop --user "$1" "$2"
  case "$(am start --user "$1" -p "$2" -a "$3" 2>&1)" in
    *Error*) am broadcast --user "$1" --include-stopped-packages -p "$2" -a "$3" ;;
  esac
"""

private const val START_MODULE_AGAIN = """
  found=
  cd "$1" || exit 3
  for module in *; do
    [ -f "${'$'}module/service.sh" ] && [ ! -e "${'$'}module/disable" ] && [ ! -e "${'$'}module/remove" ] || continue
    grep -Eiq '^(id|name)=.*tailscale' "${'$'}module/module.prop" || continue
    [ -z "${'$'}found" ] || exit 3
    found=${'$'}PWD/${'$'}module
  done
  [ -n "${'$'}found" ] || exit 3
  if running=$(pidof tailscaled); then
    [ "$2" = up ] || exit 3
    kill ${'$'}running
    sleep 3
    kill -9 ${'$'}running 2>/dev/null
    sleep 1
    pidof tailscaled >/dev/null && exit 0
  fi
  export ASH_STANDALONE=1
  set -- /data/adb/magisk/busybox sh
  [ -x "$1" ] || shift
  nsenter -t 1 -m setsid "$@" "${'$'}found/service.sh" </dev/null >/dev/null 2>&1 &
"""

private const val INSTALL = """
  found=$(sha256sum "$1") || exit 3
  [ "${'$'}{found%% *}" = "$3" ] || { echo 'the file changed'; exit 3; }
  cat "$1" | pm install -r -i "$4" --user "$5" -S "$2"
"""

private const val RUN_FROM_THE_APP = """CLASSPATH="$1" exec app_process /system/bin "$2" "$3" "$4" "$5""""

private const val LOOK_FOR_CARD = """
  ping -c 3 -W 2 "$1" >/dev/null
  if grep '^ipv4 .* udp ' /proc/net/nf_conntrack | grep -E "$2" | grep -qvF UNREPLIED; then echo direct; fi
  ip -4 neigh show dev "$3"
"""

internal class AppOnPhone(val packageName: String, val uid: Int) {
  val user: String = (uid / USERS_APART).toString()

  init {
    require(packageShape.matches(packageName)) { "this is not the name of a package" }
    require(uid >= 0) { "this is not the number of an app" }
  }

  fun ownComponent(className: String): String {
    require(packageShape.matches(className)) { "this is not the name of a class" }
    return "$packageName/$className"
  }

  private companion object {
    const val USERS_APART = 100_000
  }
}

internal class RootCommand private constructor(
  val words: List<String>,
  val patienceMillis: Long = USUAL_PATIENCE,
) {
  companion object {
    val hello = RootCommand(listOf("id", "-u"))

    fun allowListener(app: AppOnPhone, listener: String) =
      RootCommand(listOf("cmd", "notification", "allow_listener") + listenerOf(app, listener))

    fun bindListenerAgain(app: AppOnPhone, listener: String) =
      RootCommand(listOf("sh", "-c", BIND_AGAIN, "sh") + listenerOf(app, listener))

    fun allowMessages(app: AppOnPhone) = RootCommand(
      listOf("pm", "grant", "--user", app.user, app.packageName, "android.permission.POST_NOTIFICATIONS"),
    )

    fun allowBackgroundWork(app: AppOnPhone) =
      RootCommand(listOf("cmd", "deviceidle", "whitelist", "+${app.packageName}"))

    fun keepAwake(app: AppOnPhone) = RootCommand(listOf("sh", "-c", KEEP_AWAKE, "sh", app.user, app.packageName))

    fun startAgain(app: AppOnPhone, action: String): RootCommand {
      require(packageShape.matches(action)) { "this is not the name of an action" }
      return RootCommand(listOf("sh", "-c", START_AGAIN.trimIndent(), "sh", app.user, app.packageName, action))
    }

    fun startModuleAgain(modules: File, isUp: Boolean) =
      RootCommand(listOf("sh", "-c", START_MODULE_AGAIN.trimIndent(), "sh", modules.path, if (isUp) "up" else "down"))

    fun allowBackgroundData(app: AppOnPhone) =
      RootCommand(listOf("cmd", "netpolicy", "add", "restrict-background-whitelist", app.uid.toString()))

    fun allowBubbles(app: AppOnPhone) =
      RootCommand(listOf("cmd", "notification", "set_bubbles", app.packageName, ALL_CONVERSATIONS, app.user))

    fun showCodes(app: AppOnPhone) = change(app, "RECEIVE_SENSITIVE_NOTIFICATIONS", "allow")

    fun hideCodes(app: AppOnPhone) = change(app, "RECEIVE_SENSITIVE_NOTIFICATIONS", "ignore")

    fun allowInstalls(app: AppOnPhone) = change(app, "REQUEST_INSTALL_PACKAGES", "allow")

    fun keepPermissions(app: AppOnPhone) = change(app, "AUTO_REVOKE_PERMISSIONS_IF_UNUSED", "ignore")

    fun allowMockLocation(app: AppOnPhone) = change(app, "android:mock_location", "allow")

    fun install(app: AppOnPhone, apk: File, size: Long, sha256: String): RootCommand {
      require(size > 0) { "an app cannot be empty" }
      require(digestShape.matches(sha256)) { "this is not a SHA-256" }
      val words = listOf(apk.absolutePath, size.toString(), sha256, app.packageName, app.user)
      return RootCommand(listOf("sh", "-c", INSTALL.trimIndent(), "sh") + words, LONGEST_INSTALL)
    }

    fun openApp(app: AppOnPhone, screen: String) =
      RootCommand(listOf("am", "start", "--user", app.user, "-n", app.ownComponent(screen)))

    fun clipboard(app: AppOnPhone, code: File, task: ClipboardTask): RootCommand {
      val words = listOf(code.path, ShellClipboard::class.java.name, task.value, app.packageName + CopyListenerProvider.ENDING, app.user)
      return RootCommand(listOf("sh", "-c", RUN_FROM_THE_APP, "sh") + words)
    }

    fun wirelessAdb(script: ByteArray, words: List<String>) =
      RootCommand(listOf("sh", "-c", script.decodeToString(), "sh") + words, LONG_PATIENCE)

    fun lookForCard(tailnetAddress: String, address: String, port: Int, networkInterface: String): RootCommand {
      require(addressShape.matches(tailnetAddress) && addressShape.matches(address)) { "this is not an IPv4 address" }
      require(port in 1..LAST_PORT) { "this is not a port" }
      require(interfaceShape.matches(networkInterface)) { "this is not the name of an interface" }
      val answers = " dst=${address.replace(".", "[.]")} sport=[0-9]+ dport=$port "
      return RootCommand(listOf("sh", "-c", LOOK_FOR_CARD.trimIndent(), "sh", tailnetAddress, answers, networkInterface))
    }

    private fun change(app: AppOnPhone, operation: String, mode: String) =
      RootCommand(listOf("cmd", "appops", "set", "--user", app.user, app.packageName, operation, mode))

    private fun listenerOf(app: AppOnPhone, listener: String): List<String> =
      listOf(app.ownComponent(listener)) + if (app.user == "0") emptyList() else listOf(app.user)
  }
}
