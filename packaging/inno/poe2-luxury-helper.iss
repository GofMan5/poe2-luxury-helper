; POE2 Luxury Helper — Inno Setup 6 Compact Installer Script
; Per-user installation (no admin / UAC required), LZMA2/ultra64 compression,
; preserves user config, SQLite DB, and DPAPI secrets in %APPDATA%\poe2-luxury-helper.

#ifndef MyAppVersion
  #define MyAppVersion "0.0.4"
#endif

#define MyAppName "POE2 Luxury Helper"
#define MyAppPublisher "GofMan5"
#define MyAppURL "https://github.com/GofMan5/poe2-luxury-helper"
#define MyAppExeName "poe2overlay.exe"
#define MyProbeExeName "poe2probe.exe"

[Setup]
AppId={{8B4A3E10-7D2F-4E91-9A63-52F8D0C41E7B}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} v{#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}/issues
AppUpdatesURL={#MyAppURL}/releases
DefaultDirName={localappdata}\Programs\POE2LuxuryHelper
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir=..\..\dist
OutputBaseFilename=POE2LuxuryHelper-{#MyAppVersion}-Setup
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern
LicenseFile=..\..\LICENSE
UninstallDisplayIcon={app}\{#MyAppExeName}
CloseApplications=force
RestartApplications=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked
Name: "startup"; Description: "Launch automatically with Windows"; GroupDescription: "Startup:"

[Files]
Source: "..\..\bin\{#MyAppExeName}"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\bin\{#MyProbeExeName}"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\configs\config.example.toml"; DestDir: "{app}\configs"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{group}\Uninstall {#MyAppName}"; Filename: "{uninstallexe}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "POE2LuxuryHelper"; ValueData: """{app}\{#MyAppExeName}"""; Flags: uninsdeletevalue; Tasks: startup

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "{cm:LaunchProgram,{#StringChange(MyAppName, '&', '&&')}}"; Flags: nowait postinstall skipifsilent

[Code]
function InitializeSetup(): Boolean;
var
  ResultCode: Integer;
begin
  // Terminate any stale older poe2overlay instances (e.g. v0.0.1/v0.0.2 without single-instance mutex).
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM poe2overlay.exe', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Result := True;
end;
