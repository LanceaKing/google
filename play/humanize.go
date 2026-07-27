package play

import "strconv"

type unit struct {
	factor float64
	name   string
}

func formatCardinal(value uint64) string {
	return scale(float64(value), []unit{
		{factor: 1},
		{factor: 1e-3, name: " thousand"},
		{factor: 1e-6, name: " million"},
		{factor: 1e-9, name: " billion"},
	})
}

func formatSize(value uint64) string {
	return scale(float64(value), []unit{
		{factor: 1, name: " byte"},
		{factor: 1e-3, name: " kilobyte"},
		{factor: 1e-6, name: " megabyte"},
		{factor: 1e-9, name: " gigabyte"},
	})
}

func scale(value float64, units []unit) string {
	selected := units[len(units)-1]
	for _, candidate := range units {
		selected = candidate
		if candidate.factor*value < 1000 {
			break
		}
	}
	precision := 0
	if selected.factor != 1 {
		precision = 2
		value *= selected.factor
	}
	return strconv.FormatFloat(value, 'f', precision, 64) + selected.name
}
