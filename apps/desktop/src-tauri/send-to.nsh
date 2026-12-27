!define SENDTOENTRY "$SENDTO\tsynapse.lnk"
!define SENDTOMADE "SendTo"
!define INSTALLEDNODE "$LOCALAPPDATA\Programs\tsynapse"

!macro NSIS_HOOK_POSTINSTALL
  ReadRegStr $0 SHCTX "${MANUPRODUCTKEY}" "${SENDTOMADE}"
  ${If} $NoShortcutMode <> 1
    ${If} $UpdateMode <> 1
    ${OrIf} $0 == ""
      CreateShortcut "${SENDTOENTRY}" "$INSTDIR\${MAINBINARYNAME}.exe" "--send"
      WriteRegStr SHCTX "${MANUPRODUCTKEY}" "${SENDTOMADE}" "1"
    ${EndIf}
  ${EndIf}
!macroend

!macro NSIS_HOOK_POSTUNINSTALL
  ${If} $UpdateMode <> 1
    !insertmacro IsShortcutTarget "${SENDTOENTRY}" "$INSTDIR\${MAINBINARYNAME}.exe"
    Pop $0
    ${If} $0 = 1
      Delete "${SENDTOENTRY}"
      ${If} ${FileExists} "${INSTALLEDNODE}\tsyn.exe"
        CreateShortcut "${SENDTOENTRY}" "${INSTALLEDNODE}\tsyn.exe" "send --ask" "${INSTALLEDNODE}\tsynapse.ico"
      ${EndIf}
    ${EndIf}
    DeleteRegValue SHCTX "${MANUPRODUCTKEY}" "${SENDTOMADE}"
  ${EndIf}
!macroend
