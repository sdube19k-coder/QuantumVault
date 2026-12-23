# Run from PowerShell 7. Reuse existing state and never initialize a new chain.
$ErrorActionPreference='Stop'
$root=$PSScriptRoot
$genesis=Get-Content "$root/chain/devnet/0/config/genesis.json" -Raw | ConvertFrom-Json
if($genesis.chain_id -notmatch '^qv-test-[0-9a-f]{16}$'){throw 'No valid local genesis'}
$adb="$env:ANDROID_HOME/platform-tools/adb.exe"
$jobs=@()
$forwarded=$false
function Test-QVListener([int]$Port){
 $socket=[Net.Sockets.TcpClient]::new()
 try{$socket.Connect('127.0.0.1',$Port);return $true}catch{return $false}finally{$socket.Dispose()}
}
try {
 $ports=@(27200,27201,27202,27203,4173,8443)
 $listening=@($ports | Where-Object {Test-QVListener $_})
 if($listening.Count -gt 0 -and $listening.Count -ne 6){throw 'Partial network or port conflict. Check existing validator and relay terminals.'}
 if($listening.Count -eq 0){
  foreach($module in 'chain','backend'){
   Push-Location "$root/$module"
   try{
    if($module -eq 'chain'){go build -o quantumchain.exe .}else{go build -o ../chain/qvrelay.exe ./cmd/companion}
    if($LASTEXITCODE){throw "Failed to build $module"}
   }finally{Pop-Location}
  }
  foreach($n in 0..3){
    $jobs+=Start-Job -WorkingDirectory "$root/chain" -ArgumentList $n -ScriptBlock {param($node) ./quantumchain.exe $node}
  }
  $jobs+=Start-Job -WorkingDirectory "$root/backend" -ArgumentList $genesis.chain_id -ScriptBlock {param($network) $env:QV_CHAIN_ID=$network; ../chain/qvrelay.exe}
 }
 $deadline=(Get-Date).AddSeconds(60)
 do{
  if((Get-Date) -gt $deadline){throw 'Local network did not start'}
  Start-Sleep -Milliseconds 600
  $ready=@($ports|Where-Object {Test-QVListener $_}).Count -eq 6
 }until($ready)
 $network=Invoke-RestMethod 'http://127.0.0.1:27200/account/community-pool'
 if($network.Chain -ne $genesis.chain_id){throw 'Different network already running'}
 if(!(& $adb reverse --list | Select-String 'tcp:8443 tcp:8443')){
   & $adb reverse --no-rebind tcp:8443 tcp:8443
   if($LASTEXITCODE){throw 'Connect one authorized Android phone via USB and check port 8443'}
   $forwarded=$true
 }
 for($attempt=1;$attempt -le 12;$attempt++){
   try { & "$root/check-devnet.ps1"; break }
   catch { if($attempt -eq 12){throw};Start-Sleep -Seconds 1 }
 }
 Write-Host 'Open http://127.0.0.1:4173/pair.html and select Approvals on your phone.'
 if($jobs.Count){
  Write-Host 'Leave this terminal open. Press Ctrl+C to stop the services launched here.'
  $ended=Wait-Job -Job $jobs -Any
  Receive-Job -Job $ended
  throw 'A devnet process exited.'
 }
}finally{
 if($jobs.Count){
  if($forwarded){& $adb reverse --remove tcp:8443}
  $jobs | Stop-Job
  $jobs | Remove-Job
 }
}

