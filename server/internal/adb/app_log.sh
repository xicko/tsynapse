found=$(pm list packages -U "$package" </dev/null 2>/dev/null | sed -n "s/^package:$package uid:\([0-9]*\).*/\1/p" | head -n 1)
[ -n "$found" ] || exit 3
logcat -d -v time --uid="$found" </dev/null 2>/dev/null | tail -n "$lines"
