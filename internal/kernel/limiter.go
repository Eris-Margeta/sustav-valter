package kernel

import (
	"fmt"
	"time"

	"github.com/Eris-Margeta/sustav-valter/internal/style"
)

// RateLimiter kontrolira brzinu izvršavanja
type RateLimiter struct {
	Interval     time.Duration
	SafetyBuffer time.Duration
	LastRequest  time.Time
}

func NewRateLimiter(rpm int) *RateLimiter {
	// Izračunaj interval (npr. 60s / 2 RPM = 30s)
	interval := time.Second * 60 / time.Duration(rpm)

	// Fiksni sigurnosni buffer od 15 sekundi
	buffer := time.Second * 15

	style.SystemLog("LIMITER", fmt.Sprintf("Postavljen RPM: %d (Interval: %s + Buffer: %s)", rpm, interval, buffer))

	return &RateLimiter{
		Interval:     interval,
		SafetyBuffer: buffer,
		// Postavljamo LastRequest u prošlost tako da je prvi request odmah dostupan
		LastRequest: time.Now().Add(-(interval + buffer)),
	}
}

// Wait blokira izvršavanje dok se ne otvori slot
func (r *RateLimiter) Wait() {
	timeSinceLast := time.Since(r.LastRequest)
	requiredWait := r.Interval + r.SafetyBuffer

	if timeSinceLast < requiredWait {
		sleepDuration := requiredWait - timeSinceLast

		// Vizualizacija čekanja da korisnik zna što se događa
		style.SystemLog("LIMITER", fmt.Sprintf("Dosegnut RPM limit. Čekanje %v...", sleepDuration.Round(time.Second)))

		time.Sleep(sleepDuration)
	}

	r.LastRequest = time.Now()
}
