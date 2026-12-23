$ErrorActionPreference='Stop'
$adb="$env:ANDROID_HOME/platform-tools/adb.exe"
$cc="$env:ANDROID_HOME/ndk/28.2.13676358/toolchains/llvm/prebuilt/windows-x86_64/bin/aarch64-linux-android28-clang.cmd"
$lib="$PSScriptRoot/../android/app/src/main/jniLibs/arm64-v8a"
$target="/data/local/tmp/qv-recovery-$([Guid]::NewGuid().ToString('N'))"
$binary="$PSScriptRoot/../build/qv-recovery"
& $cc "$PSScriptRoot/recovery.c" "-I$lib" "-L$lib" -lqv -o $binary
if($LASTEXITCODE){throw 'Compile failed'}
& $adb shell mkdir $target
if($LASTEXITCODE){throw 'Unable to create temporary directory'}
try{
 & $adb push $binary "$lib/libqv.so" "$target/"
 if($LASTEXITCODE){throw 'Unable to copy test library'}
 & $adb shell chmod 700 "$target/qv-recovery"
 & $adb shell "LD_LIBRARY_PATH=$target $target/qv-recovery"
 if($LASTEXITCODE){throw 'Native recovery checks failed'}
}finally{
 & $adb shell rm "$target/qv-recovery" "$target/libqv.so"
 & $adb shell rmdir $target
}
