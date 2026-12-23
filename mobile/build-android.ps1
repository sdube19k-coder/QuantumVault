$ErrorActionPreference="Stop"
Push-Location "$PSScriptRoot/../backend"
try {
 $env:CGO_ENABLED="1"
 $env:GOOS="android"
 $env:GOARCH="arm64"
 $env:CC="$env:ANDROID_HOME/ndk/28.2.13676358/toolchains/llvm/prebuilt/windows-x86_64/bin/aarch64-linux-android28-clang.cmd"
 go build -buildmode=c-shared -o ../mobile/android/app/src/main/jniLibs/arm64-v8a/libqv.so ./mobilebridge
 if ($LASTEXITCODE) {throw "Native build failed"}
} finally { Pop-Location }
