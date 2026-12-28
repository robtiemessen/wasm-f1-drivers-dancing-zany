package engine

type rgb = [3]float32

// hex converts an sRGB colour to linear light.
func hex(h uint32) rgb {
	f := func(v uint32) float32 {
		x := float32(v&255) / 255
		return x * (0.0123 + x*(0.6717*x+0.3160)) // close fit of the sRGB curve
	}
	return rgb{f(h >> 16), f(h >> 8), f(h)}
}

type Team struct {
	Name   string `json:"name"`
	Base   uint32 `json:"base"`
	Second uint32 `json:"second"`
	Accent uint32 `json:"accent"`
	Ink    uint32 `json:"ink"`
	Style  int    `json:"style"` // suit panel layout used by the shader
}

const (
	HairShort = iota
	HairSwept
	HairQuiff
	HairCurly
	HairWavy
	HairMullet
	HairBraids
	HairMessy
)

// Star is a caricature recipe: a handful of facial proportions plus styling.
type Star struct {
	Name   string  `json:"name"`
	Short  string  `json:"short"`
	Num    int     `json:"num"`
	Flag   string  `json:"flag"`
	Team   string  `json:"team"`
	Skin   uint32  `json:"skin"`
	Hair   uint32  `json:"hair"`
	Style  int     `json:"-"`
	Vol    float32 `json:"-"`
	Eyes   uint32  `json:"eyes"`
	Beard  int     `json:"beard"` // 0 none, 1 stubble, 2 short beard, 3 moustache
	Brow   float32 `json:"brow"`  // thickness
	Jaw    float32 `json:"-"`
	Long   float32 `json:"-"` // face length
	Nose   float32 `json:"-"`
	NoseW  float32 `json:"-"`
	Cheek  float32 `json:"-"`
	Lips   float32 `json:"-"`
	Smile  float32 `json:"-"`
	Open   float32 `json:"-"` // eye opening
	Tilt   float32 `json:"-"`
	Ears   float32 `json:"-"`
	Age    float32 `json:"age"`
	Height float32 `json:"height"`
	Girth  float32 `json:"-"`
	Cap    bool    `json:"cap"`
	Helmet bool    `json:"helmet"`
}

var Teams = map[string]Team{
	"mcl": {"McLaren", 0xFF7A00, 0x15161a, 0x3fd0ff, 0x15161a, 1},
	"mer": {"Mercedes", 0x16181c, 0xc4cbd2, 0x00d7b6, 0xf2f6f8, 2},
	"rbr": {"Red Bull Racing", 0x14224d, 0xe0102f, 0xffc40c, 0xffffff, 3},
	"fer": {"Ferrari", 0xdc0514, 0xffffff, 0xffe100, 0xffffff, 4},
	"wil": {"Williams", 0x0f4fd6, 0x07163f, 0x66c8ff, 0xffffff, 1},
	"rcb": {"Racing Bulls", 0xf1f3f7, 0x1b3fd8, 0xe0102f, 0x1b3fd8, 3},
	"amr": {"Aston Martin", 0x00594f, 0x003a34, 0xcedc00, 0xffffff, 2},
	"haa": {"Haas", 0xf2f2f3, 0x17181b, 0xe10a1c, 0x17181b, 4},
	"aud": {"Audi", 0x9ea3a8, 0x141518, 0xf50537, 0x141518, 1},
	"alp": {"Alpine", 0x0a1f6b, 0x0095ea, 0xff87bc, 0xffffff, 3},
	"cad": {"Cadillac", 0x121316, 0xeceef0, 0xb99a5b, 0xffffff, 2},
	"msh": {"Marshal", 0xff5a00, 0x1a1c22, 0xe4ecee, 0x15161a, 5},   // track marshals: orange with reflective bands
	"fir": {"Fire Dept", 0xc99b4e, 0x17181c, 0xe6ff3a, 0x15161a, 5}, // bunker gear: sand with fluorescent bands
}

func st(name, short string, num int, flag, team string, skin, hair uint32, style int, f func(*Star)) *Star {
	s := &Star{Name: name, Short: short, Num: num, Flag: flag, Team: team, Skin: skin, Hair: hair, Style: style,
		Vol: 1, Eyes: 0x5a3a1e, Brow: 1, Jaw: 1, Long: 1, Nose: 1, NoseW: 1, Cheek: 1, Lips: 1, Smile: .7, Open: 1, Ears: 1, Height: 1, Girth: 1}
	f(s)
	return s
}

const (
	fair  = 0xe6ac88
	pale  = 0xebb899
	warm  = 0xd99f78
	olive = 0xcb9068
	tan   = 0xb97a52
	brown = 0x8a5636
	blue  = 0x4f86b8
	green = 0x6d8a5c
)

