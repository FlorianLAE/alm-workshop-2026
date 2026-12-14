package main

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Counts every request on /workshop, split by HTTP method and status code
var workshopRequests = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "workshop_requests_total",
		Help: "Number of requests on the /workshop endpoint.",
	},
	[]string{"method", "code"},
)
