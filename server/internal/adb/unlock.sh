stop_unless_lock_screen_is_in_front() {
  policy=$(dumpsys window policy </dev/null) || exit 3
  case $policy in
  *' showing=false'* | *' mIsShowing=false'*) exit 0 ;;
  *' occluded=true'*) exit 3 ;;
  *' showing=true'*) ;;
  *) exit 3 ;;
  esac
}
IFS= read -r pin || exit 1
input keyevent KEYCODE_WAKEUP </dev/null || exit 1
sleep 1
stop_unless_lock_screen_is_in_front
size=$(wm size </dev/null)
size=${size##* }
width=${size%x*}
height=${size#*x}
middle=$((width / 2))
input swipe "$middle" $((height * 4 / 5)) "$middle" $((height / 5)) 300 </dev/null || exit 1
sleep 1
stop_unless_lock_screen_is_in_front
input text "$pin" </dev/null || exit 1
sleep 1
stop_unless_lock_screen_is_in_front
input keyevent KEYCODE_ENTER </dev/null
