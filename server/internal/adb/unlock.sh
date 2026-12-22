IFS= read -r pin || exit 1
input keyevent KEYCODE_WAKEUP </dev/null || exit 1
sleep 1
if dumpsys window policy </dev/null | grep -q ' showing=false'; then
  exit 0
fi
size=$(wm size </dev/null)
size=${size##* }
width=${size%x*}
height=${size#*x}
middle=$((width / 2))
input swipe "$middle" $((height * 4 / 5)) "$middle" $((height / 5)) 300 </dev/null || exit 1
sleep 1
input text "$pin" </dev/null || exit 1
input keyevent KEYCODE_ENTER </dev/null
