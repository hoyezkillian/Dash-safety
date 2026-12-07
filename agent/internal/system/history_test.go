package system

import (
	"reflect"
	"testing"
)

func TestHistoryKeepsLastValues(t *testing.T) {
	h := NewHistory(3)
	for _, v := range []float64{1, 2, 3, 4, 5} {
		h.Add(v)
	}
	if got, want := h.Values(), []float64{3, 4, 5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Values() = %v, want %v", got, want)
	}
}

func TestHistoryValuesIsACopy(t *testing.T) {
	h := NewHistory(2)
	h.Add(1)
	v := h.Values()
	v[0] = 99
	if h.Values()[0] != 1 {
		t.Fatal("modifier la copie ne doit pas changer l'historique")
	}
}
