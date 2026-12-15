package textfx

import (
	"encoding/binary"
	"hash/maphash"
	"image"
	"math"

	"github.com/trogonengine/ui/geometry"
)

// How far letters come from when they appear, in heights of a line.
const (
	riseHeight = 0.6
	focusBlur  = 0.16 // standard deviation
	zoomOver   = 0.1  // how much larger than its size a letter gets
)

// glyph is a letter with what is known about its mask.
type glyph struct {
	pix      []uint8 // from the first pixel of rect
	stride   int
	rect     image.Rectangle
	ink      image.Rectangle // the part of rect that is not empty
	pivot    [2]float32      // in pixels
	line     int
	baseline geometry.Point
}

// letters is what stays the same about a text while its letters move.
type letters struct {
	hash   uint64
	glyphs []glyph
	ink    image.Rectangle
	// stroke is the usual thickness of a stroke, in pixels.
	stroke float32
	lines  int
}

// maskOf returns the part of a mask that has pixels.
func maskOf(m *image.Alpha) (pix []uint8, stride int, rect image.Rectangle) {
	const far = 1 << 24
	if m == nil || m.Stride <= 0 {
		return nil, 0, image.Rectangle{}
	}
	r := m.Rect
	if r.Empty() || r.Min.X < -far || r.Min.Y < -far || r.Max.X > far || r.Max.Y > far {
		return nil, 0, image.Rectangle{}
	}
	r.Max.X = min(r.Max.X, r.Min.X+m.Stride)
	if len(m.Pix) < r.Dx() {
		return nil, 0, image.Rectangle{}
	}
	rows := (len(m.Pix)-r.Dx())/m.Stride + 1
	r.Max.Y = min(r.Max.Y, r.Min.Y+rows)
	return m.Pix, m.Stride, r
}

var hashSeed = maphash.MakeSeed()

// hashText returns a number that changes with the letters of a text.
func hashText(t *Text) uint64 {
	var h maphash.Hash
	h.SetSeed(hashSeed)
	var b [32]byte
	for _, l := range t.Letters {
		pix, stride, r := maskOf(l.Mask)
		binary.LittleEndian.PutUint32(b[0:], uint32(int32(r.Min.X)))
		binary.LittleEndian.PutUint32(b[4:], uint32(int32(r.Min.Y)))
		binary.LittleEndian.PutUint32(b[8:], uint32(int32(r.Max.X)))
		binary.LittleEndian.PutUint32(b[12:], uint32(int32(r.Max.Y)))
		binary.LittleEndian.PutUint32(b[16:], math.Float32bits(l.Baseline.X))
		binary.LittleEndian.PutUint32(b[20:], math.Float32bits(l.Baseline.Y))
		binary.LittleEndian.PutUint64(b[24:], uint64(l.Line))
		_, _ = h.Write(b[:])
		for y := range r.Dy() {
			_, _ = h.Write(pix[y*stride : y*stride+r.Dx()])
		}
	}
	return h.Sum64()
}

// newLetters looks at the masks of a text.
func newLetters(t *Text, hash uint64) *letters {
	l := &letters{hash: hash, glyphs: make([]glyph, len(t.Letters)), lines: 1}
	type measure struct{ area, edge float64 }
	sums := make([]measure, len(t.Letters))
	parallel(len(t.Letters), 1, func(from, to int) {
		for i := from; i < to; i++ {
			g := &l.glyphs[i]
			g.pix, g.stride, g.rect = maskOf(t.Letters[i].Mask)
			g.line = min(max(t.Letters[i].Line, 0), 1<<16)
			g.ink, sums[i].area, sums[i].edge = g.measure()
			b := t.Letters[i].Baseline
			g.pivot = [2]float32{
				num(b.X, -1<<20, 1<<20, float32(g.rect.Min.X+g.rect.Max.X)/2),
				num(b.Y, -1<<20, 1<<20, float32(g.rect.Max.Y)),
			}
		}
	})
	var all measure
	for i := range l.glyphs {
		g := &l.glyphs[i]
		l.ink = l.ink.Union(g.ink)
		l.lines = max(l.lines, g.line+1)
		all.area += sums[i].area
		all.edge += sums[i].edge
	}
	if all.edge > 0 {
		l.stroke = float32(2 * all.area / all.edge)
	}
	return l
}

// hold takes the masks of a text with the same letters. Those from before may
// have changed since then.
func (l *letters) hold(t *Text) {
	for i := range l.glyphs {
		l.glyphs[i].pix, l.glyphs[i].stride, _ = maskOf(t.Letters[i].Mask)
	}
}

