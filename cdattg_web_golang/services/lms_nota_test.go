package services

import (
	"errors"
	"testing"
	"time"
)

func float64LMS(value float64) *float64 { return &value }

func TestValidarNotaActividadLMS(t *testing.T) {
	tests := []struct {
		name string
		nota *float64
		max  *float64
		want error
	}{
		{name: "sin calificacion", nota: nil, max: float64LMS(80), want: nil},
		{name: "cero permitido", nota: float64LMS(0), max: float64LMS(80), want: nil},
		{name: "maximo incluido", nota: float64LMS(80), max: float64LMS(80), want: nil},
		{name: "escala anterior sin maximo", nota: float64LMS(100), max: nil, want: nil},
		{name: "mayor al maximo", nota: float64LMS(81), max: float64LMS(80), want: errNotaMayorAlMaximo},
		{name: "negativa", nota: float64LMS(-1), max: float64LMS(80), want: errNotaFueraRango},
		{name: "mayor a cien", nota: float64LMS(101), max: nil, want: errNotaFueraRango},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidarNotaActividadLMS(tt.nota, tt.max); !errors.Is(err, tt.want) {
				t.Fatalf("ValidarNotaActividadLMS() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestParsePuntosLMS(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    float64
		wantErr bool
	}{
		{name: "vacio usa cien", input: "  ", want: 100},
		{name: "decimal", input: " 75.5 ", want: 75.5},
		{name: "rechaza texto", input: "max", wantErr: true},
		{name: "rechaza fuera de rango", input: "101", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePuntosLMS(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParsePuntosLMS() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && *got != tt.want {
				t.Fatalf("ParsePuntosLMS() = %v, want %v", *got, tt.want)
			}
		})
	}
}

func TestEntregaEsTardia(t *testing.T) {
	plazo := time.Date(2026, 4, 12, 10, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name  string
		when  time.Time
		plazo *time.Time
		want  bool
	}{
		{name: "antes del plazo", when: plazo.Add(-time.Minute), plazo: &plazo, want: false},
		{name: "exactamente en plazo", when: plazo, plazo: &plazo, want: false},
		{name: "despues del plazo", when: plazo.Add(time.Nanosecond), plazo: &plazo, want: true},
		{name: "sin plazo", when: plazo.Add(time.Hour), plazo: nil, want: false},
		{name: "sin fecha de entrega", when: time.Time{}, plazo: &plazo, want: false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := EntregaEsTardia(tt.when, tt.plazo); got != tt.want {
				t.Fatalf("EntregaEsTardia() = %v, want %v", got, tt.want)
			}
		})
	}
}
