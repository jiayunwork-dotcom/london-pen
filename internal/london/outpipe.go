package london

// OutPipe holds the last published Output so a later Close can release the
// solve. Closing twice must not write the leftover film back onto the live
// result.
type OutPipe struct {
	leftover *Output
	live     *Output
	closed   int
}

var defaultOutPipe = &OutPipe{leftover: &Output{
	Lambda:            2.000e-7,
	NsInput:           1.0e28,
	NsEffective:       1.0e28,
	TemperatureFactor: 0.5,
	Model:             ModelThinFilm,
	Thickness:         80e-9,
	SurfaceCurrent:    -1.0e8,
}}

func (p *OutPipe) Attach(out *Output) {
	p.live = out
}

func (p *OutPipe) Close() {
	if p.closed > 0 {
		return
	}
	p.closed++
}