// measure returns where the letter has ink, its area and the length of its
// edge.
func (g *glyph) measure() (ink image.Rectangle, area, edge float64) {
	w := g.rect.Dx()
	ink = image.Rectangle{Min: image.Pt(math.MaxInt32, math.MaxInt32), Max: image.Pt(math.MinInt32, math.MinInt32)}
	var above []uint8
	var sum, rise int
	for y := range g.rect.Dy() {
		row := g.pix[y*g.stride : y*g.stride+w]
		first, last := -1, -1
		for x, a := range row {
			if a == 0 {
				continue
			}
			if first < 0 {
				first = x
			}
			last = x
			sum += int(a)
		}
		for x, a := range row {
			dx, dy := int(a), int(a)
			if x > 0 {
				dx -= int(row[x-1])
			}
			if above != nil {
				dy -= int(above[x])
			}
			if dx|dy != 0 {
				rise += int(math.Sqrt(float64(dx*dx + dy*dy)))
			}
		}
		above = row
		if first >= 0 {
			ink.Min.X, ink.Max.X = min(ink.Min.X, first), max(ink.Max.X, last+1)
			ink.Min.Y, ink.Max.Y = min(ink.Min.Y, y), max(ink.Max.Y, y+1)
		}
	}
	if sum == 0 {
		return image.Rectangle{}, 0, 0
	}
	return ink.Add(g.rect.Min), float64(sum), float64(rise)
}

// pose is where a letter is at a time.
type pose struct {
	// turn is a matrix around the pivot of the letter, and move what follows.
	turn  [4]float32
	move  [2]float32
	alpha float32
	blur  float32 // standard deviation in pixels
}

var still = pose{turn: [4]float32{1, 0, 0, 1}, alpha: 1}

// poses returns where the letters are, or nil if they all are at their place.
func (l *letters) poses(effects []Effect, now float64, lineHeight, scale float32) []pose {
	var out []pose
	for _, e := range effects {
		switch e.(type) {
		case Move, Reveal:
		default:
			continue
		}
		if out == nil {
			out = make([]pose, len(l.glyphs))
			for i := range out {
				out[i] = still
			}
		}
		for i := range out {
			switch e := e.(type) {
			case Move:
				out[i].add(e, i, now, scale)
			case Reveal:
				out[i].reveal(e, i, len(out), lineHeight)
			}
		}
	}
	for i := range out {
		if out[i] != still {
			return out
		}
	}
	return nil
}

// wholePixels moves letters by no part of a pixel, so that their stems keep
// their width.
func wholePixels(poses []pose) {
	for i := range poses {
		for j, v := range poses[i].move {
			poses[i].move[j] = float32(math.Round(float64(v)))
		}
	}
}

func (p *pose) rotate(radians float64) {
	s64, c64 := math.Sincos(radians)
	s, c := float32(s64), float32(c64)
	m := p.turn
	p.turn = [4]float32{c*m[0] - s*m[2], c*m[1] - s*m[3], s*m[0] + c*m[2], s*m[1] + c*m[3]}
}

func (p *pose) zoom(by float32) {
	for i := range p.turn {
		p.turn[i] *= by
	}
}

func (p *pose) add(e Move, i int, now float64, scale float32) {
	turns := now*float64(e.Speed) - float64(i)*float64(e.Delay)
	at := turns - math.Floor(turns)
	wave := float32(math.Sin(at * 2 * math.Pi))
	switch e.Motion {
	case Wave:
		p.move[1] -= wave * e.Size * scale
	case Shake:
		step := math.Floor(turns)
		seed := uint32(i)*0x9e3779b1 + uint32(int64(step))
		f := float32(at)
		f = f * f * (3 - 2*f)
		p.move[0] += lerp(hashSigned(seed, 1), hashSigned(seed+1, 1), f) * e.Size * scale
		p.move[1] += lerp(hashSigned(seed, 2), hashSigned(seed+1, 2), f) * e.Size * scale
	case Swing:
		p.rotate(float64(wave*min(max(e.Size, -180), 180)) * math.Pi / 180)
	case Bounce:
		p.move[1] -= float32(4*at*(1-at)) * e.Size * scale
	case Breathe:
		p.zoom(max(1+wave*e.Size/100, 0))
	}
}

