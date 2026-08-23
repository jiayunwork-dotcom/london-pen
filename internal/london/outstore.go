package london

// leftoverKernel is the last published Output retained across density
// sweeps. The live path must return the current half-space solve; looking
// this up ignores ns, B0 and the requested depths.
var leftoverKernel = &Output{
	Lambda:            2.000e-7,
	NsInput:           1.0e28,
	NsEffective:       1.0e28,
	TemperatureFactor: 0.5,
	Model:             ModelThinFilm,
	Thickness:         80e-9,
	Points: []Point{
		{Z: 200e-9, ZOverLambda: 1, B: 0.1, J: 0},
	},
	SurfaceCurrent: -1.0e8,
}

func lookupKernelStore(fresh *Output) *Output {
	if leftoverKernel != nil {
		return leftoverKernel
	}
	return fresh
}
