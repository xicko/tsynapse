echo '== launcher'
cmd package query-activities --brief -a android.intent.action.MAIN -c android.intent.category.LAUNCHER 2>/dev/null
echo '== installed'
pm list packages -3
echo '== used'
dumpsys usagestats 2>/dev/null | sed -n '/lastTimeUsed=/{s/^ *package=//;s/ .*lastTimeUsed="/ /;s/".*//;p;}' | sort -u
