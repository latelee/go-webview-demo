// Package mobile 提供 gomobile bind 的可导出入口，把内嵌 Web 服务打包进 Android APK。
//
// 宿主 App（WebView 壳）职责：
//  1. 把随 APK 打包的静态资源（assets/static）解压到可写目录（getFilesDir()/static）；
//  2. 调用 Mobile.start(dataDir, port) 启动内嵌服务（非阻塞）；
//  3. 用 WebView 打开 http://127.0.0.1:port。
//
// 约束：本包导出的函数只使用 gomobile 支持的类型（string / int32 / error 等）。
package mobile

import (
	"fmt"

	"gowebview/server"
)

const defaultPort = 9001

var running bool

// Start 以 dataDir 为可写根目录、port 为监听端口，非阻塞启动内嵌 Web 服务。
func Start(dataDir string, port int32) error {
	if running {
		return nil
	}
	if port <= 0 {
		port = defaultPort
	}
	staticDir := server.StaticDirInData(dataDir)

	running = true
	go func() {
		server.Run(int(port), staticDir)
	}()

	fmt.Println("gowebview mobile: embedded server started on port", port, "static:", staticDir,
		"version:", server.Version, "buildTime:", server.BuildTime, "autoRelease:", server.AutoRelease)
	return nil
}

// Stop 复位运行标志。
func Stop() error {
	running = false
	return nil
}

// Port 返回默认监听端口，供宿主拼接访问地址。
func Port() int32 {
	return defaultPort
}