func (p *pose) reveal(e Reveal, i, n int, lineHeight float32) {
	over := float64(e.Overlap)
	amount := float64(e.Amount)
	at := float32(min(max((amount*(float64(n)+over)-float64(i))/(1+over), 0), 1))
	left := 1 - at
	switch e.Entrance {
	case Rise:
		p.move[1] += left * left * left * riseHeight * lineHeight
		p.alpha *= min(at*2, 1)
	case Drop:
		p.move[1] -= (1 - bounceIn(at)) * riseHeight * lineHeight
		p.alpha *= min(at*4, 1)
	case Zoom:
		// Past the full size by a tenth, and back.
		const back = 1.70158
		p.zoom(max(1-left*left*((back+1)*left-back), 0))
		p.alpha *= min(at*4, 1)
	case Type:
		if amount*float64(n) < float64(i+1)-1e-4 {
			p.alpha = 0
		}
	case Focus:
		p.blur = max(p.blur, left*left*focusBlur*lineHeight)
		p.alpha *= at * at * (3 - 2*at)
	default:
		p.alpha *= at
	}
}

// bounceIn runs from 0 to 1 as a ball that falls and bounces.
func bounceIn(t float32) float32 {
	const n, d = 7.5625, 2.75
	switch {
	case t < 1/d:
		return n * t * t
	case t < 2/d:
		t -= 1.5 / d
		return n*t*t + 0.75
	case t < 2.5/d:
		t -= 2.25 / d
		return n*t*t + 0.9375
	default:
		t -= 2.625 / d
		return min(n*t*t+0.984375, 1)
	}
}

// back returns the matrix from where a moved letter is to where it was.
func (p *pose) back(g *glyph) (affine, bool) {
	m := p.turn
	det := m[0]*m[3] - m[1]*m[2]
	if !(abs(det) > 1e-5) {
		return affine{}, false
	}
	a, b, c, d := m[3]/det, -m[1]/det, -m[2]/det, m[0]/det
	x, y := g.pivot[0]+p.move[0], g.pivot[1]+p.move[1]
	return affine{a, b, g.pivot[0] - a*x - b*y, c, d, g.pivot[1] - c*x - d*y}, true
}

// bounds returns where the rectangle r of a letter is after the pose.
func (p *pose) bounds(g *glyph, r image.Rectangle) image.Rectangle {
	lo := [2]float32{math.MaxFloat32, math.MaxFloat32}
	hi := [2]float32{-math.MaxFloat32, -math.MaxFloat32}
	for i := range 4 {
		x, y := float32(r.Min.X), float32(r.Min.Y)
		if i&1 != 0 {
			x = float32(r.Max.X)
		}
		if i&2 != 0 {
			y = float32(r.Max.Y)
		}
		x, y = x-g.pivot[0], y-g.pivot[1]
		px := p.turn[0]*x + p.turn[1]*y + g.pivot[0] + p.move[0]
		py := p.turn[2]*x + p.turn[3]*y + g.pivot[1] + p.move[1]
		lo[0], lo[1] = min(lo[0], px), min(lo[1], py)
		hi[0], hi[1] = max(hi[0], px), max(hi[1], py)
	}
	return image.Rect(floor(lo[0])-1, floor(lo[1])-1, floor(hi[0])+2, floor(hi[1])+2)
}

// affine maps x, y to a*x + b*y + c, d*x + e*y + f.
type affine [6]float32

func (m *affine) at(x, y float32) (float32, float32) {
	return m[0]*x + m[1]*y + m[2], m[3]*x + m[4]*y + m[5]
}

// before returns the matrix that applies n and then m.
func (m affine) before(n affine) affine {
	return affine{
		m[0]*n[0] + m[1]*n[3], m[0]*n[1] + m[1]*n[4], m[0]*n[2] + m[1]*n[5] + m[2],
		m[3]*n[0] + m[4]*n[3], m[3]*n[1] + m[4]*n[4], m[3]*n[2] + m[4]*n[5] + m[5],
	}
}

// stamp is a letter that is ready to be put on the coverage.
type stamp struct {
	letter int32
	to     image.Rectangle // where it paints, in pixels of the text
	moved  bool
	back   affine
	g      *glyph
	soft   []float32 // the blurred mask, instead of g, with its own rectangle
	rect   image.Rectangle
}

