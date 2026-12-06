package main

import (
	"reflect"
	"testing"
	"time"
)

func TestTripSettlesOnceAfterRestart(t *testing.T) {
	s, k, n := setup(t)
	plan := planBody("marsh", n.Unix()/300, `["suit","filter","repeller","ammo"]`)
	start := call(t, s, "POST", "expeditions", k, plan, 201)
	if start["ends_at"] != n.Add(time.Second).Format(time.RFC3339) {
		t.Fatal(start)
	}
	call(t, s, "POST", "expeditions", k, plan, 409)
	*n = n.Add(time.Second - time.Nanosecond)
	if call(t, s, "GET", "base", k, "", 200)["active"] == nil {
		t.Fatal("early return")
	}
	s = &Server{dir: s.dir, now: s.now, unit: s.unit}
	*n = n.Add(time.Nanosecond)
	p := call(t, s, "GET", "base", k, "", 200)
	if p["active"] != nil || p["health"] != float64(100) || p["stock"].(map[string]any)["scrap"] == nil || len(p["reports"].([]any)) != 1 {
		t.Fatal(p)
	}
	if !reflect.DeepEqual(p, call(t, s, "GET", "base", k, "", 200)) {
		t.Fatal("second settlement")
	}
}
