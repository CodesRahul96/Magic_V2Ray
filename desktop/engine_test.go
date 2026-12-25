package main

import (
	"encoding/json"
	"testing"
)

func TestPatchConfig(t *testing.T) {
	in := `{"inbounds":[{"tag":"tun-in","protocol":"tun","settings":{"mtu":1350}}],
	"routing":{"rules":[{"port":"53","outboundTag":"dns-out"},{"outboundTag":"proxy"}]}}`
	out, err := patchConfig([]byte(in), []string{"game.exe"}, []string{"192.168.0.0/16"}, []string{"100.64.0.0/10"}, "auto", true, false)
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Inbounds []struct{ Settings map[string]any }
		Routing  struct{ Rules []map[string]any }
	}
	json.Unmarshal(out, &c)
	if c.Inbounds[0].Settings["autoOutboundsInterface"] != "auto" || c.Inbounds[0].Settings["mtu"] != float64(1350) {
		t.Fatal(c.Inbounds[0].Settings)
	}
	if len(c.Routing.Rules) != 5 || c.Routing.Rules[1]["outboundTag"] != "direct" || c.Routing.Rules[2]["outboundTag"] != "direct" || c.Routing.Rules[3]["outboundTag"] != "proxy" {
		t.Fatal(c.Routing.Rules)
	}
}
