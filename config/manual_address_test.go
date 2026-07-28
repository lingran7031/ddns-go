package config

import (
	"testing"

	"gopkg.in/yaml.v3"
)

// TestNormalizeManualAddress 验证手动地址的格式、地址族与规范化结果。
func TestNormalizeManualAddress(t *testing.T) {
	tests := []struct {
		name    string
		address string
		ipv4    bool
		want    string
		wantErr bool
	}{
		{name: "IPv4", address: " 203.0.113.10 ", ipv4: true, want: "203.0.113.10"},
		{name: "IPv6", address: " 2001:0db8:0:0:0:0:0:10 ", ipv4: false, want: "2001:db8::10"},
		{name: "IPv4地址族错误", address: "2001:db8::10", ipv4: true, wantErr: true},
		{name: "IPv6地址族错误", address: "203.0.113.10", ipv4: false, wantErr: true},
		{name: "IPv4映射地址", address: "::ffff:192.0.2.1", ipv4: false, wantErr: true},
		{name: "IPv4映射地址不能作为IPv4", address: "::ffff:192.0.2.1", ipv4: true, wantErr: true},
		{name: "带区域标识的IPv6", address: "fe80::1%eth0", ipv4: false, wantErr: true},
		{name: "CIDR", address: "203.0.113.10/24", ipv4: true, wantErr: true},
		{name: "带端口的IPv6", address: "[2001:db8::10]:53", ipv4: false, wantErr: true},
		{name: "越界的IPv4", address: "999.0.0.1", ipv4: true, wantErr: true},
		{name: "域名", address: "example.com", ipv4: true, wantErr: true},
		{name: "空地址", address: " ", ipv4: true, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeManualAddress(tt.address, tt.ipv4)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("normalizeManualAddress() 未返回错误，结果为 %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizeManualAddress() 返回错误: %v", err)
			}
			if got != tt.want {
				t.Fatalf("normalizeManualAddress() = %q，期望 %q", got, tt.want)
			}
		})
	}
}

// TestValidateManualAddresses 验证启用的手动地址会在保存前统一规范化。
func TestValidateManualAddresses(t *testing.T) {
	conf := DnsConfig{}
	conf.Ipv4.Enable = true
	conf.Ipv4.GetType = "manual"
	conf.Ipv4.Address = " 203.0.113.10 "
	conf.Ipv6.Enable = true
	conf.Ipv6.GetType = "manual"
	conf.Ipv6.Address = " 2001:0db8:0:0:0:0:0:10 "

	if err := conf.ValidateManualAddresses(); err != nil {
		t.Fatalf("ValidateManualAddresses() 返回错误: %v", err)
	}
	if conf.Ipv4.Address != "203.0.113.10" {
		t.Fatalf("IPv4 地址 = %q，期望 %q", conf.Ipv4.Address, "203.0.113.10")
	}
	if conf.Ipv6.Address != "2001:db8::10" {
		t.Fatalf("IPv6 地址 = %q，期望 %q", conf.Ipv6.Address, "2001:db8::10")
	}
}

// TestValidateManualAddressesSkipsInactive 验证未启用或非手动模式不会校验残留地址。
func TestValidateManualAddressesSkipsInactive(t *testing.T) {
	conf := DnsConfig{}
	conf.Ipv4.Enable = false
	conf.Ipv4.GetType = "manual"
	conf.Ipv4.Address = "invalid"
	conf.Ipv6.Enable = true
	conf.Ipv6.GetType = "url"
	conf.Ipv6.Address = "invalid"

	if err := conf.ValidateManualAddresses(); err != nil {
		t.Fatalf("ValidateManualAddresses() 不应校验未使用的地址: %v", err)
	}
}

// TestGetManualAddresses 验证运行时会使用手动指定的 IPv4 和 IPv6 地址。
func TestGetManualAddresses(t *testing.T) {
	conf := DnsConfig{}
	conf.Ipv4.GetType = "manual"
	conf.Ipv4.Address = " 203.0.113.20 "
	conf.Ipv6.GetType = "manual"
	conf.Ipv6.Address = "2001:0db8:0:0:0:0:0:20"

	if got := conf.GetIpv4Addr(); got != "203.0.113.20" {
		t.Fatalf("GetIpv4Addr() = %q，期望 %q", got, "203.0.113.20")
	}
	if got := conf.GetIpv6Addr(); got != "2001:db8::20" {
		t.Fatalf("GetIpv6Addr() = %q，期望 %q", got, "2001:db8::20")
	}
}

// TestManualAddressYAMLRoundTrip 验证新字段可持久化，旧配置缺少字段时仍可读取。
func TestManualAddressYAMLRoundTrip(t *testing.T) {
	conf := DnsConfig{}
	conf.Ipv4.Enable = true
	conf.Ipv4.GetType = "manual"
	conf.Ipv4.Address = "203.0.113.40"
	conf.Ipv6.Enable = true
	conf.Ipv6.GetType = "manual"
	conf.Ipv6.Address = "2001:db8::40"

	data, err := yaml.Marshal(conf)
	if err != nil {
		t.Fatalf("序列化手动地址配置失败: %v", err)
	}
	var roundTrip DnsConfig
	if err := yaml.Unmarshal(data, &roundTrip); err != nil {
		t.Fatalf("反序列化手动地址配置失败: %v", err)
	}
	if roundTrip.Ipv4.Address != conf.Ipv4.Address || roundTrip.Ipv6.Address != conf.Ipv6.Address {
		t.Fatalf("手动地址往返失败: IPv4=%q, IPv6=%q", roundTrip.Ipv4.Address, roundTrip.Ipv6.Address)
	}
	if roundTrip.Ipv4.GetType != "manual" || roundTrip.Ipv6.GetType != "manual" {
		t.Fatalf("手动获取方式往返失败: IPv4=%q, IPv6=%q", roundTrip.Ipv4.GetType, roundTrip.Ipv6.GetType)
	}

	const legacy = `
ipv4:
  enable: true
  gettype: url
  url: https://api.ipify.org
ipv6:
  enable: true
  gettype: netInterface
`
	var legacyConf DnsConfig
	if err := yaml.Unmarshal([]byte(legacy), &legacyConf); err != nil {
		t.Fatalf("读取旧配置失败: %v", err)
	}
	if legacyConf.Ipv4.Address != "" || legacyConf.Ipv6.Address != "" {
		t.Fatalf("旧配置的手动地址应为空: IPv4=%q, IPv6=%q", legacyConf.Ipv4.Address, legacyConf.Ipv6.Address)
	}
	if legacyConf.Ipv4.GetType != "url" || legacyConf.Ipv6.GetType != "netInterface" {
		t.Fatalf("旧配置获取方式发生变化: IPv4=%q, IPv6=%q", legacyConf.Ipv4.GetType, legacyConf.Ipv6.GetType)
	}
}
