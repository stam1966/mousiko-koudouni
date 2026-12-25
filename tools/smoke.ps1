# Ανοίγει το πραγματικό EXE σε Windows και ελέγχει ότι δουλεύει.
param([string]$Exe, [int]$Port)
$ErrorActionPreference = 'Stop'
$data = Join-Path $env:RUNNER_TEMP "koudouni-$Port"
Start-Process $Exe -ArgumentList '--hidden', '--port', $Port, '--data', "`"$data`""
$u = "http://127.0.0.1:$Port"
$h = @{ Origin = $u }
function Cmd($b) { Invoke-RestMethod "$u/api/cmd" -Method Post -Headers $h -Body ($b | ConvertTo-Json) | Out-Null }
$s = $null
foreach ($i in 1..40) { try { $s = Invoke-RestMethod "$u/api/state"; break } catch { Start-Sleep -Milliseconds 500 } }
if (-not $s) { throw 'Δεν άνοιξε' }
$c = Invoke-RestMethod "$u/api/config"
if ($c.config.days[0].Count -ne 5 -or $c.config.lists.Count -ne 14) { throw 'Λάθος αρχικές ρυθμίσεις' }
Cmd @{ do = 'ring' }
Start-Sleep 2
$s = Invoke-RestMethod "$u/api/state"
if (-not $s.playing -or $s.title -ne 'Καμπανάκι') { throw "Δεν χτύπησε: $($s | ConvertTo-Json -Depth 3)" }
Write-Host "Παίζει: $($s.title). Ήχος: '$($s.audio)'"
Cmd @{ do = 'autostart'; val = 1 }
if (-not (Invoke-RestMethod "$u/api/config").autostart) { throw 'Δεν γράφτηκε η αυτόματη εκκίνηση' }
Cmd @{ do = 'autostart'; val = 0 }
Invoke-RestMethod "$u/api/backup" -Method Post -Headers $h -Body '{}' | Out-Null
Cmd @{ do = 'restart' }
Start-Sleep 6
Invoke-RestMethod "$u/api/state" | Out-Null
if ($s.audio) { # χωρίς κάρτα ήχου: πρέπει να ξαναδοκιμάσει μόνο του μετά από ένα λεπτό
  Start-Sleep 70
  Invoke-RestMethod "$u/api/state" | Out-Null
  $n = (Select-String -Path (Join-Path $data 'app.log') -Pattern 'Έναρξη' -Encoding utf8).Count
  if ($n -lt 3) { throw "Δεν ξαναδοκίμασε τον ήχο ($n εκκινήσεις)" }
}
Cmd @{ do = 'quit' }
Start-Sleep 3
$open = $true
try { Invoke-RestMethod "$u/api/state" -TimeoutSec 3 | Out-Null } catch { $open = $false }
Get-Content (Join-Path $data 'app.log') -Encoding utf8
if ($open) { throw 'Δεν έκλεισε' }
Write-Host 'Όλα εντάξει'
