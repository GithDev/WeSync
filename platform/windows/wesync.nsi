; WeSync Windows Installer
; Build: make windows  (cross-built via Docker; makensis is invoked by platform/linux/build.sh)

Unicode true

!define APP_NAME    "WeSync"
!define APP_VERSION "0.1.0"
!define INSTALL_DIR "$LOCALAPPDATA\WeSync"
!define REG_KEY     "Software\Microsoft\Windows\CurrentVersion\Uninstall\WeSync"
!define AUTORUN_KEY "Software\Microsoft\Windows\CurrentVersion\Run"

Name "${APP_NAME} ${APP_VERSION}"
OutFile "..\..\dist\windows\WeSync-${APP_VERSION}-setup.exe"
InstallDir "${INSTALL_DIR}"
InstallDirRegKey HKLM "${REG_KEY}" "InstallLocation"
; Per-user install — no admin required.
; Each user gets their own isolated WeSync in %LOCALAPPDATA%\WeSync directory.
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!define MUI_ABORTWARNING
!define MUI_ICON "..\..\dist\windows\wesync.ico"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

; --------------------------------------------------------------------------
Section "WeSync" SecMain
  SectionIn RO

  ; 0. Stop running processes and WAIT until they have fully exited
  ; before attempting to overwrite the binary files.
  DeleteRegValue HKCU "${AUTORUN_KEY}" "WeSync"
  DeleteRegValue HKCU "${AUTORUN_KEY}" "WeSync App"
  nsExec::Exec 'taskkill /F /IM wesync.exe'
  nsExec::Exec 'taskkill /F /IM wesync-app.exe'
  Sleep 2000

  ; 1. Install binaries and start an install log
  SetOutPath "$INSTDIR"
  File "..\..\wesync.exe"
  File "..\..\dist\windows\wesync-app.exe"
  CreateDirectory "$INSTDIR\data"
  FileOpen $R1 "$INSTDIR\data\install.log" a
  FileWrite $R1 "=== WeSync ${APP_VERSION} installed ===$\r$\n"
  FileClose $R1

  ; 2. Firewall rules — one UAC prompt for WeSync itself, waited synchronously so
  ; the rules exist before WeSync starts listening in step 4.
  DetailPrint "Configuring firewall (one admin prompt)..."
  Delete "$INSTDIR\data\firewall.ok"
  ExecShellWait "runas" "$INSTDIR\wesync.exe" "firewall install"
  IfFileExists "$INSTDIR\data\firewall.ok" +2
    MessageBox MB_OK|MB_ICONEXCLAMATION "Firewall rules were not configured. Windows will ask for network access the first time WeSync connects."

  ; 3. Register WeSync to start at login (visible in Task Manager > Startup)
  ;   WeSync     — the headless backend + Syncthing (the sync engine).
  ;   WeSync App — the tray/GUI. Launched with --hidden so login is SILENT:
  ;                it starts minimized to the tray (no window) but its webview
  ;                still connects, which gives the backend its foreground signal
  ;                so discovery + the peer wire come up. Without this entry the
  ;                tray never appears at login and discovery stays gated off.
  WriteRegStr HKCU "${AUTORUN_KEY}" "WeSync"     '"$INSTDIR\wesync.exe"'
  WriteRegStr HKCU "${AUTORUN_KEY}" "WeSync App" '"$INSTDIR\wesync-app.exe" --hidden'

  ; 4. Start WeSync now and open the UI
  ; WeSync manages Syncthing as a subprocess â€” no separate service needed.
  ; Data goes to %APPDATA%\WeSync\ which is naturally private to this user.
  DetailPrint "Starting WeSync..."
  Exec '"$INSTDIR\wesync.exe"'
  Exec '"$INSTDIR\wesync-app.exe"'

  ; 5. Shortcuts
  CreateDirectory "$SMPROGRAMS\WeSync"
  CreateShortcut "$SMPROGRAMS\WeSync\WeSync.lnk"           "$INSTDIR\wesync-app.exe"
  CreateShortcut "$SMPROGRAMS\WeSync\Uninstall WeSync.lnk"  "$INSTDIR\uninstall.exe"
  CreateShortcut "$DESKTOP\WeSync.lnk" "$INSTDIR\wesync-app.exe"

  ; 6. Add/Remove Programs
  WriteRegStr   HKCU "${REG_KEY}" "DisplayName"     "${APP_NAME}"
  WriteRegStr   HKCU "${REG_KEY}" "DisplayVersion"  "${APP_VERSION}"
  WriteRegStr   HKCU "${REG_KEY}" "Publisher"       "WeSync"
  WriteRegStr   HKCU "${REG_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr   HKCU "${REG_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegDWORD HKCU "${REG_KEY}" "NoModify"        1
  WriteRegDWORD HKCU "${REG_KEY}" "NoRepair"        1
  WriteUninstaller "$INSTDIR\uninstall.exe"
SectionEnd

; --------------------------------------------------------------------------
Section "Uninstall"
  DeleteRegValue HKCU "${AUTORUN_KEY}" "WeSync"
  DeleteRegValue HKCU "${AUTORUN_KEY}" "WeSync App"
  ExecWait 'taskkill /F /IM "wesync.exe"' $0
  ExecWait 'taskkill /F /IM "wesync-app.exe"' $0
  ExecWait 'taskkill /F /IM "syncthing.exe"' $0
  Sleep 1500

  ; Remove application binaries.
  ; Your actual synced files are never touched.
  ExecShellWait "runas" "$INSTDIR\wesync.exe" "firewall remove"
  Delete "$INSTDIR\syncthing.exe"
  Delete "$INSTDIR\syncthing.exe.new-*"
  Delete "$INSTDIR\syncthing.exe.old"
  Delete "$INSTDIR\wesync.exe"
  Delete "$INSTDIR\wesync-app.exe"
  Delete "$INSTDIR\uninstall.exe"

  ; Ask whether to delete sync data (default = No = keep data).
  ; Keeping data means a reinstall picks up where you left off.
  MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 \
    "Delete your WeSync data?$\r$\n$\r$\nThis removes Syncthing configuration, device certificates, and sync history.$\r$\nYour actual synced files will NOT be deleted.$\r$\n$\r$\nClick No to keep your data (useful if you plan to reinstall)." \
    IDNO keep_data

  RMDir /r "$INSTDIR\data"
  RMDir /r "$LOCALAPPDATA\Syncthing"

  keep_data:
  ; Remove install dir only if now empty (silently skips if data\ still present).
  RMDir "$INSTDIR"

  Delete "$SMPROGRAMS\WeSync\WeSync.lnk"
  Delete "$SMPROGRAMS\WeSync\Uninstall WeSync.lnk"
  RMDir  "$SMPROGRAMS\WeSync"
  Delete "$DESKTOP\WeSync.lnk"

  DeleteRegKey HKCU "${REG_KEY}"

SectionEnd
