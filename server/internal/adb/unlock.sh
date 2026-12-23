lock_screen() {
  policy=$(dumpsys window policy </dev/null) || return 0
  case $policy in
  *' showing=false'* | *' mIsShowing=false'*) echo gone ;;
  *' occluded=true'*) echo covered ;;
  *' showing=true'*) echo locked ;;
  esac
}
stop_unless_lock_screen_is_in_front() {
  case $(lock_screen) in
  gone) exit 0 ;;
  locked) ;;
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
input keyevent KEYCODE_ENTER </dev/null || exit 1
for second in 1 2 3 4; do
  sleep 1
  seen=$(lock_screen)
  [ "$seen" != gone ] || exit 0
done
[ "$seen" != locked ] || exit 4
exit 5
