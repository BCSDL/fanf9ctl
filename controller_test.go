package main

import "testing"

func TestMatchDevicesReturnsAllSameName(t *testing.T) {
	devs := []DeviceInfo{
		{Address: "d1:02:d1:64:fc:42", Name: "LEGION_F9_BT"},
		{Address: "d3:ae:b7:96:59:d7", Name: "MX Anywhere 3S"},
		{Address: "d1:02:d1:0f:af:ee", Name: "LEGION_F9_BT"},
	}
	got := matchDevices(devs, "", "F9_BT")
	if len(got) != 2 {
		t.Fatalf("got %d candidates, want 2: %+v", len(got), got)
	}
	if got[0].Address != devs[0].Address || got[1].Address != devs[2].Address {
		t.Fatalf("same-name devices must keep their stable order, got %+v", got)
	}
}

func TestMatchDevicesRanking(t *testing.T) {
	devs := []DeviceInfo{
		{Address: "aa:bb:cc:dd:ee:01", Name: "LEGION_F9_BT"},
		{Address: "aa:bb:cc:dd:ee:02", Name: "F9_BT"},
		{Address: "aa:bb:cc:dd:ee:03", Name: "LEGION_F9_BT_2"},
	}
	// 地址匹配优先于名称匹配，即使它在列表后面。
	got := matchDevices(devs, "aa:bb:cc:dd:ee:03", "F9_BT")
	if len(got) != 1 || got[0].Address != "aa:bb:cc:dd:ee:03" {
		t.Fatalf("address match = %+v", got)
	}
	// 名称完全相等的排在子串匹配之前。
	got = matchDevices(devs[:1:1], "", "F9_BT")
	if len(got) != 1 || got[0].Address != "aa:bb:cc:dd:ee:01" {
		t.Fatalf("substring match = %+v", got)
	}
	sub := []DeviceInfo{devs[2], devs[1]}
	got = matchDevices(sub, "", "F9_BT")
	if len(got) != 2 || got[0].Address != devs[1].Address || got[1].Address != devs[2].Address {
		t.Fatalf("exact-name match should rank first: %+v", got)
	}
}

func TestMatchDevicesSingleFallback(t *testing.T) {
	one := []DeviceInfo{{Address: "aa:bb:cc:dd:ee:01", Name: "Some Fan"}}
	got := matchDevices(one, "", "F9_BT")
	if len(got) != 1 || got[0].Address != one[0].Address {
		t.Fatalf("single-device fallback = %+v", got)
	}
	// 多个设备都没匹配上时不能乱连其中一个。
	two := []DeviceInfo{one[0], {Address: "aa:bb:cc:dd:ee:02", Name: "Mouse"}}
	if got := matchDevices(two, "", "F9_BT"); got != nil {
		t.Fatalf("ambiguous no-match should return nil, got %+v", got)
	}
}