// Cast is everyone who raced in the 2026 season, stand-ins included.
var Cast = []*Star{
	st("Lando Norris", "NORRIS", 1, "gb", "mcl", fair, 0x4a3220, HairCurly, func(s *Star) { s.Eyes, s.Smile, s.Beard, s.Jaw, s.Brow = green, 1, 1, .97, 1.15 }),
	st("Oscar Piastri", "PIASTRI", 81, "au", "mcl", fair, 0x5b3f29, HairShort, func(s *Star) { s.Smile, s.Jaw, s.Cheek, s.Vol, s.Long = .35, 1.03, 1.1, 1.15, 1.02 }),
	st("Kimi Antonelli", "ANTONELLI", 12, "it", "mer", olive, 0x2a1b12, HairCurly, func(s *Star) { s.Smile, s.Jaw, s.Cheek, s.Brow, s.Vol = .9, .95, 1.05, 1.25, 1.12 }),
	st("George Russell", "RUSSELL", 63, "gb", "mer", fair, 0x4b3221, HairQuiff, func(s *Star) {
		s.Eyes, s.Long, s.Jaw, s.Height, s.Smile, s.Nose = blue, 1.07, .97, 1.045, .8, 1.05
	}),
	st("Max Verstappen", "VERSTAPPEN", 3, "nl", "rbr", fair, 0x7d5a3a, HairSwept, func(s *Star) {
		s.Eyes, s.Beard, s.Jaw, s.Lips, s.Smile, s.Nose, s.NoseW, s.Cheek = blue, 1, 1.09, 1.12, .62, 1.12, 1.1, 1.08
	}),
	st("Isack Hadjar", "HADJAR", 6, "fr", "rbr", tan, 0x18110d, HairCurly, func(s *Star) { s.Beard, s.Brow, s.Smile, s.Nose, s.Vol, s.Height = 1, 1.35, .7, 1.1, .9, .97 }),
	st("Charles Leclerc", "LECLERC", 16, "mc", "fer", warm, 0x3b2617, HairMessy, func(s *Star) { s.Eyes, s.Beard, s.Brow, s.Smile, s.Jaw = green, 1, 1.25, .8, 1.02 }),
	st("Lewis Hamilton", "HAMILTON", 44, "gb", "fer", brown, 0x17100c, HairBraids, func(s *Star) { s.Beard, s.Lips, s.NoseW, s.Smile, s.Age, s.Brow = 2, 1.3, 1.25, .8, .35, 1.1 }),
	st("Carlos Sainz", "SAINZ", 55, "es", "wil", olive, 0x20150f, HairSwept, func(s *Star) { s.Beard, s.Brow, s.Jaw, s.Vol, s.Smile, s.Nose = 1, 1.45, 1.05, 1.45, .8, 1.08 }),
	st("Alexander Albon", "ALBON", 23, "th", "wil", warm, 0x1d140f, HairQuiff, func(s *Star) { s.Open, s.Tilt, s.Smile, s.Height, s.Long, s.Vol = .86, .10, 1, 1.05, 1.04, 1.1 }),
	st("Liam Lawson", "LAWSON", 30, "nz", "rcb", fair, 0xb98c55, HairSwept, func(s *Star) { s.Eyes, s.Smile, s.Jaw, s.Brow = blue, .8, 1.03, .85 }),
	st("Arvid Lindblad", "LINDBLAD", 41, "gb", "rcb", tan, 0x1b120d, HairWavy, func(s *Star) { s.Smile, s.Jaw, s.Cheek, s.Brow = .8, .95, 1.05, 1.2 }),
	st("Fernando Alonso", "ALONSO", 14, "es", "amr", olive, 0x2c211b, HairShort, func(s *Star) {
		s.Beard, s.Brow, s.Jaw, s.Smile, s.Age, s.Height, s.Vol, s.Nose = 2, 1.5, 1.05, .6, .8, .97, 1.3, 1.1
	}),
	st("Lance Stroll", "STROLL", 18, "ca", "amr", warm, 0x2a1c14, HairSwept, func(s *Star) { s.Brow, s.Smile, s.Nose, s.Height, s.Long = 1.35, .3, 1.1, 1.03, 1.04 }),
	st("Oliver Bearman", "BEARMAN", 87, "gb", "haa", pale, 0x9a7146, HairMessy, func(s *Star) { s.Eyes, s.Smile, s.Jaw, s.Height, s.Ears, s.Cheek = blue, .9, .97, 1.04, 1.12, 1.05 }),
	st("Esteban Ocon", "OCON", 31, "fr", "haa", warm, 0x2b1d14, HairShort, func(s *Star) { s.Long, s.Jaw, s.Nose, s.Height, s.Smile, s.Beard = 1.10, .94, 1.15, 1.06, .7, 1 }),
	st("Nico Hülkenberg", "HÜLKENBERG", 27, "de", "aud", fair, 0xb08552, HairSwept, func(s *Star) {
		s.Eyes, s.Beard, s.Age, s.Smile, s.Height, s.Long, s.Vol = blue, 2, .6, .7, 1.04, 1.04, 1.1
	}),
	st("Gabriel Bortoleto", "BORTOLETO", 5, "br", "aud", olive, 0x24170f, HairWavy, func(s *Star) { s.Brow, s.Smile, s.Jaw, s.Beard = 1.3, .9, 1.0, 1 }),
	st("Pierre Gasly", "GASLY", 10, "fr", "alp", warm, 0x2f2016, HairQuiff, func(s *Star) { s.Eyes, s.Beard, s.Brow, s.Smile, s.Jaw, s.Nose = blue, 2, 1.25, .9, 1.02, 1.08 }),
	st("Franco Colapinto", "COLAPINTO", 43, "ar", "alp", fair, 0x4a3120, HairWavy, func(s *Star) { s.Smile, s.Vol, s.Brow, s.Jaw = 1, 1.25, 1.2, 1.02 }),
	st("Sergio Pérez", "PÉREZ", 11, "mx", "cad", tan, 0x1a120e, HairShort, func(s *Star) {
		s.Cheek, s.Beard, s.Jaw, s.Height, s.Smile, s.Girth, s.NoseW, s.Age = 1.2, 1, 1.06, .96, .8, 1.05, 1.15, .4
	}),
	st("Valtteri Bottas", "BOTTAS", 77, "fi", "cad", pale, 0xa77b4b, HairMullet, func(s *Star) { s.Eyes, s.Beard, s.Smile, s.Age, s.Jaw = blue, 3, .8, .4, 1.03 }),
	st("Yuki Tsunoda", "TSUNODA", 22, "jp", "rcb", warm, 0x12100f, HairMessy, func(s *Star) { s.Open, s.Tilt, s.Height, s.Smile, s.Cheek, s.Nose = .8, .13, .92, .9, 1.1, .9 }),
	st("Rafael Câmara", "CÂMARA", 51, "br", "haa", warm, 0x3a2517, HairWavy, func(s *Star) { s.Smile, s.Jaw, s.Brow = .9, .96, 1.1 }),
	st("Ryo Hirakawa", "HIRAKAWA", 50, "jp", "haa", warm, 0x14110f, HairSwept, func(s *Star) { s.Open, s.Tilt, s.Smile, s.Jaw, s.Vol = .8, .12, .6, 1.02, 1.1 }),
}

