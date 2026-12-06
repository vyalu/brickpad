; Установщик BrickPad (NSIS 3, собирается makensis)
Unicode true
ManifestDPIAware true
SetCompressor /SOLID lzma
RequestExecutionLevel admin

!define APP      "BrickPad"
!define VER      "1.3.1"
!define SRC      "../build/windows/BrickPad"
!define UNKEY    "Software\Microsoft\Windows\CurrentVersion\Uninstall\BrickPad"
!define RUNKEY   "Software\Microsoft\Windows\CurrentVersion\Run"

Name "${APP}"
Caption "Установка ${APP} ${VER}"
OutFile "../dist/BrickPad-Setup-${VER}.exe"
InstallDir "$PROGRAMFILES64\BrickPad"
InstallDirRegKey HKLM "${UNKEY}" "InstallLocation"
BrandingText "BrickPad ${VER}"

VIProductVersion "1.3.1.0"
VIAddVersionKey /LANG=1049 "ProductName" "BrickPad"
VIAddVersionKey /LANG=1049 "FileDescription" "Установка BrickPad"
VIAddVersionKey /LANG=1049 "FileVersion" "${VER}"
VIAddVersionKey /LANG=1049 "ProductVersion" "${VER}"
VIAddVersionKey /LANG=1049 "LegalCopyright" "BrickPad"

!include "MUI2.nsh"
!include "x64.nsh"
!include "LogicLib.nsh"
!include "Sections.nsh"

!define MUI_ICON   "brickpad.ico"
!define MUI_UNICON "brickpad.ico"
!define MUI_ABORTWARNING
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_RIGHT
!define MUI_HEADERIMAGE_BITMAP "header.bmp"
!define MUI_WELCOMEFINISHPAGE_BITMAP "wizard.bmp"
!define MUI_UNWELCOMEFINISHPAGE_BITMAP "wizard.bmp"
!define MUI_COMPONENTSPAGE_SMALLDESC

!define MUI_WELCOMEPAGE_TITLE "BrickPad — приставка как геймпад"
!define MUI_WELCOMEPAGE_TEXT "TrimUI Brick Pro превратится в беспроводной геймпад Xbox 360 для этого компьютера — по Wi-Fi.$\r$\n$\r$\nУстановщик поставит программу, драйвер виртуального геймпада ViGEmBus и, если хотите, включит автозапуск вместе с Windows.$\r$\n$\r$\nНажмите «Далее»."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_TITLE "BrickPad установлен"
!define MUI_FINISHPAGE_TEXT "Программа живёт в трее — значок у часов (если не видно, нажмите стрелку «^»).$\r$\n$\r$\nНа приставке откройте Tools → «Геймпад для ПК» — она найдёт компьютер сама."
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Запустить BrickPad"
!define MUI_FINISHPAGE_RUN_FUNCTION RunApp
!define MUI_FINISHPAGE_SHOWREADME "$INSTDIR\ПРОЧТИ.txt"
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Открыть инструкцию"
!define MUI_FINISHPAGE_SHOWREADME_NOTCHECKED
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Russian"

; ---------- разделы ----------

