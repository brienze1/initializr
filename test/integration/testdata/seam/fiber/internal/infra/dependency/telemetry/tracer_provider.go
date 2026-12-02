package telemetry

import (
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

var propagator = propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})

var tracerProviderOnce sync.Once
var tracerProviderInstance trace.TracerProvider

func GetTracerProvider() trace.TracerProvider {
	if tracerProviderInstance == nil {
		tracerProviderOnce.Do(func() {
			provider := noop.NewTracerProvider()
			otel.SetTracerProvider(provider)
			otel.SetTextMapPropagator(propagator)
			tracerProviderInstance = provider
		})
	}
	return tracerProviderInstance
}

func SetTracerProvider(provider trace.TracerProvider) {
	tracerProviderOnce.Do(func() {})
	tracerProviderInstance = provider
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagator)
}
