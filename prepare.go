package main

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"time"
)

type Item struct {
	Name   string `json:"name"`
	Slot   string `json:"slot"`
	Mass   int    `json:"mass"`
	Volume int    `json:"volume"`
	Price  int    `json:"price"`
	Effect string `json:"effect"`
}

var items = map[string]Item{"coat": {"Полевой плащ", "body", 1, 1, 5, "Защищает от пыли"}, "suit": {"Гермокостюм", "body", 3, 2, 10, "С фильтром защищает от тумана"}, "insulator": {"Диэлектрик", "body", 3, 2, 14, "Защищает от разрядов"}, "filter": {"Фильтр", "head", 1, 1, 3, "Заряд на одну вылазку в туман"}, "carbine": {"Карабин", "weapon", 3, 2, 9, "С патронами сдерживает бегунов"}, "ammo": {"Магазин", "supply", 1, 1, 2, "Расходуется при встрече с бегунами"}, "repeller": {"Отпугиватель", "device", 2, 2, 9, "Сдерживает прыгунов"}, "sensor": {"Датчик движения", "device", 1, 1, 10, "Предупреждает о засаднике"}, "detector": {"Детектор", "device", 2, 2, 12, "Находит активные артефакты"}, "case": {"Изолированный контейнер", "pack", 2, 2, 12, "Позволяет доставить артефакт"}, "sampler": {"Пробоотборник", "device", 2, 2, 8, "Извлекает образцы"}}

type Zone struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Weather   string `json:"weather"`
	Mutant    string `json:"mutant"`
	Loot      string `json:"loot_hint"`
	Intensity int    `json:"intensity"`
	Active    bool   `json:"artifact_signal"`
}

func zones(epoch int64) []Zone {
	z := []Zone{{"cottages", "Заброшенные поселки", "Пылевой фронт", "Бегуны", "Лом и детали", 0, false}, {"marsh", "Ржавые болота", "Едкий туман", "Прыгуны", "Биоматериалы и реагенты", 0, false}, {"station", "Старая подстанция", "Сухая гроза", "Засадник", "Детали и электрические артефакты", 0, false}}
	if epoch%4 == 1 {
		z[1].Weather = "Сухая гроза"
		z[1].Mutant = "Бегуны"
		z[2].Weather = "Едкий туман"
		z[2].Mutant = "Прыгуны"
	}
	for i := range z {
		z[i].Intensity = 1 + int((epoch+int64(i))%2)
		z[i].Active = i != 0 && (epoch+int64(i))%3 != 0
	}
	return z
}
func world(n time.Time, u time.Duration) any {
	e := n.Unix() / 300
	return map[string]any{"forecast": e, "issued_at": time.Unix(e*300, 0).UTC(), "refresh_at": time.Unix((e+1)*300, 0).UTC(), "zones": zones(e), "loot_prices": prices, "gear": items, "durations": durations, "unit_seconds": u.Seconds(), "mass_limit": 10, "volume_limit": 9, "tutorial": []string{"Начните в Заброшенных поселках: плащ закрывает пыль, карабин с магазином сдерживает бегунов.", "Сравните два комплекта через preview. Оставьте место под добычу.", "Если нет денег, идите в поселки осторожно даже без вещей. Вернувшись, продайте лом."}}
}

var durations = map[string]int{"short": 1, "standard": 2, "long": 3}

type Plan struct {
	Zone     string   `json:"zone"`
	Forecast int64    `json:"forecast"`
	Duration string   `json:"duration"`
	Goal     string   `json:"goal"`
	Behavior string   `json:"behavior"`
	Gear     []string `json:"gear"`
}
type Preview struct {
	GoalReady bool     `json:"goal_ready"`
	Zone      Zone     `json:"zone"`
	Protected bool     `json:"protected"`
	Guarded   bool     `json:"guarded"`
	Free      int      `json:"free_volume"`
	Mass      int      `json:"mass"`
	Hints     []string `json:"hints"`
}
type problem struct {
	status int
	msg    string
}

func decode(r *http.Request, v any) bool {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func readPlan(r *http.Request, p Player, n time.Time) (q Plan, v Preview, e *problem) {
	bad := func(msg string) (Plan, Preview, *problem) { return q, v, &problem{400, msg} }
	if !decode(r, &q) {
		return bad("Некорректный план")
	}
	if q.Forecast != n.Unix()/300 {
		return q, v, &problem{409, "Обновите сводку"}
	}
	for _, z := range zones(q.Forecast) {
		if z.ID == q.Zone {
			v.Zone = z
		}
	}
	if v.Zone.ID == "" || durations[q.Duration] == 0 || !slices.Contains([]string{"resources", "samples", "artifacts"}, q.Goal) || !slices.Contains([]string{"cautious", "balanced", "risky"}, q.Behavior) {
		return bad("Проверьте зону, длительность, цель и поведение")
	}
	slots := map[string]bool{}
	v.Free = 9
	for _, id := range q.Gear {
		i, ok := items[id]
		if !ok || p.Gear[id] <= 0 || slots[i.Slot] {
			return bad("Вещь недоступна или слот занят")
		}
		slots[i.Slot] = true
		v.Free -= i.Volume
		v.Mass += i.Mass
	}
	if v.Free < 0 || v.Mass > 10 {
		return bad("Превышена нагрузка")
	}
	has := func(id string) bool { return slices.Contains(q.Gear, id) }
	switch v.Zone.Weather {
	case "Пылевой фронт":
		v.Protected = has("coat")
	case "Едкий туман":
		v.Protected = has("suit") && has("filter")
	case "Сухая гроза":
		v.Protected = has("insulator")
	}
	switch v.Zone.Mutant {
	case "Бегуны":
		v.Guarded = has("carbine") && has("ammo")
	case "Прыгуны":
		v.Guarded = has("repeller")
	case "Засадник":
		v.Guarded = has("sensor")
	}
	v.Hints = []string{}
	v.GoalReady = v.Free > 0
	switch q.Goal {
	case "samples":
		v.GoalReady = v.GoalReady && q.Zone == "marsh" && has("sampler")
	case "artifacts":
		v.GoalReady = v.GoalReady && v.Zone.Active && has("detector") && has("case")
	}
	if !v.GoalReady {
		v.Hints = append(v.Hints, "Цель недоступна: проверьте сводку, поисковые инструменты и свободный объём.")
	}
	if !v.Protected {
		v.Hints = append(v.Hints, "Нет защиты от погоды: "+v.Zone.Weather)
	}
	if !v.Guarded {
		v.Hints = append(v.Hints, "Не прикрыта встреча: "+v.Zone.Mutant)
	}
	if v.Free < 3 {
		v.Hints = append(v.Hints, "Мало места под добычу")
	}
	return q, v, nil
}
