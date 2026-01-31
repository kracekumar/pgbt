package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	listen := flag.String("listen", ":9001", "listen address")
	flag.Parse()

	registry := prometheus.NewRegistry()
	registry.MustRegister(sampleGauge())

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

	server := &http.Server{
		Addr:    *listen,
		Handler: mux,
	}

	log.Printf("sample metrics server listening on %s", *listen)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func sampleGauge() prometheus.Collector {
	gauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "pgbt_sample_requests_total",
			Help: "Sample metric for local Prometheus testing.",
		},
		[]string{"status"},
	)

	go func() {
		for {
			gauge.WithLabelValues("ok").Set(float64(time.Now().Second()))
			gauge.WithLabelValues("error").Set(float64(time.Now().Second()) / 2)
			time.Sleep(5 * time.Second)
		}
	}()

	return gauge
}