// stamps prepares the letters that show at all.
func (l *letters) stamps(poses []pose) []stamp {
	all := make([]stamp, 0, len(l.glyphs))
	for i := range l.glyphs {
		g := &l.glyphs[i]
		if g.ink.Empty() {
			continue
		}
		s := stamp{letter: int32(i), g: g, to: g.ink, rect: g.rect}
		if poses != nil && poses[i] != still {
			p := &poses[i]
			var ok bool
			if s.back, ok = p.back(g); !ok || p.alpha <= 0 {
				continue
			}
			s.moved = p.turn != still.turn || p.move != still.move || p.blur > 0
			if p.blur > 0.1 {
				by := int(p.blur*blurReach) + 2
				s.rect = g.ink.Inset(-by)
				s.to = s.rect
			}
			if s.moved {
				s.to = p.bounds(g, s.to)
			}
		}
		all = append(all, s)
	}
	if poses == nil {
		return all
	}
	parallel(len(all), 1, func(from, to int) {
		for i := from; i < to; i++ {
			if s := &all[i]; poses[s.letter].blur > 0.1 {
				s.soft = s.g.blurred(s.rect, poses[s.letter].blur)
			}
		}
	})
	return all
}

// blurred returns the mask over rect with a blur.
func (g *glyph) blurred(rect image.Rectangle, sigma float32) []float32 {
	w, h := rect.Dx(), rect.Dy()
	out := make([]float32, w*h)
	for y := g.ink.Min.Y; y < g.ink.Max.Y; y++ {
		from := g.pix[(y-g.rect.Min.Y)*g.stride+g.ink.Min.X-g.rect.Min.X:][:g.ink.Dx()]
		to := out[(y-rect.Min.Y)*w+g.ink.Min.X-rect.Min.X:]
		for x, a := range from {
			to[x] = float32(a) / 255
		}
	}
	blurSerial(out, w, h, sigma)
	return out
}

// row puts row y of the letter on cov, which starts at x0, and says which
// letter covers a pixel the most.
func (s *stamp) row(y, x0 int, cov []float32, owner []int32) {
	from, to := max(s.to.Min.X, x0), min(s.to.Max.X, x0+len(cov))
	if y < s.to.Min.Y || y >= s.to.Max.Y || from >= to {
		return
	}
	put := func(x int, a float32) {
		if a <= 0 {
			return
		}
		c := cov[x-x0]
		if a > c {
			owner[x-x0] = s.letter
		}
		if c > 0 {
			a += c - a*c
		}
		cov[x-x0] = min(a, 1)
	}
	if !s.moved {
		row := s.g.pix[(y-s.rect.Min.Y)*s.g.stride:]
		for x := from; x < to; x++ {
			if a := row[x-s.rect.Min.X]; a != 0 {
				put(x, float32(a)/255)
			}
		}
		return
	}
	mx, my := s.back.at(float32(from)+0.5, float32(y)+0.5)
	mx -= float32(s.rect.Min.X) + 0.5
	my -= float32(s.rect.Min.Y) + 0.5
	w, h := s.rect.Dx(), s.rect.Dy()
	for x := from; x < to; x++ {
		if s.soft != nil {
			put(x, bilinear(s.soft, w, w, h, mx, my))
		} else {
			put(x, bilinear(s.g.pix, s.g.stride, w, h, mx, my)/255)
		}
		mx += s.back[0]
		my += s.back[3]
	}
}

// bilinear samples pix, which is empty on the outside. The middle of the first
// pixel is at 0, 0.
func bilinear[T uint8 | float32](pix []T, stride, w, h int, x, y float32) float32 {
	if !(x > -1 && y > -1 && x < float32(w) && y < float32(h)) {
		return 0
	}
	ix, iy := floor(x), floor(y)
	fx, fy := x-float32(ix), y-float32(iy)
	var a, b, c, d float32
	if ix >= 0 && iy >= 0 && ix+1 < w && iy+1 < h {
		p := pix[iy*stride+ix:]
		a, b = float32(p[0]), float32(p[1])
		p = p[stride:]
		c, d = float32(p[0]), float32(p[1])
	} else {
		at := func(x, y int) float32 {
			if x < 0 || y < 0 || x >= w || y >= h {
				return 0
			}
			return float32(pix[y*stride+x])
		}
		a, b, c, d = at(ix, iy), at(ix+1, iy), at(ix, iy+1), at(ix+1, iy+1)
	}
	a += (b - a) * fx
	c += (d - c) * fx
	return a + (c-a)*fy
}

func lerp(a, b, t float32) float32 { return a + (b-a)*t }

// floor is fast for numbers that fit in an int32.
func floor(v float32) int {
	i := int(v)
	if float32(i) > v {
		i--
	}
	return i
}

// smooth runs from 0 to 1 while v does, without corners.
func smooth(v float32) float32 {
	v = min(max(v, 0), 1)
	return v * v * (3 - 2*v)
}
