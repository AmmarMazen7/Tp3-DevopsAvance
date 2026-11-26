package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

// Fault-injection knobs (environment variables)
var (
	errRate  = envFloat("ERROR_RATE", 0)  // probability of HTTP 500
	slowRate = envFloat("SLOW_RATE", 0)   // probability of a "slow" request
	slowMs   = envFloat("SLOW_MS", 600)   // latency of slow requests
	fastMs   = envFloat("FAST_MS", 15)    // latency of normal requests
	cpuMs    = envFloat("CPU_MS", 1.5)    // CPU time burned per request
	sink     float64
)

func envFloat(k string, d float64) float64 {
	if v := os.Getenv(k); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return d
}

func threadCPUNs() (int64, bool) {
	var ru syscall.Rusage
	if err := syscall.Getrusage(1, &ru); err != nil { // 1 = RUSAGE_THREAD
		return 0, false
	}
	return ru.Utime.Nano() + ru.Stime.Nano(), true
}

// burnCPU consumes `ms` milliseconds of real CPU time (not wall time), so that a
// Kubernetes CPU limit really constrains throughput.
func burnCPU(ms float64) {
	if ms <= 0 {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	target := int64(ms * 1e6)
	start, ok := threadCPUNs()
	deadline := time.Now().Add(2 * time.Second)
	x := 1.0
	for {
		for i := 0; i < 2000; i++ {
			x = x*1.0000001 + 0.5
		}
		if !ok || time.Now().After(deadline) {
			break
		}
		now, _ := threadCPUNs()
		if now-start >= target {
			break
		}
	}
	sink = x
}

func priceHandler(w http.ResponseWriter, r *http.Request) {
	if rand.Float64() < errRate {
		http.Error(w, `{"error":"injected failure"}`, http.StatusInternalServerError)
		return
	}
	burnCPU(cpuMs)
	d := fastMs
	if rand.Float64() < slowRate {
		d = slowMs
	}
	time.Sleep(time.Duration(d * float64(time.Millisecond)))
	qty, _ := strconv.Atoi(r.URL.Query().Get("qty"))
	if qty < 1 {
		qty = 1
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"item":       r.URL.Query().Get("item"),
		"qty":        qty,
		"unit_price": 9.99,
		"price":      9.99 * float64(qty),
	})
}

func main() {
	http.HandleFunc("/price", priceHandler)
	log.Printf("pricing-engine on :8080 err=%.2f slow=%.2f slowMs=%.0f fastMs=%.0f cpuMs=%.2f", errRate, slowRate, slowMs, fastMs, cpuMs)
	log.Fatal(http.ListenAndServe(":8080", nil))
}