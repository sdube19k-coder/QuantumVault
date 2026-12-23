$ErrorActionPreference='Stop'
$address=(Get-Content "$PSScriptRoot/chain/genesis-account.local" -Raw).Trim()
$views=foreach($node in 0..3){
 try{
  $view=Invoke-RestMethod "http://127.0.0.1:2720$node/account/$address" -TimeoutSec 2
  [pscustomobject]@{Node=$node;Chain=$view.Chain;Height=$view.Height;Root=$view.Root;Balance=$view.Balance;Nonce=$view.Nonce;Transfers=$view.History.Count}
 }catch{Write-Warning "Validator $node unavailable"}
}
$views | Format-Table Node,Height,Balance,Nonce,Transfers,Root
if(!($views | Group-Object Chain,Height,Root | Where-Object Count -ge 3)){throw 'No matching quorum in this sample. Retry after the next block.'}