Section "BrickPad (программа)" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"
  ; закрыть запущенную копию перед обновлением
  nsExec::Exec 'taskkill /IM BrickPad.exe /F'
  nsExec::Exec 'taskkill /IM "BrickPad-консоль.exe" /F'
  Sleep 500
  File "${SRC}/BrickPad.exe"
  File "${SRC}/BrickPad-консоль.exe"
  File "${SRC}/ViGEmClient.dll"
  File "${SRC}/ПРОЧТИ.txt"
  SetOutPath "$INSTDIR\Лицензии"
  File "${SRC}/Лицензии/*.*"
  SetOutPath "$INSTDIR"

  ; разрешить в брандмауэре (вместо вопроса Windows при первом запуске)
  nsExec::Exec 'netsh advfirewall firewall delete rule name="BrickPad"'
  nsExec::Exec 'netsh advfirewall firewall add rule name="BrickPad" dir=in action=allow program="$INSTDIR\BrickPad.exe" enable=yes profile=private,domain'
  nsExec::Exec 'netsh advfirewall firewall add rule name="BrickPad" dir=in action=allow program="$INSTDIR\BrickPad-консоль.exe" enable=yes profile=private,domain'

  ; меню «Пуск»
  CreateDirectory "$SMPROGRAMS\BrickPad"
  CreateShortcut "$SMPROGRAMS\BrickPad\BrickPad.lnk" "$INSTDIR\BrickPad.exe"
  CreateShortcut "$SMPROGRAMS\BrickPad\Удалить BrickPad.lnk" "$INSTDIR\Uninstall.exe"

  ; «Установка и удаление программ»
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr   HKLM "${UNKEY}" "DisplayName" "BrickPad"
  WriteRegStr   HKLM "${UNKEY}" "DisplayVersion" "${VER}"
  WriteRegStr   HKLM "${UNKEY}" "Publisher" "BrickPad"
  WriteRegStr   HKLM "${UNKEY}" "DisplayIcon" "$INSTDIR\BrickPad.exe"
  WriteRegStr   HKLM "${UNKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr   HKLM "${UNKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKLM "${UNKEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNKEY}" "NoRepair" 1
SectionEnd

Section "Драйвер виртуального геймпада ViGEmBus" SecDriver
  SetOutPath "$PLUGINSDIR"
  File "${SRC}/ViGEmBusSetup_x64.msi"
  DetailPrint "Устанавливаю драйвер ViGEmBus…"
  ExecWait 'msiexec /i "$PLUGINSDIR\ViGEmBusSetup_x64.msi" /passive /norestart' $0
  ${If} $0 == 3010
    SetRebootFlag true
  ${ElseIf} $0 != 0
  ${AndIf} $0 != 1638
    MessageBox MB_ICONEXCLAMATION "Драйвер ViGEmBus не установился (код $0).$\r$\nМожно поставить его позже вручную: ViGEmBusSetup_x64.msi с GitHub nefarius/ViGEmBus."
  ${EndIf}
  SetOutPath "$INSTDIR"
SectionEnd

Section "Запускать вместе с Windows" SecAuto
  WriteRegStr HKCU "${RUNKEY}" "BrickPad" '"$INSTDIR\BrickPad.exe"'
SectionEnd

Section "Ярлык на рабочем столе" SecDesk
  CreateShortcut "$DESKTOP\BrickPad.lnk" "$INSTDIR\BrickPad.exe"
SectionEnd

Section "-autostart-off"
  ; галочку автозапуска сняли — убрать старую запись
  ${IfNot} ${SectionIsSelected} ${SecAuto}
    DeleteRegValue HKCU "${RUNKEY}" "BrickPad"
  ${EndIf}
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecMain}   "Сама программа: значок в трее, окно со статусом и схемой геймпада."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDriver} "Нужен, чтобы в Windows появился геймпад Xbox 360. Если уже стоит (например, для Sunshine), галочка снята."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecAuto}   "BrickPad будет тихо запускаться в трей при входе в Windows. Можно поменять потом в меню значка."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesk}   "Значок BrickPad на рабочем столе."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "BrickPad работает только на 64-битной Windows."
    Abort
  ${EndIf}
  SetRegView 64
  ; драйвер уже стоит — не ставить заново
  ClearErrors
  ReadRegStr $0 HKLM "SYSTEM\CurrentControlSet\Services\ViGEmBus" "ImagePath"
  ${IfNot} ${Errors}
    !insertmacro UnselectSection ${SecDriver}
    SectionSetText ${SecDriver} "Драйвер ViGEmBus (уже установлен)"
  ${EndIf}
FunctionEnd

; запускать без прав администратора — через Проводник
Function RunApp
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\BrickPad.exe"'
FunctionEnd

; ---------- удаление ----------

Function un.onInit
  SetRegView 64
FunctionEnd

Section "Uninstall"
  nsExec::Exec 'taskkill /IM BrickPad.exe /F'
  nsExec::Exec 'taskkill /IM "BrickPad-консоль.exe" /F'
  Sleep 500
  nsExec::Exec 'netsh advfirewall firewall delete rule name="BrickPad"'
  DeleteRegValue HKCU "${RUNKEY}" "BrickPad"
  Delete "$DESKTOP\BrickPad.lnk"
  RMDir /r "$SMPROGRAMS\BrickPad"
  Delete "$INSTDIR\BrickPad.exe"
  Delete "$INSTDIR\BrickPad-консоль.exe"
  Delete "$INSTDIR\ViGEmClient.dll"
  Delete "$INSTDIR\ПРОЧТИ.txt"
  Delete "$INSTDIR\brickpad-log.txt"
  RMDir /r "$INSTDIR\Лицензии"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  RMDir /r "$APPDATA\BrickPad"
  DeleteRegKey HKLM "${UNKEY}"
  ; драйвер ViGEmBus не трогаем — им могут пользоваться другие программы (Sunshine, DS4Windows)
SectionEnd
