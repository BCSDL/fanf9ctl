package main

import (
	"errors"
	"testing"
	"time"
)

type flakyFanLink struct {
	link
	writes int
}

func (l *flakyFanLink) Write([]byte) error {
	l.writes++
	if l.writes == 1 {
		return errors.New("write failed")
	}
	return nil
}

func TestEmergencyRetryWithoutReapply(t *testing.T) {
	lk := &flakyFanLink{}
	c := &Controller{cfg: defaultConfig(), lk: lk, curve: DefaultFanCurve(), settings: defaultSettings()}
	c.curve.Enabled = true
	c.settings.FanAI = true
	c.cfg.ReapplyMS = 0
	c.settings.Speed = 0
	previous := c.buildFrame(c.settings)
	c.lastSet = previous
	hot := thermalReading{CPU: 95}
	c.applyReading(lk, hot)
	if c.settings.Speed != 0 || c.lastSet != previous || lk.writes != 1 {
		t.Fatal("failed write reported as applied")
	}
	c.applyReading(lk, hot)
	if c.settings.Speed != 3 || c.lastSet[5+offSpeed] != 3 || lk.writes != 2 || c.lastErr != "" {
		t.Fatal("failed to retry emergency gear")
	}
	c.settings.FanAI = false
	c.settings.Speed = 1
	c.applyReading(lk, hot)
	if c.settings.Speed != 1 || lk.writes != 2 {
		t.Fatal("automatic policy overrode manual control")
	}
}

func TestSimulationCurveGears(t *testing.T) {
	sim := newSimLink()
	defer sim.Close()
	c := &Controller{cfg: defaultConfig()}
	s := defaultSettings()
	for gear := 0; gear < 4; gear++ {
		s.Speed = gear
		set := c.buildFrame(s)
		if err := sim.Write(set[:]); err != nil {
			t.Fatal(err)
		}
		read := LightRead()
		if err := sim.Write(read[:]); err != nil {
			t.Fatal(err)
		}
		timeout := time.After(time.Second)
		for {
			select {
			case b := <-sim.Notifications():
				lc, ok := ParseLightConfig(b)
				if !ok {
					continue
				}
				if int(lc.Speed) != gear {
					t.Fatalf("simulated gear %d, expected %d", lc.Speed, gear)
				}
			case <-timeout:
				t.Fatal("no simulated reply")
			}
			break
		}
	}
}
