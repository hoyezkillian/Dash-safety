package system

// History garde les N dernières valeurs d'une mesure (un "buffer circulaire" simplifié) :
// quand il est plein, la plus ancienne valeur est retirée à chaque ajout.
type History struct {
	values []float64
	size   int
}

func NewHistory(size int) *History {
	return &History{values: make([]float64, 0, size), size: size}
}

func (h *History) Add(v float64) {
	if len(h.values) == h.size {
		// on décale tout d'un cran vers la gauche pour faire de la place
		copy(h.values, h.values[1:])
		h.values = h.values[:h.size-1]
	}
	h.values = append(h.values, v)
}

// Values renvoie une copie : l'appelant ne peut pas modifier l'historique par erreur.
func (h *History) Values() []float64 {
	out := make([]float64, len(h.values))
	copy(out, h.values)
	return out
}
