type_line() { IFS= read -r line && input text "$line" </dev/null; }
press() { input keyevent "$1" </dev/null; }
