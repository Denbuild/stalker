package main

import (
	"testing"
	"time"
)

func TestNewFrontChangesPreparationButNotDispatchedForecast(t *testing.T) {
	s, k, n := setup(t)
	q := func() string { return planBody("marsh", n.Unix()/300, `["suit","filter","repeller"]`) }
	old := call(t, s, "POST", "expeditions", k, q(), 201)
	*n = n.Add(5 * time.Minute)
	v := call(t, s, "POST", "preview", k, q(), 200)
	if v["protected"] != false || v["guarded"] != false {
		t.Fatal(v)
	}
	p := call(t, s, "GET", "base", k, "", 200)
	r := p["reports"].([]any)[0].(map[string]any)
	if r["damage"] != float64(0) || old["readiness"].(map[string]any)["protected"] != true {
		t.Fatal(r)
	}
}
