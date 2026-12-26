#!/bin/bash

proname=gowebview

VERFILE="VERSION"
Version=`cat $VERFILE`

TIMEOUT=1

if [ $# = 1 ] ; then
    VER=$1
    Version=""$VER
else
    echo "not set version, using " $Version
    echo "pls confirm(press enter, will do it in $TIMEOUT second)"
    read -t $TIMEOUT

fi

target=$proname-win.exe
BUILD_TYPE="win"

ARCH_NAME1=`uname -m`
# check for platform
if [ $ARCH_NAME1 = "x86_64" ]; then
    SYS=`uname -s`
    if [ $SYS = "Linux" ]; then
        BUILD_TYPE="linux"
        target=$proname
    else
        target=$proname-win.exe
    fi
elif [ $ARCH_NAME1 = "aarch64" ]; then
    BUILD_TYPE="arm"
    target=$proname-arm
elif [ $ARCH_NAME1 = "loongarch64" ]; then
    BUILD_TYPE="mips"
    target=$proname-mips
fi

# CI 交叉编译时可通过 OUT_NAME 指定输出文件名（配合 GOOS/GOARCH 环境变量）
if [ -n "$OUT_NAME" ]; then
    target="$OUT_NAME"
fi

echo "build for platform:" $BUILD_TYPE " version:" $Version " output file:" $target

BuildDate=`date +'%Y-%m-%d '`
BuildTime1=`date +'%H:%M:%S'`
BuildTime=$BuildDate$BuildTime1

AutoRelease=`cat auto_release 2>/dev/null`


CGO_ENABLED=0 GO111MODULE=on go build -mod=vendor -ldflags "-s -w -X '$proname/server.BuildTime=${BuildTime}' -X '$proname/server.Version=${Version}'  -X '$proname/server.AutoRelease=${AutoRelease}'" -o $target . || exit 1

if [ $BUILD_TYPE != "win" ] && [ -z "$OUT_NAME" ]; then
    echo "need copy" $target "to bin"
    mkdir -p bin
    cp $target bin/$target
fi
