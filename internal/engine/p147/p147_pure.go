package p147

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p146"
	"math"
	"unsafe"
)

func Fn53(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, aY, d, g, f, aZ, b, a0, a1, O, a2, a3, a4, a5, u, P int32
	var Q, v, l, R, a6, w, S, a7, T, U, V, a8, x, W, a9, X int32
	var Y, Z, n, aa, ba, y, ab, bb, ac, ad, ae, bc, z, af, bd, ag int32
	var ah, ai, aj, be, A, ak, bf, al, am, an, bg, B, ao, bh, ap, aq int32
	var ar, h, o, C, p, bi, i, e, bj, c, bk, bl, as, bm, bn, bo int32
	var bp, D, at, au, E, q, av, bq, F, aw, br, ax, ay, az, bs, G int32
	var aA, bt, aB, aC, aD, r, aE, bu, H, aF, bv, aG, aH, aI, bw, I int32
	var aJ, bx, aK, aL, aM, aN, by, J, aO, bz, aP, aQ, aR, bA, K, aS int32
	var bB, aT, aU, aV, j, bC, bD, bE, k, bF, bG, L, s int32
	var aW, aX, t int64
	N = 0
	aW = 0
	aY = m.G0
	d = aY - 1024
	m.G0 = d
	if uint32(l2) < uint32(l4) {
		s = N
		t = aW
		goto c
	}
	if 1 < uint32(l4) {
		goto i
	}
	if l4 != 0 {
		goto j
	}
	L = N
d:
	s = L
	t = 4294967296
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t | base.I64_extend_i32_u(s)
	m.G0 = d + 1024
	return
e:
	s = 0
	t = aW
	goto c
j:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if l2 == 0 {
		goto k
	}
	k = 0
l:
	if l2 == k {
		goto m
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if bF != bE&255 {
		goto n
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(d))) = k
f:
	aX = *(*int64)(unsafe.Add(a, uint32(d)))
	s = base.I32_wrap_i64(aX)
	t = aX & -4294967296
	goto c
i:
	if uint32(l2) < 52 {
		goto o
	}
	if 5 <= uint32(l4) {
		goto p
	}
o:
	g = 0
q:
	if uint32(l2-l4) < uint32(g) {
		goto e
	}
	f = l1 + g
	aZ = m.G0
	b = aZ - 48
	m.G0 = b
	if l4 != l4 {
		goto g
	}
	if f != l3 {
		goto r
	}
	h = 1
a:
	m.G0 = b + 48
	if h&1 != 0 {
		L = g
		goto d
	}
	g = g + 1
	goto q
p:
	o = 0
s:
	if o != 1024 {
		goto t
	}
	C = l3
	p = l4 + -1
u:
	if p == 0 {
		goto v
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*int32)(unsafe.Add(a, uint32(d+bi<<2))) = p
	C = C + 1
	p = p + -1
	goto u
g:
	h = 0
	goto a
r:
	if 16 < uint32(l4) {
		goto w
	}
	if 4 <= uint32(l4) {
		goto x
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	O = l4 + -1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+O))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+O))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	h = base.B2i32(a0 == a1) & base.B2i32(a2 == a3) & base.B2i32(a4 == a5)
	goto a
y:
	h = base.B2i32(v == 0)
	goto a
w:
	n = 0
z:
	if n == int32(uint32(l4+-1)>>2) {
		goto A
	}
	aa = n << 2
	ba = *(*int32)(unsafe.Add(a, uint32(f+aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba
	y = 3
	ab = 0
B:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+y))))
	ac = ab<<8 | bb
	ad = -1
	ae = y + ad
	if ae != ad {
		y = ae
		ab = ac
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3+aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	z = 3
	af = 0
C:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+36+z))))
	ag = af<<8 | bd
	ah = -1
	ai = z + ah
	if ai != ah {
		z = ai
		af = ag
		goto C
	}
	if ac != ag {
		goto g
	}
	n = n + 1
	goto z
x:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	P = l4 + -4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	Q = int32(uint32(l4)>>1) & 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P - Q
	v = u
	l = u
D:
	if l == 4 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+8+l<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f+R)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	w = 3
	S = 0
E:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+24+w))))
	T = S<<8 | a7
	U = -1
	V = w + U
	if V != U {
		w = V
		S = T
		goto E
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3+R)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a8
	x = 3
	W = 0
F:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+28+x))))
	X = W<<8 | a9
	Y = -1
	Z = x + Y
	if Z != Y {
		x = Z
		W = X
		goto F
	}
	v = X ^ T | v
	l = l + 1
	goto D
A:
	aj = l4 + -4
	be = *(*int32)(unsafe.Add(a, uint32(f+aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	A = 3
	ak = 0
G:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+40+A))))
	al = ak<<8 | bf
	am = -1
	an = A + am
	if an != am {
		A = an
		ak = al
		goto G
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3+aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	B = 3
	ao = 0
H:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+44+B))))
	ap = ao<<8 | bh
	aq = -1
	ar = B + aq
	if ar != aq {
		B = ar
		ao = ap
		goto H
	}
	h = base.B2i32(al == ap)
	goto a
v:
	i = 0
I:
	if uint32(l2-l4) < uint32(i) {
		goto e
	}
	e = l1 + i
	bj = m.G0
	c = bj - 48
	m.G0 = c
	if l4 != l4 {
		goto h
	}
	if e != l3 {
		goto J
	}
	j = 1
b:
	m.G0 = c + 48
	if j&1 != 0 {
		L = i
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+l4+-1))))
	bD = *(*int32)(unsafe.Add(a, uint32(d+bC<<2)))
	i = bD + i
	goto I
t:
	*(*int32)(unsafe.Add(a, uint32(d+o))) = l4
	o = o + 4
	goto s
h:
	j = 0
	goto b
J:
	if 16 < uint32(l4) {
		goto K
	}
	if 4 <= uint32(l4) {
		goto L
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	as = l4 + -1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e+as))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l3+as))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	j = base.B2i32(bk == bl) & base.B2i32(bm == bn) & base.B2i32(bo == bp)
	goto b
M:
	j = base.B2i32(E == 0)
	goto b
K:
	r = 0
N:
	if r == int32(uint32(l4+-1)>>2) {
		goto O
	}
	aE = r << 2
	bu = *(*int32)(unsafe.Add(a, uint32(e+aE)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bu
	H = 3
	aF = 0
P:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+H))))
	aG = aF<<8 | bv
	aH = -1
	aI = H + aH
	if aI != aH {
		H = aI
		aF = aG
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3+aE)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bw
	I = 3
	aJ = 0
Q:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+36+I))))
	aK = aJ<<8 | bx
	aL = -1
	aM = I + aL
	if aM != aL {
		I = aM
		aJ = aK
		goto Q
	}
	if aG != aK {
		goto h
	}
	r = r + 1
	goto N
L:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	at = l4 + -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	au = int32(uint32(l4)>>1) & 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at - au
	E = D
	q = D
R:
	if q == 4 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+8+q<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(e+av)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bq
	F = 3
	aw = 0
S:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+24+F))))
	ax = aw<<8 | br
	ay = -1
	az = F + ay
	if az != ay {
		F = az
		aw = ax
		goto S
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3+av)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bs
	G = 3
	aA = 0
T:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+28+G))))
	aB = aA<<8 | bt
	aC = -1
	aD = G + aC
	if aD != aC {
		G = aD
		aA = aB
		goto T
	}
	E = aB ^ ax | E
	q = q + 1
	goto R
