lock_screen() {
  policy=$(dumpsys window policy </dev/null) || return 0
  case $policy in
    *' showing=false'* | *' mIsShowing=false'*) echo gone ;;
    *' occluded=true'*) echo covered ;;
    *' showing=true'*) echo locked ;;
  esac
}