func hc(x, y, z float32) V { return HC.Add(V{x, y, z}) }

// surf finds the front surface of a shape at a given x,y.
func surf(ps []*Prim, x, y float32) V {
	p := V{x, y, .25}
	for i := 0; i < 40; i++ {
		d := field(ps, p)
		if d < .0004 {
			break
		}
		p.Z -= d * .8
	}
	return p
}

func (c *Star) Sculpt() []*Part {
	var out []*Part
	part := func(name string, m Mat, col rgb, rough float32, rig RigMode, h float32) *Part {
		p := &Part{Name: name, Mat: m, Color: col, Rough: rough, Rig: rig, H: h}
		out = append(out, p)
		return p
	}
	L, J := c.Long, c.Jaw
	ly := func(y float32) float32 { // stretch the lower face
		if y < 0 {
			return y * L
		}
		return y
	}
	skinC := hex(c.Skin)

	// ---------------------------------------------------------------- head
	hd := part("head", MSkin, skinC, .46, RHead, .0042)
	hd.Decal = DecFace
	s := &hd.Shape
	s.ell(hc(0, .045, -.015), V{.104, .115, .124}, 0)
	s.ell(hc(0, ly(-.040), .020), V{.083 * J, .112 * L, .089}, .05)
	s.ball(hc(0, ly(-.119), .072), .024*(.6+.4*J), .035)
	for sg := float32(-1); sg <= 1; sg += 2 {
		s.ball(hc(sg*.066*J, ly(-.082), .018), .026, .05) // jaw corner
		s.ball(hc(sg*.052, ly(-.030), .066), .032*c.Cheek, .035)
		s.cone(hc(sg*.018, .043, .1), hc(sg*.068, .042, .078), .0115, .009, .028) // brow ridge
		s.ell(hc(sg*.112, -.002, -.018), V{.0115, .034 * c.Ears, .0225}, .012).turn(rotY(sg * .45).Mul(rotX(-.15)))
	}
	s.cone(HC.Add(V{0, ly(-.09), -.022}), V{0, 1.29, -.026}, .054, .060, .04) // neck
	for sg := float32(-1); sg <= 1; sg += 2 {
		s.ell(hc(sg*.1235, .0, -.010), V{.008, .021 * c.Ears, .012}, .008).sub()
		s.ball(V{sg * EyeC.X, EyeC.Y, EyeC.Z + .012}, EyeR+.0022, .012).sub()
	}
	n, nw := c.Nose, c.NoseW
	tip := hc(0, ly(-.036), .118+.013*n)
	s.cone(hc(0, .030, .094), tip, .0095, .0125*nw, .018)
	s.ball(tip, .0135*(.5+.5*nw), .012)
	for sg := float32(-1); sg <= 1; sg += 2 {
		s.ell(hc(sg*.0145*nw, ly(-.041), .112), V{.0088, .0085, .0125}, .009)
		s.ell(hc(sg*.0075*nw, ly(-.051), .119), V{.0035, .003, .0055}, .004).sub()
	}
	// mouth
	my := ly(-.076)
	mw := float32(.0345) * (1 + .12*c.Smile)
	open := .0100 * max(0, c.Smile-.45) / .55
	s.ell(hc(0, my-.001, .066), V{.043, .026, .037}, .03) // muzzle
	plain := refs(append([]Prim(nil), s.P...))
	mouth := func(u, off float32) V { // point on the lip curve, lying on the skin
		return surf(plain, u*mw, HC.Y+my+.0125*c.Smile*u*u+off)
	}
	line := func(sh *S, n int, off func(u float32) float32, dz float32, r func(u float32) float32, k float32) {
		var a V
		for i := 0; i <= n; i++ {
			u := float32(i)/float32(n)*2 - 1
			b := mouth(u, off(u))
			b.Z += dz
			if i > 0 {
				ua := float32(i-1)/float32(n)*2 - 1
				sh.cone(a, b, r(ua), r(u), k)
			}
			a = b
		}
	}
	taper := func(u float32) float32 { return sqrt(max(0, 1-u*u)) }
	if open > 0 {
		at := len(s.P)
		line(s, 10, func(u float32) float32 { return -open * .35 * taper(u) }, .006, func(u float32) float32 { return .0012 + open*.95*taper(u) }, .002)
		for i := at; i < len(s.P); i++ {
			s.P[i].op = opSub
		}
	}
	for sg := float32(-1); sg <= 1; sg += 2 { // smile folds and corners
		p := mouth(sg, 0)
		s.ball(p.Add(V{sg * .004, 0, .005}), .0045, .012).sub()
	}
	// lower eyelids
	th, ps := .66*c.Open, .47*c.Open
	face := refs(hd.Shape.P)

	lips := part("lips", MGloss, mixc(skinC, rgb{.50, .10, .10}, .62), .40, RHead, .0022)
	lt := .0042 * c.Lips
	line(&lips.Shape, 10, func(u float32) float32 { return open*.65*taper(u) + lt*.45*taper(u) }, .0008, func(u float32) float32 { return .0016 + lt*.62*taper(u) }, .003)
	line(&lips.Shape, 10, func(u float32) float32 { return -open*1.35*taper(u) - lt*.75*taper(u) }, .0008, func(u float32) float32 { return .0016 + lt*.85*taper(u) }, .003)
	if open > 0 {
		in := part("mouth", MGloss, rgb{.05, .008, .008}, .5, RHead, .003)
		line(&in.Shape, 8, func(u float32) float32 { return -open * .35 * taper(u) }, -.0125, func(u float32) float32 { return .002 + open*1.15*taper(u) }, .004)
		tt := part("teeth", MTeeth, rgb{.86, .84, .79}, .18, RHead, .0022)
		line(&tt.Shape, 10, func(u float32) float32 { return open * .22 * taper(u) }, -.0038, func(u float32) float32 { return .0008 + open*.62*taper(u*.96) }, .003)
	}

	for sd := 0; sd < 2; sd++ {
		sg := float32(sd*2 - 1)
		c0 := V{sg * EyeC.X, EyeC.Y, EyeC.Z}
		e := part("eye", MEye, hex(c.Eyes), .04, REye, .0030)
		e.Shape.ball(c0, EyeR, 0)
		e.Shape.ball(c0.Add(V{0, 0, .0105}), .0160, .003)
		lid := part("lid", MSkin, mixc(skinC, rgb{.30, .12, .09}, .10), .5, RLid, .0024)
		lid.Shape.ball(c0, EyeR+.0040, 0)
		lid.Shape.ball(c0, EyeR+.0004, .0015).sub()
		tl := rotZ(sg * c.Tilt)
		low := part("lowerlid", MSkin, mixc(skinC, rgb{.40, .13, .10}, .10), .45, RHead, .0024)
		low.Shape.ball(c0, EyeR+.0034, 0)
		low.Shape.ball(c0, EyeR+.0003, .0015).sub()
		lm := tl.Ap(V{0, -cos(ps), -sin(ps)})
		low.Shape.add(Prim{kind: kPlane, a: lm.Mul(-1), ra: -lm.Dot(c0), op: opAnd, k: .0020})
		m := tl.Ap(V{0, cos(th), -sin(th)})
		lid.Shape.add(Prim{kind: kPlane, a: m.Mul(-1), ra: -m.Dot(c0), op: opAnd, k: .0015})
		lash := part("lash", MGloss, rgb{.02, .014, .011}, .7, RLid, .0013)
		var pts []V
		for i := 0; i <= 10; i++ {
			a := (float32(i)/5 - 1) * 1.2
			d := tl.Ap(V{sin(a), cos(a) * sin(th), cos(a) * cos(th)})
			pts = append(pts, c0.Add(d.Mul(EyeR+.0040)))
		}
		lash.Shape.path(pts, func(t float32) float32 { return .0009 + .0009*sin(t*3.14) }, 0)

		br := part("brow", MHair, mixc(hex(c.Hair), rgb{.03, .02, .015}, .35), .7, RHead, .0021)
		var bp []V
		for i := 0; i <= 5; i++ {
			t := float32(i) / 5
			x := sg * (.0165 + .052*t)
			y := HC.Y + .0425 + .010*sin(t*2.3) - .007*t*t
			q := surf(face, x, y)
			q.Z -= .0006
			bp = append(bp, q)
		}
		br.Shape.path(bp, func(t float32) float32 {
			return (.0030 + .0022*sin(min(t*1.6+.5, 3.1))) * (.55 + .45*c.Brow) * (1 - .45*t)
		}, .003)
	}

	c.hair(part, face)
	if c.Cap {
		cp := part("cap", MCloth, hex(Teams[c.Team].Base), .75, RHead, .0036)
		s := &cp.Shape
		s.ell(HC.Add(skullC).Add(V{0, .004, 0}), skullR.Add(V{.020, .022, .020}), 0)
		s.above(HC.Y+.052, .006)
		s.ell(hc(0, .060, .118), V{.082, .009, .088}, .008).turn(rotX(.16))
		s.ball(hc(0, .183, -.015), .009, .004)
	}
	if c.Helmet { // a big red one, with a wide brim, a ridge and a brass shield
		top := HC.Add(skullC).Add(V{0, .008, 0})
		hm := part("helmet", MGloss, rgb{.62, .012, .012}, .22, RHead, .0040)
		s := &hm.Shape
		s.ell(top, skullR.Add(V{.030, .040, .030}), 0)
		s.above(HC.Y+.058, .005)
		s.ell(hc(0, .064, -.030), V{.158, .011, .200}, .010).turn(rotX(-.10))
		s.cone(top.Add(V{0, skullR.Y + .034, .075}), top.Add(V{0, skullR.Y + .034, -.075}), .013, .013, .02)
		tr := part("shield", MGloss, rgb{.95, .62, .12}, .25, RHead, .0030)
		tr.Shape.ell(hc(0, .118, .140), V{.034, .046, .010}, 0).turn(rotX(-.30))
		bd := part("band", MCloth, rgb{.80, 1, .06}, .6, RHead, .0036)
		bd.Shape.ell(top, skullR.Add(V{.0335, .0435, .0335}), 0)
		bd.Shape.above(HC.Y+.078, .002)
		bd.Shape.below(HC.Y+.092, .002)
	}
	if c.Beard >= 2 {
		c.beard(part, face, mouth)
	}

	// ---------------------------------------------------------------- hands
	hn := part("hands", MSkin, skinC, .5, RBody, .0036)
	for sd := 0; sd < 2; sd++ {
		w := side(WristR, sd)
		d := side(ArmDir, sd)
		pn := side(V{-r2, -r2, 0}, sd)
		at := func(l, z, p float32) V { return w.Add(d.Mul(l)).Add(V{0, 0, z}).Add(pn.Mul(p)) }
		s := &hn.Shape
		s.cone(at(-.05, 0, 0), at(.02, 0, 0), .024, .023, .015)
		rot := frame(d, pn)
		s.box(at(.048, .002, 0), V{.042, .0135, .036}, .0125, .02).turn(rot)
		s.ell(at(.030, .026, .008), V{.030, .014, .016}, .015).turn(rot)
		ln := [...]float32{.066, .073, .068, .054}
		for f := 0; f < 4; f++ {
			z := .029 - float32(f)*.0185
			r := float32(.0098)
			if f == 3 {
				r = .0084
			}
			sp := z * .22
			s.cone(at(.080, z, 0), at(.085+ln[f]*.5, z+sp*.6, .002), r, r*.96, .004)
			s.cone(at(.085+ln[f]*.5, z+sp*.6, .002), at(.080+ln[f], z+sp, .005), r*.96, r*.8, .003)
		}
		s.cone(at(.018, .026, .006), at(.052, .054, .012), .0130, .0112, .012)
		s.cone(at(.052, .054, .012), at(.082, .064, .014), .0112, .0092, .004)
	}

	// ---------------------------------------------------------------- race suit
	tm := Teams[c.Team]
	g := c.Girth
	su := part("suit", MCloth, hex(tm.Base), .72, RBody, .0066)
	su.Decal = DecTorso
	su.Folds = .0052
	s = &su.Shape
	s.ell(V{0, 1.175, .004}, V{.158 * g, .155, .108 * g}, 0)
	s.cone(V{-.118, 1.262, -.006}, V{.118, 1.262, -.006}, .060, .060, .06)
	s.ell(V{0, 1.02, .002}, V{.130 * g, .15, .096 * g}, .06)
	s.ell(V{0, .885, -.004}, V{.142 * g, .10, .106 * g}, .05)
	s.cone(V{0, 1.29, -.010}, V{0, 1.335, -.016}, .078, .064, .03)
	for sd := 0; sd < 2; sd++ {
		sh, el, wr := side(ShoulderR, sd), side(ElbowR, sd), side(WristR, sd)
		s.cone(sh, el, .0585, .0465, .035)
		s.cone(el, wr.Lerp(el, .17), .0465, .0365, .02)
		hp, kn, an := side(HipR, sd), side(KneeR, sd), side(AnkleR, sd)
		s.cone(hp.Add(V{0, -.02, 0}), kn, .083, .0590, .035)
		s.cone(kn, an.Add(V{0, .045, 0}), .0590, .0470, .03)
	}
	// hollow neck opening
	s.cone(V{0, 1.30, -.012}, V{0, 1.42, -.012}, .055, .062, .006).sub()

	tr := part("collar", MCloth, hex(tm.Second), .7, RBody, .0045)
	tr.Shape.torus(V{0, 1.345, -.014}, V{.064, 2.2, .066}, .0085, 0).turn(rotX(.10))
	for sd := 0; sd < 2; sd++ {
		wr, d := side(WristR, sd), side(ArmDir, sd)
		tr.Shape.cone(wr.Add(d.Mul(-.032)), wr.Add(d.Mul(-.018)), .0385, .0370, 0)
		an := side(AnkleR, sd)
		tr.Shape.cone(an.Add(V{0, .045, 0}), an.Add(V{0, .062, 0}), .0480, .0490, 0)
	}
	bl := part("belt", MCloth, hex(tm.Second), .6, RBody, .0045)
	bl.Shape.torus(V{0, .955, 0}, V{.131 * g, 2.6, .100 * g}, .0080, 0)
	bl.Shape.box(V{0, .955, .107 * g}, V{.028, .019, .007}, .005, .003)
	ep := part("epaulettes", MCloth, hex(tm.Accent), .6, RBody, .0040)
	for sd := 0; sd < 2; sd++ {
		sg := float32(sd*2 - 1)
		ep.Shape.box(V{sg * .125, 1.3205, -.006}, V{.036, .0055, .017}, .004, 0).turn(rotZ(-sg * .10))
	}

	// ---------------------------------------------------------------- boots
	bt := part("boots", MGloss, hex(tm.Second), .38, RBody, .0046)
	so := part("soles", MGloss, rgb{.75, .75, .75}, .6, RBody, .0046)
	if c.Team == "cad" || c.Team == "mer" || c.Team == "fer" {
		so.Color = rgb{.02, .02, .022}
	}
	for sd := 0; sd < 2; sd++ {
		a := side(AnkleR, sd)
		s := &bt.Shape
		s.cone(a.Add(V{0, .05, 0}), a.Add(V{0, -.01, -.004}), .0415, .043, 0)
		s.ell(a.Add(V{0, -.028, .055}), V{.044, .042, .092}, .03)
		s.ell(a.Add(V{0, -.036, -.018}), V{.040, .042, .044}, .02)
		s.above(.014, .004)
		so.Shape.ell(a.Add(V{0, -.062, .048}), V{.049, .034, .106}, 0)
		so.Shape.ell(a.Add(V{0, -.062, -.018}), V{.044, .034, .050}, .02)
		so.Shape.above(.001, .004)
		so.Shape.below(.024, .004)
	}
	return out
}

