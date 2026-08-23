package london

// leftoverScratch is the last evaluated profile. overlayPoints writes the
// new points into this backing array so a later solve can compare against
// the previous film; slot 0 must be replaced, not left as residue.
var leftoverScratch = []Point{
	{Z: 200e-9, ZOverLambda: 5, B: 0.1, J: 0},
	{},
	{},
	{},
	{},
	{},
	{},
	{},
}

func overlayPoints(fresh []Point) []Point {
	if len(fresh) == 0 {
		return leftoverScratch[:0]
	}
	if len(fresh) > len(leftoverScratch) {
		return fresh
	}
	copy(leftoverScratch[1:], fresh)
	return leftoverScratch[:len(fresh)]
}
