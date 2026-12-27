package controllers

import (
	"encoding/json"
	"errors"
	"strings"

	"ehang.io/nps/lib/file"
)

type GlobalController struct {
	BaseController
}

func (s *GlobalController) Index() {
	s.Data["menu"] = "global"
	s.SetInfo("global")

	global := file.GetDb().GetGlobal()
	settings := file.GetDb().GetGlobalSettings()
	blackIpList := ""
	serverUrl := ""
	if global != nil {
		blackIpList = strings.Join(global.BlackIpList, "\r\n")
		serverUrl = global.ServerUrl
	}

	s.Data["globalBlackIpList"] = blackIpList
	s.Data["serverUrl"] = serverUrl
	s.Data["allowPorts"] = settings.AllowPorts
	s.Data["ipLimit"] = settings.IpLimit
	s.Data["showHttpProxyPort"] = settings.ShowHttpProxyPort
	s.Data["allowFlowLimit"] = settings.AllowFlowLimit
	s.Data["allowRateLimit"] = settings.AllowRateLimit
	s.Data["allowConnectionNumLimit"] = settings.AllowConnectionNumLimit
	s.Data["allowTunnelNumLimit"] = settings.AllowTunnelNumLimit
	s.Data["allowMultiIp"] = settings.AllowMultiIp
	s.Data["allowLocalProxy"] = settings.AllowLocalProxy
	s.Data["allowUserLogin"] = settings.AllowUserLogin
	s.Data["allowUserRegister"] = settings.AllowUserRegister
	s.Data["allowUserChangeUsername"] = settings.AllowUserChangeUsername
	s.Data["openCaptcha"] = settings.OpenCaptcha
	s.Data["systemInfoDisplay"] = settings.SystemInfoDisplay
	s.Data["httpAddOriginHeader"] = settings.HttpAddOriginHeader

	s.display("global/index")
}

// Get 返回全局参数 JSON 数据，供 Vue 页面使用。
func (s *GlobalController) Get() {
	global := file.GetDb().GetGlobal()
	settings := file.GetDb().GetGlobalSettings()
	blackIpList := ""
	serverUrl := ""
	if global != nil {
		blackIpList = strings.Join(global.BlackIpList, "\r\n")
		serverUrl = global.ServerUrl
	}
	s.Data["json"] = map[string]interface{}{
		"status": 1,
		"data": map[string]interface{}{
			"globalBlackIpList":       blackIpList,
			"serverUrl":               serverUrl,
			"allowPorts":              settings.AllowPorts,
			"ipLimit":                 settings.IpLimit,
			"showHttpProxyPort":       settings.ShowHttpProxyPort,
			"allowFlowLimit":          settings.AllowFlowLimit,
			"allowRateLimit":          settings.AllowRateLimit,
			"allowConnectionNumLimit": settings.AllowConnectionNumLimit,
			"allowTunnelNumLimit":     settings.AllowTunnelNumLimit,
			"allowMultiIp":            settings.AllowMultiIp,
			"allowLocalProxy":         settings.AllowLocalProxy,
			"allowUserLogin":          settings.AllowUserLogin,
			"allowUserRegister":       settings.AllowUserRegister,
			"allowUserChangeUsername": settings.AllowUserChangeUsername,
			"openCaptcha":             settings.OpenCaptcha,
			"systemInfoDisplay":       settings.SystemInfoDisplay,
			"httpAddOriginHeader":     settings.HttpAddOriginHeader,
			"certList":                certListOrEmpty(settings.CertList),
		},
	}
	s.ServeJSON()
	s.StopRun()
}

// Save 保存全局参数。global.json 会同时更新内存和文件，保存后相关配置立即生效。
func (s *GlobalController) Save() {
	if s.Ctx.Request.Method == "GET" {
		s.Data["menu"] = "global"
		s.SetInfo("save global")
		s.display()
		return
	}

	global := file.GetDb().GetGlobal()
	if global == nil {
		global = new(file.Glob)
	}
	global.BlackIpList = RemoveRepeatedElement(strings.Split(s.getEscapeString("globalBlackIpList"), "\r\n"))
	global.ServerUrl = s.getEscapeString("serverUrl")
	global.AllowPorts = globalStringPtr(strings.TrimSpace(s.getEscapeString("allowPorts")))
	global.IpLimit = globalBoolPtr(s.GetBoolNoErr("ipLimit"))
	global.ShowHttpProxyPort = globalBoolPtr(s.GetBoolNoErr("showHttpProxyPort"))
	global.AllowFlowLimit = globalBoolPtr(s.GetBoolNoErr("allowFlowLimit"))
	global.AllowRateLimit = globalBoolPtr(s.GetBoolNoErr("allowRateLimit"))
	global.AllowConnectionNumLimit = globalBoolPtr(s.GetBoolNoErr("allowConnectionNumLimit"))
	global.AllowTunnelNumLimit = globalBoolPtr(s.GetBoolNoErr("allowTunnelNumLimit"))
	global.AllowMultiIp = globalBoolPtr(s.GetBoolNoErr("allowMultiIp"))
	global.AllowLocalProxy = globalBoolPtr(s.GetBoolNoErr("allowLocalProxy"))
	global.AllowUserLogin = globalBoolPtr(s.GetBoolNoErr("allowUserLogin"))
	global.AllowUserRegister = globalBoolPtr(s.GetBoolNoErr("allowUserRegister"))
	global.AllowUserChangeUsername = globalBoolPtr(s.GetBoolNoErr("allowUserChangeUsername"))
	global.OpenCaptcha = globalBoolPtr(s.GetBoolNoErr("openCaptcha"))
	global.SystemInfoDisplay = globalBoolPtr(s.GetBoolNoErr("systemInfoDisplay"))
	global.HttpAddOriginHeader = globalBoolPtr(s.GetBoolNoErr("httpAddOriginHeader"))
	// certList 是 JSON 数组字符串（由前端把表单里的证书对序列化后提交）。
	// 老页面不传这个字段时保持原有列表不变；传了空数组表示清空。
	if raw := s.GetString("certList"); raw != "" {
		certList, err := parseCertList(raw)
		if err != nil {
			s.AjaxErr(err.Error())
			return
		}
		global.CertList = certList
	}

	if err := file.GetDb().SaveGlobal(global); err != nil {
		s.AjaxErr(err.Error())
		return
	}
	s.AjaxOk("save success")
}

// certListOrEmpty 保证 JSON 里返回 [] 而不是 null，方便前端直接遍历。
func certListOrEmpty(list []file.CertPair) []file.CertPair {
	if list == nil {
		return []file.CertPair{}
	}
	return list
}

// parseCertList 解析前端提交的证书对列表。
// 规则：证书和私钥必须成对填写；两项都空的条目直接忽略。
func parseCertList(raw string) ([]file.CertPair, error) {
	var list []file.CertPair
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil, errors.New("invalid certList")
	}
	out := make([]file.CertPair, 0, len(list))
	for _, item := range list {
		pair := file.CertPair{
			Remark: strings.TrimSpace(item.Remark),
			Cert:   strings.TrimSpace(item.Cert),
			Key:    strings.TrimSpace(item.Key),
		}
		if pair.Cert == "" && pair.Key == "" {
			continue
		}
		if pair.Cert == "" || pair.Key == "" {
			return nil, errors.New("certificate and private key must be filled in together")
		}
		out = append(out, pair)
	}
	return out, nil
}

func globalBoolPtr(value bool) *bool {
	return &value
}

func globalStringPtr(value string) *string {
	return &value
}