func mixc(a, b rgb, t float32) rgb {
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}
	return a
}

var skullC, skullR = V{0, .045, -.015}, V{.104, .115, .124}

// pushOut keeps hair from growing through the skull, neck and shoulders.
func pushOut(p V, m float32) V {
	c := HC.Add(skullC)
	r := skullR.Add(V{m, m, m})
	q := p.Sub(c)
	n := V{q.X / r.X, q.Y / r.Y, q.Z / r.Z}
	if l := n.Len(); l < 1 {
		p = c.Add(q.Mul(1 / max(l, .01)))
	}
	if p.Y < 1.468 {
		d := V{p.X, 0, p.Z + .02}
		if l := d.Len(); l < .066+m {
			d = d.Mul((.066 + m) / max(l, .001))
			p.X, p.Z = d.X, d.Z-.02
		}
	}
	return p
}

func (c *Star) hair(part func(string, Mat, rgb, float32, RigMode, float32) *Part, face []*Prim) {
	h := part("hair", MHair, hex(c.Hair), .42, RHead, .0044)
	s := &h.Shape
	r := rng(uint32(c.Num)*2654435 + 99)
	v := c.Vol
	inflate := float32(.004)
	if c.Style == HairBraids {
		inflate = .0015
	}
	// scalp layer with a natural hairline, temples and nape
	s.ell(HC.Add(skullC), skullR.Add(V{inflate, inflate, inflate}), 0)
	s.ell(hc(0, -.052, .128), V{.098, .138, .105}, .012).sub()
	s.box(hc(0, -.125, .068), V{.2, .118, .092}, .02, .012).sub()
	s.above(HC.Y-.070, .012)
	for sg := float32(-1); sg <= 1; sg += 2 { // sideburns
		s.cone(hc(sg*.100, .03, .022), hc(sg*.0965, -.022, .024), .009, .004, .01)
	}

	inScalp := func(n V) bool {
		p := HC.Add(skullC).Add(V{n.X * skullR.X, n.Y * skullR.Y, n.Z * skullR.Z})
		d := p.Sub(hc(0, -.052, .128))
		if (V{d.X / .103, d.Y / .143, d.Z / .11}).Len() < 1 {
			return false
		}
		q := p.Sub(HC)
		return q.Y > .012 && q.Z > -.03 || q.Y > -.055 && q.Z <= -.03
	}
	N, blend := 300, float32(.0065)
	if c.Style == HairCurly || c.Style == HairWavy {
		N, blend = 210, .0035
	}
	if c.Style == HairBraids {
		N = 0
	}
	part0 := float32(.045) // side parting
	for i := 0; i < N; i++ {
		y := 1 - 2*(float32(i)+.5)/float32(N)
		a := float32(i)*2.39996 + r.s()*.25
		q := sqrt(1 - y*y)
		n := V{q * cos(a), y, q * sin(a)}
		if !inScalp(n) {
			continue
		}
		top := ss(.25, .75, n.Y) // 1 on the crown, 0 on the clipped sides
		front := ss(-.2, .7, n.Z)
		p := HC.Add(skullC).Add(V{n.X * skullR.X, n.Y * skullR.Y, n.Z * skullR.Z})
		var dir V
		length, r0, lift, grav := float32(.03), float32(.0108), float32(.25), float32(.2)
		curl, segs, turns := float32(0), 4, float32(5.5)
		switch c.Style {
		case HairShort:
			dir = V{n.X*.4 + .35*top, 0, .9*top - .8*(1-top)}
			length = (.020 + .020*top) * v
			lift = .25 + .25*top*front
		case HairSwept:
			d := float32(1)
			if p.X > part0 {
				d = -.0
			}
			dir = V{-d*1.0*top + n.X*.5 + .5*(1-d)*top, -.5 * (1 - top), -.55*top - .7*(1-top) + .25*front*top}
			length = (.020 + .048*top) * v
			lift = .22 + .5*top*front
			r0 = .0112
		case HairQuiff:
			dir = V{n.X*.6 - .25*top, -.4 * (1 - top), -1}
			length = (.018 + .054*top) * v
			lift = .25 + 1.15*top*front
			r0 = .0112
		case HairMessy:
			dir = V{n.X*.5 + r.s()*.9, 0, .75*top*front - .6*(1-front) + r.s()*.6}
			length = (.022 + .040*top) * v
			lift = .45 + .4*r.f()*top
		case HairCurly:
			dir = V{n.X + r.s()*.6, .1, n.Z*.6 + r.s()*.6}
			length = (.020 + .036*top) * v
			lift, curl, r0, segs = .75, .0095, .0078, 9
			grav, turns = .1, 9
		case HairWavy:
			d := float32(1)
			if p.X > .02 {
				d = -1
			}
			dir = V{-d*.9*top + n.X*.7, -.5 * (1 - top), -.35*top - .4*(1-top) + .35*top*front}
			length = (.026 + .056*top) * v
			lift, curl, segs, grav = .4+.35*top*front, .0055, 6, .5
			r0 = .0125
		case HairMullet:
			dir = V{n.X*.5 - .4*top, -.5 * (1 - top), -1}
			length = (.020 + .040*top) * v
			lift = .25 + .5*top*front
			if n.Z < -.35 && n.Y < .25 {
				length, segs, grav, curl, lift = .15*(1+.25*r.s()), 8, 1.3, .004, .1
			}
		}
		length *= 1 + .22*r.s()
		dir = dir.Sub(n.Mul(dir.Dot(n))).Norm()
		pts := []V{p}
		q0 := p
		ph := r.f() * 6.28
		b1 := n.Cross(dir).Norm()
		for j := 1; j <= segs; j++ {
			t := float32(j) / float32(segs)
			d := dir.Add(n.Mul(lift * (1 - t*1.1))).Add(V{0, -grav * t, 0}).Norm()
			q0 = pushOut(q0.Add(d.Mul(length/float32(segs))), .003)
			w := q0
			if curl > 0 {
				an := ph + t*turns
				w = w.Add(b1.Mul(cos(an) * curl)).Add(n.Mul(sin(an) * curl * .7))
			}
			pts = append(pts, w)
		}
		rr := r0 * (.85 + .3*r.f())
		s.path(pts, func(t float32) float32 { return rr * (1 - .72*t*t) }, blend)
	}
	if c.Style == HairMullet {
		h.Rig = RHair
	}
	if c.Style == HairBraids {
		h.H = .0036
		h.Rig = RHair
		// cornrows run back over the scalp and hang as loose braids
		for i := 0; i < 15; i++ {
			u := (float32(i)/14)*2 - 1
			var pts []V
			for j := 0; j <= 12; j++ {
				a := 1.22 - float32(j)/12*2.95 // front hairline over the crown to the nape
				w := u * 1.30
				d := V{sin(w), cos(w) * cos(a-.0), cos(w) * sin(a)}
				d.Y = max(d.Y, -.6)
				pts = append(pts, HC.Add(skullC).Add(V{d.X * (skullR.X + .004), d.Y * (skullR.Y + .004), d.Z * (skullR.Z + .004)}))
			}
			// scalp entries that would cross the forehead or ears are skipped
			var keep []V
			for _, q := range pts {
				d := q.Sub(hc(0, -.052, .128))
				if (V{d.X / .100, d.Y / .141, d.Z / .107}).Len() > 1 && !(q.Y < HC.Y+.014 && q.Z > -.05) {
					keep = append(keep, q)
				}
			}
			e := keep[len(keep)-1]
			for j := 1; j <= 8; j++ {
				e = pushOut(e.Add(V{u * .002, -.021, -.0035 + .0015*r.s()}), .012)
				keep = append(keep, e)
			}
			// woven look: beads of alternating radius
			for j := 0; j+1 < len(keep); j++ {
				for b := 0; b < 3; b++ {
					q := keep[j].Lerp(keep[j+1], (float32(b)+.5)/3)
					s.ball(q, .0074, .0025)
				}
				s.cone(keep[j], keep[j+1], .0052, .0052, .002)
			}
		}
	}
}

