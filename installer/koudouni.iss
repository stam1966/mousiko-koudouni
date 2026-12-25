; Εγκατάσταση «Μουσικό Κουδούνι» (Inno Setup 6). Χτίζεται στο GitHub Actions:
;   iscc /DAppVersion=1.1.0 installer\koudouni.iss
#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif

[Setup]
AppId={{5D0E7B52-93C4-4B0E-8E6B-2C7A61F4D9A3}
AppName=Μουσικό Κουδούνι
AppVersion={#AppVersion}
AppVerName=Μουσικό Κουδούνι {#AppVersion}
AppPublisher=Σταμάτης Κοκολόγος (22ο Δημ. Σχ. Λαμίας)
AppPublisherURL=https://github.com/stam1966/mousiko-koudouni
; Η ίδια θέση που χρησιμοποιεί και η «εκκίνηση με τα Windows» της εφαρμογής
DefaultDirName={localappdata}\Programs\MousikoKoudouni
DisableDirPage=yes
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
OutputDir=..\dist
OutputBaseFilename=MousikoKoudouni_Setup
SetupIconFile=..\app.ico
UninstallDisplayIcon={app}\MousikoKoudouni.exe
UninstallDisplayName=Μουσικό Κουδούνι
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
CloseApplications=no
RestartApplications=no

[Languages]
#ifexist AddBackslash(SourcePath) + "Greek.isl"
Name: "el"; MessagesFile: "{#SourcePath}\Greek.isl"
#else
Name: "el"; MessagesFile: "compiler:Default.isl"
#endif

[Tasks]
Name: "autostart"; Description: "Να ξεκινά μαζί με τα Windows, για να χτυπά μόνο του κάθε πρωί"; Check: FirstInstall
Name: "desktopicon"; Description: "Εικονίδιο στην επιφάνεια εργασίας"

[Files]
Source: "..\dist\MousikoKoudouni.exe"; DestDir: "{app}"; Flags: ignoreversion; Check: Is64BitInstallMode
Source: "..\dist\MousikoKoudouni_32bit.exe"; DestDir: "{app}"; DestName: "MousikoKoudouni.exe"; Flags: ignoreversion; Check: not Is64BitInstallMode
Source: "..\README_EL.txt"; DestDir: "{app}"; DestName: "ΟΔΗΓΙΕΣ.txt"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"; Flags: ignoreversion
Source: "..\web\fonts\OFL_*.txt"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\Μουσικό Κουδούνι"; Filename: "{app}\MousikoKoudouni.exe"
Name: "{autodesktop}\Μουσικό Κουδούνι"; Filename: "{app}\MousikoKoudouni.exe"; Tasks: desktopicon

[Registry]
; Ακριβώς η τιμή που γράφει και η εφαρμογή (win_windows.go), ώστε ο διακόπτης στις Ρυθμίσεις να συμφωνεί
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "MousikoKoudouni"; ValueData: """{app}\MousikoKoudouni.exe"" --hidden"; Tasks: autostart

[Run]
Filename: "{app}\MousikoKoudouni.exe"; Description: "Άνοιγμα της εφαρμογής"; Flags: nowait postinstall skipifsilent
Filename: "{app}\MousikoKoudouni.exe"; Parameters: "--hidden"; Flags: nowait; Check: WizardSilent

[UninstallRun]
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM MousikoKoudouni.exe"; Flags: runhidden; RunOnceId: "stop"

[Messages]
el.FinishedLabel=Το Μουσικό Κουδούνι εγκαταστάθηκε. Χτυπά όσο υπάρχει το εικονίδιό του δίπλα στο ρολόι, ακόμη και με κλειστό παράθυρο.

[Code]
var
  First: Boolean;

function InitializeSetup(): Boolean;
begin
  { σε αναβάθμιση δεν πειράζεται η επιλογή που έχει κάνει ο χρήστης στις Ρυθμίσεις }
  First := not FileExists(ExpandConstant('{localappdata}\Programs\MousikoKoudouni\MousikoKoudouni.exe'));
  Result := True;
end;

function FirstInstall(): Boolean;
begin
  Result := First;
end;

procedure StopApp();
var
  R: Integer;
begin
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM MousikoKoudouni.exe', '', SW_HIDE, ewWaitUntilTerminated, R);
  Exec(ExpandConstant('{sys}\taskkill.exe'), '/F /IM MousikoKoudouni_32bit.exe', '', SW_HIDE, ewWaitUntilTerminated, R);
  Sleep(700);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  StopApp();
  Result := '';
end;

procedure CurUninstallStepChanged(Step: TUninstallStep);
begin
  if Step = usPostUninstall then
    RegDeleteValue(HKEY_CURRENT_USER, 'Software\Microsoft\Windows\CurrentVersion\Run', 'MousikoKoudouni');
end;
