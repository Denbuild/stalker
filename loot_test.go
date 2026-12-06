package main

import (
	"strings"
	"testing"
	"time"
)

func TestArtifactRequiresSignalDetectorAndContainer(t *testing.T) {
	for _, tc := range []struct {
		name, gear string
		wait       time.Duration
		want       bool
	}{{"complete", `["detector","case"]`, 0, true}, {"missing container", `["detector"]`, 0, false}, {"quiet window", `["detector","case"]`, 5 * time.Minute, false}} {
		t.Run(tc.name, func(t *testing.T) {
			s, k, n := setup(t) // Earn enough for both specialist items via the starter route.
			for i := 0; i < 2; i++ {
				call(t, s, "POST", "expeditions", k, planBody("cottages", n.Unix()/300, `[]`), 201)
				*n = n.Add(time.Second)
				call(t, s, "POST", "base/sell", k, `{"item":"scrap"}`, 200)
			}
			for _, id := range []string{"detector", "case"} {
				call(t, s, "POST", "base/buy", k, `{"item":"`+id+`"}`, 200)
			}
			*n = n.Add(tc.wait)
			q := strings.NewReplacer("resources", "artifacts", "cautious", "balanced").Replace(planBody("station", n.Unix()/300, tc.gear))
			v := call(t, s, "POST", "preview", k, q, 200)
			if v["goal_ready"] != tc.want {
				t.Fatal(v)
			}
			call(t, s, "POST", "expeditions", k, q, 201)
			*n = n.Add(time.Second)
			p := call(t, s, "GET", "base", k, "", 200)
			if (p["stock"].(map[string]any)["artifact"] == float64(1)) != tc.want {
				t.Fatal(p)
			}
		})
	}
}