func (c *Star) beard(part func(string, Mat, rgb, float32, RigMode, float32) *Part, face []*Prim, mouth func(u, o float32) V) {
	b := part("beard", MHair, mixc(hex(c.Hair), rgb{.05, .035, .025}, .25), .6, RHead, .0030)
	s := &b.Shape
	r := rng(uint32(c.Num) + 5)
	tuft := func(x, y float32, l float32) {
		p := surf(face, x, y)
		if p.Z < -.02 {
			return
		}
		e := p.Add(V{x * .10, -l, .0015})
		s.cone(p.Add(V{0, 0, -.0018}), e.Add(V{0, 0, -.0005}), .0036, .0016, .003)
	}
	if c.Beard == 2 {
		for i := 0; i < 900; i++ {
			x, y := r.s()*.082*c.Jaw, HC.Y-.035-r.f()*.115*c.Long
			dx, dy := x/.082/c.Jaw, (HC.Y-y)/c.Long
			if dy < .045+.055*(1-dx*dx) { // clean cheeks above the beard line
				continue
			}
			m := mouth(0, 0)
			if q := (V{(x) / .036, (y - m.Y + .001) / .017, 0}); q.Len() < 1 {
				continue
			}
			tuft(x, y, .0075)
		}
	}
	for i := 0; i < 70; i++ { // moustache
		u := r.s()
		m := mouth(u, 0)
		l := float32(.008)
		if c.Beard == 3 {
			l = .013
		}
		p := surf(face, m.X*1.02, m.Y+.0145-.003*u*u+r.s()*.0025)
		s.cone(p.Add(V{0, 0, -.002}), p.Add(V{u * l, -l * .75, .001}), .0046, .0022, .004)
	}
}
