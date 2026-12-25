# Εγκατάσταση, αναβάθμιση ενώ τρέχει, απεγκατάσταση. Τα στοιχεία του χρήστη πρέπει να μένουν.
$ErrorActionPreference = 'Stop'
$setup = (Resolve-Path dist/MousikoKoudouni_Setup.exe).Path
$exe = "$env:LOCALAPPDATA\Programs\MousikoKoudouni\MousikoKoudouni.exe"
$run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$cfg = Join-Path $env:USERPROFILE 'Documents\Μουσικό Κουδούνι\rythmiseis.json'
$u = 'http://127.0.0.1:8795'; $h = @{ Origin = $u }
function Install { $p = Start-Process $setup '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -PassThru; $null = $p.Handle; if (-not $p.WaitForExit(120000)) { throw 'Το Setup κόλλησε' }; if ($p.ExitCode) { throw "Setup: $($p.ExitCode)" } }
function State { foreach ($i in 1..40) { try { return Invoke-RestMethod "$u/api/state" } catch { Start-Sleep -Milliseconds 500 } }; throw 'Δεν άνοιξε μετά την εγκατάσταση' }
function Auto { (Get-ItemProperty $run).PSObject.Properties.Name -contains 'MousikoKoudouni' }
# το smoke.ps1 αφήνει εδώ αντίγραφο από την «εκκίνηση με τα Windows»· θέλουμε καθαρή πρώτη εγκατάσταση
if (Test-Path $exe) { Remove-Item $exe }
Install
State | Out-Null
if (-not (Invoke-RestMethod "$u/api/config").autostart) { throw 'Η εφαρμογή δεν βλέπει την αυτόματη εκκίνηση του Setup' }
$lnk = Join-Path ([Environment]::GetFolderPath('Programs')) 'Μουσικό Κουδούνι.lnk'
if (-not (Test-Path $lnk)) { throw 'Λείπει το εικονίδιο στην Έναρξη' }
Invoke-RestMethod "$u/api/cmd" -Method Post -Headers $h -Body '{"do":"vol","val":37}' | Out-Null
Invoke-RestMethod "$u/api/cmd" -Method Post -Headers $h -Body '{"do":"autostart","val":0}' | Out-Null
$old = (Get-Process MousikoKoudouni).Id
Install   # αναβάθμιση ενώ τρέχει
if ((State).vol -ne 37) { throw 'Η αναβάθμιση έχασε τις ρυθμίσεις' }
if ((Get-Process MousikoKoudouni).Id -contains $old) { throw 'Έμεινε ανοιχτή η παλιά έκδοση' }
if (Auto) { throw 'Η αναβάθμιση άλλαξε την επιλογή αυτόματης εκκίνησης' }
Invoke-RestMethod "$u/api/cmd" -Method Post -Headers $h -Body '{"do":"autostart","val":1}' | Out-Null
$un = Get-ChildItem (Split-Path $exe) -Filter 'unins*.exe' | Select-Object -First 1
Start-Process $un.FullName '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART'
foreach ($i in 1..20) { if (-not (Test-Path $exe)) { break }; Start-Sleep 1 }
if (Test-Path $exe) { throw 'Έμεινε το πρόγραμμα' }
if (Auto) { throw 'Έμεινε η αυτόματη εκκίνηση' }
if (-not (Test-Path $cfg)) { throw 'Σβήστηκαν οι ρυθμίσεις του χρήστη' }
Write-Host 'Εγκατάσταση, αναβάθμιση, απεγκατάσταση: εντάξει'
