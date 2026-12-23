$ErrorActionPreference='Stop'
Push-Location $PSScriptRoot
try {
 $pem=Get-Content ../backend/relay.pem -Raw
 $der=[Convert]::FromBase64String(($pem -replace '-----[^-]+-----',''))
 $pin=[Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($der)).ToLowerInvariant()
 pwsh -NoProfile -File ./build-android.ps1
 if($LASTEXITCODE){throw 'Native build failed'}
 flutter build apk --debug --target-platform android-arm64 --dart-define="QV_PIN=$pin"
 if($LASTEXITCODE){throw 'APK build failed'}
}finally{Pop-Location}