O:
	aN = l4 + -4
	by = *(*int32)(unsafe.Add(a, uint32(e+aN)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = by
	J = 3
	aO = 0
U:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+40+J))))
	aP = aO<<8 | bz
	aQ = -1
	aR = J + aQ
	if aR != aQ {
		J = aR
		aO = aP
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3+aN)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bA
	K = 3
	aS = 0
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c+44+K))))
	aT = aS<<8 | bB
	aU = -1
	aV = K + aU
	if aV != aU {
		K = aV
		aS = aT
		goto V
	}
	j = base.B2i32(aP == aT)
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto f
k:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto f
n:
	k = k + 1
	goto l
}
func Fn82(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	a := m.M
	var A, b, j, k, l, n, o, p, c, d, B, e int32
	var q, r, s, t, u, v, w, x, h, i, C, y, D, z, f, g int64
	_ = B
	A = m.G0
	b = A - 16
	m.G0 = b
	q = l2 & 9223372036854775807
	r = 9223090561878065152
	if q == r {
		j = base.B2i32(l1 != 0)
	} else {
		j = base.B2i32(uint64(r) < uint64(q))
	}
	s = l2 & 9223372036854775807
	t = 9223090561878065152
	if s == t {
		k = base.B2i32(l1 != 0)
	} else {
		k = base.B2i32(uint64(t) < uint64(s))
	}
	if j|k == 0 {
		l = 0
		n = base.I32_wrap_i64(int64(uint64(l2) >> 48))
		o = 32767
		p = n & o
		if p == o {
			f = l1
			g = l2
			e = l
		} else {
			if p != 0 {
				f = l1
				g = l2&-9223090561878065153 | 4611123068473966592
				e = n&32767 + -16382
			} else {
				if l1|l2&281474976710655 == 0 {
					f = l1
					g = l2
					e = l
				} else {
					u = 16
					v = l2<<(uint(u)%64) | int64(uint64(l1)>>48)
					if v != 0 {
						w = base.I64_clz(v)
					} else {
						w = base.I64_clz(l1<<(uint(u)%64)) + 64
					}
					c = base.I32_wrap_i64(w)
					d = (c + 1) & 127
					if d <= 63 {
						if d == 0 {
							h = l1
							i = l2
						} else {
							x = base.I64_extend_i32_u(d)
							h = l1 << (uint(x) % 64)
							i = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-d))%64)) | l2<<(uint(x)%64)
						}
					} else {
						h = 0
						i = l1 << (uint(base.I64_extend_i32_u(d)) % 64)
					}
					*(*int64)(unsafe.Add(a, uint32(b))) = h
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
					C = *(*int64)(unsafe.Add(a, uint32(b)))
					B = base.B2i32(uint32(c&127) < 111)
					if uint32(c&127) < 111 {
						y = C
					} else {
						y = 0
					}
					D = *(*int64)(unsafe.Add(a, uint32(b)+8))
					if uint32(c&127) < 111 {
						z = D & 281474976710655
					} else {
						z = 0
					}
					f = y
					g = l2&int64(-9223372036854775807-1) | z | 4611123068473966592
					e = -16382 - c
				}
			}
		}
	} else {
		f = l1
		g = l2
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 16
	return
}
func Fn91(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, d, o, p, q, r, e, s, f, t, u, v, g, b, h int32
	var x, y, i, j, k, c, w int32
	l = base.I32_ctz(l0) & 31
	n = 4
	if uint32(n) < uint32(l) {
		goto c
	}
	d = n
d:
	o = int32(1) << (uint(d) % 32)
	p = int32(int64(o) + int64(l1))
	q = 0
	r = p + 4
	if uint32(r) < uint32(p) {
		goto e
	}
	e = r
f:
	s = int32(1) << (uint(d) % 32)
	if uint32(s) < uint32(e) {
		goto g
	}
	f = s
h:
	t = base.I32_clz(f + -1)
	if t == 0 {
		k = q
		goto a
	}
	u = 32 - t
	v = u&65535 + -3
	if 13 <= uint32(v) {
		goto i
	}
	g = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(u)&65535) % 64))
	b = v << 2
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if h == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(g+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = x
	c = h
b:
	if c == 0 {
		return 0
	}
	w = int32(int64(c) + int64(o))
	*(*int64)(unsafe.Add(a, uint32(w+-8))) = base.I64_extend_i32_u(l1)<<5 | base.I64_extend_i32_u(d)
	return w
c:
	d = l
	goto d
a:
	c = k
	goto b
e:
	e = -1
	goto f
g:
	f = e
	goto h
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if i&65535 != 0 {
		goto k
	}
	j = Fn87(m, 1)
	a = m.M
	if j == 0 {
		k = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j + g
	c = j
	goto b
i:
	y = Fn87(m, int32(uint32(f+65539)>>16))
	a = m.M
	k = y
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i + g
	c = i
	goto b
}
func Fn236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, d, c, n, o, p, q, e int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if 12294 < l1 {
		goto c
	}
	if l1 == 9479 {
		goto a
	}
	if l1 == 12292 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	if uint32(l1+-65) < 26 {
		goto e
	}
	e = l1
f:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(e)
	m.G0 = b + 32
	return
a:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 104101
	c = Fn22911(m, 82573472)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104102
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104103
	Fn22925(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = l1 + -12295
	if 29 < uint32(d) {
		goto g
	}
	if int32(1)<<(uint(d)%32)&539362913 != 0 {
		goto a
	}
g:
	switch l1 + -12340 {
	case 0, 2:
		goto a
	default:
		goto d
	}
b:
	return
e:
	e = l1 | 32
	goto f
}
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, c, o, d, p, e, q, f, r, s, g, h, t int32
	var u, i, v, w int32
	var j int64
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 477338370310148
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = Fn24802(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111140
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = Fn536(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111141
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn537(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111142
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111143
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	r = Fn533(m, l0, l1, d, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		i = k
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 111144
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	t = Fn489(m, l0, l1, c, h, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = base.B2i32(t == 0)
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return i
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) float64 {
	a := m.M
	var i, j, b, k, l, n, o, p, e, q, d, r, s, t, f, u int32
	var v, w, x int32
	var g, h, c float64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 119598
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if l&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119599
	o = Fn25510(m, 83713752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = Fn22907(m, o, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l0 == 0 {
		c = l2
		goto b
	}
	if l1 == 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	d = Fn515(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119601
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	s = Fn24758(m, d, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119602
	f = Fn24757(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 119603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = Fn1983(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32((e+15)&-4)))
	if d == w {
		c = l2
		goto b
	}
	if base.F64_lt(g, l3) != 0 {
		goto d
	}
	h = g
e:
	c = h
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return c
a:
	return float64(0)
d:
	h = l3
	goto e
}
func Fn994(m *base.Module) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, e, p, q, r int32
	var s, t int32
	_ = s
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141755
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn22911(m, 83713752)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn24747(m, c, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141757
	d = Fn22911(m, 83713752)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141758
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn24747(m, d, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 141759
	e = Fn22911(m, 83713752)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 141760
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn24747(m, e, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		*(*int32)(unsafe.Add(a, _consts[14])) = e
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = t
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, b, j, k, e, l, n, c, o, d, p, q, f, r, g int32
	var s, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 145300
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = 12
	*(*int32)(unsafe.Add(a, _consts[2])) = b + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if l&e != 0 {
		goto d
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145301
	c = Fn24913(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145302
	d = Fn24913(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145303
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145304
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q <= 0 {
		goto c
	}
	if c < d {
		goto e
	}
	f = d
f:
	*(*int32)(unsafe.Add(a, uint32((l2+15)&-4))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 145305
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 145306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r <= 0 {
		goto c
	}
	if d < c {
		goto g
	}
	g = d
h:
	*(*int32)(unsafe.Add(a, uint32((l3+15)&-4))) = g
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = s
	m.G0 = b + 32
	return
a:
	return
c:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = c
	goto f
g:
	g = c
	goto h
}
func Fn1249(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, h, b, i, c, j, d, k, l, n, o, p int32
	var q, r, s, t, f, g float64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153887
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn1247(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153889
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153890
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn1247(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153891
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if l&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153892
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153893
	if c != 0 {
		q = *(*float64)(unsafe.Add(a, uint32(d)+16))
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = o
		r = *(*float64)(unsafe.Add(a, uint32(c)+24))
		s = *(*float64)(unsafe.Add(a, uint32(d)+24))
		t = *(*float64)(unsafe.Add(a, uint32(c)+16))
		m.G0 = b + 32
		f = base.F64_sub(q, t)
		g = base.F64_sub(s, r)
		return base.F64_sqrt(base.F64_add(base.F64_mul(f, f), base.F64_mul(g, g)))
	}
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn1257(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k, l, n int32
	var o, p, q, r float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153899
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l0 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153900
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	c = Fn1247(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 153901
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153902
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	d = Fn1247(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153903
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if j&1 != 0 {
		goto c
	}
	Fn25031(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153904
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 153905
	if d != 0 {
		o = *(*float64)(unsafe.Add(a, uint32(c)+16))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = l
		p = *(*float64)(unsafe.Add(a, uint32(d)+24))
		q = *(*float64)(unsafe.Add(a, uint32(c)+24))
		r = *(*float64)(unsafe.Add(a, uint32(d)+16))
		m.G0 = b + 32
		return base.F64_add(base.F64_mul(o, r), base.F64_mul(q, p))
	}
b:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, d, e, o, p, q, r, s int32
	var t, u, c, v, w, x int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27512
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn1635(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = -1
	if l2 < 0 {
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27514
	d = 64
	if uint32(d) < uint32(l2) {
		goto c
	}
	e = d
d:
	o = Fn22907(m, 82491784, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = *(*int32)(unsafe.Add(a, _consts[5]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 32
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27515
	c = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27516
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27517
	Fn22925(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = l2
	goto d
}
func Fn1650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, g, o, p, h, c, q, d, i, e, f, r, s, t int32
	var j, k, u, v int32
	_, _ = l, q
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = o - p
	if l3 < h {
		goto d
	}
	c = h
e:
	q = base.B2i32(c < 1)
	if c < 1 {
		goto f
	}
	d = l2
	i = c
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29095
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29096
	if e < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r <= e {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f+12+e))))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 29097
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 29098
	if d < 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t <= d {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+d+12))) = uint8(s)
	j = i + -1
	if j != 0 {
		d = d + 1
		i = j
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = g
	m.G0 = b + 32
	if c < 1 {
		goto h
	}
	k = c
i:
	return k
a:
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = l3
	goto e
h:
	k = -1
	goto i
c:
	return 0
}
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, b, j, k, l, c, f, d, e, n, o, p, g, q, r int32
	var s int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2544
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn1661(m, l0, k+l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l3 < 1 {
		goto d
	}
	c = l2
	f = l3
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2545
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2546
	if c < 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2547
	if e == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c+12))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2548
	if d < 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p <= d {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e+12+d))) = uint8(o)
	g = f + -1
	if g != 0 {
		c = c + 1
		f = g
		goto e
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	m.G0 = b + 32
	return
b:
	return
a:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1896(m *base.Module) {
	a := m.M
	var i, j, b, k, l, n, o, p, c, q, g, d, e, f, r, s int32
	var t, u, v, w, h, x, y int32
	_, _ = i, x
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = Fn25522(m, 83717392)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16277
	o = Fn25510(m, 82582784)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = Fn22907(m, o, 256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto b
	}
	d = (c + 15) & -4
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16278
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn22911(m, 82582784)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = e ^ 128
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16279
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	h = e + 1
	if g != h {
		d = d + 4
		e = h
		goto c
	}
b:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = c
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return
a:
	return
}
func Fn1925(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, b, l, e, n, f, g, o, p, h, q, i, r, d int32
	var s, t, u int32
	c = l0
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if 1114111 < uint32(c) {
		goto b
	}
	if uint32(c) < 65536 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13241
	e = Fn22907(m, 82491784, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = (e + 13) & -2
	g = 1023
	o = c&g | 56320
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(o)
	p = int32(uint32(c+983040)>>10)&g | 55296
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	i = e
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 32
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13245
	d = Fn22911(m, 82573472)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13246
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13247
	Fn22925(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13244
	h = Fn22907(m, 82491784, 1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*uint16)(unsafe.Add(a, uint32((h+13)&-2))) = uint16(c)
		i = h
		goto d
	}
a:
	return 0
}
func Fn2023(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s int32
	var t float32
	_, _ = e, i
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17999
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	t = *(*float32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn22911(m, 82569200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18000
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 12618613915648
	Fn1571(m, c, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18001
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 12425340387329
	d = Fn1840(m, c, n, t)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18003
	q = Fn1573(m, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = s
		m.G0 = b + 48
		return q
	}
a:
	return 0
}
func Fn2042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var c, u, v, d, w, x, y, z, A int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2512555868160
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = Fn25510(m, 82586640)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn22907(m, h, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	q = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 586
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2534030704640
	s = Fn23117(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = 0
		u = *(*int32)(unsafe.Add(a, _consts[4]))
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		d = 2048
		w = base.I32_div_s(l0-v, d)
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = *(*int32)(unsafe.Add(a, _consts[5]))
		z = base.I32_div_s(l0-y, d)
		*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = A
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn2350(m *base.Module, l0 int64) int32 {
	a := m.M
	var h, i, b, j, f, g, k, c, l, n, d, o, p, q, r, e int32
	var s int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 21986
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = g | 1
	Fn2302(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	if uint64(l0+2147483648) < 4294967296 {
		goto d
	}
	if l0 < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21987
	c = Fn22911(m, 82593744)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21988
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn2304(m, c, 0, 2147483647)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = c
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = s
	m.G0 = b + 32
	return e
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21991
	q = Fn2333(m, 0, base.I32_wrap_i64(l0))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21989
	d = Fn22911(m, 82593744)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 21990
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2304(m, d, 0, -2147483648)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn2358(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, e, n, f, g, d, o, h, p, c, q, r, s, t int32
	var u, v, w, x, i, j int32
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto b
	}
	i = e
	j = l0
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = i
	m.G0 = b + 32
	return j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33854
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = f + 1
	d = Fn22907(m, 82492552, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33855
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn2363(m, d, h, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33856
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c = Fn22911(m, 82594000)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = base.I32_div_s(c-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33858
	Fn2310(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		i = x
		j = c
		goto c
	}
a:
	return 0
}
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, c, o, p, q, d, r int32
	var s, t int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32123
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	Fn1605(m, l0, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	if l3 <= -2 {
		goto c
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = base.I32_div_s(l0-k, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	m.G0 = b + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32124
	d = Fn22911(m, 82573472)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32125
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32126
	Fn22925(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32127
	c = Fn22911(m, 82572704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32128
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1610(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32129
	Fn22925(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var j, k, l, b, n, c, o, p, q, d, e, f, r, s, t, g int32
	var h, i, u int32
	j = l7
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	if l1 != 0 {
		goto a
	}
	d = l0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	if e != 0 {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7624
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = Fn22907(m, 82493064, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = 1
	*(*uint16)(unsafe.Add(a, uint32((f+13)&-2))) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32((f+15)&-4))))
	if t != 0 {
		goto e
	}
	g = 89435368
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[19])) = h
	i = h
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	*(*uint8)(unsafe.Add(a, uint32(l0)+53)) = uint8(base.B2i32(c != i))
	m.G0 = b + 32
	return
a:
	d = l1
	goto b
d:
	return
e:
	g = 89435376
	goto f
}
func Fn3078(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, g, b, h, i, j, k, d, l, e, c, n, o int32
	var p, q, r, s int64
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 56258
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56259
a:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-3855) < 4294967292 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	e = l1
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56261
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	p = int64(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	q = int64(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	r = int64(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	s = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	m.G0 = b + 32
	return s + (q*60000000000 + p*3600000000000 + r*1000000000)
d:
	d = Fn25607(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	e = d
	goto e
b:
	return 0
}
func Fn3114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, c, o, d, p, f, g, q, r, s int32
	var e, t, u, v, w int32
	_, _ = l, t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51602
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	l = Fn4162(m, l1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51603
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51604
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if o != 0 {
		goto c
	}
	e = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51607
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	t = Fn3113(m, l0, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = v
		m.G0 = b + 32
		return l0
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51605
	d = Fn22911(m, 82630408)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(d-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	e = d
	goto d
}
func Fn3215(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, i, d, j, k, g, l, c, n, o, p, q, e, r int32
	var s, t, u, v, w, x int32
	_, _ = p, s
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 229604656676866
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	g = Fn2175(m, d, j, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53460
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53461
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53462
	p = Fn1586(m, c, 39)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53463
	e = Fn1572(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53465
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	s = Fn1586(m, e, 39)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53466
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return u
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, b, l, f, c, n, g, o, p, q, r, h, s, i, j int32
	var t, u, d, v, w int32
	_ = t
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53450
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53451
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn3227(m, l1, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53452
	if c == g {
		d = e
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if 4294967289 < uint32(r+-3797) {
		i = c
		goto d
	}
	h = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		d = o
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53453
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 53454
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 53455
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	t = Fn1723(m, l2, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, g, c, k, h, l, n, o, f, p, q, r, s, t int32
	var u, v, d, e, w int32
	_ = i
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 == l1 {
		d = g
		e = c
		goto a
	}
	if l1 != 0 {
		goto b
	}
	d = 0
	e = c
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = e
	m.G0 = b + 48
	return d
c:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(h+l<<3)+16))
	if uint32(n+-4251) < 4294967294 {
		d = k
		e = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81121
	o = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 348424926920705
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	if f == o {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81123
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h+r<<3)+76))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		d = base.B2i32(p*7+q == t)
		e = v
		goto a
	}
d:
	return 0
}
func Fn3475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, c, l, n, o, p, q, r, s, t int32
	var u, d, v, w, x, e, y, z int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 3416
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+224))
	c = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3417
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3418
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+108))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	e = 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return e
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 1
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3419
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	d = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3420
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	w = Fn3990(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, l, n, o, c, e, p, f, d, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = g, j
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19496
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19498
	l = Fn3600(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3601(m, l0, l+1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19499
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto d
	}
	f = p
e:
	d = f + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19502
	if d < 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q <= d {
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w + 1
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22930(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e
	goto e
}
func Fn3602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, p, q, c, d, r, e, s, t, u int32
	var v, w, x, f, g, h, y, z int32
	_, _ = i, l
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19503
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	l = Fn4163(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19505
	o = Fn3600(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn3601(m, l0, o+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19506
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19507
	if d < 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= d {
		goto b
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(c-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x + f
	g = d + f
	if g == w {
		goto d
	}
	h = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	m.G0 = b + 32
	return
a:
	return
b:
	Fn22930(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = e
	goto e
}
func Fn3637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, h, e, i, j, d, f, g, r, s, t int32
	var k, l, u, v, w int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 793
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = Fn22907(m, 82491784, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 794
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 795
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < h {
		goto d
	}
	e = h
e:
	if e < 1 {
		goto f
	}
	i = 13
	j = -2
	d = 0
	f = (c + i) & j
	g = (l0 + i) & j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 796
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r <= d {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 797
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= d {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	k = 2
	l = d + 1
	if e != l {
		d = l
		f = f + k
		g = g + k
		goto g
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return c
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = l1
	goto e
}
func Fn3639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, h, e, i, j, d, f, g, r, s, t int32
	var k, l, u, v, w int32
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 803
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = Fn22907(m, 82492552, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 804
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 805
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < h {
		goto d
	}
	e = h
e:
	if e < 1 {
		goto f
	}
	i = 15
	j = -4
	d = 0
	f = (c + i) & j
	g = (l0 + i) & j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 806
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r <= d {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 807
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	k = 4
	l = d + 1
	if e != l {
		d = l
		f = f + k
		g = g + k
		goto g
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return c
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = l1
	goto e
}
func Fn3640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, c, q, h, e, i, j, d, f, g, r, s, k int32
	var l, t, u, v int32
	var w float64
	n = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 818
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = Fn22907(m, 82492040, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 819
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 820
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < h {
		goto d
	}
	e = h
e:
	if e < 1 {
		goto f
	}
	i = 19
	j = -8
	d = 0
	f = (c + i) & j
	g = (l0 + i) & j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 821
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r <= d {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 822
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= d {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(f))) = w
	k = 8
	l = d + 1
	if e != l {
		d = l
		f = f + k
		g = g + k
		goto g
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return c
a:
	return 0
b:
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = l1
	goto e
}
func Fn3663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, d, j, k, c, l, f, n, o, e, p, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l1 < g {
		goto b
	}
	d = int32(uint32(l1) >> 5)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 < j {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4345
	Fn3664(m, l0, d+1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1 + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4346
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4347
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(l <= d) {
		f = (c+15)&-4 + d<<2
		n = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = int32(int64(n) | int64(int32(1)<<(uint(l1)%32)))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = o
		m.G0 = b + 32
		return
	}
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4348
	e = Fn22911(m, 82571680)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4349
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4350
	Fn22925(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn3695(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n, o int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 374117421285377
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87107
	if l1 < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i <= l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32((c+15)&-4+l1<<2))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87108
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 87109
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j <= l1 {
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(d+l1)+12)) = uint8(k)
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
	if 5 < uint32(l1+-3) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	m.G0 = b + 32
	return
a:
	Fn22930(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if !(uint32(l1+-12) < 4294967294) {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
		goto b
	}
	if l1 != 9 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 10
	goto b
d:
	return
}
func Fn3787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, c, d, l, n, o, e, p, q, r, s, t, u int32
	var v, w, x, f, y, z int32
	var g, h int64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 251594889232386
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+104))
	e = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 58580
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58581
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+104))
	g = m.T0[s].(func(*base.Module, int32, int32) int64)(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58582
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+104))
	h = m.T0[w].(func(*base.Module, int32, int32) int64)(m, c, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = base.B2i32(h < g) - base.B2i32(g < h)
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3821(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, h, c, i, f, d, j, e, o, p, q, k, g, r int32
	var s int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 521598008295425
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == l {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	d = i
	j = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121446
	e = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121447
	if i < 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p <= d {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+d+12))))
	if q != 0 {
		goto b
	}
	k = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121444
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121445
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		d = k
		j = g
		goto e
	}
a:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = h
	m.G0 = b + 32
	return
c:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, i, j, k, l, c, d, n, e, f, o, p, q, r int32
	var s int32
	_ = g
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 71176198029314
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 71833328025600
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	Fn3885(m, l0, l1, 263)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16573
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == k {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16574
	if d < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= d {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16578
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn1583(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16579
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn3880(m, l0, l2, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = q
		m.G0 = b + 48
		return
	}
a:
	return
b:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, l, e, n, o, c, f, g, p, h, q, j, r, s int32
	var i, t, u, v int32
	d = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39573828665345
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == d {
		goto a
	}
	n = Fn1943(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		i = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9215
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9216
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_div_s(f, int32(32))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9217
	if f < -31 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= g {
		goto c
	}
	h = (c+15)&-4 + g<<2
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	j = int32(1) << (uint(f) % 32)
	if q&j == 0 {
		i = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9218
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= g {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s & int32(int64(j)^int64(int32(-1)))
	i = 1
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return i
c:
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn3899(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, k, d, e, c, g, l, h, n, o, f, p, q, r int32
	var s, t int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59410
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59411
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59412
	g = int32(uint32(d) >> 5)
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(l <= g) {
		h = (c+15)&-4 + g<<2
		n = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = n & base.I32_rotl(int32(-2), d)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = o
		m.G0 = b + 32
		return
	}
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 59413
	f = Fn22911(m, 82587408)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn1610(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 59415
	Fn22925(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn3913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, c, e, f, g, h, i, j, d, o, p, q, r int32
	var s int32
	k = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 11617886535681
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 == k {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2707
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c <= 1073741823 {
		goto d
	}
	d = 1073741824
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 11587821764608
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 12
	Fn3392(m, l0, d, float32(0.75))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2708
	Fn3914(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 48
	return
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c == 0 {
		d = 16
		goto b
	}
	e = c + -1
	f = 1
	g = e>>(uint(f)%32) | e
	h = g>>2 | g
	i = h>>4 | h
	j = i>>8 | i
	d = j>>16 | j + f
	goto b
a:
	return
}
func Fn3940(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, k, l, r, c, f, g, n, d, e, h, s, t, u int32
	var o, i, v, w, j int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		j = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56702
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56703
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	n = 0
	d = f
	e = g
	h = f << 2
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s <= d {
		j = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56704
	if f < n {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t <= d {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+h)))
	if u == 0 {
		goto f
	}
	j = 1
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	m.G0 = b + 32
	return j
c:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto a
f:
	o = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 56703
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		d = o
		e = i
		h = h + 4
		goto e
	}
	goto g
d:
	return 0
}
func Fn4025(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, k, l, r, c, f, g, n, d, e, h, s, t, u int32
	var o, i, v, w, j int32
	_ = p
	p = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		j = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58046
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58047
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	n = 0
	d = f
	e = g
	h = f << 2
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s <= d {
		j = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58048
	if f < n {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t <= d {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32((e+15)&-4+h)))
	if u == 0 {
		goto f
	}
	j = 1
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	m.G0 = b + 32
	return j
c:
	Fn22930(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto a
f:
	o = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 58047
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		d = o
		e = i
		h = h + 4
		goto e
	}
	goto g
d:
	return 0
}
func Fn4047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, p, e, q, r int32
	var s, t, u, v, w int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18241
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18242
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18243
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	d = Fn1572(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18245
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	o = Fn1572(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18246
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn1573(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18247
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1605(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return
}
func Fn4170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, p, e, q, r int32
	var s, t, u, v, w int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18255
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18256
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18257
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	d = Fn1572(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	o = Fn1572(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18260
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn1573(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18261
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1605(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return
}
func Fn4232(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, c, e, f, g, h, i, j, p, q, r, d, s int32
	var k, t, u, v, w, x, y, z, A int32
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l < e {
		j = e
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101832
	if c == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = 1
	if uint32(h) < uint32(g) {
		goto d
	}
	i = h
e:
	j = i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101833
	p = Fn25510(m, 82571160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101834
	if c == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = Fn22907(m, p, r+j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 101835
	k = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn1608(m, c, k, d, k, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = g
	goto e
a:
	return
}
func Fn4351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, p, e, q, r int32
	var s, t, u, v, w int32
	_ = o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18234
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18235
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18236
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	d = Fn1572(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18238
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	o = Fn1572(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18239
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn1573(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18240
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1605(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = base.I32_div_s(l0-u, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return
}
func Fn4863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, e, o, p, c, q, f, d, r, g, s int32
	var t, u, h, v, w int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(o+-1009) < 4294967290 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38842
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(p+-1009) < 4294967290 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38844
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = l1
e:
	d = Fn4861(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38845
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn4861(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38847
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto c
	}
	t = Fn1714(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	h = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return h
c:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = 1
	goto f
d:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38844
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	f = c
	goto e
a:
	return 0
}
func Fn4938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, e, o, p, c, q, f, d, r, g, s int32
	var t, u, h, v, w int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l + n<<3
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(o+-1003) < 4294967294 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 38762
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(p+-1003) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38764
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	f = l1
e:
	d = Fn4935(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38765
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	g = Fn4935(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if d == 0 {
		goto c
	}
	t = Fn1714(m, d, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	h = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return h
c:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = 1
	goto f
d:
	c = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 38764
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto c
	}
	f = c
	goto e
a:
	return 0
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, o, p, q, r, s, t int32
	var u, d, e, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39175
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l3 == f {
		goto a
	}
	c = l1 + 1
	i = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if i <= c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39176
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39178
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l2, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n&64512 == 56320 {
		e = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
e:
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if s == u {
		goto f
	}
	d = -1
g:
	e = d
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return e
a:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39180
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto a
	}
	goto e
b:
	return 0
f:
	d = 1
	goto g
}
func Fn4993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, k, l, n, o, p, q, r, s, t int32
	var u, d, e, v, w int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 39144
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l3 == f {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if l1 <= i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39145
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	c = -1
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+104))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l2, l1+c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n&64512 == 55296 {
		e = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
e:
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+104))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if s == u {
		goto f
	}
	d = -1
g:
	e = d
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return e
a:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 39149
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if l2 == 0 {
		goto a
	}
	goto e
b:
	return 0
f:
	d = 1
	goto g
}
func Fn5004(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, c, j, d, k, l, e, n, o, f, p, q, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 16716012716033
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3893
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j <= 0 {
		goto a
	}
	d = (c + 15) & -4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != -1 {
		f = b + 12
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3894
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3895
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n <= 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	f = o
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 3896
	p = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 16651588206592
	q = Fn5001(m, l0, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = s
	m.G0 = b + 48
	return
a:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn5307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, c, n, o, p, q, e, r, s int32
	var t, u, v, d, w, x int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14937
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn1931(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if l1 == 95 {
		d = 0
		goto b
	}
	if i != 0 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14938
	k = Fn1923(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 6 {
		goto c
	}
	c = l2 + -1
d:
	if c < l3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14939
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	if l4 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14940
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+104))
	e = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l4, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14941
	s = Fn1931(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14942
	u = Fn1923(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 6 {
		c = c + -1
		goto d
	}
c:
	d = 1
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return d
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5487(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var p, q, b, r, d, s, g, t, u, e, v, w, x int32
	var h, i, j, c, k, l, n, o, f int64
	p = 0
	h = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if l1 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134258
	i = 2048
	if l1 < i {
		goto d
	}
	j = i
e:
	d = Fn22907(m, 82491528, base.I32_wrap_i64(j))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l1 == 0 {
		f = h
		goto b
	}
	c = 0
f:
	k = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = l1 - c
	if l < k {
		goto g
	}
	n = k
h:
	g = Fn5489(m, l0, d, 0, base.I32_wrap_i64(n))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == -1 {
		f = c
		goto b
	}
	o = c + base.I64_extend_i32_s(g)
	if o != l1 {
		c = o
		goto f
	}
	f = l1
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134260
	e = Fn22911(m, 82573472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134261
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134262
	Fn22925(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = l1
	goto e
a:
	return 0
g:
	n = l
	goto h
}
func Fn5746(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, e, f, p, q, r, s, t, g, u, d, v, w int32
	var x, y, h, z, i, j, k, c, A int32
	_ = l
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 52785148067840
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	e = 1
	f = *(*int32)(unsafe.Add(a, _consts[27]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = f | 1
	Fn5513(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	if l0 == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12291
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+100))
	g = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g < 1 {
		c = 1
		goto b
	}
	d = q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 12292
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+104))
	h = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = h + -9
	if 23 < uint32(i) {
		goto e
	}
	if int32(1)<<(uint(i)%32)&8388627 != 0 {
		goto f
	}
e:
	if h != 0 {
		c = v
		goto b
	}
f:
	j = 1
	k = d + j
	if g != k {
		d = k
		goto d
	}
	c = j
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = A
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn6502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, e, j, c, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_ = p
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74696
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74697
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	e = Fn15667(m, l2, i, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74698
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74699
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74700
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 74702
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn1572(m, d, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 74703
	r = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, e, l, f, n, c, o, p, q, r, g int32
	var s, t, u int32
	_, _ = h, q
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126257
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = Fn22911(m, 82591976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126258
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn1944(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126259
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn1583(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126260
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126261
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126262
	q = Fn1572(m, c, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126263
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126264
	Fn1605(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126265
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6609(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, e, l, f, n, c, o, p, q, r, g int32
	var s, t, u int32
	_, _ = h, q
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 126266
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = Fn22911(m, 82591976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126267
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn1944(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126268
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn1583(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126269
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126270
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126271
	q = Fn1572(m, c, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126273
	Fn1605(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 126274
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6713(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	var n, o, p, q float64
	_ = i
	d = 0
	e = m.G0
	b = e - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190848
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = Fn22911(m, 82797704)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190849
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190850
	n = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	o = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	p = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 819591429226496
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 819660148703232
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 32
	Fn13485(m, c, q, p)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4503599627370496
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = n
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	m.G0 = b + 64
	return c
}
func Fn6786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, d, o, p, q, r, s, e, t int32
	var u, v int32
	var f, g float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 900792080924673
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+228))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209733
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(d)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_gt(f, g) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209737
	p = Fn12062(m, base.F64_mul(base.F64_sub(g, f), float64(0.5)))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 32
	return p
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209734
	e = Fn22911(m, 82587408)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209735
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209736
	Fn22925(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn6820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, j, k, l, n, o, c, p, e, q, r int32
	var s, t, u, v int32
	var w float64
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 835345369268226
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 835341074300928
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	w = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	d = Fn12063(m, w)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194495
	if l1 == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194496
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	c = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 194498
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+120))
	m.T0[s].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 48
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, f, d, k, e, l, n, o int32
	var p, q, r, s float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208751
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn6611(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208753
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	d = Fn6611(m, f, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208754
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208755
	if d == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+16))
	q = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 208758
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	s = *(*float64)(unsafe.Add(a, uint32(d)+24))
	e = Fn22911(m, 83039216)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208759
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_sub(p, q)
		*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_sub(r, s)
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = n
		m.G0 = b + 32
		return e
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var c, u, d, v, w, x int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 == i {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 != k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208707
	l = Fn7093(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208704
	d = Fn22911(m, 82591976)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208705
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 208706
	Fn22925(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208710
	s = Fn7092(m, l0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208709
	q = Fn7091(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 208708
	o = Fn7094(m, l0, l2)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = o
		goto b
	}
a:
	return 0
}
func Fn7239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, n, b, o, c, p, d, q, e, r, f, s, t, u int32
	var g int64
	var h, i, j, k float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 877560602820612
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	h = float64(0)
	c = Fn13749(m, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204324
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	i = float64(0)
	d = Fn13749(m, i, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204325
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = float64(0)
	e = Fn13749(m, j, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = float64(0)
	f = Fn13749(m, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204327
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn7250(m, l0, l1, l2, l3, l4, l5, c, d, f, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, n, b, o, c, p, d, q, e, r, f, s, t, u int32
	var g int64
	var h, i, j, k float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 877942854909956
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	h = float64(0)
	c = Fn13749(m, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204413
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	i = float64(0)
	d = Fn13749(m, i, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204414
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = float64(0)
	e = Fn13749(m, j, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204415
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = float64(0)
	f = Fn13749(m, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204416
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn7250(m, l0, l1, l2, l3, l4, l5, c, f, e, d)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, p, d, q, e, r, s, t, u int32
	var f, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 900985354452993
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == j {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209778
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 209779
	e = Fn22911(m, 82797704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 209780
	if base.F64_gt(f, float64(0)) != 0 {
		goto c
	}
	g = f
d:
	h = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	i = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	Fn6731(m, e, base.F64_add(g, h), i, base.F64_mul(h, float64(0.5)), float64(0), i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	g = base.F64_add(f, float64(5))
	goto d
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, n, b, o, c, p, d, q, e, r, f, s, t, u int32
	var g int64
	var h, i, j, k float64
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 878428186214404
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	h = float64(0)
	c = Fn13749(m, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204526
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	i = float64(0)
	d = Fn13749(m, i, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204527
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = float64(0)
	e = Fn13749(m, j, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204528
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = float64(0)
	f = Fn13749(m, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 204529
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn7250(m, l0, l1, l2, l3, l4, l5, c, d, f, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn7772(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, p, q, e, f, c, r, s, t, u int32
	var v, w, x, g, h, y, z, A, B, C, i, D, E int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 631416027086849
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147014
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 1 {
		i = d
		goto c
	}
	e = 0
	f = e
	c = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147016
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+104))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn7765(m, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 147014
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	g = w + f
	h = c + 1
	y = *(*int32)(unsafe.Add(a, _consts[20]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(y+z<<3)+100))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h < B {
		f = g
		c = h
		goto d
	}
	i = g
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = D
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn7793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, k, d, e, c, f, l, n, g, o, p, h, q, r int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 130861
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l1 < l2 {
		goto c
	}
	d = l2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130862
	if l2 < l1 {
		goto e
	}
	e = l2
f:
	if e <= d {
		goto g
	}
	c = d
h:
	if c <= d {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130863
	f = Fn7791(m, l0, c, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130864
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n | 4
i:
	if e <= c {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130865
	g = Fn7791(m, l0, c, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130866
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p | 8
j:
	h = c + 1
	if h <= e {
		c = h
		goto h
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	m.G0 = b + 32
	return
c:
	d = l1
	goto d
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = l1
	goto f
a:
	return
}
func Fn7794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, k, d, e, c, f, l, n, g, o, p, h, q, r int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 130867
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l2 < l3 {
		goto c
	}
	d = l3
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130868
	if l3 < l2 {
		goto e
	}
	e = l3
f:
	if e <= d {
		goto g
	}
	c = d
h:
	if c <= d {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130869
	f = Fn7791(m, l0, l1, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130870
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n | 1
i:
	if e <= c {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130871
	g = Fn7791(m, l0, l1, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 130872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p | 2
j:
	h = c + 1
	if h <= e {
		c = h
		goto h
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	m.G0 = b + 32
	return
c:
	d = l2
	goto d
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = l2
	goto f
a:
	return
}
func Fn8122(m *base.Module, l0 float64, l1 float64, l2 int32) int32 {
	a := m.M
	var q, r, b, s, g, t, h, u, v, e, w, x, f, y, z, A int32
	var B, C, D, E, F, i, j, G, H, I, J, c, K, k, l, L float64
	var N, O, P, d, p float64
	var n, o int64
	_ = q
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 164450
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	g = Fn8022(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164451
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto d
	}
	B = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164452
	if l2 == 0 {
		goto d
	}
	C = *(*float64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 164453
	D = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	h = Fn22911(m, 83039216)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164454
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	v = m.G0
	e = v - 16
	m.G0 = e
	n = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(n) {
		goto e
	}
	if uint64(n) < 1044816030 {
		c = float64(1)
		goto a
	}
	F = Fn25648(m, l1, float64(0))
	a = m.M
	c = F
a:
	m.G0 = e + 16
	x = m.G0
	f = x - 16
	m.G0 = f
	o = int64(uint64(base.I64_reinterpret_f64(l1))>>32) & 2147483647
	if 1072243195 < uint64(o) {
		goto f
	}
	if uint64(o) < 1045430272 {
		d = l1
		goto b
	}
	K = Fn25647(m, l1, float64(0), 0)
	a = m.M
	d = K
b:
	m.G0 = f + 16
	p = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_sub(C, base.F64_mul(base.F64_add(c, float64(1)), base.F64_mul(E, p)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = base.F64_sub(B, base.F64_mul(base.F64_sub(float64(1), d), base.F64_mul(D, p)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	m.G0 = b + 32
	return h
c:
	return 0
d:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 2146435071 < uint64(n) {
		goto g
	}
	w = Fn25643(m, l1, e)
	a = m.M
	i = *(*float64)(unsafe.Add(a, uint32(e)+8))
	j = *(*float64)(unsafe.Add(a, uint32(e)))
	switch w & 3 {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	}
	G = Fn25648(m, j, i)
	a = m.M
	c = G
	goto a
g:
	c = base.F64_sub(l1, l1)
	goto a
j:
	J = Fn25647(m, j, i, 1)
	a = m.M
	c = J
	goto a
i:
	I = Fn25648(m, j, i)
	a = m.M
	c = base.F64_neg(I)
	goto a
h:
	H = Fn25647(m, j, i, 1)
	a = m.M
	c = base.F64_neg(H)
	goto a
f:
	if 2146435071 < uint64(o) {
		goto k
	}
	y = Fn25643(m, l1, f)
	a = m.M
	k = *(*float64)(unsafe.Add(a, uint32(f)+8))
	l = *(*float64)(unsafe.Add(a, uint32(f)))
	switch y & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	L = Fn25647(m, l, k, 1)
	a = m.M
	d = L
	goto b
k:
	d = base.F64_sub(l1, l1)
	goto b
n:
	P = Fn25648(m, l, k)
	a = m.M
	d = base.F64_neg(P)
	goto b
m:
	O = Fn25647(m, l, k, 1)
	a = m.M
	d = base.F64_neg(O)
	goto b
l:
	N = Fn25648(m, l, k)
	a = m.M
	d = N
	goto b
}
func Fn8132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, b, o, d, c, p, q, r, s, h, t, e, i, j, k int32
	var u, l, v, w, f, x, y int32
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 712573729112066
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	c = Fn3753(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 165911
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if 4294967293 < uint32(s+-5681) {
		e = c
		goto d
	}
	h = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	e = h
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if i != 0 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 165912
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn8133(m, l0, e, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 165913
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	v = Fn7938(m, l, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, e, o, p, f, g, d, q, h, c, r int32
	var s, t, u, v int32
	_ = l
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 90803
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = Fn4163(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90804
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	if l1 == 0 {
		goto b
	}
	e = 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90805
	o = Fn8563(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90806
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = o | e<<1
	d = Fn3646(m, f, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d < 0 {
		e = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90807
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 90808
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r <= d {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32((c+15)&-4+d<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return s
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, e, c, i, j, k, l, n, o, p, q, r, d int32
	var s, t, u, v, w, x, y int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 59925
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59926
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn21022(m, l2, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59927
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l+j<<3)+148))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59929
	if c == 0 {
		goto b
	}
	q = Fn21030(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 59930
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+104))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, d, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return v
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn9313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l, n, o, d, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10394
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4163(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10395
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if 4294967293 < uint32(l+-1531) {
		d = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 10396
	if l1 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(l0-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	m.G0 = b + 32
	return
}
func Fn9351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, d, k, f, l, c, g, n, o, p int32
	var q, r, s, t, u, v float64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 378549827534851
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == h {
		goto b
	}
	d = Fn13616(m, e, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88139
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	f = Fn22911(m, 83101624)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88140
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88141
	if d == 0 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)+32))
	r = *(*float64)(unsafe.Add(a, uint32(c)+16))
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	u = *(*float64)(unsafe.Add(a, uint32(d)+16))
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 88142
	Fn13485(m, f, base.F64_add(r, base.F64_add(q, s)), base.F64_add(t, base.F64_add(v, u)))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = o
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn9589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var j, k, b, l, n, o, p, e, q, r, s, t, f, u, v, w int32
	var c, d, g, h, i float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177867
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l2 == j {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177868
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	e = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177869
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 177870
	if l3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177871
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+152))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l3, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 177872
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_ne(c, c) != 0 {
		h = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	i = d
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return i
a:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
d:
	i = h
	goto e
c:
	if base.F64_ge(c, d) != 0 {
		goto f
	}
	g = d
g:
	h = g
	goto d
f:
	g = c
	goto g
}
func Fn9636(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, c, B int32
	_ = d
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 446663713882112
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, _consts[31]))
	h = Fn1736(m, g, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103998
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	k = Fn1736(m, j, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 103999
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	o = Fn1736(m, n, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104000
	q = *(*int32)(unsafe.Add(a, _consts[34]))
	r = Fn1736(m, q, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	c = 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = B
	m.G0 = b + 16
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104004
	z = Fn9632(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto b
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104003
	x = Fn9631(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104002
	v = Fn9630(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 104001
	t = Fn9629(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto b
}
func Fn9758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, o int32
	var e, f int64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135334
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn22911(m, 82922584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135336
	d = Fn22911(m, 82922584)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135338
	l = Fn9684(m, l1, c, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = o
		m.G0 = b + 32
		return l
	}
a:
	return 0
}
func Fn9904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, d, e, n, o, p, q, r int32
	var f int64
	var s, g float64
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 582461989847044
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	c = Fn22911(m, 83312040)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 135616
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 135617
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	s = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(c-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	if base.F64_gt(s, float64(0)) != 0 {
		goto c
	}
	g = float64(0)
d:
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 32
	return c
c:
	g = float64(4)
	goto d
}
func Fn9989(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, d, n, o, p, q, r int32
	var s int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135164
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn13684(m, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if base.F64_gt(l6, float64(0)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135166
	if c == 0 {
		goto b
	}
	i = Fn13885(m, c, l6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135170
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135171
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+120))
	m.T0[p].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = r
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135168
	if c == 0 {
		goto b
	}
	k = Fn13685(m, c, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto d
}
func Fn10433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, i, j, k, d, l, c, n, e, o, p, q, r int32
	var s, t, u, v, w, x int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	k = base.I32_div_s(l0-j, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(i+k))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 178586
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l2 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178587
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = Fn12883(m, l2, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(l0-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 178588
	r = Fn13790(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[4]))
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		w = base.I32_div_s(l0-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn10534(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, l, c, d, n, o, p, g, e, q, h, r int32
	var s int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10154
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	f = Fn10531(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10155
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 10156
	d = Fn22911(m, 82646704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10157
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn3419(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10158
	Fn10537(m, b, d, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g == 0 {
		goto b
	}
	e = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10160
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn10537(m, b, d, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10159
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h != 0 {
		e = h
		goto d
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 32
	return d
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, e, k, l, c, f, n, d, g, o, p, q, r int32
	var s, t, u int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 132634
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	if e&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = e | 1
	Fn10589(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132636
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == l {
		goto b
	}
	f = Fn12854(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132637
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 132638
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 132639
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = t
		m.G0 = b + 32
		return r
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, b, k, e, c, l, n, o, p, i, q, d, r, s, f int32
	var t, u, g, v, w int32
	_ = t
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 195734544580610
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto b
	}
	c = Fn3383(m, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45574
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if p&-2 == 1928 {
		g = c
		goto c
	}
	i = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		g = i
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45575
	d = Fn22911(m, 82971424)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn10642(m, d, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45578
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	t = Fn3462(m, f, l1, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = d
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn10848(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, f, e, p, q, g, c, r, h int32
	var s, t, u, v, w, x, y int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 102497
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if l&1 != 0 {
		goto c
	}
	Fn18259(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102499
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d == o {
		goto b
	}
	e = Fn10747(m, d, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102501
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if e == q {
		goto b
	}
	c = Fn17681(m, e, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 102503
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = x
		m.G0 = b + 32
		return v
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, e, d, k, l, n, o, p, q, r, s int32
	var t, f, u, v int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if j == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135813
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = Fn11777(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135815
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	l = Fn11792(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135816
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135817
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	o = Fn11792(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135818
	q = Fn10792(m, c, o-l+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 135819
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 135820
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	s = Fn11781(m, l1, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = s
		goto d
	}
a:
	return 0
}
func Fn11134(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var d, g, b, h, i, j, k, l, e, n, o, p, q, c, r, f int32
	var s, t, u, v, w, x int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190573
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190574
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+120))
	m.T0[k].(func(*base.Module, int32, int32))(m, l1, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190575
	e = Fn12062(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190576
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+192))
	c = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190578
	if c == f {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+120))
	m.T0[u].(func(*base.Module, int32, int32))(m, c, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn11175(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var g, h, b, i, e, j, c, k, d, l, n, o, p, f, q, r int32
	var s int32
	var t, u, v float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 163784
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = Fn11116(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163786
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	c = Fn17957(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163787
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163788
	d = Fn11176(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163790
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+152))
	f = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	u = *(*float64)(unsafe.Add(a, uint32(f)+16))
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	m.G0 = b + 32
	return base.F64_add(v, base.F64_add(t, u))
a:
	return float64(0)
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11321(m *base.Module, l0 int32, l1 int32, l2 float64) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s float64
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157543
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Fn11322(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157545
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l0 == 0 {
		goto b
	}
	Fn11225(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 157546
	Fn11216(m, l0, l1, float64(0))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157547
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157548
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+184))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157549
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	s = Fn11318(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 157550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn11216(m, l0, l1, s)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = q
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, l, e, n, o, p, q, f, r int32
	var s, t, u, v, w, x int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 188428
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83023576)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188429
	d = Fn22911(m, 83026448)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188430
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188431
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = base.I32_div_s(d-p, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(o+q))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 188432
	f = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	r = Fn11722(m, d, l1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return c
}
func Fn11693(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, j, c, k, e, l, n, o, p, q, r, s, t int32
	var f, g, u int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 186587
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if l0 == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186588
	c = Fn22911(m, 83024616)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186589
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = e | 1
	Fn11694(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = base.I32_div_s(c-q, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = s
	g = c
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = f
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 186591
	t = *(*int32)(unsafe.Add(a, uint32((l0+15)&-4)))
	f = d
	g = t
	goto e
a:
	return 0
}
func Fn11963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, o, p, q, r, s, e int32
	var t, d, u, v, w, x int32
	_, _, _, _ = f, n, p, r
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 44370
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = Fn11964(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44371
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44373
	n = Fn1586(m, c, 39)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44374
	p = Fn1586(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44375
	r = Fn1586(m, c, 39)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44376
	e = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44377
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	d = Fn11971(m, l0, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	Fn22925(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return
a:
	return
}
func Fn12094(m *base.Module, l0 int32) float64 {
	a := m.M
	var k, l, b, n, c, o, g, p, q, d, e, r, h, s, t, i int32
	var u, v, w int32
	var j, x, f float64
	k = 0
	j = float64(0)
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == k {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88306
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	g = *(*int32)(unsafe.Add(a, _consts[43]))
	if g&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = g | 1
	Fn12093(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88308
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == q {
		goto c
	}
	e = Fn5061(m, d, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88310
	if e == h {
		goto c
	}
	s = Fn5022(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 88311
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	x = Fn1983(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = x
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return f
c:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn12322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, e, l, f, n, c, o, p, q, r, g int32
	var s, t, u int32
	_, _ = h, q
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 22036
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = Fn22911(m, 82591976)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22037
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = Fn1944(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22038
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn1583(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22039
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22040
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22041
	q = Fn1572(m, c, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22042
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22043
	Fn1605(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 22044
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn22925(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn12361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, p, e, q, d, r, g, f, s int32
	var t, h, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44071
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn12362(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44072
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44073
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+120))
	e = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == l1 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44074
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = Fn12362(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44076
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44078
	if g != 0 {
		goto d
	}
	f = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == 0 {
		goto b
	}
	s = Fn12363(m, c, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return h
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = g
	goto e
}
func Fn12362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, n, o, p, f, g, c, q, r, s, t int32
	var u, v, w, h, x, d, y, z int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 44079
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44080
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+188))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44082
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	q = Fn12363(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 44083
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+128))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	h = 8
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	d = x
	goto c
a:
	return 0
e:
	h = 12
	goto f
}
func Fn12422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, e, j, d, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_ = f
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 182044
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	c = Fn22911(m, 83058328)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = Fn12186(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182046
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = Fn22911(m, 83057480)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn12423(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 182048
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 781894501269504
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = *(*int32)(unsafe.Add(a, _consts[5]))
		r = base.I32_div_s(c-q, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(p+r))) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		u = *(*int32)(unsafe.Add(a, _consts[5]))
		v = base.I32_div_s(c-u, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = w
		m.G0 = b + 48
		return c
	}
a:
	return 0
}
func Fn12665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, e, c, o, p, q, d, r int32
	var s, t int32
	var u, v float64
	_, _ = f, n
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 183986
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Fn12666(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183988
	j = Fn12667(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = Fn12668(m, l0, j+-1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183990
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 791025601740801
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = e
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = Fn12669(m, l0, p+-1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183991
	d = Fn22911(m, 83101624)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 183992
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn13485(m, d, u, v)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 48
	return d
}
func Fn12673(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var q, r, b, s, t, u, e, f, v, w, i, g, j, x, y, z int32
	var A int32
	var k, c, d, l, n, o, h, p float64
	_ = q
	q = 0
	k = float64(0)
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184151
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	t = Fn12667(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 1 {
		p = k
		goto d
	}
	e = 0
	c = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184152
	f = Fn12677(m, l0, l1, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		h = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 184153
	w = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 663851620106241
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g == w {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = i
	d = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(c, c) != 0 {
		n = c
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	o = d
h:
	h = o
f:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 184151
	j = e + 1
	x = Fn12667(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j < x {
		e = j
		c = h
		goto e
	}
	p = h
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	m.G0 = b + 48
	return p
g:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
c:
	o = n
	goto h
b:
	if base.F64_ge(c, d) != 0 {
		goto i
	}
	l = d
j:
	n = l
	goto c
i:
	l = c
	goto j
}
func Fn12835(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, g, k, c, l, n, d, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = q, s
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 408571648933891
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = Fn1583(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95129
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95130
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95131
	d = Fn1572(m, c, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95132
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95133
	q = Fn1586(m, d, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 95134
	s = Fn1572(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 95135
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return u
}
func Fn13245(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, p, q, e, r, s int32
	var f, t, u int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 114088
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if uint32(k+-4591) < 2 {
		c = l1
		goto b
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114089
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l6 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114091
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Fn13246(m, f, c, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(l6)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if !(uint32(q+-5089) < 4294967294) {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114091
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
		f = l6
		goto d
	}
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 114091
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		f = e
		goto d
	}
	goto c
	goto c
}
func Fn13311(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103392
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = Fn22911(m, 83095808)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103393
	if l0 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 103394
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn12950(m, c, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(c-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 103396
	Fn12976(m, c, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(c-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return c
}
func Fn13489(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var v, w, b, x, g, y, z, A, h, B, C, D, E int32
	var e, i, j, k, f, l, n, o, c, p, q, r, d, s, t, u float64
	_ = v
	v = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if base.F64_ne(l1, l1) != 0 {
		goto j
	}
	if base.F64_eq(l2, l2) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100203
	g = Fn22911(m, 82573472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100204
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Fn1610(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100205
	Fn22925(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(l1, l1) != 0 {
		j = l1
		goto f
	}
	if base.F64_ne(base.F64_div(float64(1), l1), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto b
	}
	k = e
l:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = k
	f = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(l2, l2) != 0 {
		n = l2
		goto g
	}
	if base.F64_ne(base.F64_div(float64(1), l2), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(f, float64(0)) != 0 {
		goto c
	}
	o = f
m:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = o
	c = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_ne(l1, l1) != 0 {
		q = l1
		goto h
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	r = c
n:
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = r
	d = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_ne(l2, l2) != 0 {
		t = l2
		goto i
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(base.F64_div(float64(1), d), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	u = d
o:
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = u
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = E
	m.G0 = b + 32
	return
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100206
	h = Fn22911(m, 82573472)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100207
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	Fn1610(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 100208
	Fn22925(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	k = j
	goto l
b:
	if base.F64_ge(l1, e) != 0 {
		goto p
	}
	i = e
q:
	j = i
	goto f
p:
	i = l1
	goto q
g:
	o = n
	goto m
c:
	if base.F64_ge(l2, f) != 0 {
		goto r
	}
	l = f
s:
	n = l
	goto g
r:
	l = l2
	goto s
h:
	r = q
	goto n
d:
	if base.F64_le(l1, c) != 0 {
		goto t
	}
	p = c
u:
	q = p
	goto h
t:
	p = l1
	goto u
i:
	u = t
	goto o
e:
	if base.F64_le(l2, d) != 0 {
		goto v
	}
	s = d
w:
	t = s
	goto i
v:
	s = l2
	goto w
}
func Fn13636(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, d, l, n, o, p, g, q, e, r, s int32
	var f, t, u, v int32
	var w, x float64
	_ = r
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 398873612779521
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92871
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Fn3618(m, c, k+-1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92874
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if 4294967293 < uint32(p+-6267) {
		e = d
		goto c
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	e = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 137469
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	f = Fn22911(m, 83102656)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)+56))
	x = *(*float64)(unsafe.Add(a, uint32(e)+64))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = x
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = w
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 48
	return f
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn13860(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var j, k, b, f, g, l, c, n, d, o, e, p, q, h, i, r int32
	var s, t, u, v float64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if base.F64_eq(l1, float64(0)) != 0 {
		h = l0
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 92301
	g = Fn12193(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92302
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 83102656)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	s = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	t = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92304
	d = Fn13563(m, c, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92305
	e = Fn22911(m, 83119296)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 92306
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if d == 0 {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	v = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = u
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = e
	i = q
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = i
	m.G0 = b + 32
	return h
c:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14112(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, o, g, p, d, e, q, r, h, i, s int32
	var f, t, u, v, w int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 685652874100739
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159642
	n = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if n&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159644
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == p {
		goto b
	}
	e = Fn18001(m, d, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159646
	if e == h {
		goto b
	}
	i = Fn18234(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 159648
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	t = Fn17680(m, f, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return t
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, i, e, j, c, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_ = p
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 76164
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if l2 == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76165
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	e = Fn15667(m, l2, i, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76166
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76167
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76168
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 76170
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn1572(m, d, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 76171
	r = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn14208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, e, r, g, h, i, j, s, t int32
	var u, v, c, f, d float64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184394
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184395
d:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-7275) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184395
	g = l1
f:
	u = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	v = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 184396
	c = base.F64_sub(u, v)
	if base.F64_eq(c, c) != 0 {
		goto g
	}
	d = c
h:
	if base.F64_lt(base.F64_abs(d), float64(2.147483648e+09)) == 0 {
		goto i
	}
	j = base.I32_trunc_sat_f64_s(d)
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = s
	m.G0 = b + 32
	return j
e:
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 184395
	if e == 0 {
		goto d
	}
	g = e
	goto f
a:
	return 0
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto k
	}
	h = -2147483648
l:
	if base.F64_ne(d, d) != 0 {
		goto m
	}
	i = h
n:
	j = i
	goto j
g:
	if base.F64_lt(c, float64(0)) != 0 {
		f = float64(-1)
		goto b
	}
	if base.F64_gt(c, float64(0)) == 0 {
		f = c
		goto b
	}
	f = float64(1)
b:
	d = f
	goto h
k:
	h = 2147483647
	goto l
m:
	i = 0
	goto n
}
func Fn14235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, o, p, f, g, q, d, e, r int32
	var s, t, u, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 56728
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if k&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56729
	c = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if n&1 != 0 {
		goto d
	}
	Fn18259(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56731
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == p {
		goto b
	}
	g = Fn18310(m, c, f, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56733
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 56735
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	s = Fn17680(m, e, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 32
		return s
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn14537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, b, k, l, n, o, h, p, q, d, r, e, s, t, i int32
	var f, u, v, c, w, x int32
	g = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == g {
		c = g
		goto a
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = n + o<<3
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(p+-3819) < 4294967294 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 51289
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(q+-3819) < 4294967294 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51290
	e = l1
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if s&255 != t {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51292
	if f == 0 {
		goto c
	}
	u = Fn1714(m, f, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		c = 1
		goto a
	}
f:
	c = 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 51290
	if d == 0 {
		goto c
	}
	e = d
	goto e
b:
	return 0
}
func Fn14650(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, b, l, d, n, h, i, o, p, q, r, s, f, j, e int32
	var t, u, v, w, x, y, c, z, A int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 421847392845825
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == g {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n < 1 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98220
	h = 0
	i = Fn3618(m, d, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if i == 0 {
		c = h
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-6641) < 4294967294 {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98222
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	j = 0
	e = Fn3618(m, f, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 98223
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		c = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-6641) {
		c = e
		goto a
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = x
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn14777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, e, d, l, f, n, o, p, q, r int32
	var s, t, u int32
	_ = k
	g = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 98265
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn22911(m, 83163224)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98266
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 421216032653313
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = e
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 98267
	n = Fn14714(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = base.I32_div_s(c-s, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 48
	return c
}
func Fn14802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, k, l, n, o, c, p, f, q, r, s, t, g, u int32
	var v, h, w, i, x, d, y, z int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 123607
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123608
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+100))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123610
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	f = 1
	q = Fn3474(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = s + t<<3
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if u&-2 != 6044 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 123612
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if v&-2 == 6044 {
		i = l1
		goto e
	}
	h = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	i = h
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if x != 0 {
		d = f
		goto c
	}
d:
	d = 0
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return d
b:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15035(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, k, e, f, l, c, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	_, _, _ = p, r, t
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 233242493976578
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54307
	f = Fn1583(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54308
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54309
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54310
	p = Fn1586(m, c, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54311
	r = Fn1586(m, c, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 54312
	t = Fn1572(m, c, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 54313
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = x
		m.G0 = b + 32
		return v
	}
a:
	return 0
}
func Fn15046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, f, g, o, h, e, p, q, r, s int32
	var t, u, v, w int32
	var i int64
	_ = j
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 233074990252036
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = Fn22911(m, 83172304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54268
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54270
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	g = Fn15047(m, d, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 54272
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	p = Fn15047(m, e, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[4]))
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		u = base.I32_div_s(c-t, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = v
		m.G0 = b + 32
		return c
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, d, l, b, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, g, N int32
	var O, P, Q int32
	var c, R, S, h, e, T, i, f float32
	_ = j
	j = 0
	k = m.G0
	d = k - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 48571
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	b = Fn15136(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 48572
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 48573
	if b == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 48574
	c = base.F32_convert_i32_s(o)
	R = Fn21502(m, b, l2, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 48576
	switch int32(0) {
	case 0, 8:
		goto e
	case 1:
		goto f
	case 2, 9:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	default:
		h = float32(0)
	case 11:
		goto m
	case 12:
		goto n
	case 13:
		goto o
	}
p:
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 48577
	switch int32(2) {
	case 0, 8:
		goto q
	case 1:
		goto r
	case 2, 9:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	default:
		i = float32(0)
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	}
B:
	f = i
b:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 48578
	g = Fn22911(m, 83101624)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 48579
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	Fn13485(m, g, base.F64_promote_f32(R), base.F64_promote_f32(base.F32_add(base.F32_mul(c, float32(0.15)), base.F32_sub(e, f))))
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = P
		m.G0 = d + 32
		return g
	}
c:
	return 0
d:
	Fn22909(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = *(*float32)(unsafe.Add(a, uint32(b)+72))
	h = S
	goto p
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(A)), float32(1000))
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(z)), float32(1000))
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(x-y)), float32(1000))
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(w)), float32(1000))
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(v)), float32(1000))
	goto a
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(u)), float32(1000))
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(t)), float32(1000))
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(s)), float32(1000))
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(r)), float32(1000))
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	e = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(q)), float32(1000))
	goto a
t:
	T = *(*float32)(unsafe.Add(a, uint32(b)+72))
	i = T
	goto B
A:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(L)), float32(1000))
	goto b
z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(K)), float32(1000))
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(I-J)), float32(1000))
	goto b
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(H)), float32(1000))
	goto b
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(G)), float32(1000))
	goto b
v:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(F)), float32(1000))
	goto b
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(E)), float32(1000))
	goto b
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(D)), float32(1000))
	goto b
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(C)), float32(1000))
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f = base.F32_div(base.F32_mul(c, base.F32_convert_i32_s(B)), float32(1000))
	goto b
}
func Fn15235(m *base.Module) {
	a := m.M
	var n, o, b, p, q, r, c, s, g, t, u, v, w, x, y, h int32
	var d, z, e, f, i, j, k, A, l, B, C, D int32
	var E, F, G int64
	_ = n
	n = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 80208
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = Fn25510(m, 82575928)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = Fn22907(m, q, 11)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 16
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b+g))) = t
	E = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b+20))) = E
	F = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = F
	G = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = G
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = y - g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if h < 1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = (c + 15) & -4
	f = z
	i = h
c:
	j = 4
	k = f + j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	l = i + -1
	if l != 0 {
		e = e + j
		f = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 80209
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	B = Fn3469(m, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, _consts[59])) = B
		D = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, _consts[2])) = D
		m.G0 = b + 64
		return
	}
a:
	return
}
func Fn15243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, d, o, p, e, q, r, s int32
	var t, u, v int32
	var f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 155160
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn15197(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155162
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+152))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155163
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	e = Fn22911(m, 83101624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if p != 0 {
		goto c
	}
	f = float64(16)
d:
	Fn13485(m, e, float64(0), f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 155166
	if d == 0 {
		goto b
	}
	s = Fn13584(m, d, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 32
		return s
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = float64(32)
	goto d
}
func Fn15416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, d, k, e, l, n, o, p, q, r, s, t, c int32
	var f, u, v, w, g, x, y int32
	_ = v
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 27814
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = Fn15365(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27815
	l = Fn15367(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27816
	o = Fn15367(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27817
	q = Fn15367(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27818
	s = Fn15367(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27819
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	f = Fn2054(m, s|(q<<8|(o<<16|l<<24)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 27821
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto d
	}
	v = Fn3413(m, c, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = e + -1
	if g != 0 {
		e = g
		goto c
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return
d:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn15583(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, e, f, p, q, r, g, s, t, c, h, i, u int32
	var j, k, v, w, x, d, y int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81031
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f&e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = f | 1
	Fn15563(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81032
	if l0 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81033
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = Fn1709(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81034
	g = 0
	s = Fn1709(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 1 {
		d = g
		goto c
	}
	c = 0
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81035
	i = Fn1702(m, l0, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if uint32(i+-58) < 4294967286 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81034
	j = h*10 + i + -48
	k = c + 1
	v = Fn1709(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k < v {
		c = k
		h = j
		goto f
	}
	d = j
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return d
a:
	return 0
b:
	d = -1
	goto c
e:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15656(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, g, l, c, n, o, p, q, d, r int32
	var s, t, u, v, w, x int32
	_, _ = p, t
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 350069899395074
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	f = Fn3469(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81508
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = Fn1583(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81509
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81510
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81511
	p = Fn1586(m, c, 123)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81512
	d = Fn1572(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 81514
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	t = Fn1586(m, d, 125)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 81515
	v = Fn1573(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return v
}
func Fn15821(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var g, h, b, i, c, d, j, k, l, n, e, o, f, p, q, r int32
	var s, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 160142
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83039216)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160143
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = l3
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160144
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160145
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+192))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 160147
	if c == f {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+148))
	m.T0[r].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = t
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15959(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, e, l, c, n, o, p, g, q, f, r, s int32
	var t, u, v, w, h, x, y int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 578738253201409
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	e = Fn15759(m, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134749
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134751
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1) < 2 {
		f = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134752
	r = *(*int32)(unsafe.Add(a, _consts[61]))
	s = Fn1952(m, f, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		h = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134753
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	v = Fn1952(m, f, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = base.B2i32(v != 0)
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15967(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, e, l, c, n, o, p, q, g, r, f, s int32
	var t, u, v, w, x, h, y, z int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 579008836141057
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	e = Fn15759(m, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134812
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134814
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		f = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134815
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	t = Fn1952(m, f, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		h = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134816
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	w = Fn2169(m, f, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = base.B2i32(w != 0)
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn15991(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, e, l, c, n, o, p, g, q, f, r, s int32
	var t, u, v, w, h, x, y int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 579227879473153
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	e = Fn15759(m, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134865
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(n+o<<3)+16))
	if uint32(p+-1) < 2 {
		f = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134866
	r = *(*int32)(unsafe.Add(a, _consts[64]))
	s = Fn1952(m, f, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		h = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134867
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	v = Fn1952(m, f, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = base.B2i32(v != 0)
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn16017(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, e, l, c, n, o, p, q, g, r, f, s int32
	var t, u, v, w, x, h, y, z int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 578519209869313
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == i {
		goto b
	}
	e = Fn15759(m, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134698
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134700
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if uint32(q+-1) < 2 {
		f = c
		goto c
	}
	g = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134701
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	t = Fn1952(m, f, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		h = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 134702
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	w = Fn2169(m, f, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = base.B2i32(w != 0)
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return h
b:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn16104(m *base.Module, l0 int32) float64 {
	a := m.M
	var h, r, b, s, f, g, i, e, t, j, u, v, w, k, x, l int32
	var y, z, A int32
	var B, d, c, n, o, p, q float64
	h = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 808866895888386
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == h {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188331
	if g == 0 {
		goto a
	}
	e = Fn4007(m, g, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188333
	if e == j {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if 4294967293 < uint32(w+-7501) {
		l = e
		goto e
	}
	k = Fn25607(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	l = k
e:
	B = *(*float64)(unsafe.Add(a, uint32(l)+8))
	d = base.F64_add(B, float64(2))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if y != 0 {
		q = d
		goto f
	}
	c = float64(4)
	if base.F64_ne(c, c) != 0 {
		o = c
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), c), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto c
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto c
	}
	p = d
g:
	q = p
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	m.G0 = b + 32
	return q
a:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return float64(0)
d:
	p = o
	goto g
c:
	if base.F64_ge(c, d) != 0 {
		goto h
	}
	n = d
i:
	o = n
	goto d
h:
	n = c
	goto i
}
func Fn16195(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var e, f, b, d, g, h int32
	var i, j, k, l, n, o, p, q, c float64
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 809455306407936
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l2 == e {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch g {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188471
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188472
	if l1 == 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	o = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	c = base.F64_sub(n, o)
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = d
	m.G0 = b + 16
	return c
a:
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188473
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188474
	if l0 == 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	q = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = base.F64_sub(p, q)
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188469
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188470
	if l1 == 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	l = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	c = base.F64_sub(k, l)
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188467
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 188468
	if l0 == 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	j = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = base.F64_sub(i, j)
	goto b
f:
	return float64(0)
}
func Fn16262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, c, d, j, k, l, n, e, o, f, p, q, r int32
	var s, t, u int32
	var v, w float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 168896
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	d = Fn22911(m, 83039216)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168897
	v = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	w = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168898
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168899
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+192))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 168901
	if c == f {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+148))
	m.T0[r].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = t
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16369(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, k, c, l, n, o, p, f, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47950
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, _consts[67]))
	if d&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = d | 1
	Fn16368(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47951
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47952
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	e = Fn2179(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47953
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	c = Fn16374(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 47954
	n = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if n&1 != 0 {
		goto d
	}
	Fn4157(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 47956
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if c == p {
		goto b
	}
	q = Fn2186(m, c, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = s
		m.G0 = b + 32
		return q
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, b, l, e, c, n, o, p, d, q, r, s, t, i, u int32
	var f, j, v, w, g, x, y int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 642969489113090
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == h {
		goto a
	}
	c = Fn3477(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149704
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149705
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o < p {
		goto f
	}
	g = 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return g
a:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	g = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149706
	d = Fn3478(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149709
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<3)+16))
	if t&-2 == 4954 {
		f = d
		goto g
	}
	i = Fn25607(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	f = i
g:
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v == l1 {
		g = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w != l1 {
		goto e
	}
	goto d
	goto d
}
func Fn16582(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, f, h, b, i, j, c, k, l, n, o, p, q, d, r, s int32
	var t, u, v, e, w, x, y int32
	g = l2
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104431
	c = Fn4163(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104432
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-3637) < 2 {
		d = c
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = base.I32_div_s(l0-t, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(s+u))) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104433
	e = Fn22911(m, 82587408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104434
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Fn1610(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 104435
	Fn22925(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn16648(m *base.Module) {
	a := m.M
	var j, k, b, l, e, n, o, c, p, d, q, f, r, s, g, h int32
	var i, t, u, v, w int32
	_, _ = j, v
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60468
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	if e&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = e | 1
	Fn16648(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60469
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	c = Fn5116(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60470
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = Fn5127(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60471
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = Fn5133(m, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60472
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	g = 0
	h = -1
	i = Fn5102(m, s, g, f, g, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 60473
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	Fn5103(m, c, d)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = 0
		*(*int32)(unsafe.Add(a, _consts[72])) = i
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = w
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn16938(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	var p, q float64
	_ = c
	c = 0
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 148512
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, _consts[20]))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(f+g<<3)+200))
	p = m.T0[h].(func(*base.Module, int32) float64)(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148513
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+192))
	q = m.T0[l].(func(*base.Module, int32) float64)(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 148514
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = o
		m.G0 = b + 32
		return base.F64_sub(p, q)
	}
a:
	return float64(0)
}
func Fn16956(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, e, l, n, o, p, d, q, r int32
	var s, t int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if base.F64_lt(l1, float64(0)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142454
	c = Fn22911(m, 83262824)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142456
	if l0 == 0 {
		goto c
	}
	j = Fn15495(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = base.I32_div_s(c-n, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(l+o))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	m.G0 = b + 32
	return c
c:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142458
	d = Fn22911(m, 82573472)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142459
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1610(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142460
	Fn22925(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn16962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, e, n, o, p, q, r int32
	var s, t, u, v int32
	f = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 190073
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn22911(m, 83272624)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190074
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190076
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+192))
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 190077
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 816327254081536
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = *(*int32)(unsafe.Add(a, _consts[5]))
		t = base.I32_div_s(c-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(q)
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 48
		return c
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17000(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, n, o, p, q, r, s, e, d int32
	var t, u, v, f, w, x, y, z, A, B int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149692
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 83196568)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn22907(m, j, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149693
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = Fn16987(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149695
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	u = Fn16991(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = Fn15558(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = B
	m.G0 = b + 32
	return z
}
func Fn17001(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, n, o, p, q, r, s, e, d int32
	var t, u, v, f, w, x, y, z, A, B int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 149697
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn25510(m, 83196568)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn22907(m, j, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149698
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = Fn16987(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	e = (c + 15) & -4
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149700
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	u = Fn16991(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = base.I32_div_s(c-x, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(w+y))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 149701
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	z = Fn15556(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = B
	m.G0 = b + 32
	return z
}
func Fn17040(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, b, i, c, j, k, l, e, n, o, d, p, q, r, f int32
	var s, t, u, v int32
	var w, x float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 641719653629953
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+140))
	e = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149414
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	w = Fn15477(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149416
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+188))
	f = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 149418
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto b
	}
	x = Fn15477(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return base.F64_mul(base.F64_add(w, x), float64(0.5))
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return float64(0)
}
func Fn17182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, g, b, h, i, c, j, k, e, l, n, o, p, f, q, r int32
	var s, t, u, v, w, x, y int32
	var z float64
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151378
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 == d {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	e = 2048
	l = base.I32_div_s(l0-k, e)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, e)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151380
	if l3 == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 151382
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	z = Fn17183(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn16956(m, f, z)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = base.I32_div_s(l0-v, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn17242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var e, f, b, g, h, i, c, j, k, d, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	var y float64
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151473
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l2 != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	d = 2048
	l = base.I32_div_s(l0-k, d)
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, d)
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 151476
	y = Fn17302(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn17290(m, l6, y)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[4]))
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		w = base.I32_div_s(l0-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn17426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, c, j, k, l, n, d, o, f, p, q, r int32
	var s int32
	var t, u float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 671926158622722
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == g {
		goto b
	}
	c = Fn17414(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156447
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+152))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156448
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = Fn22911(m, 83101624)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156449
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 156450
	u = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn13485(m, f, t, base.F64_add(u, float64(8)))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn17553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, f, q, g, r, h, i, j, k, s int32
	var t, u, v, w int32
	var e int64
	var x float64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 448927161647111
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = Fn22911(m, 83263904)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104526
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	g = Fn17548(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104527
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	x = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn16896(m, c, f, g, k, j, i, h, s, x, t, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 48
	return c
}
func Fn17554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, c, p, d, f, g, q, h, r, i, j, k, s int32
	var t, u, v, w int32
	var e int64
	var x float64
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 448944341516295
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	c = Fn22911(m, 83263904)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104530
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if d != 0 {
		goto b
	}
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	h = Fn17548(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 104531
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
	x = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn16896(m, c, g, f, h, k, j, i, s, x, t, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 48
	return c
}
func Fn17598(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, l, f, n, g, o, d, p, q, r, h, s, e int32
	var t, c, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch l {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132814
	d = Fn22911(m, 82582192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132815
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn1610(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132816
	Fn22925(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return u
c:
	Fn10057(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = e
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132817
	h = 89439072
	s = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if s&1 != 0 {
		c = h
		goto b
	}
	e = h
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132813
	g = 89439068
	o = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if o&1 == 0 {
		e = g
		goto c
	}
	c = g
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 132812
	f = 89438940
	n = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if n&1 == 0 {
		e = f
		goto c
	}
	c = f
	goto b
a:
	return 0
}
func Fn17640(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	*(*int32)(unsafe.Add(a, _consts[87])) = b
	*(*int32)(unsafe.Add(a, _consts[88])) = b
	*(*int32)(unsafe.Add(a, _consts[89])) = b
	*(*int32)(unsafe.Add(a, _consts[90])) = b
	*(*int32)(unsafe.Add(a, _consts[91])) = b
	*(*int32)(unsafe.Add(a, _consts[92])) = b
	*(*int32)(unsafe.Add(a, _consts[93])) = b
	*(*int32)(unsafe.Add(a, _consts[94])) = b
	*(*int32)(unsafe.Add(a, _consts[95])) = b
	*(*int32)(unsafe.Add(a, _consts[96])) = b
	*(*int32)(unsafe.Add(a, _consts[97])) = b
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	Fn25600(m, 83282144, 26)
	a = m.M
	return
}
func Fn18162(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, d, h, i, j, k, l, n, o, c, p, q, r int32
	var s, t int32
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45114
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = *(*int32)(unsafe.Add(a, _consts[100]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = d | 1
	Fn17686(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45115
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	j = Fn1952(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45117
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	n = Fn2169(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45118
	c = Fn22911(m, 82573472)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45119
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1605(m, c, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45120
	Fn22925(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18171(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, f, d, g, h, c, l, n, o, p, q, r, s, t int32
	var u, v, w, x, i, j, y int32
	_, _, _ = o, q, s
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 193977902956546
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == e {
		goto b
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45165
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = Fn22911(m, 82569200)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45166
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45167
	o = Fn1586(m, c, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45168
	q = Fn1586(m, c, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 45169
	s = Fn1572(m, c, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 45170
	u = Fn1573(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = u
	j = w
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = j
	m.G0 = b + 32
	return i
b:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = x
	j = f
	goto d
a:
	return 0
}
func Fn18297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, c, g, k, l, d, n, o, e, p, q, r, s int32
	var t, u, f, v int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 351255310368769
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == h {
		goto b
	}
	g = c
d:
	k = Fn21045(m, g, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81785
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	n = Fn21045(m, d, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81787
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	p = Fn21045(m, e, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != l2 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81788
	Fn18140(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81789
	Fn18140(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 81790
	Fn18140(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 81783
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		g = f
		goto d
	}
	goto f
a:
	return
}
func Fn18404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, e, j, k, l, n, o, d, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162403
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn4163(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162404
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	if c == e {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+16))
	if uint32(l+-4977) < 2 {
		d = c
		goto b
	}
	n = Fn25607(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(l0-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 162405
	if l1 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 162406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	u = Fn5827(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = base.I32_div_s(l0-y, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(x+z))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = A
	m.G0 = b + 32
	return
}
func Fn18462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, h, b, i, d, e, j, k, l, n, o, g, p, c, q, r int32
	var s int32
	var t, u float64
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 611298400272386
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == f {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142330
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = Fn17690(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 142331
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142332
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+192))
	g = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142333
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 142334
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	u = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Fn19074(m, g, t, u)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn18636(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, g, d, e, n, o, p, q, f, r, h, s int32
	var i, t, u, v, w int32
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 735556099112963
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if c == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171262
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171263
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+180))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171265
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f == 0 {
		goto b
	}
	h = Fn18001(m, f, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 171267
	if e == i {
		goto b
	}
	t = Fn17680(m, e, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return t
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn18647(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, e, f, j, c, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_ = p
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 798417240457219
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l0 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185897
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn1583(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185898
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185899
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185900
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	d = Fn1572(m, c, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 185902
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	p = Fn1572(m, d, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 185903
	r = Fn1573(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return r
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn18744(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, f, o, p, g, q, r, s, t, u int32
	var v, w, h, d, i, e float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188754
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 83325024)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4616189618054758400
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188755
	f = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188756
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188757
	v = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = v
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188759
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = base.F64_add(base.F64_add(l2, float64(-1.5707963267948966)), float64(1.5707963267948966))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	d = base.F64_div(base.F64_mul(h, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(d)), float64(0.05)) == g {
		goto d
	}
	e = float64(0)
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return c
d:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), d)), float64(0.05)) != 0 {
		e = float64(1.5707963267948966)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), d)), float64(0.05)) != 0 {
		e = float64(3.141592653589793)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), d)), float64(0.05)) != 0 {
		e = float64(4.71238898038469)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), d)), float64(0.05)) != 0 {
		goto e
	}
	i = h
f:
	e = i
	goto a
e:
	i = float64(0)
	goto f
}
func Fn18757(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, f, o, p, g, q, r, s, t, u int32
	var v, w, h, d, i, e float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188766
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 83326064)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4616189618054758400
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188767
	f = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188769
	v = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = v
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188771
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = base.F64_add(base.F64_add(l2, float64(-1.5707963267948966)), float64(1.5707963267948966))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	d = base.F64_div(base.F64_mul(h, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(d)), float64(0.05)) == g {
		goto d
	}
	e = float64(0)
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return c
d:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), d)), float64(0.05)) != 0 {
		e = float64(1.5707963267948966)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), d)), float64(0.05)) != 0 {
		e = float64(3.141592653589793)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), d)), float64(0.05)) != 0 {
		e = float64(4.71238898038469)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), d)), float64(0.05)) != 0 {
		goto e
	}
	i = h
f:
	e = i
	goto a
e:
	i = float64(0)
	goto f
}
func Fn18768(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, f, o, p, g, q, r, s, t, u int32
	var v, w, h, d, i, e float64
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 188772
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = Fn22911(m, 83330768)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4616189618054758400
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188773
	f = Fn22911(m, 83102656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188774
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l1 != 0 {
		goto c
	}
	Fn22909(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188775
	v = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = v
	g = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	s = base.I32_div_s(c-r, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 188777
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	h = base.F64_add(base.F64_add(l2, float64(-1.5707963267948966)), float64(1.5707963267948966))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	d = base.F64_div(base.F64_mul(h, float64(180)), float64(3.141592653589793))
	if base.F64_lt(base.F64_abs(base.F64_neg(d)), float64(0.05)) == g {
		goto d
	}
	e = float64(0)
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return c
d:
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(90), d)), float64(0.05)) != 0 {
		e = float64(1.5707963267948966)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(180), d)), float64(0.05)) != 0 {
		e = float64(3.141592653589793)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(270), d)), float64(0.05)) != 0 {
		e = float64(4.71238898038469)
		goto a
	}
	if base.F64_lt(base.F64_abs(base.F64_sub(float64(360), d)), float64(0.05)) != 0 {
		goto e
	}
	i = h
f:
	e = i
	goto a
e:
	i = float64(0)
	goto f
}
func Fn18894(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, b, l, c, d, e, n, o, p, q, f, h, i, r, j int32
	var s, t, u, v int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 743965645078531
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == g {
		goto b
	}
	e = Fn17649(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173219
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if o&1 != 0 {
		goto c
	}
	Fn18312(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173220
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173222
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if f == 0 {
		goto b
	}
	i = Fn18001(m, f, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 173224
	if e == j {
		goto b
	}
	s = Fn17680(m, e, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return s
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn18896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, d, p, e, q, r, s, t int32
	var u, f, g, h float64
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 744000004816897
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+152))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173227
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173228
	f = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83101624)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 173229
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	g = float64(2.23606797749979)
	h = base.F64_mul(base.F64_add(base.F64_div(base.F64_add(u, base.F64_add(f, f)), g), float64(10)), g)
	Fn13485(m, e, h, base.F64_mul(h, float64(0.5)))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = s
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn19291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, f, g, k, l, n, o, p, q, r, s, t, d int32
	var u, v, w, x, e, y, z, c, A, B int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 19025
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[105]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = g | 1
	Fn19285(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19026
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19027
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	l = Fn1709(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= l1 {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19029
	o = Fn1702(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn19292(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19030
	s = Fn1709(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= l1 {
		c = l1
		goto b
	}
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19032
	u = Fn1702(m, l0, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn19293(m, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19030
	e = d + 1
	y = Fn1709(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e < y {
		d = e
		goto e
	}
	c = e
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = A
	m.G0 = b + 32
	return c
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19305(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, l, f, c, n, o, p, e, q, r, s int32
	var t, u, v, g, w, x int32
	_ = r
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 42709154791427
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == h {
		goto b
	}
	k = Fn1709(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9945
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9946
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9947
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	e = Fn1572(m, c, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9949
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	r = Fn1572(m, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9950
	t = Fn1573(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	m.G0 = b + 32
	return g
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	g = v
	goto d
a:
	return 0
}
func Fn19373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, h, b, i, c, j, k, l, d, n, o, p, e, q, g, r int32
	var s, t, u, v, w int32
	f = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 81063212744706
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == f {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn19317(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k <= j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18876
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = Fn19318(m, d, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == l1 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18877
	e = Fn22911(m, 83355544)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18878
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn19355(m, e, r, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18879
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w + 1
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn19377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, c, l, f, g, n, o, d, p, h, q, r, s int32
	var t, u, v, e, w, x, y int32
	_ = u
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 81110457384962
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = c
	g = l
d:
	n = Fn19317(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18887
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = Fn19318(m, d, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 18888
	r = Fn19293(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18889
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18890
	u = Fn1586(m, l1, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18885
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		f = e
		g = w
		goto d
	}
b:
	Fn22909(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return
a:
	return
}
func Fn19492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, l, b, n, h, o, c, d, p, q, e, r, s, t, j, f int32
	var g, u, v, w, x, k, y, z int32
	i = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 12600
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l1 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12601
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = Fn1709(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 < h {
		goto d
	}
	f = l0
	g = l2
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12604
	v = Fn1706(m, l1, l2, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = v
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 32
	return k
c:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = l0
	d = l2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 12603
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = Fn1702(m, l1, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = Fn19493(m, c, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		f = c
		g = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s != 0 {
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if t == 0 {
		f = c
		g = d
		goto b
	}
h:
	j = d + 1
	if h != j {
		c = e
		d = j
		goto g
	}
	f = e
	g = h
	goto b
a:
	return 0
e:
	x = *(*int32)(unsafe.Add(a, _consts[109]))
	k = x
	goto f
}
func Fn19550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, d, i, j, k, l, e, n, c, o, p, q, r, s int32
	var t, f, u, v, w, x int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30328
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[110]))
	Fn19533(m, j, l2, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30329
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30330
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l <= 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30331
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	c = Fn19534(m, n, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30333
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+128))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30334
	if s != 0 {
		goto d
	}
	f = 89435048
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return u
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = 89435044
	goto e
}
func Fn19553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, d, i, j, k, l, e, n, c, o, p, q, r, s int32
	var t, f, u, v, w, x int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30335
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn19533(m, j, l2, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30336
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30337
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l <= 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30338
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[111]))
	c = Fn19534(m, n, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30340
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+128))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30341
	if s == 0 {
		goto d
	}
	f = 89435048
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return u
a:
	return 0
c:
	Fn22930(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = 89435044
	goto e
}
func Fn20312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, o, p, q, r, e int32
	var s, t, u, v int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14861
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l1 == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14862
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = Fn19709(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14863
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14864
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(j != 0) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14865
	d = Fn4187(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 14867
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto e
	}
	e = 0
b:
	s = Fn19912(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return s
c:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 14868
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	e = r
	goto b
e:
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	if uint32(o+-1) < 2 {
		e = d
		goto b
	}
	p = Fn25607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
	goto b
}
func Fn20319(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, f, c, g, n, o, p, q, d, r, s int32
	var t, u, v, w, e, x, y int32
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 121433
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = Fn20318(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121434
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121436
	if c == 0 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+100))
	d = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 121437
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		e = n
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-3725) {
		e = d
		goto b
	}
	v = Fn25607(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	m.G0 = b + 32
	return e
c:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20588(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, e, o, p, q, f, r, g, d, s int32
	var h, t, u, v, w int32
	_ = n
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 98480
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn5765(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98481
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 422070731145216
	o = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if o&1 != 0 {
		f = e
		goto c
	}
	Fn18312(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = q
c:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98483
	g = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if c == r {
		goto b
	}
	d = Fn17680(m, c, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 98485
	if d == h {
		goto b
	}
	t = Fn18269(m, d)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = v
		m.G0 = b + 48
		return t
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, c, o, p, q, e, r, s int32
	var f, t, u, v int32
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 173949
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i+j<<3)+16))
	if k&-2 == 746 {
		c = l1
		goto b
	}
	l = Fn25607(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173950
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	t = Fn2091(m, f, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return t
e:
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if base.B2i32(q&-2 == 746) != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173952
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
		f = l2
		goto d
	}
	e = Fn25607(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 173952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e != 0 {
		f = e
		goto d
	}
	goto c
	goto c
}
func Fn20799(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, i, b, j, c, k, l, n, o, p, d, h, q, r, s, e int32
	var t, u, v, w, x, y, f, z, A int32
	g = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 192088117346305
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(k+l<<3)+116))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44726
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto c
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+100))
	e = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44727
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		f = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	if uint32(w+-1403) < 2 {
		f = e
		goto b
	}
	x = Fn25607(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	m.G0 = b + 32
	return f
c:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20927(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var i, j, b, k, l, e, n, f, g, d, o, c, p, q, r, s int32
	var t, u, v int32
	var h int64
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 775129927778308
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn13684(m, l2, base.F64_convert_i32_s(l))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180475
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180476
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	d = Fn20479(m, l3, g, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180478
	if d == 0 {
		goto b
	}
	c = Fn12079(m, d, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 180480
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+120))
	m.T0[s].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 32
		return
	}
a:
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21034(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, b, k, c, l, n, o, p, q, d, r, s, t, u, e int32
	var v, w, x, y, g, z, h, A, i, B, C int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 193007240347649
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+116))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		i = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44940
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+100))
	e = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 44942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(w+x<<3)+16))
	if uint32(y+-1403) < 2 {
		h = e
		goto d
	}
	g = Fn25607(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	h = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = B
	m.G0 = b + 32
	return i
a:
	Fn22909(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn21185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, q, r, e, c, s, f, g, h, i, t int32
	var u, v, j, k, w int32
	_ = l
	l = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l0 != l1 {
		goto c
	}
	j = 1
	k = d
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = k
	m.G0 = b + 32
	return j
b:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 41993
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41994
		o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-3083) < 4294967294 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41994
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	g = l1
	h = e
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41995
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	t = Fn3990(m, h, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = t
	k = v
	goto d
e:
	c = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 41994
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if c == 0 {
		goto b
	}
	g = c
	h = f
	goto f
a:
	return 0
}
func Fn21192(m *base.Module) {
	a := m.M
	var p, q, b, r, s, t, d, u, v, w, x, y, h, e, z, f int32
	var g, i, j, k, A, l, B, C, c, D, n, E, o, F, G, H int32
	var I, J int32
	_ = I
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 76410
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = Fn22907(m, s, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = y - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if h < 1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = z
	i = h
c:
	j = 4
	k = g + j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	l = i + -1
	if l != 0 {
		f = f + j
		g = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76411
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	B = Fn3469(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 76412
	c = Fn22911(m, 82755664)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76413
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	n = Fn22911(m, 83443104)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76414
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
		F = *(*int32)(unsafe.Add(a, _consts[4]))
		G = *(*int32)(unsafe.Add(a, _consts[5]))
		H = base.I32_div_s(c-G, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
		I = 0
		*(*int32)(unsafe.Add(a, _consts[116])) = c
		J = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, _consts[2])) = J
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn21208(m *base.Module) {
	a := m.M
	var p, q, b, r, s, t, d, u, v, w, x, y, h, e, z, f int32
	var g, i, j, k, A, l, B, C, c, D, n, E, o, F, G, H int32
	var I, J int32
	_ = I
	p = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 76680
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = Fn25510(m, 82575928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = Fn22907(m, s, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = y - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if h < 1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = (d + 15) & -4
	g = z
	i = h
c:
	j = 4
	k = g + j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	l = i + -1
	if l != 0 {
		f = f + j
		g = k
		i = l
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76681
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	B = Fn3469(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = B
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 76682
	c = Fn22911(m, 82755664)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76683
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	n = Fn22911(m, 83443624)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76684
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
		F = *(*int32)(unsafe.Add(a, _consts[4]))
		G = *(*int32)(unsafe.Add(a, _consts[5]))
		H = base.I32_div_s(c-G, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(F+H))) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
		I = 0
		*(*int32)(unsafe.Add(a, _consts[118])) = c
		J = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, _consts[2])) = J
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn21265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, o, e, p, q, r int32
	var s, t, u, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 705444083400705
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+152))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = Fn21262(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164251
	if d == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164252
	u = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83102656)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164253
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_mul(u, f)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_sub(s, base.F64_mul(t, f))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, n, o, e, p, q, r int32
	var s, t, u, f float64
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 705469853204481
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<3)+152))
	d = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164256
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = Fn21262(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164257
	if d == 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164258
	u = *(*float64)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = Fn22911(m, 83102656)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 164259
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_mul(u, f)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(s, base.F64_mul(t, f))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	m.G0 = b + 32
	return e
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	_ = e
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137014
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = Fn22911(m, 82646704)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137015
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn3419(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	n = base.I32_div_s(l0-l, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 137016
	d = Fn22911(m, 82646704)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 137017
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn3419(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = *(*int32)(unsafe.Add(a, _consts[5]))
		t = base.I32_div_s(l0-s, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(r+t))) = uint8(q)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l6
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l5
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l7
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn21331(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, n, d, o, e, p, q, r, s int32
	var f, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 27987
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27988
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn2179(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27989
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27990
	k = *(*int32)(unsafe.Add(a, _consts[119]))
	l = Fn1952(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27991
	d = Fn1703(m, c, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27993
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	e = Fn2179(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 27995
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[119]))
	r = Fn1952(m, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = 1
		goto d
	}
c:
	f = 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, d, c, n, g, o, p, q, r, s, e int32
	var t, f, u, v, w, x, y int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, _consts[120]))
	if k != l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32196
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	c = Fn3618(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		e = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-2517) {
		e = c
		goto b
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32198
	f = Fn22911(m, 82587408)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32199
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn1605(m, f, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32200
	Fn22925(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, d, c, n, g, o, p, q, r, s, e int32
	var t, f, u, v, w, x, y int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, _consts[122]))
	if k != l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32202
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto d
	}
	c = Fn4067(m, d, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32203
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	g = 0
	if c == g {
		e = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<3)+16))
	if 4294967293 < uint32(q+-2517) {
		e = c
		goto b
	}
	r = Fn25607(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return e
d:
	Fn22909(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 32204
	f = Fn22911(m, 82587408)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	v = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn1605(m, f, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32206
	Fn22925(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21497(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, g, l, d, h, n, c, o, e, p, q, r, s int32
	var t, f, u, v int32
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 177732
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = *(*int32)(unsafe.Add(a, _consts[124]))
	if g&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = g | 1
	Fn21501(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177733
	d = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = Fn2054(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177735
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if d == 0 {
		goto d
	}
	c = Fn3383(m, d, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 177736
	if c == e {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<3)+16))
	if uint32(r+-1) < 2 {
		f = c
		goto b
	}
	s = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return f
a:
	return 0
d:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, b, r, g, s, h, t, u, v int32
	var w, x, y, c, z, A, e, j, k, l, B, d, C, D, f, n float32
	var o, p float32
	i = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 211415
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l1 == i {
		goto a
	}
	w = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	x = *(*float32)(unsafe.Add(a, uint32(l1)+20))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = base.F32_add(w, x)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211416
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if s != 0 {
		goto f
	}
	c = math.Float32frombits(uint32(0xff800000))
g:
	z = *(*float32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*float32)(unsafe.Add(a, uint32(l1)+32))
	e = base.F32_sub(z, A)
	if base.F32_ne(c, c) != 0 {
		k = c
		goto d
	}
	if base.F32_ne(base.F32_div(float32(1), c), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto b
	}
	if base.F32_ne(c, float32(0)) != 0 {
		goto b
	}
	if base.F32_ne(e, float32(0)) != 0 {
		goto b
	}
	l = e
h:
	*(*float32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 211417
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t != 0 {
		goto i
	}
	d = math.Float32frombits(uint32(0xff800000))
j:
	C = *(*float32)(unsafe.Add(a, uint32(l1)+28))
	D = *(*float32)(unsafe.Add(a, uint32(l1)+32))
	f = base.F32_add(C, D)
	if base.F32_ne(d, d) != 0 {
		o = d
		goto e
	}
	if base.F32_ne(base.F32_div(float32(1), d), math.Float32frombits(uint32(0xff800000))) != 0 {
		goto c
	}
	if base.F32_ne(d, float32(0)) != 0 {
		goto c
	}
	if base.F32_ne(f, float32(0)) != 0 {
		goto c
	}
	p = f
k:
	*(*float32)(unsafe.Add(a, uint32(l0)+28)) = p
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return
a:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *(*float32)(unsafe.Add(a, uint32(l0)+24))
	c = y
	goto g
d:
	l = k
	goto h
b:
	if base.F32_ge(c, e) != 0 {
		goto m
	}
	j = e
n:
	k = j
	goto d
m:
	j = c
	goto n
i:
	B = *(*float32)(unsafe.Add(a, uint32(l0)+28))
	d = B
	goto j
e:
	p = o
	goto k
c:
	if base.F32_ge(d, f) != 0 {
		goto o
	}
	n = f
p:
	o = n
	goto e
o:
	n = d
	goto p
l:
	return
}
func Fn22006(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, n, d, o, c, p, q, r, s, h int32
	var t, e, u, v, w, x, y, z, A int32
	_ = i
	i = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 199635
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	g = *(*int32)(unsafe.Add(a, _consts[126]))
	if g&f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = g | 1
	Fn21856(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199637
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	c = Fn3383(m, d, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 199640
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+16))
	if uint32(s+-737) < 22 {
		e = c
		goto d
	}
	h = Fn25607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	e = h
d:
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+100))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = z
		m.G0 = b + 32
		return x
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, b, h, c, i, j, k, l, n, o, d, p, f, q, r int32
	var s int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 199905
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l1 == e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199906
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn22741(m, l1, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199907
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199908
	j = *(*int32)(unsafe.Add(a, _consts[109]))
	k = Fn1714(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = n
		m.G0 = b + 32
		return c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199909
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = Fn22911(m, 83511080)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199910
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	Fn22742(m, d, q, f, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 199911
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn22925(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn22458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, e, k, l, n, o, p, q, r int32
	var s, t int32
	var u float32
	_ = f
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 198686
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[130]))
	if d&c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = d | 1
	Fn22516(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198687
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198688
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j <= 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32((l1+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 198689
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	u = Fn2029(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 198690
	l = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if l&1 != 0 {
		goto e
	}
	Fn22019(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	o = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if p == o {
		goto f
	}
	*(*float32)(unsafe.Add(a, _consts[132])) = base.F32_div(u, float32(1000))
f:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 32
	return q
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22554(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, d, e, j, k, l, f, n, o, p, c, q, r int32
	var s, t, u, v, w, x int32
	_ = g
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 194299
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, _consts[133]))
	if e&d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = e | 1
	Fn22242(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194300
	k = Fn22911(m, 82675720)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = base.I32_div_s(l0-o, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(n+p))) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194301
	c = Fn22911(m, 83499360)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 194302
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn22562(m, c, r, l0, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[4]))
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		w = base.I32_div_s(l0-v, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = x
		m.G0 = b + 32
		return
	}
a:
	return
}
func Fn22845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, e, k, l, f, n, o, p, q int32
	var r, s, t float32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 895290227818498
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == g {
		goto b
	}
	c = Fn22729(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208452
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208453
	if l1 == 0 {
		goto b
	}
	r = *(*float32)(unsafe.Add(a, uint32(c)+28))
	s = *(*float32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208455
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = Fn21897(m, e, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*float32)(unsafe.Add(a, uint32(c)+32)) = base.F32_sub(base.F32_mul(base.F32_add(s, r), float32(-0.5)), t)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208456
	f = Fn22911(m, 83472760)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 208457
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn21863(m, f, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	m.G0 = b + 32
	return f
b:
	Fn22909(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn22855(m *base.Module, l0 int32, l1 int32, l2 float32) {
	a := m.M
	var e, f, b, g, d, h, c, i, j, k, l, n, o, p, q, r int32
	var s int32
	_ = j
	e = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 908767835193345
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 211590
	c = Fn22911(m, 83490600)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211591
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 898807806033920
	Fn21921(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = l2
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 211592
	Fn22244(m, l0, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 211593
	Fn22244(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 48
	return
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn23073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, b, L, i, j, c, d, N, O, k, l, f, P, n, o int32
	var Q, R, p, q, r, S, s, t, g, T, u, v, U, V, w, x int32
	var y, W, e, X, z, A, h, Y, B, C, Z, aa, D, E, F, ab int32
	var G, H, ac, I, ad int32
	_ = J
	J = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	i = *(*int32)(unsafe.Add(a, _consts[134]))
	if i != 0 {
		c = i
		goto i
	}
	j = 83616728
	*(*int32)(unsafe.Add(a, _consts[134])) = j
	c = j
i:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16843
	d = Fn23069(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16844
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	O = Fn25614(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < 1 {
		goto a
	}
	l = k
	f = 0
k:
	P = base.I32_rem_u_s(O+f, l)
	n = c + 4 + P<<3
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = Fn25615(m, Q, d)
	a = m.M
	if R != 0 {
		goto l
	}
	p = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q <= p {
		goto a
	}
	l = q
	f = p
	goto k
j:
	return 0
b:
	X = Fn25614(m, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z < 1 {
		goto c
	}
	A = z
	h = 0
m:
	Y = base.I32_rem_u_s(X+h, A)
	B = c + 4 + Y<<3
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = Fn25615(m, Z, e)
	a = m.M
	if aa != 0 {
		goto e
	}
	D = h + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= D {
		goto c
	}
	A = E
	h = D
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16848
	e = d
	goto b
f:
	if r != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16845
	S = Fn25614(m, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s < 1 {
		goto d
	}
	t = s
	g = 0
o:
	T = base.I32_rem_u_s(S+g, t)
	u = c + 4 + T<<3
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = Fn25615(m, U, l0)
	a = m.M
	if V != 0 {
		goto p
	}
	w = g + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= w {
		goto d
	}
	t = x
	g = w
	goto o
a:
	r = 0
	goto f
l:
	r = n
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16847
	e = l0
	goto b
g:
	if y != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16846
	W = *(*int32)(unsafe.Add(a, _consts[135]))
	e = W
	goto b
d:
	y = 0
	goto g
p:
	y = u
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 16849
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(ab)))
	if H == G {
		I = G
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ac
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = ad
	m.G0 = b + 32
	return I
c:
	F = 0
	goto h
e:
	F = B
	goto h
	goto e
}
func Fn23178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, j, u, v, i, k, c, w, x, l, y, e, n, d, z int32
	var A, B, o, C, f, D, E, F, p, g, q, G, H, r, h, I int32
	var J, K, L, N, s int32
	b = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(l1) < uint32(b) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	j = b + t
	if uint32(j) <= uint32(l1) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = v << 1
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if -1 < k {
		goto a
	}
	c = k<<2 + b
	if c == 0 {
		goto a
	}
	if uint32(c) < uint32(b) {
		e = c
		goto c
	}
	if uint32(j) <= uint32(c) {
		e = c
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < w {
		e = c
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = x << 1
	if l == 0 {
		e = c
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = y
c:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = int32(uint32(e-b)>>2) | -2147483648
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if F&240 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p < 1 {
		goto e
	}
	g = (l1 + 15) & -4
	q = p
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = Fn23174(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	r = q + -1
	if r != 0 {
		g = g + 4
		q = r
		goto h
	}
e:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < n {
		goto a
	}
	d = n<<2 + b
	if d == 0 {
		goto a
	}
	if uint32(d) < uint32(b) {
		f = d
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[136]))
	if uint32(b+z) <= uint32(d) {
		f = d
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < A {
		f = d
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = B << 1
	if o == 0 {
		f = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = C
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32(f-b)>>2) | -2147483648
	goto a
g:
	if l0 == 0 {
		goto i
	}
	h = l0
j:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch int32(uint32(I)>>1)&7 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	Fn23183(m, h, l1)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if s != 0 {
		h = s
		goto j
	}
i:
	return
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = Fn23174(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = Fn23174(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = N
	goto f
k:
	Fn23182(m, l1)
	a = m.M
	goto f
}
func Fn23688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, e, o, p, q, r int32
	var s, t, u, v int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104509439213569
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = Fn24661(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	switch i {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24338
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	o = Fn24662(m, e, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24339
	Fn23682(m, l0, 10, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24341
	r = Fn23686(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23682(m, l0, 15, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24335
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	k = Fn24662(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24336
	Fn23682(m, l0, 7, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	return
}
func Fn23689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, i, j, d, k, l, n, e, o, p, q, r int32
	var s, t, u, v int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 104552388886529
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	i = Fn24661(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	switch i {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24348
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		goto b
	}
	o = Fn24662(m, e, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24349
	Fn23682(m, l0, 11, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	m.G0 = b + 32
	return
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24351
	r = Fn23686(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23682(m, l0, 16, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24345
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto b
	}
	k = Fn24662(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 24346
	Fn23682(m, l0, 8, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	return
}
func Fn23746(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var g, h, b, i, e, j, d, k, l, c, n, o, p, q, r, s int32
	var f, t, u, v int32
	_, _ = p, r
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33072
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = Fn2085(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33073
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e == 0 {
		goto b
	}
	d = e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33074
	k = Fn1709(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l1 <= k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33075
	c = Fn22911(m, 82569200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33076
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1584(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33077
	p = Fn1586(m, c, 48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33078
	r = Fn1572(m, c, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 33079
	f = Fn1573(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33073
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if f != 0 {
		d = f
		goto c
	}
b:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return d
}
func Fn23812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, e, l, n, o, p, q, r int32
	var s int32
	var t, u int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37285
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37286
	i = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn23755(m, i, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37287
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37288
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37289
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn23737(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37290
	t = Fn23739(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37291
	u = base.I64_rem_s(t+6, int64(7))
	o = Fn2054(m, base.I32_wrap_i64(u))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	m.G0 = b + 32
	return o
c:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn23821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, d, e, l, n, o, p, q, r int32
	var s int32
	var t int64
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37313
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37314
	i = *(*int32)(unsafe.Add(a, _consts[138]))
	Fn23755(m, i, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37315
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37316
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37317
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn23737(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37318
	t = Fn23739(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37319
	o = Fn2054(m, base.I32_wrap_i64(t))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	m.G0 = b + 32
	return o
c:
	Fn22930(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn23824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, c, j, k, l, d, e, n, f, o, p, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 37320
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37321
	j = *(*int32)(unsafe.Add(a, _consts[139]))
	Fn23755(m, j, l2, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37322
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37323
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37324
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	e = Fn23737(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37325
	f = Fn23741(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 37326
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = Fn23751(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 32
	return p
c:
	Fn22930(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn24097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, b, A, j, B, c, C, d, D, k, l, n, o, p, q int32
	var r, e, f, E, s, F, t, g, G, h, i, u, v, w, H, x int32
	var I int32
	_ = y
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 161920267059200
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	if j&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = j | 1
	Fn23996(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 37701
	c = Fn24096(m, l0, l1, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 37702
	d = Fn24096(m, l0, l1+1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if -1 < c {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 37703
	k = 0
	l = c + l2
	if l < k {
		goto d
	}
	n = l
e:
	o = n
c:
	if -1 < d {
		e = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 37704
	p = 0
	q = d + l2
	if q < p {
		goto g
	}
	r = q
h:
	e = r
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 37705
	f = Fn22907(m, 82492552, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e < l2 {
		goto i
	}
	s = l2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	F = m.G0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = F - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	if t < 1 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = (f + 15) & -4
	i = G
	u = t
l:
	v = 4
	w = i + v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	x = u + -1
	if x != 0 {
		h = h + v
		i = w
		u = x
		goto l
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[2])) = I
	m.G0 = b + 32
	return f
a:
	return 0
d:
	n = k
	goto e
g:
	r = p
	goto h
i:
	s = e
	goto j
}
func Fn24139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, l, e, g, n, o, p, c, q, h, r, s, t, u int32
	var i, v, j, w, x, f, y, z int32
	d = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 144435455197186
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 144177757159424
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	g = Fn24119(m, l1, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33631
	if e == o {
		goto c
	}
	c = Fn4078(m, e, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 33632
	if c == h {
		f = d
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(s+t<<3)+16))
	if 4294967293 < uint32(u+-2651) {
		j = c
		goto d
	}
	i = Fn25607(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		f = r
		goto b
	}
	j = i
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = x
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 48
	return f
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, d, k, c, l, n, o, e, p, f, q, r, g int32
	var s, t, u, v, w, x int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 30368
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	d = Fn22911(m, 83684184)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30369
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = Fn22911(m, 83684440)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30370
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = Fn25510(m, 82571160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn22907(m, n, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	g = 2048
	s = base.I32_div_s(e-r, g)
	*(*uint8)(unsafe.Add(a, uint32(q+s))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32((e+15)&-4))) = l1
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = base.I32_div_s(c-u, g)
	*(*uint8)(unsafe.Add(a, uint32(t+v))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 30372
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn24140(m, d, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, _consts[2])) = x
		m.G0 = b + 32
		return d
	}
a:
	return 0
}
func Fn24235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, e, l, n, c, o, d, p, q, r, f int32
	var s, t, u, v int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39233
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if j&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39234
	e = 0
	l = *(*int32)(unsafe.Add(a, _consts[141]))
	Fn24093(m, l2, e, e, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39235
	c = Fn24092(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39236
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39237
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	p = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if p&1 != 0 {
		goto d
	}
	Fn4157(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39239
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if d == r {
		goto b
	}
	s = Fn2188(m, d, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = u
		m.G0 = b + 32
		return s
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, d, n, e, o, p, f, q, r int32
	var s, t int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39539
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if j&1 != 0 {
		goto c
	}
	Fn24110(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39540
	c = Fn24092(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39541
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 39542
	if l2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n < 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39543
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39544
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	o = Fn24206(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		f = 1
		goto e
	}
d:
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 39545
	q = Fn24108(m, d, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, _consts[2])) = s
		m.G0 = b + 32
		return q
	}
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24294(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, e, f, k, l, n, o, p, c, q, r, d, s int32
	var t, u, g, v, w int32
	_ = h
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30148
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	f = *(*int32)(unsafe.Add(a, _consts[143]))
	if f&e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = f | 1
	Fn24220(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	if 65535 < l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30149
	l = Fn24239(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30150
	o = Fn1744(m, l0&65535)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	m.G0 = b + 32
	return g
a:
	return 0
e:
	Fn22909(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30151
	c = Fn22911(m, 82569200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn1571(m, c, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30153
	d = Fn24295(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30155
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d == 0 {
		goto e
	}
	t = Fn1573(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
	goto d
}
func Fn24295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, d, i, j, k, l, n, o, p, q, r, e int32
	var s, t int32
	_, _, _ = f, l, o
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 30141
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	d = *(*int32)(unsafe.Add(a, _consts[143]))
	if d&c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = d | 1
	Fn24220(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30142
	j = Fn24239(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30143
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30144
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	l = Fn1586(m, l0, (int32(uint32(l1+4139008)>>6)+55296)&65535)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30145
	o = Fn1586(m, l0, l1&63|55552)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = l0
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[2])) = s
	m.G0 = b + 32
	return e
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30146
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 30147
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = Fn2224(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto e
}
func Fn24314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, j, k, l, n, d, o, p, q, e, r int32
	var s int32
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 30164
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = *(*int32)(unsafe.Add(a, _consts[143]))
	if c&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = c | 1
	Fn24220(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30165
	j = Fn24222(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30166
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30167
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	l = Fn1732(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = int32(uint32(l^-1) >> 31)
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	m.G0 = b + 32
	return e
a:
	return 0
b:
	Fn22909(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30168
	d = Fn24294(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30169
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 30170
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	p = Fn2174(m, l0, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
	goto e
}
func Fn24476(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, b, k, d, l, n, o, g, p, q, r, s, h, e, t int32
	var u, v, i, w, x, c, y int32
	f = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if l0 == f {
		goto b
	}
	d = 1
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<3)+16))
	g = o + -2531
	if 5 < uint32(g) {
		goto c
	}
	if int32(base.Ui32(int32(51))>>(uint(g&255)%32))&1 != 0 {
		c = d
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31334
	p = Fn24207(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if p != 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = r + s<<3
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(e+-2529) < 2 {
		c = d
		goto a
	}
	if uint32(e+-2655) < 2 {
		c = d
		goto a
	}
	if uint32(e+-2841) < 2 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(t+-2843) < 2 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(u+v<<3)+16))
	c = base.B2i32(uint32(i+-2845) < 38) & base.B2i32(uint32(i+-2881) < 4294967272)
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	m.G0 = b + 16
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31334
	w = Fn24207(m, 0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = w
		goto a
	}
d:
	return 0
}
func Fn24671(m *base.Module, l0 int64) int32 {
	a := m.M
	var A, B, b, C, e, D, E, i, j, f, k, l, n, o, F int32
	var d, g, p, q, c, r, G, H, I, h, J, K, s, t, u, v int64
	var w, x, L, y, z, N int64
	_ = A
	A = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 140247862083584
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	d = l0 + 719468
	g = 146097
	p = base.I64_div_s(d, g)
	q = p - base.I64_extend_i32_u(base.B2i32(g^d < 0)&base.B2i32(p*g != d))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 32655
	e = Fn22907(m, 82492808, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		return 0
	}
	c = q*-146097 + d
	r = -1460
	G = base.I64_div_s(c, r)
	H = base.I64_div_s(c, int64(36524))
	I = base.I64_div_s(c, int64(-146096))
	h = G + c + H + I
	J = base.I64_div_s(h, r)
	K = base.I64_div_s(h, int64(36500))
	s = base.I64_div_s(h, int64(365))
	t = J + c + K + s*-365
	u = 2
	v = t*5 + u
	w = 153
	x = base.I64_div_s(v, w)
	L = base.I64_div_s(x*w+u, int64(-5))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = t + L + 1
	if v < 1530 {
		y = 3
	} else {
		y = -9
	}
	z = y + x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = s + q*400 + base.I64_extend_i32_u(base.B2i32(z < 3))
	E = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(E-16)+12)) = b
	if i < 1 {
	} else {
		j = b
		f = (e + 19) & -8
		k = i
		for {
			l = (j + 7) & -8
			N = *(*int64)(unsafe.Add(a, uint32(l)))
			*(*int64)(unsafe.Add(a, uint32(f))) = N
			n = 8
			o = k + -1
			if o != 0 {
				j = l + n
				f = f + n
				k = o
				continue
			}
			break
			break
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = F
	m.G0 = b + 48
	return e
}
func Fn24686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, l, d, e, n, o, f, p, q, r, s int32
	var t, u int32
	var v, w, g int64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34936
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[144]))
	Fn24665(m, k, l2, h, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34937
	if l2 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34938
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if d <= 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34939
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	v = Fn24667(m, b, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = v
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34941
	f = Fn24672(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34942
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = Fn24669(m, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = s
		m.G0 = b + 32
		return q
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34940
	w = Fn24666(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = w
	goto e
}
func Fn24689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, l, d, e, n, o, f, p, q, r, s int32
	var t, u int32
	var v, w, g int64
	h = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34943
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn24665(m, k, l2, h, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34944
	if l2 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34945
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	if d <= 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32((l2+15)&-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34946
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	v = Fn24667(m, b, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = v
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34948
	f = Fn24672(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34949
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	q = Fn24669(m, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, _consts[2])) = s
		m.G0 = b + 32
		return q
	}
a:
	return 0
d:
	Fn22930(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn22909(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 34947
	w = Fn24666(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = w
	goto e
}
func Fn25008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, c, k, l, n, o, e, p, q, r, s int32
	var f, t, u int32
	g = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 112408
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	d = *(*int32)(unsafe.Add(a, _consts[146]))
	if d&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = d | 1
	Fn24793(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112409
	c = Fn22911(m, 83713752)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn24747(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112411
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112412
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	n = Fn24758(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112413
	e = 0
	p = Fn24758(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if n != p {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112414
	r = Fn24778(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = base.B2i32(r == 0)
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	m.G0 = b + 32
	return f
a:
	return 0
c:
	Fn22909(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25024(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = b
	*(*int32)(unsafe.Add(a, _consts[148])) = b
	*(*int32)(unsafe.Add(a, _consts[149])) = b
	*(*int32)(unsafe.Add(a, _consts[150])) = b
	*(*int32)(unsafe.Add(a, _consts[151])) = b
	*(*int32)(unsafe.Add(a, _consts[152])) = b
	*(*int32)(unsafe.Add(a, _consts[153])) = b
	*(*int32)(unsafe.Add(a, _consts[154])) = b
	*(*int32)(unsafe.Add(a, _consts[155])) = b
	*(*int32)(unsafe.Add(a, _consts[156])) = b
	*(*int32)(unsafe.Add(a, _consts[157])) = b
	*(*int32)(unsafe.Add(a, _consts[158])) = b
	*(*int32)(unsafe.Add(a, _consts[159])) = b
	*(*int32)(unsafe.Add(a, _consts[160])) = b
	*(*int32)(unsafe.Add(a, _consts[161])) = b
	*(*int32)(unsafe.Add(a, _consts[162])) = b
	*(*int32)(unsafe.Add(a, _consts[163])) = b
	*(*int32)(unsafe.Add(a, _consts[164])) = b
	*(*int32)(unsafe.Add(a, _consts[165])) = b
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	*(*int32)(unsafe.Add(a, _consts[167])) = b
	*(*int32)(unsafe.Add(a, _consts[168])) = b
	*(*int32)(unsafe.Add(a, _consts[169])) = b
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	*(*int32)(unsafe.Add(a, _consts[171])) = b
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	Fn25600(m, 83716560, 26)
	a = m.M
	return
}
func Fn25122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, n, o, p, k, x, q, y, r, f, z, A, B, s, t int32
	var C, d, D, u, g, E, v, F, G, h, c, i, j, H, e, w int32
	var I int32
	b = l2 * l1
	l = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if l != 0 {
		r = l
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = o + -1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p&8 == n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p | 32
	q = -1
f:
	if q != 0 {
		e = n
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = y
d:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(b) <= uint32(r-f) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	e = A
a:
	if e != b {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	w = 0
j:
	return w
e:
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = k + x
	q = 0
	goto f
g:
	s = 0
	if b != 0 {
		goto k
	}
	h = l0
	c = b
	i = f
	j = s
b:
	if c == 0 {
		goto l
	}
	base.MemoryCopy(m, i, h, c)
l:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = H + c
	e = j + c
	goto a
c:
	return 0
k:
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if !(t <= C) {
		h = l0
		c = b
		i = f
		j = s
		goto b
	}
	d = t
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b+d+-1))))
	if D == 10 {
		goto n
	}
	u = d + -1
	if b+u != 0 {
		d = u
		goto m
	}
	h = l0
	c = b
	i = f
	j = 0
	goto b
n:
	g = b + d
	E = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	v = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if uint32(v) < uint32(g) {
		e = v
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	h = g + l0
	c = 0 - d
	i = G
	j = g
	goto b
h:
	I = base.I32_div_u_s(e, l1)
	return I
i:
	w = l2
	goto j
}
func Fn25154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, d, f, k, l, g, h, i, j int32
	var b int64
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32(l3)>>14) & c
	e = l3 & 4095
	d = 2
	f = 3
	k = base.I32_div_u_s(e+d, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + c
	l = base.I32_div_u_s(int32(uint32(e)>>(uint(d)%32))+d, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l + c
	g = l3 & 32768
	if g != 0 {
	} else {
		base.MemoryFill(m, l0+168562, int32(0), int32(65536))
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[173]))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l0 + 37490
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l0 + 37491
	i = l0 + 234098
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	if g != 0 {
	} else {
		base.MemoryFill(m, l0+144, int32(0), int32(33025))
	}
	j = 0
	base.MemoryFill(m, l0+33170, j, int32(640))
	return j
}
func Fn25293(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, j, w, x, e, b, k, l, y, z, n, f, c, o, g, h int32
	var A, p, q, d, i, B, r, s, C, D, t, E, F, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch v {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		u = 0
	}
g:
	return u
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E+t<<2)))
	u = F
	goto g
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + s
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C+r<<(uint(s)%32)))))
	return D
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+b))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[174]))))
	y = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[175])))
	if 192 <= uint32(k) {
		goto h
	}
	d = b
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	return i - y + B
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+w))))
	return x
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = z + -1
	if n < b {
		goto i
	}
	f = n
j:
	c = b
	o = l
	g = 0
k:
	if f != c {
		goto l
	}
	d = f
	i = g
	goto a
i:
	f = b
	goto j
b:
	d = h
	i = p
	goto a
l:
	h = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	p = (g + A) << 6
	q = o + -1
	if q&255 != 0 {
		c = h
		o = q
		g = p
		goto k
	}
	goto b
	goto b
}
func Fn25300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, b, al, ba, i, C, am, D, g, c, l, E, an, ao, q, U int32
	var F, G, ap, aq, ar, bb, bc, bd, r, s, H, as, at, be, au, av int32
	var aw, ax, I, V, W, bf, bg, bh, t, u, p, J, ay, az, aA, bi int32
	var X, Y, f, aB, bj, j, K, aC, L, h, d, n, N, aD, aE, v int32
	var Z, O, P, aF, aG, aH, bk, bl, bm, w, x, Q, aI, aJ, bn, aK int32
	var aL, aM, aN, R, aa, ab, bo, bp, bq, y, z, aO, ac, ad, aP, k int32
	var aQ, e, aR, A, aS, aT, aU, br, bs, S, o, aV, aW, bt, bu, T int32
	var aX, ae, aY, af, aZ, B, a0, a1, a2, bv, bw, ag, ah, a3, a4, a5 int32
	var ai, a6, aj, a7, a8, ak, bx int32
	_, _ = bb, bk
	a9 = m.G0
	b = a9 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	al = 16
	ba = m.G0
	i = ba - al
	m.G0 = i
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = C >> 31 & C
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = am
	if C < 1 {
		goto a
	}
	D = C
	g = am
l:
	if g < D {
		goto m
	}
	t = D
	u = g
c:
	if u < t {
		D = t
		g = u
		goto l
	}
a:
	m.G0 = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if J != 0 {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 32
	return
m:
	c = D
	l = g
p:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = E + l
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if uint32(ao) < 28 {
		goto q
	}
	if ao != 30 {
		goto r
	}
	if l < -1 {
		goto s
	}
	q = l + 1
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	if c < q {
		goto u
	}
	U = c
v:
	F = q
w:
	if U != F {
		goto x
	}
	t = c
	u = U
	goto c
q:
	H = l + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = H
	as = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if as != 12 {
		au = as
		goto i
	}
	if c <= H {
		au = 256
		goto i
	}
	at = l + 2
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = at
	be = int32(*(*uint8)(unsafe.Add(a, uint32(E+H))))
	av = at
	aw = be | 256
y:
	if aw != 18 {
		t = c
		u = av
		goto c
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	I = l - g
	if I|g < ax {
		goto a
	}
	if c < g {
		goto a
	}
	if c-g < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E + g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	if I < 1 {
		goto a
	}
	V = b + al
	W = 1
z:
	bf = Fn25315(m, i+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = bf
	if 2 <= uint32(W) {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bg < bh {
		V = V + 4
		W = W + 1
		goto z
	}
	goto a
d:
	if s < r {
		c = r
		l = s
		goto p
	}
	t = r
	u = s
	goto c
r:
	bb = Fn25315(m, l2)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = bc
	s = bd
	goto d
s:
	q = c
	goto t
u:
	U = q
	goto v
x:
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = G
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	aq = 15
	if ap&aq == aq {
		r = c
		s = G
		goto d
	}
	ar = 240
	if ap&ar != ar {
		F = G
		goto w
	}
	r = c
	s = G
	goto d
i:
	av = H
	aw = au
	goto y
o:
	if 0 <= J|p {
		goto A
	}
	aA = 0
B:
	X = aA
	Y = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	f = b + 4
	aB = 1
	bj = m.G0
	j = bj - 16
	m.G0 = j
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = K >> 31 & K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aC
	if K < aB {
		goto b
	}
	L = K
	h = aC
C:
	if h < L {
		goto D
	}
	y = L
	z = h
e:
	if z < y {
		L = y
		h = z
		goto C
	}
b:
	m.G0 = j + 16
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
F:
	if az-p < J {
		X = ay
		Y = 0
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = J
	Y = bi + p
	goto j
A:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= az {
		goto F
	}
	aA = ay
	goto B
D:
	d = L
	n = h
G:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = N + n
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if uint32(aE) < 28 {
		goto H
	}
	if aE != 30 {
		goto I
	}
	if n < -1 {
		goto J
	}
	v = n + 1
K:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	if d < v {
		goto L
	}
	Z = d
M:
	O = v
N:
	if Z != O {
		goto O
	}
	y = d
	z = Z
	goto e
H:
	Q = n + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aI != 12 {
		aK = aI
		goto k
	}
	if d <= Q {
		aK = 256
		goto k
	}
	aJ = n + 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aJ
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(N+Q))))
	aL = aJ
	aM = bn | 256
P:
	if aM != 19 {
		y = d
		z = aL
		goto e
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aN
	R = n - h
	if R|h < aN {
		goto b
	}
	if d < h {
		goto b
	}
	if d-h < R {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N + h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	if R < 1 {
		goto b
	}
	aa = b + 28
	ab = 1
Q:
	bo = Fn25315(m, j+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = bo
	if uint32(aB) <= uint32(ab) {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bp < bq {
		aa = aa + 4
		ab = ab + 1
		goto Q
	}
	goto b
f:
	if x < w {
		d = w
		n = x
		goto G
	}
	y = w
	z = x
	goto e
I:
	bk = Fn25315(m, f)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = bl
	x = bm
	goto f
J:
	v = d
	goto K
L:
	Z = v
	goto M
O:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(N+O))))
	aG = 15
	if aF&aG == aG {
		w = d
		x = P
		goto f
	}
	aH = 240
	if aF&aH != aH {
		O = P
		goto N
	}
	w = d
	x = P
	goto f
k:
	aL = Q
	aM = aK
	goto P
E:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = aO + p
	if ad < ac {
		goto R
	}
	aP = ac
S:
	if ad < 0 {
		goto T
	}
	k = aP
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	aQ = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = aQ
	A = k
	aS = aQ
V:
	aT = aR << 8
	if e <= A {
		S = aT
		o = A
		goto W
	}
	aU = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aU
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+A))))
	S = aT | bs
	o = aU
W:
	aV = 1
	if aS&aV == 0 {
		aR = S
		A = o
		aS = aV
		goto V
	}
	if S == 0 {
		a7 = o
		goto X
	}
	if o < e {
		goto Y
	}
	T = 0
	aX = o
Z:
	ae = aX + T*S
	if ae < e {
		goto aa
	}
	aY = e
ab:
	if ae < 0 {
		goto ac
	}
	af = aY
ad:
	if T != 0 {
		goto ae
	}
	a4 = -1
	a5 = af
af:
	ai = a4 + a5
	if ai < e {
		goto ag
	}
	a6 = e
ah:
	if ai < 0 {
		goto ai
	}
	aj = a6
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj
	a7 = aj
X:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ak = a7 - k
	if ak|k < a8 {
		goto g
	}
	if e < k {
		goto g
	}
	if e-k < ak {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx + k
g:
	goto h
R:
	aP = ad
	goto S
T:
	k = ac
	goto U
Y:
	aW = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aW
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+o))))
	T = bu
	aX = aW
	goto Z
aa:
	aY = ae
	goto ab
ac:
	af = e
	goto ad
ae:
	aZ = 0
	B = af
	a0 = T
ak:
	a1 = aZ << 8
	if e <= B {
		ag = a1
		ah = B
		goto al
	}
	a2 = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a2
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+B))))
	ag = a1 | bw
	ah = a2
al:
	a3 = a0 + -1
	if a3 != 0 {
		aZ = ag
		B = ah
		a0 = a3
		goto ak
	}
	a4 = ag + -1
	a5 = ah
	goto af
ag:
	a6 = ai
	goto ah
ai:
	aj = e
	goto aj
}
func Fn25333(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, c, d, e, A, B, C, D, t, h, u, E, F, G, i, H int32
	var j, k, b, I, l, n, o, J, v, p, q, r, f, w, K, L int32
	var N, g, x, O, P, Q, R, S, y, T, U, z, s int32
	var V, W int64
	X = m.G0
	c = X - 16
	m.G0 = c
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	W = int64(uint64(V) >> 32)
	d = base.I32_wrap_i64(W)
	e = base.I32_wrap_i64(V)
	if e != 0 {
		B = e >> 31
		C = e ^ B - B
		if W == 0 {
			s = C
		} else {
			D = d >> 31
			t = d ^ D - D | C
			h = base.I32_clz(t)
			u = h + -2
			if 1073741823 < uint32(t) {
				E = 2 - h
				F = d >> (uint(E) % 32)
				G = e >> (uint(E) % 32)
			} else {
				F = d << (uint(u) % 32)
				G = e << (uint(u) % 32)
			}
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
			i = c + 8
			H = 0
			j = *(*int32)(unsafe.Add(a, uint32(i)))
			k = H - j
			b = *(*int32)(unsafe.Add(a, uint32(i)+4))
			if b <= j {
				if b < k {
					l = -5898240
					n = 0 - b
					o = j
				} else {
					l = H
					n = j
					o = b
				}
			} else {
				if b <= k {
					if 0 < b {
						I = 11796480
					} else {
						I = -11796480
					}
					l = I
					n = k
					o = 0 - b
				} else {
					l = 5898240
					n = b
					o = k
				}
			}
			J = 1
			v = l
			p = J
			q = n
			r = J
			f = o
			w = 68944352
			for {
				K = (p + q) >> (uint(r) % 32)
				L = (p + f) >> (uint(r) % 32)
				N = *(*int32)(unsafe.Add(a, uint32(w)))
				if f < 1 {
					g = v - N
					x = q - L
					O = K + f
				} else {
					g = N + v
					x = L + q
					O = f - K
				}
				P = 1
				Q = r + P
				if Q != 23 {
					v = g
					p = p << (uint(P) % 32)
					q = x
					r = Q
					f = O
					w = w + 4
					continue
				}
				break
				break
			}
			if g < 0 {
				R = 0 - (16-g)&-32
			} else {
				R = (g + 16) & -32
			}
			*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
			*(*int32)(unsafe.Add(a, uint32(i))) = x
			S = 0
			y = *(*int32)(unsafe.Add(a, uint32(c)+8))
			T = y >> 31
			U = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(y^T-T)*3688454934+4294967296) >> 32))
			if y < S {
				z = S - U
			} else {
				z = U
			}
			if 536870911 < uint32(t) {
				s = z << (uint(2-h) % 32)
			} else {
				s = int32(int64(z)+int64(int32(1)<<(uint(h+-3)%32))) >> (uint(u) % 32)
			}
		}
	} else {
		A = d >> 31
		s = d ^ A - A
	}
	m.G0 = c + 16
	return s
}
func Fn25369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, B, b, C, l, D, E, F, n, d, o, G, H, e, f, p int32
	var q, r, s, t, u, v, w, I, J, K, g, h, x, c, L, N int32
	var y, z, A, O, P, i, j int32
	if 1 < uint32(l1) {
	} else {
		k = l0 + l1*28
		B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+88)))
		if B == 0 {
		} else {
			b = k + 64
			C = *(*int32)(unsafe.Add(a, uint32(b)))
			l = C << 3
			if l == 0 {
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				F = *(*int32)(unsafe.Add(a, uint32(b)+8))
				base.MemoryCopy(m, D+E<<3, F, l)
			}
			n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			d = 0
			o = *(*int32)(unsafe.Add(a, uint32(b)))
			if o == d {
				i = n
				j = d
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
				H = *(*int32)(unsafe.Add(a, uint32(b)+12))
				e = H
				f = G + n
				p = o
				for {
					q = 1
					r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
					if r&q != 0 {
						s = q
					} else {
						s = r & 2
					}
					*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(s)
					t = 1
					u = p + -1
					if u != 0 {
						e = e + t
						f = f + t
						p = u
						continue
					}
					break
					break
				}
				v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				w = *(*int32)(unsafe.Add(a, uint32(b)))
				if w == 0 {
					i = v
					j = d
				} else {
					I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
					J = *(*int32)(unsafe.Add(a, uint32(l2)))
					K = *(*int32)(unsafe.Add(a, uint32(b)+12))
					g = v
					h = K
					x = w
					c = I + J<<2
					for {
						L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
						if L&8 == 0 {
							y = c
						} else {
							*(*int32)(unsafe.Add(a, uint32(c))) = g
							N = *(*int32)(unsafe.Add(a, uint32(l2)))
							*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
							y = c + 4
						}
						z = 1
						A = x + -1
						if A != 0 {
							g = g + z
							h = h + z
							x = A
							c = y
							continue
						}
						break
						break
					}
					O = *(*int32)(unsafe.Add(a, uint32(b)))
					P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
					i = P
					j = O
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i + j
		}
	}
	return
}
func Fn25476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, i, j, k, f, s, c, g, d, l, t, h, n, o int32
	var u, v, p, w, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176])))
	if 15 < q {
		goto b
	}
	Fn25470(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(b)>>23)))))
	if i == 255 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176])))
	k = l1 + i
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1280)))
	if j < f {
		e = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = j - f
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = b << (uint(f) % 32)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1024)))
	return s
c:
	return 0
a:
	return e
d:
	c = 0
	g = -9
e:
	d = g + -1
	l = c + 4
	t = *(*int32)(unsafe.Add(a, uint32(l1+c+1580)))
	if uint32(t) <= uint32(int32(uint32(b)>>16)) {
		c = l
		g = d
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176])))
	if d == -17 {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = h + -16
		return -1
	}
	n = -1
	o = 0 - d
	if h < o {
		e = n
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	v = *(*int32)(unsafe.Add(a, uint32(l1+l+1648)))
	p = u&int32(uint32(b)>>(uint(g+31)%32)) + v
	if 255 < uint32(p) {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[177]))) = b << (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[176]))) = h + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p)+1024)))
	e = w
	goto a
}
