package main

import (
	"fmt"
	"testing"
	"time"
)

func setup(t *testing.T) (*Server, string, *time.Time) {
	n := time.Unix(1800000000, 0).UTC()
	s := &Server{dir: t.TempDir(), now: func() time.Time { return n }, unit: time.Second}
	g := call(t, s, "POST", "guests", "", "", 201)
	return s, g["token"].(string), &n
}
func planBody(zone string, epoch int64, gear string) string {
	return fmt.Sprintf(`{"zone":%q,"forecast":%d,"duration":"short","goal":"resources","behavior":"cautious","gear":%s}`, zone, epoch, gear)
}
func TestPreparationUsesForecastAndCargo(t *testing.T) {
	s, k, n := setup(t)
	world := call(t, s, "GET", "world", k, "", 200)
	if len(world["zones"].([]any)) < 3 {
		t.Fatal(world)
	}
	epoch := n.Unix() / 300
	preview := func(g string) map[string]any {
		return call(t, s, "POST", "preview", k, planBody("marsh", epoch, g), 200)
	}
	bare := preview(`[]`)
	suited := preview(`["suit","filter"]`)
	if bare["protected"] == true || suited["protected"] != true || bare["free_volume"].(float64) <= suited["free_volume"].(float64) {
		t.Fatal(bare, suited)
	}
	call(t, s, "POST", "preview", k, planBody("marsh", epoch, `["suit","coat"]`), 400)
	call(t, s, "POST", "preview", k, planBody("marsh", epoch-1, `[]`), 409)
}
