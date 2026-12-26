start_activity() {
  said=$(am start "$@" 2>&1) || exit 1
  case $said in
    *Error*) exit 1 ;;
  esac
}
[ -n "$(pm path "$package" 2>/dev/null)" ] || exit 3
case $action in
  open)
    activity=$(cmd package query-activities --brief -a android.intent.action.MAIN -c android.intent.category.LAUNCHER | sed -n "s|^ *\\($package/[^ ]*\\).*|\\1|p" | head -n 1)
    [ -n "$activity" ] || exit 4
    start_activity -n "$activity"
    ;;
  stop) am force-stop "$package" ;;
  info) start_activity -a android.settings.APPLICATION_DETAILS_SETTINGS -d "package:$package" ;;
  uninstall)
    case $(pm uninstall "$package" 2>&1) in
      *Success*) ;;
      *) exit 5 ;;
    esac
    ;;
esac
