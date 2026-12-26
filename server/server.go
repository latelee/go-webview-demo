// Package server 提供 GoWebView 的内嵌 Web 服务：gin + 静态页面 + 系统信息接口。
package server

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/host"
	"gopkg.in/yaml.v2"
)

var (
	BuildTime   string
	Version     string
	AutoRelease string
)

const (
	// DefaultPort 默认监听端口。
	DefaultPort = 9001
	// DefaultConfigFile 默认配置文件。
	DefaultConfigFile = "config.yaml"
	// DefaultStaticDir 默认前端页面目录。
	DefaultStaticDir = "./data/static"
	// Greeting 首页第一行文案。
	Greeting = "Hell World"
)

// Config 服务配置，来自 config.yaml。
type Config struct {
	Gin struct {
		Port      int    `yaml:"port"`
		StaticDir string `yaml:"static_dir"`
	} `yaml:"gin"`
}

// InfoResponse 四行文字全部由后端返回。
type InfoResponse struct {
	Line1 string `json:"line1"`
	Line2 string `json:"line2"`
	Line3 string `json:"line3"`
	Line4 string `json:"line4"`
}

// LoadConfig 读取配置文件；文件不存在或字段为空时使用代码内默认值。
func LoadConfig(path string) Config {
	cfg := Config{}
	cfg.Gin.Port = DefaultPort
	cfg.Gin.StaticDir = DefaultStaticDir

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("gowebview: config not found, use defaults:", path)
		return cfg
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		fmt.Println("gowebview: config parse failed, use defaults:", err)
		cfg.Gin.Port = DefaultPort
		cfg.Gin.StaticDir = DefaultStaticDir
		return cfg
	}
	if cfg.Gin.Port <= 0 {
		cfg.Gin.Port = DefaultPort
	}
	if strings.TrimSpace(cfg.Gin.StaticDir) == "" {
		cfg.Gin.StaticDir = DefaultStaticDir
	}
	return cfg
}

func getVersion() (ret string) {
	// 从编译脚本中获取
	ret = fmt.Sprintf("version: %v build: %v", Version, BuildTime)
	if AutoRelease != "" {
		ret += fmt.Sprintf(" (%v)", AutoRelease)
	}
	return
}

// Run 启动 gin 服务（阻塞），监听指定端口并提供静态目录。
func Run(port int, staticDir string) {
	if port <= 0 {
		port = DefaultPort
	}
	if strings.TrimSpace(staticDir) == "" {
		staticDir = DefaultStaticDir
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	r.GET("/api/info", func(c *gin.Context) {
		info := InfoResponse{
			Line1: Greeting,
			Line2: getVersion(),
			Line3: sysInfoLine(),
			Line4: time.Now().Format("2006-01-02 15:04:05"),
		}
		fmt.Printf("gowebview: GET /api/info -> %s | %s | %s | %s\n", info.Line1, info.Line2, info.Line3, info.Line4)
		c.JSON(http.StatusOK, info)
	})

	// 访问 "/" 时返回静态目录下的 index.html。
	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(staticDir, "index.html"))
	})

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("gowebview: listening on %s, static=%s, version=%s\n", addr, staticDir, Version)
	if err := r.Run(addr); err != nil {
		fmt.Println("gowebview: server stopped:", err)
	}
}

// sysInfoLine 返回"主机 | 系统名 | 内核名 | 硬件架构 | CPU"一行信息。
func sysInfoLine() string {
	hostname, osName, kernel, arch := "-", "-", "-", "-"
	if h, err := host.Info(); err == nil {
		hostname = h.Hostname
		osName = h.OS
		kernel = h.KernelVersion
		arch = h.KernelArch
	} else {
		fmt.Println("gowebview: host.Info failed:", err)
	}

	cpuName := "-"
	if cs, err := cpu.Info(); err == nil && len(cs) > 0 {
		cpuName = cs[0].ModelName
	} else if err != nil {
		fmt.Println("gowebview: cpu.Info failed:", err)
	}
	if strings.TrimSpace(cpuName) == "" {
		cpuName = "-"
	}

	return fmt.Sprintf("%s | %s | %s | %s | %s", hostname, osName, kernel, arch, cpuName)
}

// StaticDirInData 拼接 dataDir 下的 static 目录（供 Android 壳使用）。
func StaticDirInData(dataDir string) string {
	return filepath.Join(dataDir, "static")
}
