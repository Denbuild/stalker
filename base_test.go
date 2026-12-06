package main

import (
	"strings"
	"testing"
	"time"
)

func TestBaseCycle(t *testing.T) {
	s, k, n := setup(t)
	act := func(action, item string, code int) map[string]any {
		return call(t, s, "POST", "base/"+action, k, `{"item":"`+item+`"}`, code)
	}
	p := act("buy", "insulator", 200)
	if p["money"] != float64(4) {
		t.Fatal(p)
	}
	act("buy", "detector", 409)
	q := strings.Replace(planBody("marsh", n.Unix()/300, `["coat"]`), "cautious", "risky", 1)
	call(t, s, "POST", "expeditions", k, q, 201)
	act("repair", "coat", 409)
	*n = n.Add(time.Second)
	p = act("sell", "scrap", 200)
	if p["health"].(float64) >= 100 || p["gear"].(map[string]any)["coat"] != float64(2) {
		t.Fatal(p)
	}
	p = act("repair", "coat", 200)
	if p["gear"].(map[string]any)["coat"] != float64(3) {
		t.Fatal(p)
	}
	p = call(t, s, "POST", "base/rest", k, "", 200)
	if p["recover_until"] == nil {
		t.Fatal(p)
	}
	call(t, s, "POST", "expeditions", k, q, 409)
	*n = n.Add(2 * time.Second)
	p = call(t, s, "GET", "base", k, "", 200)
	if p["health"] != float64(100) || p["recover_until"] != nil {
		t.Fatal(p)
	}
}
