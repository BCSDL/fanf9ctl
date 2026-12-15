package main

import (
	"fmt"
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

const alwaysUseTemperature = false

type thermalPolicy struct {
	curvePolicy
}

func (p *thermalPolicy) next(cur int, r thermalReading, now time.Time) int {
	return p.nextCurve(cur, r.CPU, r.GPU, 0, now, DefaultFanCurve())
}

func (c *Controller) TemperatureLabel() string {
	c.mu.Lock()
	temp := c.auto.temp
	connected := c.lk != nil && c.settings.FanAI && c.curve.Enabled
	c.mu.Unlock()
	if connected && temp.CPU > 0 {
		return temp.label()
	}
	if connected && temp.GPU > 0 {
		return fmt.Sprintf("CPU %d%%  GPU %d°C", cpuLoad(), temp.GPU)
	}
	return fmt.Sprintf("CPU %d%%", cpuLoad())
}

func (c *Controller) resetFanPolicyLocked() {
	c.auto = autoGear{}
}
