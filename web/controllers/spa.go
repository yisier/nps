package controllers

import (
	"encoding/json"
	"html/template"
	"strconv"
	"strings"

	"ehang.io/nps/bridge"
	"ehang.io/nps/lib/common"
	"ehang.io/nps/lib/file"
	"ehang.io/nps/lib/version"
	"ehang.io/nps/server"

	"github.com/astaxie/beego"
)

// newSpaConfig builds the bootstrap object embedded into the Vue shell page.
func newSpaConfig(c *beego.Controller, extra map[string]interface{}) template.JS {
	settings := file.GetDb().GetGlobalSettings()

	authenticated := c.GetSession("auth") == true
	isAdmin := false
	if v, ok := c.GetSession("isAdmin").(bool); ok {
		isAdmin = v
	}
	username := ""
	if v, ok := c.GetSession("username").(string); ok {
		username = v
	}

	ip := common.GetIpByAddr(c.Ctx.Request.Host)
	if global := file.GetDb().GetGlobal(); global != nil && global.ServerUrl != "" && global.ServerUrl != ip {
		ip = strings.ReplaceAll(global.ServerUrl, "http://", "")
		ip = strings.ReplaceAll(ip, "https://", "")
	}

	tlsEnable := bridge.ServerTlsEnable
	tunnelPort := strconv.Itoa(server.Bridge.TunnelPort)
	tlsPort := strconv.Itoa(beego.AppConfig.DefaultInt("tls_bridge_port", 8025))
	bridgePortText := tunnelPort
	if tlsEnable {
		bridgePortText = tunnelPort + " / " + tlsPort
	}

	win := "./npc"
	if common.IsWindows() {
		win = "npc.exe"
	}

	httpProxyPort := beego.AppConfig.String("http_proxy_port")
	if httpProxyPort != "" && httpProxyPort != "80" && settings.ShowHttpProxyPort {
		httpProxyPort = ":" + httpProxyPort
	} else {
		httpProxyPort = ""
	}

	cfg := map[string]interface{}{
		"webBaseUrl":              beego.AppConfig.String("web_base_url"),
		"version":                 version.VERSION,
		"authenticated":           authenticated,
		"isAdmin":                 isAdmin,
		"username":                username,
		"bridgeType":              beego.AppConfig.String("bridge_type"),
		"tlsEnable":               tlsEnable,
		"tunnelPort":              tunnelPort,
		"tlsPort":                 tlsPort,
		"bridgePortText":          bridgePortText,
		"win":                     win,
		"ip":                      ip,
		"httpProxyPort":           httpProxyPort,
		"allowFlowLimit":          settings.AllowFlowLimit,
		"allowRateLimit":          settings.AllowRateLimit,
		"allowConnectionNumLimit": settings.AllowConnectionNumLimit,
		"allowTunnelNumLimit":     settings.AllowTunnelNumLimit,
		"allowMultiIp":            settings.AllowMultiIp,
		"allowLocalProxy":         settings.AllowLocalProxy,
		"allowUserLogin":          settings.AllowUserLogin,
		"allowUserRegister":       settings.AllowUserRegister,
		"allowUserChangeUsername": settings.AllowUserChangeUsername,
		"systemInfoDisplay":       settings.SystemInfoDisplay,
		"openCaptcha":             settings.OpenCaptcha,
	}
	for k, v := range extra {
		cfg[k] = v
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		b = []byte("{}")
	}
	return template.JS(b)
}

func renderSPA(c *beego.Controller, extra map[string]interface{}) {
	c.Data["web_base_url"] = beego.AppConfig.String("web_base_url")
	c.Data["version"] = version.VERSION
	c.Data["spaConfig"] = newSpaConfig(c, extra)
	c.Layout = ""
	c.TplName = "spa.html"
}
