package main

import (
	"fmt"
	"hash/fnv"
	"slices"
	"time"
)

type Trip struct {
	Plan      Plan      `json:"plan"`
	Readiness Preview   `json:"readiness"`
	Started   time.Time `json:"started_at"`
	Ends      time.Time `json:"ends_at"`
}
type Report struct {
	Trip    Trip           `json:"trip"`
	Outcome string         `json:"outcome"`
	Events  []string       `json:"events"`
	Damage  int            `json:"damage"`
	Loot    map[string]int `json:"loot"`
	Wear    map[string]int `json:"wear"`
}

func settle(p *Player, n time.Time) bool {
	if p.Recovery != nil && !n.Before(*p.Recovery) {
		p.Recovery = nil
		p.Health = 100
		return true
	}
	t := p.Active
	if t == nil || n.Before(t.Ends) {
		return false
	}
	q, v := t.Plan, t.Readiness
	d := durations[q.Duration]
	r := Report{Trip: *t, Outcome: "Вернулся с маршрута", Loot: map[string]int{}, Wear: map[string]int{}, Events: []string{"Переход завершён. Погода: " + v.Zone.Weather}}
	event := func(s string) { r.Events = append(r.Events, s) }
	risk := 0
	if !v.Protected {
		risk += v.Zone.Intensity
		event("Погодная защита не подошла.")
	} else {
		event("Комплект выдержал воздействие погоды.")
	}
	if !v.Guarded {
		risk++
		event("Не удалось сдержать угрозу: " + v.Zone.Mutant)
	} else {
		event("Подготовка помогла миновать встречу: " + v.Zone.Mutant)
	}
	search := d + 1
	if risk > 0 && q.Behavior == "cautious" {
		r.Outcome = "Досрочный отход"
		search = 1
		event("По приказу сталкер развернулся при первой угрозе.")
	} else {
		r.Damage = risk * (4 + d)
		if q.Behavior == "risky" {
			r.Damage *= 2
			search += 2
		}
		if r.Damage > 0 {
			r.Outcome = "Вернулся раненым"
		}
	}
	if r.Damage > 0 {
		event(fmt.Sprintf("На обратном пути зафиксированы травмы: −%d здоровья.", r.Damage))
	}
	p.Health = max(1, p.Health-r.Damage)
	has := func(id string) bool { return slices.Contains(q.Gear, id) }
	space := v.Free
	take := func(id string, count int) {
		qty := min(count, space)
		if qty > 0 {
			space -= qty
			r.Loot[id] += qty
			p.Stock[id] += qty
		}
	}
	if r.Outcome != "Досрочный отход" {
		switch q.Goal {
		case "samples":
			if q.Zone == "marsh" && has("sampler") {
				take("sample", d)
				event("Пробоотборник извлёк болотный образец.")
			} else {
				event("Для образца нужны болота и пробоотборник.")
			}
		case "artifacts":
			if !v.Zone.Active {
				event("В этом окне нет активного артефакта.")
			} else if !has("detector") || !has("case") {
				event("Для поиска нужен детектор, для перевозки — контейнер.")
			} else {
				take("artifact", 1)
				event("Детектор нашёл сигнал; контейнер изолировал находку.")
			}
		}
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(t.Started.Format(time.RFC3339Nano)))
	if q.Zone != "cottages" && search > 1 && h.Sum32()%2 == 0 {
		take("parts", 1)
	}
	take("scrap", search)
	if space == 0 {
		event("Рюкзак заполнен: остальное оставлено на месте.")
	}
	for _, id := range q.Gear {
		cost := 1
		switch id {
		case "ammo":
			if !has("carbine") || v.Zone.Mutant != "Бегуны" {
				continue
			}
		case "filter":
			if v.Zone.Weather != "Едкий туман" {
				continue
			}
		default:
			cost = d
		}
		cost = min(cost, p.Gear[id])
		p.Gear[id] -= cost
		r.Wear[id] = cost
	}
	event("Сталкер добрался до базы; доставленные вещи на складе.")
	p.XP++
	p.Reports = append(p.Reports, r)
	if len(p.Reports) > 20 {
		p.Reports = p.Reports[len(p.Reports)-20:]
	}
	p.Active = nil
	return true
}
