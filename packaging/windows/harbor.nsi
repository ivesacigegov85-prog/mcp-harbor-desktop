Unicode true
RequestExecutionLevel user
SetCompressor /SOLID lzma
!include "MUI2.nsh"
!include "FileFunc.nsh"
!include "x64.nsh"
!include "WinVer.nsh"
!define WEBVIEW "Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
!define PRODUCT "MCP Harbor Desktop"
!define UNINSTALL "Software\Microsoft\Windows\CurrentVersion\Uninstall\io.mcpharbor.desktop"
!define MUI_ICON "..\..\assets\harbor.ico"
!define MUI_UNICON "..\..\assets\harbor.ico"
!define MUI_ABORTWARNING
Name "${PRODUCT}"
OutFile "..\..\release\MCP-Harbor-Desktop-${VERSION}-windows-${ARCH}-setup.exe"
InstallDir "$LOCALAPPDATA\Programs\${PRODUCT}"
InstallDirRegKey HKCU "${UNINSTALL}" "InstallLocation"
ShowInstDetails show
VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "${PRODUCT}"
VIAddVersionKey "FileDescription" "${PRODUCT} Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "MCP Harbor Desktop contributors"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\Harbor.exe"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"
LangString WrongOS ${LANG_ENGLISH} "This installer requires Windows 10 or newer (${ARCH})."
LangString WrongOS ${LANG_SIMPCHINESE} "此版本要求 Windows 10 或更高版本（${ARCH}）。"
LangString WebRuntime ${LANG_ENGLISH} "Microsoft Edge WebView2 Runtime is required. Open Microsoft's download page? After installing Evergreen Runtime, run this setup again."
LangString WebRuntime ${LANG_SIMPCHINESE} "需要 Microsoft Edge WebView2 运行时。是否打开微软下载页面？安装 Evergreen 运行时后请重新运行本安装程序。"
LangString CloseApp ${LANG_ENGLISH} "Close MCP Harbor Desktop and any client using its servers, then try again."
LangString CloseApp ${LANG_SIMPCHINESE} "请先关闭 MCP Harbor Desktop 及正在使用其服务的客户端，再重试。"
LangString DirInUse ${LANG_ENGLISH} "This folder contains files with the same names. Choose an empty folder."
LangString DirInUse ${LANG_SIMPCHINESE} "所选目录中已有同名文件，请选择空目录。"

Var isolated
Function .onInit
  ${IfNot} ${AtLeastWin10}
!if "${ARCH}" == "arm64"
  ${OrIfNot} ${IsNativeARM64}
!else
  ${OrIfNot} ${IsNativeAMD64}
!endif
    MessageBox MB_ICONSTOP "$(WrongOS)" /SD IDOK
    SetErrorLevel 3
    Abort
  ${EndIf}
  ; This installer is a 32-bit process. The HKLM lookup uses the
  ; WOW6432Node view. Never download or launch a runtime in silent mode.
  SetRegView 32
  ReadRegStr $0 HKLM "${WEBVIEW}" "pv"
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    ReadRegStr $0 HKCU "${WEBVIEW}" "pv"
    ${If} $0 == ""
    ${OrIf} $0 == "0.0.0.0"
      MessageBox MB_ICONQUESTION|MB_YESNO "$(WebRuntime)" /SD IDNO IDNO skip_web
      ExecShell "open" "https://developer.microsoft.com/microsoft-edge/webview2/"
skip_web:
      SetErrorLevel 6
      Abort
    ${EndIf}
  ${EndIf}
  ${GetParameters} $0
  ClearErrors
  ${GetOptions} $0 "/ISOLATED" $1
  ${IfNot} ${Errors}
    StrCpy $isolated "yes"
  ${EndIf}
FunctionEnd

Section "Desktop" SEC_APP
  SetShellVarContext current
  ReadRegStr $0 HKCU "${UNINSTALL}" "InstallLocation"
  ${If} $0 != "$INSTDIR"
  ${OrIf} $isolated == "yes"
    ${If} ${FileExists} "$INSTDIR\Harbor.exe"
    ${OrIf} ${FileExists} "$INSTDIR\Uninstall.exe"
    ${OrIf} ${FileExists} "$INSTDIR\LICENSE.txt"
    ${OrIf} ${FileExists} "$INSTDIR\THIRD-PARTY-NOTICES.txt"
      MessageBox MB_ICONSTOP "$(DirInUse)" /SD IDOK
      SetErrorLevel 4
      Abort
    ${EndIf}
  ${EndIf}
  SetOutPath "$INSTDIR"
  SetOverwrite try
  ClearErrors
  File "..\..\build\Harbor.exe"
  ${If} ${Errors}
    MessageBox MB_ICONSTOP "$(CloseApp)" /SD IDOK
    SetErrorLevel 5
    Abort
  ${EndIf}
  SetOverwrite on
  File /oname=LICENSE.txt "..\..\LICENSE"
  File /oname=THIRD-PARTY-NOTICES.txt "..\..\build\THIRD-PARTY-NOTICES.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  ${If} $isolated != "yes"
    CreateShortCut "$SMPROGRAMS\${PRODUCT}.lnk" "$INSTDIR\Harbor.exe"
    WriteRegStr HKCU "${UNINSTALL}" "DisplayName" "${PRODUCT}"
    WriteRegStr HKCU "${UNINSTALL}" "DisplayVersion" "${VERSION}"
    WriteRegStr HKCU "${UNINSTALL}" "Publisher" "MCP Harbor Desktop contributors"
    WriteRegStr HKCU "${UNINSTALL}" "DisplayIcon" "$INSTDIR\Harbor.exe"
    WriteRegStr HKCU "${UNINSTALL}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "${UNINSTALL}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
    WriteRegStr HKCU "${UNINSTALL}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
    WriteRegDWORD HKCU "${UNINSTALL}" "NoModify" 1
    WriteRegDWORD HKCU "${UNINSTALL}" "NoRepair" 1
  ${EndIf}
SectionEnd

Section "Uninstall"
  SetShellVarContext current
  StrCpy $1 0
retry_remove:
  ClearErrors
  Delete "$INSTDIR\Harbor.exe"
  IfFileExists "$INSTDIR\Harbor.exe" 0 removed
  IntOp $1 $1 + 1
  Sleep 250
  IntCmp $1 20 locked retry_remove locked
locked:
  MessageBox MB_ICONSTOP "$(CloseApp)" /SD IDOK
  SetErrorLevel 5
  Abort
removed:
  ReadRegStr $0 HKCU "${UNINSTALL}" "InstallLocation"
  ${If} $0 == "$INSTDIR"
    Delete "$SMPROGRAMS\${PRODUCT}.lnk"
    DeleteRegKey HKCU "${UNINSTALL}"
  ${EndIf}
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\THIRD-PARTY-NOTICES.txt"
  ; The original process can hold a handle until the NSIS handoff exits.
  StrCpy $1 0
retry_self:
  ClearErrors
  Delete "$INSTDIR\Uninstall.exe"
  IfFileExists "$INSTDIR\Uninstall.exe" 0 self_removed
  IntOp $1 $1 + 1
  Sleep 250
  IntCmp $1 20 locked retry_self locked
self_removed:
  RMDir "$INSTDIR"
SectionEnd
