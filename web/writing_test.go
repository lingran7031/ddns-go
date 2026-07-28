package web

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/jeessy2/ddns-go/v6/config"
)

// TestGetDnsConfStrManualAddresses 验证手动地址能够从后端配置回显到页面。
func TestGetDnsConfStrManualAddresses(t *testing.T) {
	conf := config.DnsConfig{}
	conf.Ipv4.GetType = "manual"
	conf.Ipv4.Address = "203.0.113.30"
	conf.Ipv6.GetType = "manual"
	conf.Ipv6.Address = "2001:db8::30"

	var got []dnsConf4JS
	if err := json.Unmarshal([]byte(getDnsConfStr([]config.DnsConfig{conf})), &got); err != nil {
		t.Fatalf("解析页面配置失败: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("页面配置数量 = %d，期望 1", len(got))
	}
	if got[0].Ipv4Address != conf.Ipv4.Address {
		t.Fatalf("Ipv4Address = %q，期望 %q", got[0].Ipv4Address, conf.Ipv4.Address)
	}
	if got[0].Ipv6Address != conf.Ipv6.Address {
		t.Fatalf("Ipv6Address = %q，期望 %q", got[0].Ipv6Address, conf.Ipv6.Address)
	}
}

// TestWritingTemplateManualAddressControls 验证页面包含手动地址选项和输入框。
func TestWritingTemplateManualAddressControls(t *testing.T) {
	content, err := writingEmbedFile.ReadFile("writing.html")
	if err != nil {
		t.Fatalf("读取页面模板失败: %v", err)
	}

	html := string(content)
	for name, pattern := range map[string]string{
		"IPv4手动选项": `(?s)id="manualRadioIpv4"[^>]*value="manual"`,
		"IPv4地址输入": `(?s)name="Ipv4Address"[^>]*data-visible="manual"`,
		"IPv6手动选项": `(?s)id="manualRadioIpv6"[^>]*value="manual"`,
		"IPv6地址输入": `(?s)name="Ipv6Address"[^>]*data-visible="manual"`,
	} {
		if !regexp.MustCompile(pattern).MatchString(html) {
			t.Errorf("页面模板中的%s不完整", name)
		}
	}
}
