input keyevent KEYCODE_WAKEUP </dev/null || exit 1
if [ "$(lock_screen)" = locked ]; then
  wm dismiss-keyguard </dev/null >/dev/null 2>&1
  sleep 1
  [ "$(lock_screen)" != locked ] || exit 9
fi
