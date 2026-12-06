package main

import (
	"net/http"
	"strings"
	"time"
)

var prices = map[string]int{"scrap": 3, "parts": 7, "sample": 12, "artifact": 28}

func baseAction(r *http.Request, p *Player, now time.Time, unit time.Duration) *problem {
	conflict := func(msg string) *problem { return &problem{409, msg} }
	if p.Active != nil {
		return conflict("Дождитесь возвращения")
	}
	action := strings.TrimPrefix(r.URL.Path, "/api/base/")
	if action == "rest" || action == "heal" {
		if p.Recovery != nil || p.Health == 100 {
			return conflict("Лечение сейчас не требуется")
		}
		delay := 2 * unit
		if action == "heal" {
			if p.Money < 4 {
				return conflict("Для медпункта нужны 4 кредита")
			}
			p.Money -= 4
			delay = unit
		}
		until := now.Add(delay)
		p.Recovery = &until
		return nil
	}
	var req struct {
		Item string `json:"item"`
	}
	if !decode(r, &req) {
		return &problem{400, "Укажите предмет"}
	}
	id := req.Item
	if action == "sell" {
		price, ok := prices[id]
		if !ok {
			return &problem{400, "Неизвестная добыча"}
		}
		if p.Stock[id] < 1 {
			return conflict("На складе нет предмета")
		}
		p.Stock[id]--
		p.Money += price
		return nil
	}
	i, ok := items[id]
	if !ok {
		return &problem{400, "Неизвестный предмет"}
	}
	_, owned := p.Gear[id]
	consumable := id == "filter" || id == "ammo"
	price := i.Price
	if action == "repair" {
		if !owned || consumable || p.Gear[id] == 3 {
			return conflict("Ремонт невозможен")
		}
		price = 2
	} else if owned && !consumable {
		return conflict("Вещь уже куплена")
	}
	if p.Money < price {
		return conflict("Недостаточно денег")
	}
	p.Money -= price
	if consumable {
		p.Gear[id]++
	} else {
		p.Gear[id] = 3
	}
	return nil
}
