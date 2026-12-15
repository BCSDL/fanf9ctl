package main

import (
	"fmt"
	"math"
	"time"
)

type thermalReading struct {
	CPU, GPU int // 摄氏度，0 表示无数据
}

func (r thermalReading) label() string {
	if r.CPU == 0 {
		return ""
	}
	if r.GPU == 0 {
		return fmt.Sprintf("CPU %d°C", r.CPU)
	}
	return fmt.Sprintf("CPU %d°C  GPU %d°C", r.CPU, r.GPU)
}

type thermalStep struct {
	cpuUp, gpuUp, cpuDown, gpuDown int
	rise, fall                     time.Duration
}

// 从安静到超能的三个相邻档位边界，升档看较热的一方，降档要求同时冷却。
var transitions = [...]thermalStep{
	{63, 54, 57, 48, 12 * time.Second, 90 * time.Second},
	{75, 66, 68, 60, 6 * time.Second, 60 * time.Second},
	{85, 76, 78, 70, 4 * time.Second, 45 * time.Second},
}

type thermalPolicy struct {
	last, fallSince time.Time
	riseSince       [len(transitions)]time.Time
	cpuAvg, gpuAvg  float64
}

// 指数平滑，升温的时间常数为 6 秒，降温为 14 秒。
func smoothTemp(prev float64, raw int, dt float64) float64 {
	if raw == 0 || prev == 0 || dt <= 0 {
		return float64(raw)
	}
	tau := 6.0
	if float64(raw) < prev {
		tau = 14
	}
	return prev + (float64(raw)-prev)*(1-math.Exp(-dt/tau))
}

func (p *thermalPolicy) next(cur int, r thermalReading, now time.Time) int {
	dt := now.Sub(p.last).Seconds()
	if dt > 10 || dt <= 0 { // 唤醒、采样中断后重新计时
		*p = thermalPolicy{}
	}
	p.last = now
	p.cpuAvg = smoothTemp(p.cpuAvg, r.CPU, dt)
	p.gpuAvg = smoothTemp(p.gpuAvg, r.GPU, dt)
	if r.CPU >= 90 || r.GPU >= 82 {
		p.riseSince = [len(transitions)]time.Time{}
		p.fallSince = time.Time{}
		return 3
	}

	// 高温时绕过均值，但仍需持续满足该档位的时间要求。
	fastGear := 0
	if r.CPU >= 85 || r.GPU >= 76 {
		fastGear = 3
	} else if r.CPU >= 79 || r.GPU >= 70 {
		fastGear = 2
	}

	// 每档独立计时，避免温度反复越过更高门槛时，较低档位的计时也被清零。
	next := cur
	for i, th := range transitions {
		hot := i+1 <= fastGear || p.cpuAvg >= float64(th.cpuUp) || p.gpuAvg >= float64(th.gpuUp)
		if i+1 <= cur || !hot {
			p.riseSince[i] = time.Time{}
			continue
		}
		if p.riseSince[i].IsZero() {
			p.riseSince[i] = now
		}
		if now.Sub(p.riseSince[i]) >= th.rise {
			next = i + 1
		}
	}

	if cur > 0 && next == cur {
		th := transitions[cur-1]
		if p.cpuAvg <= float64(th.cpuDown) && p.gpuAvg <= float64(th.gpuDown) &&
			r.CPU < th.cpuUp && r.GPU < th.gpuUp {
			if p.fallSince.IsZero() {
				p.fallSince = now
			}
			if now.Sub(p.fallSince) < th.fall {
				return cur
			}
			next = cur - 1
		}
	}
	p.fallSince = time.Time{}
	return next
}
