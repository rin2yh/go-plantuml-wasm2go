package viz

import (
	_ "embed"
	"unsafe"
)

func fn2484(m *Module, l0 int32) {
	b := m.M
	var l, ag, n, L, c, d, F, N, ah, q, G, r, ai, i, aj, ak int32
	var al, s, am, an, ao, t, ap, O, aq, ar, j, u, H, as, v, P int32
	var Q, at, au, R, av, aw, I, w, ax, e, S, ay, T, az, aA, aB int32
	var aC, aD, U, x, aE, aF, J, V, aG, W, aH, aI, K, aJ, y, aK int32
	var aL, aM, X, f, g, Y, h, aN, aO, aP, Z, aQ, z, A, C, D int32
	var aR, aS, aT, o, k, aU, aV, aa, aW, aX, p, aY, ab, ac, aZ, ad int32
	var E, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ae, af float64
	_, _, _, _, _ = aL, aR, aT, aU, aV
	l = 0
	ag = m.g0
	n = ag - 16
	m.g0 = n
	L = 4
	c = n + L
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(c))) = c
	d = l0 + L
	F = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if l < F {
		N = F
	} else {
		N = l
	}
	ah = *(*int32)(unsafe.Add(b, uint32(d)+12))
	q = l
	for {
		if q == N {
			break
		}
		av = *(*int32)(unsafe.Add(b, uint32(ah+q<<2)))
		aw = 0
		*(*uint8)(unsafe.Add(b, uint32(av)+36)) = uint8(aw)
		q = q + 1
		continue
		break
	}
	G = F
	r = l
	for {
		if r < G {
			ai = *(*int32)(unsafe.Add(b, uint32(d)+12))
			i = *(*int32)(unsafe.Add(b, uint32(ai+r<<2)))
			aj = *(*int32)(unsafe.Add(b, uint32(i)+40))
			ak = *(*int32)(unsafe.Add(b, uint32(i)+44))
			if aj == ak {
				al = m.g0
				s = al - 16
				m.g0 = s
				*(*int32)(unsafe.Add(b, uint32(s)+12)) = i
				am = 1
				*(*uint8)(unsafe.Add(b, uint32(i)+36)) = uint8(am)
				an = *(*int32)(unsafe.Add(b, uint32(i)+56))
				ao = *(*int32)(unsafe.Add(b, uint32(i)+52))
				t = ao
				for {
					if t != an {
						ap = *(*int32)(unsafe.Add(b, uint32(t)))
						O = *(*int32)(unsafe.Add(b, uint32(ap)+4))
						aq = int32(*(*uint8)(unsafe.Add(b, uint32(O)+36)))
						if aq == 0 {
							fn1700(m, d, O, c)
							b = m.M
						} else {
						}
						t = t + 4
						continue
					}
					break
					break
				}
				ar = m.g0
				j = ar - 16
				m.g0 = j
				*(*int32)(unsafe.Add(b, uint32(j)+8)) = 1
				u = fn135(m, 12)
				b = m.M
				*(*int32)(unsafe.Add(b, uint32(j)+12)) = u
				H = 0
				*(*int32)(unsafe.Add(b, uint32(u)+4)) = H
				*(*int32)(unsafe.Add(b, uint32(u))) = H
				as = *(*int32)(unsafe.Add(b, uint32(s)+12))
				*(*int32)(unsafe.Add(b, uint32(u)+8)) = as
				v = *(*int32)(unsafe.Add(b, uint32(j)+12))
				*(*int32)(unsafe.Add(b, uint32(j)+12)) = H
				P = 16
				m.g0 = j + P
				*(*int32)(unsafe.Add(b, uint32(v))) = c
				Q = *(*int32)(unsafe.Add(b, uint32(c)+4))
				*(*int32)(unsafe.Add(b, uint32(v)+4)) = Q
				*(*int32)(unsafe.Add(b, uint32(Q))) = v
				*(*int32)(unsafe.Add(b, uint32(c)+4)) = v
				at = *(*int32)(unsafe.Add(b, uint32(c)+8))
				*(*int32)(unsafe.Add(b, uint32(c)+8)) = at + 1
				m.g0 = s + P
				au = *(*int32)(unsafe.Add(b, uint32(d)+16))
				R = au
			} else {
				R = G
			}
			G = R
			r = r + 1
			continue
		}
		break
		break
	}
	I = c
	for {
		w = *(*int32)(unsafe.Add(b, uint32(I)+4))
		if w == n+4 {
			break
		}
		aJ = *(*int32)(unsafe.Add(b, uint32(w)+8))
		y = *(*int32)(unsafe.Add(b, uint32(aJ)+32))
		aK = int32(*(*uint8)(unsafe.Add(b, uint32(y)+40)))
		if aK != 0 {
			I = w
			continue
		}
		aL = 179688
		aM = *(*int32)(unsafe.Add(b, _consts[324]))
		X = aM + 1
		*(*int32)(unsafe.Add(b, _consts[324])) = X
		*(*int32)(unsafe.Add(b, uint32(y)+44)) = X
		fn1015(m, y)
		b = m.M
		f = y
		for {
			g = fn1013(m, f)
			b = m.M
			if g == 0 {
				break
			}
			a6 = fn310(m, g)
			b = m.M
			if f64_lt(a6, float64(0)) == 0 {
				break
			}
			fn579(m, f+48)
			b = m.M
			Y = *(*int32)(unsafe.Add(b, uint32(g)))
			h = *(*int32)(unsafe.Add(b, uint32(Y)+32))
			aN = *(*int32)(unsafe.Add(b, uint32(h)+48))
			aO = *(*int32)(unsafe.Add(b, uint32(h)+52))
			if aN == aO {
				fn1015(m, h)
				b = m.M
				aP = *(*int32)(unsafe.Add(b, uint32(g)))
				Z = aP
			} else {
				Z = Y
			}
			a7 = *(*float64)(unsafe.Add(b, uint32(g)+8))
			a8 = *(*float64)(unsafe.Add(b, uint32(Z)+24))
			aQ = *(*int32)(unsafe.Add(b, uint32(g)+4))
			a9 = *(*float64)(unsafe.Add(b, uint32(aQ)+24))
			z = *(*int32)(unsafe.Add(b, uint32(f)))
			A = *(*int32)(unsafe.Add(b, uint32(f)+4))
			C = *(*int32)(unsafe.Add(b, uint32(h)))
			D = *(*int32)(unsafe.Add(b, uint32(h)+4))
			aR = 179688
			aS = *(*int32)(unsafe.Add(b, _consts[324]))
			*(*int32)(unsafe.Add(b, _consts[324])) = aS + 1
			aT = b2i32(uint32(A-z) < uint32(D-C))
			if uint32(A-z) < uint32(D-C) {
				o = f
			} else {
				o = h
			}
			if uint32(A-z) < uint32(D-C) {
				k = h
			} else {
				k = f
			}
			ae = f64_sub(f64_sub(a9, a8), a7)
			if uint32(A-z) < uint32(D-C) {
				af = f64_neg(ae)
			} else {
				af = ae
			}
			fn737(m, k, o, g, af)
			b = m.M
			aU = fn1013(m, k)
			b = m.M
			aV = fn1013(m, o)
			b = m.M
			aa = 48
			fn1708(m, k+aa, o+aa)
			b = m.M
			aW = *(*int32)(unsafe.Add(b, _consts[324]))
			*(*int32)(unsafe.Add(b, uint32(k)+44)) = aW
			aX = 1
			*(*uint8)(unsafe.Add(b, uint32(o)+40)) = uint8(aX)
			f = k
			continue
			break
		}
		I = w
		continue
		break
	}
	ax = *(*int32)(unsafe.Add(b, uint32(d)))
	e = ax
	for {
		if e != l0+8 {
			S = *(*int32)(unsafe.Add(b, uint32(e)+16))
			ay = int32(*(*uint8)(unsafe.Add(b, uint32(S)+40)))
			if ay == 1 {
				T = fn173(m, e)
				b = m.M
				az = *(*int32)(unsafe.Add(b, uint32(d)))
				if e == az {
					*(*int32)(unsafe.Add(b, uint32(d))) = T
				} else {
				}
				aA = *(*int32)(unsafe.Add(b, uint32(d)+8))
				*(*int32)(unsafe.Add(b, uint32(d)+8)) = aA - 1
				aB = *(*int32)(unsafe.Add(b, uint32(d)+4))
				fn1693(m, aB, e)
				b = m.M
				fn24(m, e)
				b = m.M
				aC = fn1701(m, S)
				b = m.M
				fn24(m, aC)
				b = m.M
				U = T
			} else {
				aD = fn173(m, e)
				b = m.M
				U = aD
			}
			e = U
			continue
		}
		break
		break
	}
	x = 0
	for {
		aE = *(*int32)(unsafe.Add(b, uint32(l0)+28))
		if uint32(aE) <= uint32(x) {
			break
		}
		aF = *(*int32)(unsafe.Add(b, uint32(l0)+24))
		J = *(*int32)(unsafe.Add(b, uint32(x<<2+aF)))
		V = *(*int32)(unsafe.Add(b, uint32(J)+4))
		aG = *(*int32)(unsafe.Add(b, uint32(V)+32))
		a1 = *(*float64)(unsafe.Add(b, uint32(aG)+16))
		a2 = *(*float64)(unsafe.Add(b, uint32(V)+24))
		a3 = *(*float64)(unsafe.Add(b, uint32(J)+8))
		W = *(*int32)(unsafe.Add(b, uint32(J)))
		aH = *(*int32)(unsafe.Add(b, uint32(W)+32))
		a4 = *(*float64)(unsafe.Add(b, uint32(aH)+16))
		a5 = *(*float64)(unsafe.Add(b, uint32(W)+24))
		if f64_lt(f64_sub(f64_sub(f64_add(a1, a2), a3), f64_add(a4, a5)), float64(-1e-07)) == 0 {
			x = x + 1
			continue
		}
		aI = fn77(m, 88)
		b = m.M
		K = fn651(m, aI+80)
		b = m.M
		*(*int32)(unsafe.Add(b, uint32(K))) = 160972
		fn881(m, K+4, 4050)
		b = m.M
		m.a.B(m, K, int32(161064), int32(456))
		b = m.M
		wasm_trap_unreachable()
		for {
		}
	}
	p = n + 4
	aY = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if aY == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(b, uint32(p)+4))
		ac = *(*int32)(unsafe.Add(b, uint32(ab)))
		aZ = *(*int32)(unsafe.Add(b, uint32(p)))
		ad = *(*int32)(unsafe.Add(b, uint32(aZ)+4))
		*(*int32)(unsafe.Add(b, uint32(ac)+4)) = ad
		*(*int32)(unsafe.Add(b, uint32(ad))) = ac
		*(*int32)(unsafe.Add(b, uint32(p)+8)) = 0
		E = ab
		for {
			if E == p {
				break
			}
			a0 = *(*int32)(unsafe.Add(b, uint32(E)+4))
			fn24(m, E)
			b = m.M
			E = a0
			continue
			break
		}
	}
	m.g0 = n + 16
	return
}
func fn2485(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, o, p, q, r, b, s, t, u, v, w, c float64
	var x, e, y, z, A, B, f, C, g, D, E, h, F, G, H, I int32
	var i, J, j, K, L, k, N, l, O, P, Q, R int32
	d = float64(-1.7976931348623157e+308)
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(x)+32))
	y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if z < y {
		b = d
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		B = *(*int32)(unsafe.Add(a, uint32(A)+32))
		if e == B {
			b = float64(-1.7976931348623157e+308)
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			C = *(*int32)(unsafe.Add(a, uint32(f)+32))
			n = *(*float64)(unsafe.Add(a, uint32(C)+16))
			o = *(*float64)(unsafe.Add(a, uint32(f)+24))
			p = *(*float64)(unsafe.Add(a, uint32(l1)+8))
			g = *(*int32)(unsafe.Add(a, uint32(l1)))
			D = *(*int32)(unsafe.Add(a, uint32(g)+32))
			q = *(*float64)(unsafe.Add(a, uint32(D)+16))
			r = *(*float64)(unsafe.Add(a, uint32(g)+24))
			b = f64_sub(f64_sub(f64_add(n, o), p), f64_add(q, r))
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(E)+32))
	F = *(*int32)(unsafe.Add(a, uint32(h)+44))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G < F {
		c = d
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		I = *(*int32)(unsafe.Add(a, uint32(H)+32))
		if h == I {
			c = d
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			J = *(*int32)(unsafe.Add(a, uint32(i)+32))
			s = *(*float64)(unsafe.Add(a, uint32(J)+16))
			t = *(*float64)(unsafe.Add(a, uint32(i)+24))
			u = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			j = *(*int32)(unsafe.Add(a, uint32(l0)))
			K = *(*int32)(unsafe.Add(a, uint32(j)+32))
			v = *(*float64)(unsafe.Add(a, uint32(K)+16))
			w = *(*float64)(unsafe.Add(a, uint32(j)+24))
			c = f64_sub(f64_sub(f64_add(s, t), u), f64_add(v, w))
		}
	}
	if f64_eq(c, b) != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(L)))
		N = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(N)))
		if k == l {
			O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			P = *(*int32)(unsafe.Add(a, uint32(O)))
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			R = *(*int32)(unsafe.Add(a, uint32(Q)))
			return b2i32(P < R)
		}
		return b2i32(k < l)
	}
	return f64_gt(c, b)
}
func fn2486(m *Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		fn24(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func fn2487(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, k, u, v, d, w, l, x, y, e, f, z, A, B, C int32
	var D, n, h, E, F, G, i, H, I, o, J, K, L, b, N, O int32
	var P, Q, R, S, g, j, p, q, r, T, U, V, W, X, Y, Z int32
	var aa, s int32
	t = m.g0
	c = t - 16
	m.g0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if l2 != 0 {
		goto b
	}
	k = 52
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = v
d:
	if d != u {
		goto e
	}
	fn1710(m, l0)
	a = m.M
	m.g0 = c + 16
	return
b:
	k = 40
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	l = w + k
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	e = y
f:
	if e == x {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	z = *(*int32)(unsafe.Add(a, _consts[324]))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	if l2 != 0 {
		goto h
	}
i:
	if l2 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if D == l1 {
		goto a
	}
j:
	n = c + 12
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < uint32(E) {
		goto k
	}
	G = m.g0
	i = G - 32
	m.g0 = i
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 2
	J = fn1005(m, l0, (H-I)>>(uint(o)%32)+1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = fn1704(m, i+12, J, (K-L)>>(uint(o)%32), l0+8)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P + 4
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = Q
	j = S
l:
	if R != j {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fn1703(m, b)
	a = m.M
	m.g0 = i + 32
	s = aa
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
a:
	e = e + 4
	goto f
g:
	d = d + 4
	goto d
h:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if B != l1 {
		goto j
	}
	goto i
k:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	s = h + 4
	goto n
m:
	p = 4
	q = g - p
	r = j - p
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	g = q
	j = r
	goto l
}
func fn2488(m *Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f float64
	var a int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)))
	d = *(*float64)(unsafe.Add(b, uint32(l1)))
	if f64_lt(c, d) != 0 {
		a = -1
	} else {
		if f64_gt(c, d) != 0 {
			a = 1
		} else {
			e = *(*float64)(unsafe.Add(b, uint32(l0)+8))
			f = *(*float64)(unsafe.Add(b, uint32(l1)+8))
			if f64_lt(e, f) != 0 {
				a = -1
			} else {
				a = f64_gt(e, f)
			}
		}
	}
	return a
}
func fn2489(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = i32_div_s(b+c-(d+e), int32(2))
	return f
}
func fn2490(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = i32_div_s(b+c-(d+e), int32(2))
	return f
}
func fn2491(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, o, p, q, r, l, s, t, c, d int32
	var n, b int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if g < f {
		b = e
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if i < h {
			b = e
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
			if j < k {
				b = 1
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				q = *(*int32)(unsafe.Add(a, uint32(l1)+44))
				r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
				l = 2
				s = i32_div_s(j+q-(r+k), l)
				t = i32_div_s(i-(f+h)+g, l)
				c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				if c < d {
					n = c - d
				} else {
					n = d - c
				}
				b = b2i32(o-p+s <= t+n)
			}
		}
	}
	return b
}
func fn2492(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, o, p, q, r, l, s, t, c, d int32
	var n, b int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if g < f {
		b = e
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		if i < h {
			b = e
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
			if j < k {
				b = 1
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
				r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				l = 2
				s = i32_div_s(q+(j-(k+r)), l)
				t = i32_div_s(g+i-(f+h), l)
				c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if c < d {
					n = c - d
				} else {
					n = d - c
				}
				b = b2i32(o-p+s <= t+n)
			}
		}
	}
	return b
}
func fn2493(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if c <= d {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		b = b2i32(e <= f)
	} else {
		b = 0
	}
	return b
}
func fn2494(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if c <= d {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		b = b2i32(e <= f)
	} else {
		b = 0
	}
	return b
}
func fn2495(m *Module, l0 int32) {
	b := m.M
	var cJ, f, cK, bm, cL, H, aM, cM, bn, cN, p, aN, bo, bp, cO, cP int32
	var bq, br, aO, bs, cQ, c, cR, ac, aP, bt, cS, cT, ad, cU, cV, ae int32
	var cW, af, cX, cY, cZ, bu, bv, bw, c0, c1, ag, c2, c3, c4, d, c5 int32
	var I, c6, c7, j, c8, c9, bx, aQ, da, db, dc, y, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, z, by, dp, dq, dr, q, aR, aS int32
	var ds, ah, dt, du, k, dv, J, bz, dw, dx, dy, dz, dA, dB, dC, dD int32
	var U, dE, ai, dF, V, dG, bA, dH, dI, aj, dJ, dK, dL, dM, bB, bC int32
	var dN, K, bD, dO, dP, dQ, bE, dR, W, dS, dT, aT, dU, L, dV, r int32
	var aU, dW, bF, bG, dX, bH, s, dY, bI, dZ, d0, d1, aV, h, d2, d3 int32
	var d4, t, aW, d5, bJ, bK, d6, bL, u, d7, bM, d8, d9, ea, aX, e int32
	var eb, ec, bN, bO, ed, ak, ee, ef, l, eg, N, bP, eh, ei, ej, ek int32
	var el, em, en, al, eo, O, ep, eq, er, es, bQ, et, eu, P, ev, ew int32
	var ex, bR, ey, ez, eA, eB, g, eC, eD, eE, am, Q, eF, bS, eG, eH int32
	var aY, eI, bT, eJ, eK, eL, B, eM, eN, eO, eP, eQ, eR, eS, eT, bU int32
	var eU, eV, bV, eW, eX, aZ, bW, eY, a0, eZ, e0, e1, e2, e3, an, a1 int32
	var e4, e5, e6, e7, e8, bX, a2, e9, bY, fa, ao, fb, ap, fc, fd, fe int32
	var bZ, ff, aq, fg, fh, b0, fi, fj, fk, fl, n, fm, fn, fo, fp, fq int32
	var fr, ar, fs, v, a3, b1, ft, as, fu, fv, o, fw, R, b2, fx, fy int32
	var fz, fA, X, a4, fB, C, b3, at, b4, fC, fD, fE, fF, D, E, b5 int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, au, Y, a5, fO, F, b6, av, b7 int32
	var fP, fQ, b8, fR, fS, a6, fT, b9, ca, fU, w, aw, fV, cb, cc, cd int32
	var ce, ax, fW, fX, ay, fY, Z, a7, a8, fZ, f0, cf, cg, az, aA, f1 int32
	var S, aB, f2, G, ch, ci, cj, f3, f4, f5, f6, f7, aC, ck, cl, aD int32
	var aE, cm, f8, cn, co, f9, ga, x, gb, gc, gd, ge, aa, cp, cq, gf int32
	var aF, aG, cr, cs, gg, ct, gh, gi, gj, aH, gk, gl, cu, cv, aI, a9 int32
	var ba, gm, gn, cw, gp, gq, gr, gs, gt, gu, gv, cx, gw, gx, gy, gz int32
	var aJ, gA, cy, i, gB, aK, gC, cz, gD, gE, gF, cA, gG, gH, gI, gJ int32
	var gK, bb, gL, gM, aL, ab, gN, gO, gP, gQ, gR, gS, cB, gT, gU, gV int32
	var T, cC, gW, gX, cD int32
	var cE, bc, bd, gY, cF, gZ, cG, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, cH, ha, hb, hc, hd, he, be, bf, bg, bh, bi, bj, bk float64
	var bl, hf, hg, hh, hi, hj, hk, hl, hm, hn, cI, ho float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cO, cS, cX, c0, c2, da, dk, dx, dz, dJ, dK, dQ, d3, ec, ej, eI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eM, eZ, e9, fe, fh, fy, fA, fD, fF, fQ, fS, f4, f6, gf, gh
	cJ = m.g0
	f = cJ - 48
	m.g0 = f
	cK = fn58(m, l0)
	b = m.M
	if cK == 0 {
		goto a
	}
	bm = -1
	cL = m.g0
	H = cL - 16
	m.g0 = H
	aM = fn38(m, l0, 14990)
	b = m.M
	if aM == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(H))) = H + 12
	cM = fn81(m, aM, 22772, H)
	b = m.M
	if cM == 1 {
		goto D
	}
E:
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if cN|32 != 116 {
		p = bm
		goto b
	}
	p = 8
b:
	m.g0 = H + 16
	aN = 0
	bo = f + 16
	bp = fn1028(m, l0, aN, bo)
	b = m.M
	cO = fn506(m, l0, 2, 8, bo)
	b = m.M
	if bp|b2i32(aN <= p) == aN {
		goto F
	}
	if bp != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = 3
	if p < 0 {
		goto H
	}
	br = p
I:
	aO = 0
	*(*int32)(unsafe.Add(b, uint32(f)+36)) = aO
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = br
	bs = f + 12
	cQ = m.g0
	c = cQ - 128
	m.g0 = c
	cE = 0
	*(*int64)(unsafe.Add(b, uint32(c)+120)) = cE
	*(*int64)(unsafe.Add(b, uint32(c)+112)) = cE
	cR = fn58(m, l0)
	b = m.M
	if cR == aO {
		goto J
	}
	ac = 0
	aP = 12151
	bt = 12
	switch ac {
	case 0:
		goto K
	case 1, 2, 3:
		goto L
	default:
	}
k:
	bu = 12163
	bv = 16
	bw = 0
	switch int32(1) {
	case 0:
		goto M
	case 1, 2, 3:
		goto N
	default:
	}
l:
	c4 = *(*int32)(unsafe.Add(b, _consts[795]))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = c4
	d = fn226(m, 16663, c+48, 0)
	b = m.M
	c5 = m.g0
	I = c5 - 16
	m.g0 = I
	c6 = *(*int32)(unsafe.Add(b, _consts[10]))
	c7 = fn120(m, l0)
	b = m.M
	j = c7
O:
	if j != 0 {
		goto P
	}
	m.g0 = I + 16
	do = fn28(m, l0)
	b = m.M
	z = do
Q:
	if z != 0 {
		goto R
	}
	dD = fn28(m, l0)
	b = m.M
	U = dD
S:
	if U != 0 {
		goto T
	}
	bB = fn58(m, d)
	b = m.M
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(c)+104)) = bc
	*(*int64)(unsafe.Add(b, uint32(c)+96)) = bc
	*(*int64)(unsafe.Add(b, uint32(c)+88)) = bc
	bC = 4
	dN = m.g0
	K = dN - 16
	m.g0 = K
	bD = fn907(m, c+88, bB, bC)
	b = m.M
	if bD != 0 {
		goto U
	}
	m.g0 = K + 16
	bd = 0
	*(*int64)(unsafe.Add(b, uint32(c)+72)) = bd
	*(*int64)(unsafe.Add(b, uint32(c - -64))) = bd
	*(*int64)(unsafe.Add(b, uint32(c)+56)) = bd
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = 444
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 443
	bE = *(*int32)(unsafe.Add(b, _consts[10]))
	dR = fn28(m, d)
	b = m.M
	W = dR
V:
	if W != 0 {
		goto W
	}
	e1 = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if e1 != 0 {
		goto X
	}
Y:
	fn185(m, d)
	b = m.M
	bY = 12151
	switch int32(0) {
	case 0:
		goto Z
	case 1, 2, 3:
		goto aa
	default:
	}
m:
	bZ = 12163
	switch int32(1) {
	case 0:
		goto ab
	case 1, 2, 3:
		goto ac
	default:
	}
n:
	fn1027(m, c+56)
	b = m.M
	b0 = c + 112
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(b0)+15)))
	if fi == 255 {
		goto ad
	}
ae:
	fn198(m, c+88, c+52, bs, 4)
	b = m.M
	fk = *(*int32)(unsafe.Add(b, uint32(c)+52))
	n = fk
af:
	m.g0 = c + 128
	fm = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if fm == 1 {
		goto ag
	}
	fo = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	fp = *(*int32)(unsafe.Add(b, uint32(fo)+8))
	fq = *(*int32)(unsafe.Add(b, uint32(fp)+84))
	if fq != 0 {
		goto ah
	}
	fr = 1
	*(*uint8)(unsafe.Add(b, uint32(f)+28)) = uint8(fr)
	ar = 0
ai:
	fs = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(ar) < uint32(fs) {
		goto aj
	}
	fN = fn28(m, l0)
	b = m.M
	au = fN
ak:
	if au != 0 {
		goto al
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	ca = 0
	fU = fn1753(m, b9, n, l0, f+16)
	b = m.M
	if fU == ca {
		goto am
	}
an:
	fY = fn28(m, l0)
	b = m.M
	Z = fY
ao:
	if Z != 0 {
		goto ap
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(b, uint32(f)+12))
	az = cf
	aA = cf
aq:
	if az == cg {
		goto ar
	}
	gw = *(*int32)(unsafe.Add(b, uint32(n+az<<2)))
	gx = *(*int32)(unsafe.Add(b, uint32(gw)+16))
	gy = *(*int32)(unsafe.Add(b, uint32(gx)+180))
	az = az + 1
	aA = gy + aA
	goto aq
c:
	m.g0 = f + 48
	return
d:
	fn24(m, n)
	b = m.M
	goto c
a:
	fn755(m, l0, 1)
	b = m.M
	goto c
C:
	p = bm
	goto b
D:
	bn = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if 0 <= bn {
		p = bn
		goto b
	}
	goto E
F:
	cP = fn738(m, l0)
	b = m.M
	if cP == 0 {
		goto a
	}
	goto c
e:
	aJ = 0
as:
	gA = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(aJ) < uint32(gA) {
		goto at
	}
	fn24(m, n)
	b = m.M
	goto a
ah:
	gz = fn738(m, l0)
	b = m.M
	if gz != 0 {
		goto d
	}
	goto e
H:
	m.a.A(m, int32(52104), int32(23537), int32(452), int32(3989))
	b = m.M
	wasm_trap_unreachable()
	for {
	}
G:
	if p < 0 {
		goto au
	}
	bq = p
av:
	br = bq
	goto I
au:
	bq = 8
	goto av
J:
	*(*int32)(unsafe.Add(b, uint32(bs))) = 0
	n = aO
	goto af
L:
	cV = fn28(m, l0)
	b = m.M
	ae = cV
aw:
	if ae == 0 {
		goto k
	}
	cW = fn45(m, l0, ae)
	b = m.M
	af = cW
ax:
	if af == 0 {
		goto ay
	}
	cX = fn53(m, af, aP, bt, ac)
	b = m.M
	cY = fn48(m, l0, af)
	b = m.M
	af = cY
	goto ax
K:
	cS = fn53(m, l0, aP, bt, ac)
	b = m.M
	cT = fn120(m, l0)
	b = m.M
	ad = cT
az:
	if ad == 0 {
		goto k
	}
	fn308(m, ad, 0, aP, -12, ac)
	b = m.M
	cU = fn119(m, ad)
	b = m.M
	ad = cU
	goto az
ay:
	cZ = fn29(m, l0, ae)
	b = m.M
	ae = cZ
	goto aw
N:
	c1 = fn28(m, l0)
	b = m.M
	ag = c1
aA:
	if ag == 0 {
		goto l
	}
	c2 = fn53(m, ag, bu, bv, bw)
	b = m.M
	c3 = fn29(m, l0, ag)
	b = m.M
	ag = c3
	goto aA
M:
	c0 = fn53(m, l0, bu, bv, bw)
	b = m.M
	goto l
P:
	c8 = fn196(m, j)
	b = m.M
	if c8 != 0 {
		goto aB
	}
	fn1747(m, d, j)
	b = m.M
aC:
	dn = fn119(m, j)
	b = m.M
	j = dn
	goto O
aB:
	c9 = fn33(m, j)
	b = m.M
	bx = 1
	aQ = fn139(m, d, c9, bx)
	b = m.M
	da = fn53(m, aQ, 12163, 16, bx)
	b = m.M
	db = *(*int32)(unsafe.Add(b, uint32(aQ)+16))
	*(*int32)(unsafe.Add(b, uint32(db)+12)) = j
	dc = fn28(m, j)
	b = m.M
	y = dc
aD:
	if y == 0 {
		goto aC
	}
	dd = fn107(m, y, 12163, 0)
	b = m.M
	de = *(*int32)(unsafe.Add(b, uint32(dd)+12))
	if de != 0 {
		goto aE
	}
aF:
	dl = fn107(m, y, 12163, 0)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(dl)+12)) = aQ
	dm = fn29(m, j, y)
	b = m.M
	y = dm
	goto aD
aE:
	df = fn33(m, y)
	b = m.M
	dg = fn33(m, j)
	b = m.M
	dh = fn107(m, y, 12163, 0)
	b = m.M
	di = *(*int32)(unsafe.Add(b, uint32(dh)+12))
	dj = fn33(m, di)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(I)+8)) = dj
	*(*int32)(unsafe.Add(b, uint32(I)+4)) = dg
	*(*int32)(unsafe.Add(b, uint32(I))) = df
	dk = fn31(m, c6, 81245, I)
	b = m.M
	goto aF
R:
	by = 0
	dp = fn107(m, z, 12163, by)
	b = m.M
	dq = *(*int32)(unsafe.Add(b, uint32(dp)+12))
	if dq == by {
		goto aG
	}
aH:
	dC = fn29(m, l0, z)
	b = m.M
	z = dC
	goto Q
aG:
	dr = fn33(m, z)
	b = m.M
	q = fn139(m, d, dr, 1)
	b = m.M
	aR = 12163
	aS = 16
	ds = m.g0
	ah = ds - aS
	m.g0 = ah
	dt = fn46(m, q)
	b = m.M
	du = fn107(m, q, aR, 0)
	b = m.M
	if du|0 != 0 {
		goto o
	}
	k = fn71(m, aS, 1)
	b = m.M
	if k == 0 {
		goto aI
	}
	dv = fn174(m, dt, aR)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(k))) = dv
	J = *(*int32)(unsafe.Add(b, uint32(q)+16))
	if J == 0 {
		goto aJ
	}
	bz = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if J == bz {
		goto aK
	}
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = bz
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = k
p:
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if dw&4 != 0 {
		goto o
	}
	fn964(m, q, k, 0)
	b = m.M
o:
	dx = fn107(m, q, aR, 1)
	b = m.M
	m.g0 = ah + 16
	dA = *(*int32)(unsafe.Add(b, uint32(q)+16))
	*(*int32)(unsafe.Add(b, uint32(dA)+12)) = z
	dB = fn107(m, z, 12163, 0)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(dB)+12)) = q
	goto aH
aI:
	*(*int32)(unsafe.Add(b, uint32(ah))) = aS
	dy = *(*int32)(unsafe.Add(b, _consts[10]))
	dz = fn31(m, dy, 62339, ah)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = k
	goto p
aK:
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = k
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = J
	goto p
T:
	dE = fn107(m, U, 12163, 0)
	b = m.M
	ai = *(*int32)(unsafe.Add(b, uint32(dE)+12))
	dF = fn45(m, l0, U)
	b = m.M
	V = dF
aL:
	if V == 0 {
		dM = fn29(m, l0, U)
		b = m.M
		U = dM
		goto S
	}
	dG = *(*int32)(unsafe.Add(b, uint32(V)))
	if dG&3 != 2 {
		goto aM
	}
	bA = 0
aN:
	dH = *(*int32)(unsafe.Add(b, uint32(V+bA)+40))
	dI = fn107(m, dH, 12163, 0)
	b = m.M
	aj = *(*int32)(unsafe.Add(b, uint32(dI)+12))
	if aj == ai {
		goto q
	}
	if uint32(ai) < uint32(aj) {
		goto aO
	}
	dK = fn94(m, d, aj, ai, 0, 1)
	b = m.M
q:
	dL = fn48(m, l0, V)
	b = m.M
	V = dL
	goto aL
aM:
	bA = -48
	goto aN
aO:
	dJ = fn94(m, d, ai, aj, 0, 1)
	b = m.M
	goto q
U:
	dO = fn691(m, bD)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(K)+8)) = dO
	*(*int32)(unsafe.Add(b, uint32(K)+4)) = bC
	*(*int32)(unsafe.Add(b, uint32(K))) = bB
	dP = *(*int32)(unsafe.Add(b, _consts[10]))
	dQ = fn31(m, dP, 65019, K)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
f:
	fl = fn29(m, d, W)
	b = m.M
	W = fl
	goto V
W:
	dS = *(*int32)(unsafe.Add(b, uint32(c)+84))
	dT = m.t0[dS].(func(*Module, int32, int32) int32)(m, W, -1)
	b = m.M
	if dT != 0 {
		goto f
	}
	aT = c + 112
	fn744(m, aT, 0)
	b = m.M
	dU = *(*int32)(unsafe.Add(b, uint32(c)+96))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = dU
	fn871(m, aT, c+32, 3066)
	b = m.M
	L = fn433(m, aT)
	b = m.M
	dV = m.g0
	r = dV - 16
	m.g0 = r
	if L == 0 {
		goto r
	}
	aU = 0
	dW = fn404(m, d, aU, L, r+8, aU)
	b = m.M
	if dW == aU {
		goto r
	}
	gY = *(*int64)(unsafe.Add(b, uint32(r)+8))
	bF = fn1678(m, d, gY)
	b = m.M
	if bF != 0 {
		h = bF
		goto s
	}
r:
	bG = 0
	dX = fn404(m, d, bG, L, r+8, 1)
	b = m.M
	if dX == bG {
		h = 0
		goto s
	}
	cF = *(*int64)(unsafe.Add(b, uint32(r)+8))
	bH = fn1678(m, d, cF)
	b = m.M
	if bH == 0 {
		goto aP
	}
	aV = bH
aQ:
	fn625(m, d, 0, aV)
	b = m.M
	h = aV
s:
	m.g0 = r + 16
	d4 = m.g0
	t = d4 - 16
	m.g0 = t
	if L == 0 {
		goto t
	}
	aW = 0
	d5 = fn404(m, l0, aW, L, t+8, aW)
	b = m.M
	if d5 == aW {
		goto t
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(t)+8))
	bJ = fn1678(m, l0, gZ)
	b = m.M
	if bJ != 0 {
		e = bJ
		goto u
	}
t:
	bK = 0
	d6 = fn404(m, l0, bK, L, t+8, 1)
	b = m.M
	if d6 == bK {
		e = 0
		goto u
	}
	cG = *(*int64)(unsafe.Add(b, uint32(t)+8))
	bL = fn1678(m, l0, cG)
	b = m.M
	if bL == 0 {
		goto aR
	}
	aX = bL
aS:
	fn625(m, l0, 0, aX)
	b = m.M
	e = aX
u:
	m.g0 = t + 16
	bN = 12151
	bO = 12
	ed = m.g0
	ak = ed - 16
	m.g0 = ak
	ee = fn46(m, e)
	b = m.M
	ef = fn107(m, e, bN, 0)
	b = m.M
	if ef|0 != 0 {
		goto v
	}
	l = fn71(m, bO, 1)
	b = m.M
	if l == 0 {
		goto aT
	}
	eg = fn174(m, ee, bN)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l))) = eg
	N = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if N == 0 {
		goto aU
	}
	bP = *(*int32)(unsafe.Add(b, uint32(N)+4))
	if N == bP {
		goto aV
	}
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = bP
	*(*int32)(unsafe.Add(b, uint32(N)+4)) = l
w:
	eh = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if eh&4 != 0 {
		goto v
	}
	fn964(m, e, l, 0)
	b = m.M
v:
	m.g0 = ak + 16
	ek = fn107(m, e, 12151, 0)
	b = m.M
	el = 1
	*(*uint8)(unsafe.Add(b, uint32(ek)+8)) = uint8(el)
	em = fn742(m, d, W, h, c+56)
	b = m.M
	en = fn28(m, h)
	b = m.M
	al = en
aW:
	if al != 0 {
		goto aX
	}
	eA = fn434(m, e, 0)
	b = m.M
	eB = fn120(m, l0)
	b = m.M
	g = eB
aY:
	if g != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = e
	eR = fn39(m, c+88, 4)
	b = m.M
	eS = *(*int32)(unsafe.Add(b, uint32(c)+88))
	eT = *(*int32)(unsafe.Add(b, uint32(c)+108))
	*(*int32)(unsafe.Add(b, uint32(eS+eR<<2))) = eT
	bU = *(*int32)(unsafe.Add(b, uint32(h)))
	if bU&3 != 0 {
		goto a0
	}
	eU = *(*int32)(unsafe.Add(b, uint32(h)+68))
	if d != eU {
		goto a1
	}
	eV = *(*int32)(unsafe.Add(b, uint32(h)))
	bV = eV
a2:
	switch bV&3 - 1 {
	case 0:
		goto a3
	case 1, 2:
		goto a4
	default:
	}
	fn185(m, h)
	b = m.M
g:
	eW = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if eW == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = em
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = eA
	eX = *(*int32)(unsafe.Add(b, uint32(c)+96))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = eX - 1
	aZ = 16
	bW = c + aZ
	eY = m.g0
	a0 = eY - aZ
	m.g0 = a0
	*(*int32)(unsafe.Add(b, uint32(a0)+12)) = bW
	eZ = fn1483(m, bE, 62610, bW)
	b = m.M
	m.g0 = a0 + aZ
	goto f
a5:
	*(*int32)(unsafe.Add(b, uint32(r))) = 80
	d2 = *(*int32)(unsafe.Add(b, _consts[10]))
	d3 = fn31(m, d2, 62339, r)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
aP:
	s = fn71(m, 1, 80)
	b = m.M
	if s == 0 {
		goto a5
	}
	dY = *(*int32)(unsafe.Add(b, uint32(d)+76))
	*(*int32)(unsafe.Add(b, uint32(s)+76)) = dY
	bI = *(*int32)(unsafe.Add(b, uint32(d)+24))
	*(*int32)(unsafe.Add(b, uint32(s)+24)) = bI
	*(*int32)(unsafe.Add(b, uint32(s)+68)) = d
	dZ = bI & 247
	*(*uint8)(unsafe.Add(b, uint32(s)+24)) = uint8(dZ)
	d0 = *(*int32)(unsafe.Add(b, uint32(d)+72))
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = cF
	*(*int32)(unsafe.Add(b, uint32(s)+72)) = d0
	d1 = fn1729(m, s)
	b = m.M
	aV = d1
	goto aQ
a6:
	*(*int32)(unsafe.Add(b, uint32(t))) = 80
	eb = *(*int32)(unsafe.Add(b, _consts[10]))
	ec = fn31(m, eb, 62339, t)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
aR:
	u = fn71(m, 1, 80)
	b = m.M
	if u == 0 {
		goto a6
	}
	d7 = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	*(*int32)(unsafe.Add(b, uint32(u)+76)) = d7
	bM = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(u)+24)) = bM
	*(*int32)(unsafe.Add(b, uint32(u)+68)) = l0
	d8 = bM & 247
	*(*uint8)(unsafe.Add(b, uint32(u)+24)) = uint8(d8)
	d9 = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = cG
	*(*int32)(unsafe.Add(b, uint32(u)+72)) = d9
	ea = fn1729(m, u)
	b = m.M
	aX = ea
	goto aS
aT:
	*(*int32)(unsafe.Add(b, uint32(ak))) = bO
	ei = *(*int32)(unsafe.Add(b, _consts[10]))
	ej = fn31(m, ei, 62339, ak)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = l
	goto w
aV:
	*(*int32)(unsafe.Add(b, uint32(N)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = N
	goto w
x:
	e0 = fn29(m, h, al)
	b = m.M
	al = e0
	goto aW
aX:
	eo = *(*int32)(unsafe.Add(b, uint32(al)+16))
	O = *(*int32)(unsafe.Add(b, uint32(eo)+12))
	ep = *(*int32)(unsafe.Add(b, uint32(O)))
	if ep&3 == 1 {
		goto a7
	}
	eu = fn28(m, O)
	b = m.M
	P = eu
a8:
	if P == 0 {
		goto x
	}
	ev = fn57(m, e)
	b = m.M
	ew = *(*int32)(unsafe.Add(b, uint32(P)+24))
	if ev != ew {
		goto h
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(P)+8))
	ex = fn447(m, e, g2)
	b = m.M
	if ex|0 != 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(b, uint32(e)+68))
	if bR == 0 {
		goto h
	}
	ey = fn131(m, bR, P, 1)
	b = m.M
	fn1934(m, e, ey)
	b = m.M
h:
	ez = fn29(m, O, P)
	b = m.M
	P = ez
	goto a8
a7:
	eq = fn57(m, e)
	b = m.M
	er = *(*int32)(unsafe.Add(b, uint32(O)+24))
	if eq != er {
		goto i
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(O)+8))
	es = fn447(m, e, g1)
	b = m.M
	if es|0 != 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(e)+68))
	if bQ == 0 {
		goto i
	}
	et = fn131(m, bQ, O, 1)
	b = m.M
	fn1934(m, e, et)
	b = m.M
i:
	goto x
aZ:
	eC = fn107(m, g, 12151, 0)
	b = m.M
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(eC)+8)))
	if eD != 0 {
		goto y
	}
	eE = fn28(m, g)
	b = m.M
	am = eE
	Q = 0
a9:
	if am != 0 {
		goto ba
	}
	if 1|Q == 0 {
		goto bb
	}
	B = Q
bc:
	if B == 0 {
		goto y
	}
	eM = fn434(m, B, g)
	b = m.M
	fn677(m, g, B)
	b = m.M
	eN = fn196(m, B)
	b = m.M
	if eN != 0 {
		goto bd
	}
be:
	eP = fn196(m, g)
	b = m.M
	fn1746(m, g, B, eP)
	b = m.M
y:
	eQ = fn119(m, g)
	b = m.M
	g = eQ
	goto aY
ba:
	eF = fn33(m, am)
	b = m.M
	bS = fn139(m, e, eF, 0)
	b = m.M
	if bS != 0 {
		goto bf
	}
	bT = Q
bg:
	eJ = fn29(m, g, am)
	b = m.M
	am = eJ
	Q = bT
	goto a9
bf:
	if Q == 0 {
		goto bh
	}
	aY = Q
bi:
	eI = fn131(m, aY, bS, 1)
	b = m.M
	bT = aY
	goto bg
bh:
	eG = fn33(m, g)
	b = m.M
	eH = fn145(m, e, eG, 1)
	b = m.M
	aY = eH
	goto bi
bb:
	eK = fn33(m, g)
	b = m.M
	eL = fn145(m, e, eK, 1)
	b = m.M
	B = eL
	goto bc
bd:
	eO = fn53(m, B, 16529, 12, 0)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(eO)+8)) = g
	goto be
a1:
	fn55(m, 15603, 0)
	b = m.M
	goto g
a4:
	fn781(m, d, h)
	b = m.M
	goto g
a3:
	fn595(m, d, h)
	b = m.M
	goto g
a0:
	bV = bU
	goto a2
X:
	e2 = fn58(m, l0)
	b = m.M
	e3 = fn28(m, l0)
	b = m.M
	an = e3
	a1 = 0
bj:
	if an == 0 {
		e6 = *(*int32)(unsafe.Add(b, uint32(c)+96))
		e7 = fn33(m, l0)
		b = m.M
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = e7
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = e6
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = a1
		*(*int32)(unsafe.Add(b, uint32(c))) = e2
		e8 = m.g0
		bX = 16
		a2 = e8 - bX
		m.g0 = a2
		*(*int32)(unsafe.Add(b, uint32(a2)+12)) = c
		e9 = fn1483(m, bE, 63309, c)
		b = m.M
		m.g0 = a2 + bX
		goto Y
	}
	e4 = fn1012(m, l0, an, 0, 1)
	b = m.M
	e5 = fn29(m, l0, an)
	b = m.M
	an = e5
	a1 = e4 + a1
	goto bj
Z:
	fe = fn456(m, l0, l0, 28, bY, 1)
	b = m.M
	goto m
aa:
	fa = fn28(m, l0)
	b = m.M
	ao = fa
bk:
	if ao == 0 {
		goto m
	}
	fb = fn45(m, l0, ao)
	b = m.M
	ap = fb
bl:
	if ap != 0 {
		fn225(m, ap, bY)
		b = m.M
		fc = fn48(m, l0, ap)
		b = m.M
		ap = fc
		goto bl
	}
	fd = fn29(m, l0, ao)
	b = m.M
	ao = fd
	goto bk
ab:
	fh = fn456(m, l0, l0, 28, bZ, 1)
	b = m.M
	goto n
ac:
	ff = fn28(m, l0)
	b = m.M
	aq = ff
bm:
	if aq == 0 {
		goto n
	}
	fn225(m, aq, bZ)
	b = m.M
	fg = fn29(m, l0, aq)
	b = m.M
	aq = fg
	goto bm
ad:
	fj = *(*int32)(unsafe.Add(b, uint32(b0)))
	fn24(m, fj)
	b = m.M
	goto ae
ag:
	fn = fn738(m, l0)
	b = m.M
	if fn != 0 {
		goto d
	}
	goto e
aj:
	v = *(*int32)(unsafe.Add(b, uint32(n+ar<<2)))
	a3 = 4880
	b1 = 280
	ft = m.g0
	as = ft - 16
	m.g0 = as
	fu = fn46(m, v)
	b = m.M
	fv = fn107(m, v, a3, 0)
	b = m.M
	if fv|0 != 0 {
		goto z
	}
	o = fn71(m, b1, 1)
	b = m.M
	if o == 0 {
		goto bn
	}
	fw = fn174(m, fu, a3)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(o))) = fw
	R = *(*int32)(unsafe.Add(b, uint32(v)+16))
	if R == 0 {
		goto bo
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(R)+4))
	if R == b2 {
		goto bp
	}
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = b2
	*(*int32)(unsafe.Add(b, uint32(R)+4)) = o
A:
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if fx&4 != 0 {
		goto z
	}
	fn964(m, v, o, 0)
	b = m.M
z:
	fy = fn107(m, v, a3, 1)
	b = m.M
	m.g0 = as + 16
	X = 1
	a4 = 96
	fB = m.g0
	C = fB - 32
	m.g0 = C
	if i32_wrap_i64(int64(uint64(i64_extend_i32_u(X)*i64_extend_i32_u(a4))>>32)) != 0 {
		goto bq
	}
	b3 = 0
br:
	if b3 == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = a4
	*(*int32)(unsafe.Add(b, uint32(C))) = X
	fC = *(*int32)(unsafe.Add(b, _consts[10]))
	fD = fn31(m, fC, 62388, C)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
bn:
	*(*int32)(unsafe.Add(b, uint32(as))) = b1
	fz = *(*int32)(unsafe.Add(b, _consts[10]))
	fA = fn31(m, fz, 62339, as)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = o
	goto A
bp:
	*(*int32)(unsafe.Add(b, uint32(R)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = R
	goto A
bt:
	D = *(*int32)(unsafe.Add(b, uint32(v)+16))
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = at
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	g7 = *(*float64)(unsafe.Add(b, uint32(b5)))
	*(*float64)(unsafe.Add(b, uint32(at))) = g7
	g8 = *(*float64)(unsafe.Add(b, uint32(b5)+24))
	*(*float64)(unsafe.Add(b, uint32(at)+24)) = g8
	fG = *(*int32)(unsafe.Add(b, uint32(E)+144))
	*(*int32)(unsafe.Add(b, uint32(D)+144)) = fG
	fH = int32(*(*uint8)(unsafe.Add(b, uint32(E)+115)))
	*(*uint8)(unsafe.Add(b, uint32(D)+115)) = uint8(fH)
	fI = *(*int32)(unsafe.Add(b, uint32(E)+116))
	*(*int32)(unsafe.Add(b, uint32(D)+116)) = fI
	fJ = *(*int32)(unsafe.Add(b, uint32(E)+248))
	*(*int32)(unsafe.Add(b, uint32(D)+248)) = fJ
	fK = *(*int32)(unsafe.Add(b, uint32(E)+252))
	*(*int32)(unsafe.Add(b, uint32(D)+252)) = fK
	fL = *(*int32)(unsafe.Add(b, uint32(E)+244))
	*(*int32)(unsafe.Add(b, uint32(D)+244)) = fL
	fM = fn738(m, v)
	b = m.M
	if fM == 0 {
		ar = ar + 1
		goto ai
	}
	goto d
bu:
	*(*int32)(unsafe.Add(b, uint32(C)+16)) = 96
	fE = *(*int32)(unsafe.Add(b, _consts[10]))
	fF = fn31(m, fE, 62339, C+16)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
bq:
	b3 = X
	goto br
bs:
	at = fn71(m, X, a4)
	b = m.M
	if at != 0 {
		goto bv
	}
	b4 = X
bw:
	if b4 != 0 {
		goto bu
	}
	m.g0 = C + 32
	goto bt
bv:
	b4 = 0
	goto bw
al:
	Y = 2
	a5 = 8
	fO = m.g0
	F = fO - 32
	m.g0 = F
	if i32_wrap_i64(int64(uint64(i64_extend_i32_u(Y)*i64_extend_i32_u(a5))>>32)) != 0 {
		goto bx
	}
	b6 = 0
by:
	if b6 == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(b, uint32(F)+4)) = a5
	*(*int32)(unsafe.Add(b, uint32(F))) = Y
	fP = *(*int32)(unsafe.Add(b, _consts[10]))
	fQ = fn31(m, fP, 62388, F)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
bA:
	a6 = *(*int32)(unsafe.Add(b, uint32(au)+16))
	*(*int32)(unsafe.Add(b, uint32(a6)+148)) = av
	g9 = *(*float64)(unsafe.Add(b, uint32(a6)+16))
	cH = float64(72)
	*(*float64)(unsafe.Add(b, uint32(av))) = f64_div(g9, cH)
	ha = *(*float64)(unsafe.Add(b, uint32(a6)+24))
	*(*float64)(unsafe.Add(b, uint32(av)+8)) = f64_div(ha, cH)
	fT = fn29(m, l0, au)
	b = m.M
	au = fT
	goto ak
bB:
	b8 = 16
	*(*int32)(unsafe.Add(b, uint32(F)+16)) = b8
	fR = *(*int32)(unsafe.Add(b, _consts[10]))
	fS = fn31(m, fR, 62339, F+b8)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
bx:
	b6 = Y
	goto by
bz:
	av = fn71(m, Y, a5)
	b = m.M
	if av != 0 {
		goto bC
	}
	b7 = Y
bD:
	if b7 != 0 {
		goto bB
	}
	m.g0 = F + 32
	goto bA
bC:
	b7 = 0
	goto bD
am:
	fn322(m, l0)
	b = m.M
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	hb = *(*float64)(unsafe.Add(b, uint32(w)+40))
	hc = *(*float64)(unsafe.Add(b, uint32(w)+32))
	hd = *(*float64)(unsafe.Add(b, uint32(w)+24))
	he = *(*float64)(unsafe.Add(b, uint32(w)+16))
	aw = ca
	be = hb
	bf = hc
	bg = hd
	bh = he
bE:
	if b9 == aw {
		goto bF
	}
	fV = *(*int32)(unsafe.Add(b, uint32(n+aw<<2)))
	cb = *(*int32)(unsafe.Add(b, uint32(fV)+16))
	cc = *(*int32)(unsafe.Add(b, uint32(cb)+180))
	cd = 0
	if cd < cc {
		goto bG
	}
	ce = cd
bH:
	ax = 1
	bi = be
	bj = bf
	bk = bg
	bl = bh
bI:
	if ax != ce+1 {
		goto bJ
	}
	aw = aw + 1
	be = bi
	bf = bj
	bg = bk
	bh = bl
	goto bE
bF:
	*(*float64)(unsafe.Add(b, uint32(w)+40)) = be
	*(*float64)(unsafe.Add(b, uint32(w)+32)) = bf
	*(*float64)(unsafe.Add(b, uint32(w)+24)) = bg
	*(*float64)(unsafe.Add(b, uint32(w)+16)) = bh
	goto an
bG:
	ce = cc
	goto bH
bJ:
	fW = *(*int32)(unsafe.Add(b, uint32(cb)+184))
	fX = *(*int32)(unsafe.Add(b, uint32(fW+ax<<2)))
	ay = *(*int32)(unsafe.Add(b, uint32(fX)+16))
	hf = *(*float64)(unsafe.Add(b, uint32(ay)+16))
	hg = *(*float64)(unsafe.Add(b, uint32(ay)+24))
	hh = *(*float64)(unsafe.Add(b, uint32(ay)+32))
	hi = *(*float64)(unsafe.Add(b, uint32(ay)+40))
	hj = fn35(m, bi, hi)
	b = m.M
	hk = fn35(m, bj, hh)
	b = m.M
	hl = fn41(m, bk, hg)
	b = m.M
	hm = fn41(m, bl, hf)
	b = m.M
	ax = ax + 1
	bi = hj
	bj = hk
	bk = hl
	bl = hm
	goto bI
ap:
	a7 = *(*int32)(unsafe.Add(b, uint32(Z)+16))
	a8 = *(*int32)(unsafe.Add(b, uint32(a7)+148))
	hn = *(*float64)(unsafe.Add(b, uint32(a8)))
	cI = float64(72)
	*(*float64)(unsafe.Add(b, uint32(a7)+16)) = f64_mul(hn, cI)
	ho = *(*float64)(unsafe.Add(b, uint32(a8)+8))
	*(*float64)(unsafe.Add(b, uint32(a7)+24)) = f64_mul(ho, cI)
	fn24(m, a8)
	b = m.M
	fZ = *(*int32)(unsafe.Add(b, uint32(Z)+16))
	*(*int32)(unsafe.Add(b, uint32(fZ)+148)) = 0
	f0 = fn29(m, l0, Z)
	b = m.M
	Z = f0
	goto ao
ar:
	f1 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(f1)+180)) = aA
	S = aA + 1
	aB = 4
	f2 = m.g0
	G = f2 - 32
	m.g0 = G
	if i32_wrap_i64(int64(uint64(i64_extend_i32_u(S)*i64_extend_i32_u(aB))>>32)) != 0 {
		goto bK
	}
	ch = 0
bL:
	if ch == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = aB
	*(*int32)(unsafe.Add(b, uint32(G))) = S
	f3 = *(*int32)(unsafe.Add(b, _consts[10]))
	f4 = fn31(m, f3, 62388, G)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
bN:
	f7 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(f7)+184)) = ci
	aC = 0
	ck = 1
bO:
	if aC == cg {
		goto e
	}
	cl = *(*int32)(unsafe.Add(b, uint32(n+aC<<2)))
	aD = 1
	aE = ck
bP:
	cm = *(*int32)(unsafe.Add(b, uint32(cl)+16))
	f8 = *(*int32)(unsafe.Add(b, uint32(cm)+180))
	if aD <= f8 {
		goto bQ
	}
	aC = aC + 1
	ck = aE
	goto bO
bR:
	*(*int32)(unsafe.Add(b, uint32(G)+16)) = S * aB
	f5 = *(*int32)(unsafe.Add(b, _consts[10]))
	f6 = fn31(m, f5, 62339, G+16)
	b = m.M
	fn44(m)
	b = m.M
	wasm_trap_unreachable()
	for {
	}
bK:
	ch = S
	goto bL
bM:
	ci = fn71(m, S, aB)
	b = m.M
	if ci != 0 {
		goto bS
	}
	cj = S
bT:
	if cj != 0 {
		goto bR
	}
	m.g0 = G + 32
	goto bN
bS:
	cj = 0
	goto bT
bQ:
	cn = 2
	co = aD << (uint(cn) % 32)
	f9 = *(*int32)(unsafe.Add(b, uint32(cm)+184))
	ga = *(*int32)(unsafe.Add(b, uint32(co+f9)))
	x = fn1748(m, ga)
	b = m.M
	gb = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	gc = *(*int32)(unsafe.Add(b, uint32(gb)+184))
	*(*int32)(unsafe.Add(b, uint32(gc+aE<<(uint(cn)%32)))) = x
	gd = *(*int32)(unsafe.Add(b, uint32(cl)+16))
	ge = *(*int32)(unsafe.Add(b, uint32(gd)+184))
	aa = *(*int32)(unsafe.Add(b, uint32(ge+co)))
	cp = 0
	cq = 1
	gf = fn53(m, x, 4880, 280, cq)
	b = m.M
	aF = *(*int32)(unsafe.Add(b, uint32(x)+16))
	aG = *(*int32)(unsafe.Add(b, uint32(aa)+16))
	g3 = *(*int64)(unsafe.Add(b, uint32(aG)+16))
	*(*int64)(unsafe.Add(b, uint32(aF)+16)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(aG)+40))
	*(*int64)(unsafe.Add(b, uint32(aF)+40)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(aG)+32))
	*(*int64)(unsafe.Add(b, uint32(aF)+32)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(aG)+24))
	*(*int64)(unsafe.Add(b, uint32(aF)+24)) = g6
	cr = *(*int32)(unsafe.Add(b, uint32(x)+16))
	cs = *(*int32)(unsafe.Add(b, uint32(aa)+16))
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(cs)+275)))
	*(*uint8)(unsafe.Add(b, uint32(cr)+275)) = uint8(gg)
	ct = 48
	gh = fn32(m, cr+ct, cs+ct, 64)
	b = m.M
	gi = *(*int32)(unsafe.Add(b, uint32(x)+16))
	gj = *(*int32)(unsafe.Add(b, uint32(aa)+16))
	aH = *(*int32)(unsafe.Add(b, uint32(gj)+180))
	*(*int32)(unsafe.Add(b, uint32(gi)+180)) = aH
	gk = fn26(m, aH+cq, 4)
	b = m.M
	gl = *(*int32)(unsafe.Add(b, uint32(x)+16))
	*(*int32)(unsafe.Add(b, uint32(gl)+184)) = gk
	if cp < aH {
		goto bU
	}
	cu = cp
bV:
	cv = 1
	aI = cv
bW:
	a9 = *(*int32)(unsafe.Add(b, uint32(aa)+16))
	if b2i32(aI == cu+cv) == 0 {
		goto bX
	}
	gu = *(*int32)(unsafe.Add(b, uint32(x)+16))
	gv = *(*int32)(unsafe.Add(b, uint32(a9)+12))
	*(*int32)(unsafe.Add(b, uint32(gu)+12)) = gv
	*(*int32)(unsafe.Add(b, uint32(a9)+12)) = 0
	cx = 1
	aD = aD + cx
	aE = aE + cx
	goto bP
bU:
	cu = aH
	goto bV
bX:
	ba = aI << 2
	gm = *(*int32)(unsafe.Add(b, uint32(a9)+184))
	gn = *(*int32)(unsafe.Add(b, uint32(ba+gm)))
	cw = fn1748(m, gn)
	b = m.M
	gp = *(*int32)(unsafe.Add(b, uint32(x)+16))
	gq = *(*int32)(unsafe.Add(b, uint32(gp)+184))
	*(*int32)(unsafe.Add(b, uint32(gq+ba))) = cw
	gr = *(*int32)(unsafe.Add(b, uint32(aa)+16))
	gs = *(*int32)(unsafe.Add(b, uint32(gr)+184))
	gt = *(*int32)(unsafe.Add(b, uint32(gs+ba)))
	fn1740(m, gt, cw)
	b = m.M
	aI = aI + 1
	goto bW
at:
	cy = n + aJ<<2
	i = *(*int32)(unsafe.Add(b, uint32(cy)))
	gB = fn120(m, i)
	b = m.M
	aK = gB
bY:
	if aK != 0 {
		goto bZ
	}
	cz = 0
	gD = fn53(m, i, 4880, cz, 1)
	b = m.M
	if gD == cz {
		goto B
	}
	gE = *(*int32)(unsafe.Add(b, uint32(i)+16))
	gF = *(*int32)(unsafe.Add(b, uint32(gE)+8))
	fn24(m, gF)
	b = m.M
	cA = *(*int32)(unsafe.Add(b, uint32(i)+16))
	*(*int32)(unsafe.Add(b, uint32(cA)+8)) = 0
	gG = *(*int32)(unsafe.Add(b, uint32(cA)+184))
	fn24(m, gG)
	b = m.M
	gH = *(*int32)(unsafe.Add(b, uint32(i)+16))
	gI = *(*int32)(unsafe.Add(b, uint32(gH)+268))
	fn24(m, gI)
	b = m.M
	gJ = *(*int32)(unsafe.Add(b, uint32(i)+16))
	gK = *(*int32)(unsafe.Add(b, uint32(gJ)+216))
	fn24(m, gK)
	b = m.M
	bb = *(*int32)(unsafe.Add(b, uint32(i)+16))
	gL = *(*int32)(unsafe.Add(b, uint32(bb)+196))
	if gL != 0 {
		goto b0
	}
b1:
	gT = fn57(m, i)
	b = m.M
	if gT == i {
		goto B
	}
	gU = *(*int32)(unsafe.Add(b, uint32(i)+16))
	gV = *(*int32)(unsafe.Add(b, uint32(gU)+12))
	fn188(m, gV)
	b = m.M
B:
	T = *(*int32)(unsafe.Add(b, uint32(cy)))
	cC = *(*int32)(unsafe.Add(b, uint32(T)))
	if cC&3 != 0 {
		goto b2
	}
	gW = *(*int32)(unsafe.Add(b, uint32(T)+68))
	if l0 != gW {
		goto b3
	}
	gX = *(*int32)(unsafe.Add(b, uint32(T)))
	cD = gX
b4:
	switch cD&3 - 1 {
	case 0:
		goto b5
	case 1, 2:
		goto b6
	default:
	}
	fn185(m, T)
	b = m.M
j:
	aJ = aJ + 1
	goto as
bZ:
	fn1025(m, aK)
	b = m.M
	gC = fn119(m, aK)
	b = m.M
	aK = gC
	goto bY
b0:
	gM = *(*int32)(unsafe.Add(b, uint32(bb)+232))
	aL = gM
	ab = bb
b7:
	gN = *(*int32)(unsafe.Add(b, uint32(ab)+236))
	if b2i32(gN < aL) == 0 {
		goto b8
	}
	gR = *(*int32)(unsafe.Add(b, uint32(ab)+196))
	gS = *(*int32)(unsafe.Add(b, uint32(ab)+232))
	if gS == -1 {
		goto b9
	}
	cB = 0
ca:
	fn24(m, gR+cB)
	b = m.M
	goto b1
b8:
	gO = *(*int32)(unsafe.Add(b, uint32(ab)+196))
	gP = *(*int32)(unsafe.Add(b, uint32(gO+aL*72)+12))
	fn24(m, gP)
	b = m.M
	gQ = *(*int32)(unsafe.Add(b, uint32(i)+16))
	aL = aL + 1
	ab = gQ
	goto b7
b9:
	cB = -72
	goto ca
b3:
	fn55(m, 15603, 0)
	b = m.M
	goto j
b6:
	fn781(m, l0, T)
	b = m.M
	goto j
b5:
	fn595(m, l0, T)
	b = m.M
	goto j
b2:
	cD = cC
	goto b4
}
func fn2496(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, n, o, i, p, d, e, j, f, c, k, l, q, g int32
	b = 0
	if l2 == b {
		g = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) <= uint32(h) {
		g = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = o + h
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = l1
	e = p
	j = b
	f = i
b:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	c = j + 1
	if b2i32(e == 10)|b2i32(l2 <= c) != 0 {
		goto c
	}
	k = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if l != 0 {
		d = d + k
		e = l
		j = c
		f = f + k
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + c
	g = c
a:
	return g
}
func fn2497(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 0 <= b {
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(b)
	} else {
	}
	return b2i32(d != 0)
}
func fn2498(m *Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f int32
	var g int64
	c = fn57(m, l1)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != d {
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		e = fn447(m, l1, g)
		a = m.M
		if e|0 != 0 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l1)+68))
			if b == 0 {
			} else {
				f = fn131(m, b, l0, 1)
				a = m.M
				fn1934(m, l1, f)
				a = m.M
			}
		}
	}
	return
}
func fn2499(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if 0 <= l1 {
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = b2i32(l1 != 0)
	} else {
	}
	return b2i32(c != 0)
}
func fn2500(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	var h, i, f, j, k, g float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*float64)(unsafe.Add(a, uint32(b)+8))
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	f = f64_add(h, i)
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	g = f64_add(j, k)
	if f64_gt(f, g) != 0 {
		d = -1
	} else {
		d = 0
	}
	if f64_lt(f, g) != 0 {
		e = 1
	} else {
		e = d
	}
	return e
}
func fn2501(m *Module, l0 int32, l1 int32) int32 {
	var a int32
	a = fn868(m, l0, l1, 179656, 179652)
	return a
}
func fn2502(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = 2
	c = *(*int32)(unsafe.Add(a, uint32(l2+f<<(uint(b)%32))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l2+h<<(uint(b)%32))))
	return b2i32(uint32(d) < uint32(c)) - b2i32(uint32(c) < uint32(d))
}
func fn2503(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	return b2i32(c < b) - b2i32(b < c)
}
func fn2504(m *Module, l0 int32) int32 {
	var a int32
	a = fn490(m, l0)
	return a
}
func fn2505(m *Module, l0 int32, l1 int32) int32 {
	var a, c, b int32
	a = fn63(m, l1)
	c = fn59(m, l1, 1, a, l0)
	if c != a {
		b = -1
	} else {
		b = 0
	}
	return b
}
func fn2506(m *Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, R, w, x, y, S, z, g, b, o, A, p, B, T, C, D int32
	var q, c, U, V, h, i, r, W, X, j, E, F, G, Y, s, t int32
	var H, u, I, d, Z, e, v, J, aa, K, f, ab, L, k, N, O int32
	var l, ac, P, Q int32
	_ = U
	n = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n <= R {
		goto g
	}
	w = 1
	if w < l2 {
		z = w
		goto d
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x - y | x
	if l2 != y {
		v = n
		goto b
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(S)
	J = l1
i:
	if J == 0 {
		goto j
	}
	if l1&3 == 0 {
		L = l1
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa == 0 {
		goto k
	}
	K = l1
l:
	f = K + 1
	if f&3 == 0 {
		L = f
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab != 0 {
		K = f
		goto l
	}
	P = f
m:
	Q = P - l1
n:
	return Q
b:
	J = v
	goto i
d:
	g = l1
	b = l2 - 1
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == A {
		j = g
		E = b
		goto f
	}
	p = fn379(m, o, 10, A-o)
	a = m.M
	if p != 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = C
	q = T - C
q:
	if uint32(q) < uint32(b) {
		goto r
	}
	c = b
s:
	U = fn32(m, g, D, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = V + c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = g + c
	if p != 0 {
		d = i
		goto a
	}
	r = b - c
	if r == 0 {
		d = i
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == W {
		j = i
		E = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = i
	t = X
	H = r
t:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	u = s + 1
	if t&255 == 10 {
		d = u
		goto a
	}
	I = H - 1
	if I != 0 {
		g = u
		b = I
		goto o
	}
	d = u
a:
	if l1 == 0 {
		goto u
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	e = l1
c:
	if z != 0 {
		v = e
		goto b
	}
	v = e
	goto b
g:
	if l2 < 2 {
		goto h
	}
	z = n
	goto d
f:
	F = fn701(m, l0)
	a = m.M
	if 0 <= F {
		s = j
		t = F
		H = E
		goto t
	}
	G = 0
	if l1 == j {
		e = G
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y&16 != 0 {
		d = j
		goto a
	}
	e = G
	goto c
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = B
	q = p - B + 1
	goto q
r:
	c = q
	goto s
u:
	e = 0
	goto c
j:
	return 0
e:
	k = L
v:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		k = k + 4
		goto v
	}
	l = k
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac != 0 {
		l = l + 1
		goto w
	}
	P = l
	goto m
k:
	Q = 0
	goto n
}
func fn2507(m *Module, l0 int32) int32 {
	a := m.M
	var b, n, d, e, o, f, g, p, h, i, j, q, k, l, r, s int32
	var c int32
	b = l0
	for {
		n = *(*int32)(unsafe.Add(a, uint32(b)+16))
		d = *(*int32)(unsafe.Add(a, uint32(n)+120))
		if d != 0 {
			b = d
			continue
		}
		break
		break
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o & 3
	if f != 2 {
		g = -48
	} else {
		g = e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+g)+40))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+244))
	if f != 3 {
		j = 48
	} else {
		j = 0
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+j)+40))
	k = *(*int32)(unsafe.Add(a, uint32(q)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+244))
	if l < i {
		c = e
	} else {
		if i < l {
			c = 1
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(h)+248))
			s = *(*int32)(unsafe.Add(a, uint32(k)+248))
			c = b2i32(r < s)
		}
	}
	return c
}
func fn2508(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, c, l, n, d, e, b int32
	var f, g, h, i float64
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k)+96))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if d != 0 {
		goto b
	}
	b = b2i32(c != 0)
a:
	return b
b:
	e = -1
	if c == 0 {
		b = e
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(d)+24))
	g = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if f64_gt(f, g) != 0 {
		b = e
		goto a
	}
	if f64_lt(f, g) != 0 {
		b = 1
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(d)+32))
	i = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if f64_gt(h, i) != 0 {
		b = -1
		goto a
	}
	return f64_lt(h, i)
}
func fn2509(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a0, c, o, h, q, z, A, B, f, C, a1, D, r, a2, E, i int32
	var a3, F, G, H, I, J, a4, K, a5, L, a6, N, a7, O, P, Q int32
	var s, a8, R, j, a9, S, T, U, V, W, ba, X, bb, Y, bc, Z int32
	var bd, aa, ab, ac, ad, ae, af, be, bf, t, bg, bh, b, ag, u, bi int32
	var bj, ah, ai, k, bk, aj, ak, al, bl, am, bm, an, bn, ao, ap, bo int32
	var aq, bp, ar, as, bq, br, bs, bt, at, bu, bv, au, p, bw, bx, v int32
	var by, d, w, bz, bA, bB, av, aw, l, bC, ax, ay, az, bD, aA, bE int32
	var aB, bF, aC, aD, bG, aE, bH, aF, aG, bI, bJ, bK, bL, aH, bM, bN int32
	var g, n, aI, bO, x, aJ, bP, y, bQ, bR, aK, aL, bS, bT, aM, bU int32
	var aN, aO, bV, aP, e int32
	var bW, bX, aQ, bY, bZ, aR, aS, aT, aU, aV, aW, aX, aY, aZ float64
	_, _, _, _ = bq, bt, bI, bL
	a0 = m.g0
	c = a0 - 560
	m.g0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 376
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 192
	o = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	z = *(*int32)(unsafe.Add(a, uint32(q)+164))
	A = 15
	B = z & A
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+164))
	D = a1 & A
	if uint32(B) < uint32(D) {
		e = o
		goto b
	}
	if uint32(D) < uint32(B) {
		goto a
	}
	r = h
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	E = *(*int32)(unsafe.Add(a, uint32(a2)+176))
	if E != 0 {
		r = E
		goto d
	}
	i = r
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	F = *(*int32)(unsafe.Add(a, uint32(a3)+120))
	if F != 0 {
		i = F
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = 3
	I = G & H
	if I != H {
		goto f
	}
	J = 0
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(i+J)+40))
	K = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+244))
	if I != 2 {
		goto h
	}
	L = 0
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+L)+40))
	N = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+244))
	O = a5 - a7
	P = O >> 31
	Q = O ^ P - P
	s = f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	R = *(*int32)(unsafe.Add(a, uint32(a8)+176))
	if R != 0 {
		s = R
		goto j
	}
	j = s
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	S = *(*int32)(unsafe.Add(a, uint32(a9)+120))
	if S != 0 {
		j = S
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = 3
	V = T & U
	if V != U {
		goto l
	}
	W = 0
m:
	ba = *(*int32)(unsafe.Add(a, uint32(j+W)+40))
	X = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(X)+244))
	if V != 2 {
		goto n
	}
	Y = 0
o:
	bc = *(*int32)(unsafe.Add(a, uint32(j+Y)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+244))
	aa = bb - bd
	ab = aa >> 31
	ac = aa ^ ab - ab
	if uint32(Q) < uint32(ac) {
		goto a
	}
	if uint32(ac) < uint32(Q) {
		e = o
		goto b
	}
	bW = *(*float64)(unsafe.Add(a, uint32(K)+16))
	bX = *(*float64)(unsafe.Add(a, uint32(N)+16))
	aQ = f64_abs(f64_sub(bW, bX))
	bY = *(*float64)(unsafe.Add(a, uint32(X)+16))
	bZ = *(*float64)(unsafe.Add(a, uint32(Z)+16))
	aR = f64_abs(f64_sub(bY, bZ))
	if f64_lt(aQ, aR) != 0 {
		goto a
	}
	if f64_gt(aQ, aR) != 0 {
		e = o
		goto b
	}
	ad = 4
	ae = int32(uint32(G) >> (uint(ad) % 32))
	af = int32(uint32(T) >> (uint(ad) % 32))
	if uint32(ae) < uint32(af) {
		goto a
	}
	if uint32(af) < uint32(ae) {
		e = o
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if be != 0 {
		goto p
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+84)))
	if bf != 0 {
		goto q
	}
	t = i
r:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+164))
	b = t
	ag = bh
s:
	if ag&32 != 0 {
		goto t
	}
	au = b
	p = C
u:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+44)))
	if bw != 0 {
		goto v
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+84)))
	if bx != 0 {
		goto w
	}
	v = j
x:
	by = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = by
y:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+164)))
	if bz&32 != 0 {
		goto z
	}
	g = w
A:
	n = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+44)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if bO&1 != 0 {
		goto B
	}
	x = aI
C:
	if x != 0 {
		e = x
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+84)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if bP&1 != 0 {
		goto D
	}
	y = aJ
E:
	if y != 0 {
		e = y
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+164))
	aK = 192
	aL = bR & aK
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+164))
	aM = bT & aK
	if uint32(aL) < uint32(aM) {
		goto a
	}
	if uint32(aM) < uint32(aL) {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = 4
	aO = int32(uint32(bU) >> (uint(aN) % 32))
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = int32(uint32(bV) >> (uint(aN) % 32))
	if uint32(aO) < uint32(aP) {
		e = -1
		goto b
	}
	e = b2i32(uint32(aP) < uint32(aO))
b:
	m.g0 = c + 560
	return e
a:
	e = -1
	goto b
f:
	J = 48
	goto g
h:
	L = -48
	goto i
l:
	W = 48
	goto m
n:
	Y = -48
	goto o
p:
	b = h
	ag = z
	goto s
q:
	t = h
	goto r
t:
	u = c + 96
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = fn32(m, bi, bj, 184)
	a = m.M
	ai = 48
	k = fn32(m, u, b, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ah
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = 3
	ak = bk & aj
	if ak != aj {
		goto F
	}
	al = 0
G:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl&3 != 2 {
		goto H
	}
	am = 0
I:
	bm = *(*int32)(unsafe.Add(a, uint32(b+am)+40))
	*(*int32)(unsafe.Add(a, uint32(k+al)+40)) = bm
	if ak != 2 {
		goto J
	}
	an = 0
K:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 3
	if bn&ao != ao {
		goto L
	}
	ap = 0
M:
	bo = *(*int32)(unsafe.Add(a, uint32(b+ap)+40))
	*(*int32)(unsafe.Add(a, uint32(k+an)+40)) = bo
	aq = 16
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = 56
	as = 40
	bq = fn32(m, ah+aq, bp+ar, as)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = fn32(m, br+ar, bs+aq, as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(at)+120)) = b
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(at)+112)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = u
	p = bv
	goto u
F:
	al = ai
	goto G
H:
	am = -48
	goto I
J:
	an = -48
	goto K
L:
	ap = 48
	goto M
v:
	d = f
	w = p
	goto y
w:
	v = f
	goto x
z:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = fn32(m, bA, bB, 184)
	a = m.M
	aw = 48
	l = fn32(m, c, d, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = av
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = 3
	ay = bC & ax
	if ay != ax {
		goto N
	}
	az = 0
O:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD&3 != 2 {
		goto P
	}
	aA = 0
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(d+aA)+40))
	*(*int32)(unsafe.Add(a, uint32(l+az)+40)) = bE
	if ay != 2 {
		goto R
	}
	aB = 0
S:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = 3
	if bF&aC != aC {
		goto T
	}
	aD = 0
U:
	bG = *(*int32)(unsafe.Add(a, uint32(d+aD)+40))
	*(*int32)(unsafe.Add(a, uint32(l+aB)+40)) = bG
	aE = 16
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = 56
	aG = 40
	bI = fn32(m, av+aE, bH+aF, aG)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = fn32(m, bJ+aF, bK+aE, aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+120)) = d
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+112)) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bN
	goto A
N:
	az = aw
	goto O
P:
	aA = -48
	goto Q
R:
	aB = -48
	goto S
T:
	aD = 48
	goto U
c:
	e = 1
	goto b
B:
	if aI&1 == 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(n)+16))
	aT = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if f64_lt(aS, aT) != 0 {
		goto a
	}
	if f64_gt(aS, aT) != 0 {
		goto c
	}
	aU = *(*float64)(unsafe.Add(a, uint32(n)+24))
	aV = *(*float64)(unsafe.Add(a, uint32(g)+24))
	if f64_lt(aU, aV) != 0 {
		goto a
	}
	x = f64_gt(aU, aV)
	goto C
D:
	if aJ&1 == 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(n)+56))
	aX = *(*float64)(unsafe.Add(a, uint32(g)+56))
	if f64_lt(aW, aX) != 0 {
		goto a
	}
	if f64_gt(aW, aX) != 0 {
		goto c
	}
	aY = *(*float64)(unsafe.Add(a, uint32(n)+64))
	aZ = *(*float64)(unsafe.Add(a, uint32(g)+64))
	if f64_lt(aY, aZ) != 0 {
		goto a
	}
	y = f64_gt(aY, aZ)
	goto E
}
func fn2510(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, h, i float64
	var d, e int32
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if f64_gt(b, c) != 0 {
		f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		return b2i32(f64_le(f, g) == 0)
	}
	if f64_lt(b, c) != 0 {
		h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		if f64_ge(h, i) != 0 {
			d = 0
		} else {
			d = -1
		}
		e = d
	} else {
		e = 0
	}
	return e
}
func fn2511(m *Module, l0 int32) {
	a := m.M
	var l, t, n, d, b, u, e, f, v, g, i, w, o, j, x, y int32
	var p, z, k, q, A, B, C, D, E, c, h, F, r, s, G, H int32
	var I, J int32
	var K, L, N, O int64
	l = 0
	t = m.g0
	n = 16
	d = t - n
	m.g0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u = m.g0
	e = u - n
	m.g0 = e
	f = l
	for {
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		if uint32(v) <= uint32(f) {
			break
		}
		g = 0
		for {
			i = f << 5
			w = *(*int32)(unsafe.Add(a, uint32(b)+4))
			o = i + w
			j = o + 8
			x = *(*int32)(unsafe.Add(a, uint32(o)+16))
			if uint32(x) <= uint32(g) {
				break
			}
			K = *(*int64)(unsafe.Add(a, uint32(j)+8))
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
			L = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(e))) = L
			p = fn25(m, e, g)
			a = m.M
			z = *(*int32)(unsafe.Add(a, uint32(b)+4))
			k = z + i
			q = *(*int32)(unsafe.Add(a, uint32(k)+24))
			switch q {
			case 0:
			case 1:
				A = *(*int32)(unsafe.Add(a, uint32(k)+8))
				B = *(*int32)(unsafe.Add(a, uint32(A+p<<2)))
				fn24(m, B)
				a = m.M
			default:
				C = *(*int32)(unsafe.Add(a, uint32(k)+8))
				D = *(*int32)(unsafe.Add(a, uint32(C+p<<2)))
				m.t0[q].(func(*Module, int32))(m, D)
				a = m.M
			}
			g = g + 1
			continue
			break
		}
		fn51(m, j, 4)
		a = m.M
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		fn56(m, y+i+8)
		a = m.M
		f = f + 1
		continue
		break
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fn24(m, E)
	a = m.M
	fn24(m, b)
	a = m.M
	m.g0 = e + 16
	c = l0 + 24
	h = l
	for {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if uint32(h) < uint32(F) {
			N = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
			O = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(d))) = O
			r = fn25(m, d, h)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			switch s {
			case 0:
			case 1:
				G = *(*int32)(unsafe.Add(a, uint32(c)))
				H = *(*int32)(unsafe.Add(a, uint32(G+r<<2)))
				fn24(m, H)
				a = m.M
			default:
				I = *(*int32)(unsafe.Add(a, uint32(c)))
				J = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
				m.t0[s].(func(*Module, int32))(m, J)
				a = m.M
			}
			h = h + 1
			continue
		}
		break
		break
	}
	fn51(m, c, 4)
	a = m.M
	fn56(m, c)
	a = m.M
	fn24(m, l0)
	a = m.M
	m.g0 = d + 16
	return
}
func fn2512(m *Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b float64
	var c int32
	a = *(*float64)(unsafe.Add(d, uint32(l0)))
	b = *(*float64)(unsafe.Add(d, uint32(l1)))
	if f64_lt(a, b) != 0 {
		c = -1
	} else {
		c = f64_gt(a, b)
	}
	return c
}
func fn2513(m *Module, l0 int32) {
	a := m.M
	var b, c int32
	_ = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = fn153(m, b)
	a = m.M
	fn24(m, l0)
	a = m.M
	return
}
func fn2514(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, j, d float64
	var b, e, f int32
	g = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	c = f64_sub(g, h)
	if f64_lt(c, float64(-1e-07)) != 0 {
		b = -1
	} else {
		b = f64_gt(c, float64(1e-07))
	}
	if b != 0 {
		f = b
	} else {
		i = *(*float64)(unsafe.Add(a, uint32(l0)))
		j = *(*float64)(unsafe.Add(a, uint32(l1)))
		d = f64_sub(i, j)
		if f64_lt(d, float64(-1e-07)) != 0 {
			e = -1
		} else {
			e = f64_gt(d, float64(1e-07))
		}
		f = e
	}
	return f
}
func fn2515(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, j, d float64
	var b, e, f int32
	g = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = f64_sub(g, h)
	if f64_lt(c, float64(-1e-07)) != 0 {
		b = -1
	} else {
		b = f64_gt(c, float64(1e-07))
	}
	if b != 0 {
		f = b
	} else {
		i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		j = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		d = f64_sub(i, j)
		if f64_lt(d, float64(-1e-07)) != 0 {
			e = -1
		} else {
			e = f64_gt(d, float64(1e-07))
		}
		f = e
	}
	return f
}
func fn2516(m *Module, l0 int32) {
	a := m.M
	var g, c, b, d, h, e, f, i, j, k, l int32
	var n, o int64
	g = m.g0
	c = g - 16
	m.g0 = c
	b = l0 + 4
	d = 0
	for {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if b2i32(uint32(h) <= uint32(d)) == 0 {
			n = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
			o = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(c))) = o
			e = fn25(m, c, d)
			a = m.M
			f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			switch f {
			case 0:
			case 1:
				i = *(*int32)(unsafe.Add(a, uint32(b)))
				j = *(*int32)(unsafe.Add(a, uint32(i+e<<2)))
				fn24(m, j)
				a = m.M
			default:
				k = *(*int32)(unsafe.Add(a, uint32(b)))
				l = *(*int32)(unsafe.Add(a, uint32(k+e<<2)))
				m.t0[f].(func(*Module, int32))(m, l)
				a = m.M
			}
			d = d + 1
			continue
		}
		break
		break
	}
	fn51(m, b, 4)
	a = m.M
	fn56(m, b)
	a = m.M
	m.g0 = c + 16
	return
}
func fn2517(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = *(*int32)(unsafe.Add(a, uint32(e)+248))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g)+248))
	return b2i32(c < b) - b2i32(b < c)
}
func fn2518(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, i, d, j, k, b, l, c, h, n, o, p, q int32
	_, _ = o, q
	e = 23306
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = 0
	i = m.g0
	d = i - 16
	m.g0 = d
	j = fn46(m, l1)
	a = m.M
	k = fn107(m, l1, e, g)
	a = m.M
	if k|b2i32(f == g) != 0 {
		goto a
	}
	b = fn71(m, f, 1)
	a = m.M
	if b == 0 {
		goto c
	}
	l = fn174(m, j, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c == h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n&4 != 0 {
		goto a
	}
	fn964(m, l1, b, 0)
	a = m.M
a:
	o = fn107(m, l1, e, 1)
	a = m.M
	m.g0 = d + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = fn31(m, p, 62339, d)
	a = m.M
	fn44(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	goto b
}
func fn2519(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, i, d, j, k, b, l, c, h, n, o, p, q int32
	_, _ = o, q
	e = 23321
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = 0
	i = m.g0
	d = i - 16
	m.g0 = d
	j = fn46(m, l1)
	a = m.M
	k = fn107(m, l1, e, g)
	a = m.M
	if k|b2i32(f == g) != 0 {
		goto a
	}
	b = fn71(m, f, 1)
	a = m.M
	if b == 0 {
		goto c
	}
	l = fn174(m, j, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c == h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n&4 != 0 {
		goto a
	}
	fn964(m, l1, b, 0)
	a = m.M
a:
	o = fn107(m, l1, e, 1)
	a = m.M
	m.g0 = d + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = fn31(m, p, 62339, d)
	a = m.M
	fn44(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	goto b
}
func fn2520(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, i, d, j, k, b, l, c, h, n, o, p, q int32
	_, _ = o, q
	e = 23290
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = 0
	i = m.g0
	d = i - 16
	m.g0 = d
	j = fn46(m, l1)
	a = m.M
	k = fn107(m, l1, e, g)
	a = m.M
	if k|b2i32(f == g) != 0 {
		goto a
	}
	b = fn71(m, f, 1)
	a = m.M
	if b == 0 {
		goto c
	}
	l = fn174(m, j, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c == h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n&4 != 0 {
		goto a
	}
	fn964(m, l1, b, 0)
	a = m.M
a:
	o = fn107(m, l1, e, 1)
	a = m.M
	m.g0 = d + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = fn31(m, p, 62339, d)
	a = m.M
	fn44(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	goto b
}
func fn2521(m *Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	b = *(*int32)(unsafe.Add(d, uint32(l1)))
	if uint32(a) < uint32(b) {
		c = -1
	} else {
		c = b2i32(uint32(b) < uint32(a))
	}
	return c
}
func fn2522(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = *(*int32)(unsafe.Add(a, uint32(e)+244))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g)+244))
	return b2i32(c < b) - b2i32(b < c)
}
func fn2523(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = *(*int32)(unsafe.Add(a, uint32(e)+244))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g)+244))
	return b2i32(c < b) - b2i32(b < c)
}
func fn2524(m *Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 4
	c = int32(uint32(f) >> (uint(b) % 32))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	d = int32(uint32(h) >> (uint(b) % 32))
	return b2i32(uint32(d) < uint32(c)) - b2i32(uint32(c) < uint32(d))
}
func fn2525(m *Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e, h, i, j, k int32
	var l, n int64
	f = m.g0
	b = f - 16
	m.g0 = b
	if l0 != 0 {
		c = 0
		for {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(g) <= uint32(c) {
				break
			}
			l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
			n = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b))) = n
			d = fn25(m, b, c)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			switch e {
			case 0:
			case 1:
				h = *(*int32)(unsafe.Add(a, uint32(l0)))
				i = *(*int32)(unsafe.Add(a, uint32(h+d<<2)))
				fn24(m, i)
				a = m.M
			default:
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				k = *(*int32)(unsafe.Add(a, uint32(j+d<<2)))
				m.t0[e].(func(*Module, int32))(m, k)
				a = m.M
			}
			c = c + 1
			continue
			break
		}
		fn51(m, l0, 4)
		a = m.M
		fn56(m, l0)
		a = m.M
	} else {
	}
	fn24(m, l0)
	a = m.M
	m.g0 = b + 16
	return
}
func fn2526(m *Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b+28 != l0 {
		fn24(m, l0)
		a = m.M
	} else {
	}
	return
}
func fn2527(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, e, f, g, q, c, h, r, s, i, t, u, v, w, d int32
	var j, x, y, k, z, A int32
	var l, n int64
	var B, C, D, E, o float64
	_, _ = u, A
	p = m.g0
	b = p - 48
	m.g0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	f = 32
	g = b + f
	q = m.g0
	c = q - f
	m.g0 = c
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = fn1332(m, c+16, 81048, g)
	a = m.M
	if h < 0 {
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		s = fn691(m, r)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = s
		fn55(m, 65176, c)
		a = m.M
	} else {
		i = c + 16
		t = fn654(m, i)
		a = m.M
		u = fn289(m, l0, t, h)
		a = m.M
		fn92(m, i)
		a = m.M
	}
	m.g0 = c + 32
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	D = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	o = float64(0.5)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = f64_mul(f64_add(E, D), o)
	*(*float64)(unsafe.Add(a, uint32(b))) = f64_mul(f64_add(C, B), o)
	w = m.g0
	d = w - 32
	m.g0 = d
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	j = fn1332(m, d+16, 80703, b)
	a = m.M
	if j < 0 {
		x = *(*int32)(unsafe.Add(a, _consts[11]))
		y = fn691(m, x)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = y
		fn55(m, 65176, d)
		a = m.M
	} else {
		k = d + 16
		z = fn654(m, k)
		a = m.M
		A = fn289(m, l0, z, j)
		a = m.M
		fn92(m, k)
		a = m.M
	}
	m.g0 = d + 32
	m.g0 = b + 48
	return
}
func fn2528(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	return
}
func fn2529(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ab, c, ac, ad, l, ae, d, s, af, ag, t, ah, ai, n, u, v int32
	var aj, e, w, ak, al, x, am, an, y, ao, f, z, ap, aq, B, ar int32
	var as, at, C, au, g, D, av, aw, E, ax, ay, o, az, h, F, aA int32
	var aB, G, aC, aD, p, H, I, J, aE, i, K, aF, aG, L, aH, aI int32
	var N, O, aJ, j, P, aK, aL, Q, aM, aN, aO, aP, k, R, aQ, aR int32
	var S, aS, aT int32
	var aU, aV, aW, aX, T, U, V, W, X, Y, Z, aa int64
	var q, r, aY, aZ, a0, a1, a2, a3 float64
	_, _, _, _, _, _, _, _ = ai, an, as, ay, aD, aI, aN, aT
	ab = m.g0
	c = ab - 160
	m.g0 = c
	if l0 != 0 {
		if l1 == 0 {
			m.a.A(m, int32(4954), int32(24137), int32(208), int32(24423))
			b = m.M
			wasm_trap_unreachable()
			for {
			}
		} else {
			ac = *(*int32)(unsafe.Add(b, uint32(l1)+8))
			if ac == 0 {
				m.a.A(m, int32(19535), int32(24137), int32(209), int32(24423))
				b = m.M
				wasm_trap_unreachable()
				for {
				}
			} else {
				ad = *(*int32)(unsafe.Add(b, uint32(l1)+68))
				if ad != 0 {
					aU = *(*int64)(unsafe.Add(b, uint32(l2)))
					*(*int64)(unsafe.Add(b, uint32(c)+96)) = aU
					aV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
					*(*int64)(unsafe.Add(b, uint32(c)+104)) = aV
					aW = *(*int64)(unsafe.Add(b, uint32(l2)+24))
					*(*int64)(unsafe.Add(b, uint32(c)+136)) = aW
					aX = *(*int64)(unsafe.Add(b, uint32(l2)+16))
					*(*int64)(unsafe.Add(b, uint32(c)+128)) = aX
					q = *(*float64)(unsafe.Add(b, uint32(c)+104))
					*(*float64)(unsafe.Add(b, uint32(c)+152)) = q
					r = *(*float64)(unsafe.Add(b, uint32(c)+96))
					*(*float64)(unsafe.Add(b, uint32(c)+112)) = r
					aY = *(*float64)(unsafe.Add(b, uint32(c)+128))
					*(*float64)(unsafe.Add(b, uint32(c)+144)) = aY
					aZ = *(*float64)(unsafe.Add(b, uint32(c)+136))
					*(*float64)(unsafe.Add(b, uint32(c)+120)) = aZ
					if l3 != 0 {
						l = 0
						ae = m.g0
						d = ae - 32
						m.g0 = d
						T = 0
						*(*int64)(unsafe.Add(b, uint32(d)+24)) = T
						*(*int64)(unsafe.Add(b, uint32(d)+16)) = T
						*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
						s = fn1332(m, d+16, 58375, l)
						b = m.M
						if s < l {
							af = *(*int32)(unsafe.Add(b, _consts[11]))
							ag = fn691(m, af)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(d))) = ag
							fn55(m, 65176, d)
							b = m.M
						} else {
							t = d + 16
							ah = fn654(m, t)
							b = m.M
							ai = fn289(m, l0, ah, s)
							b = m.M
							fn92(m, t)
							b = m.M
						}
						m.g0 = d + 32
						n = l
						for {
							if b2i32(n == 4) == 0 {
								u = c + 96 + n<<4
								a0 = *(*float64)(unsafe.Add(b, uint32(u)))
								*(*float64)(unsafe.Add(b, uint32(c)+80)) = a0
								a1 = *(*float64)(unsafe.Add(b, uint32(u)+8))
								*(*float64)(unsafe.Add(b, uint32(c)+88)) = a1
								v = c + 80
								aj = m.g0
								e = aj - 32
								m.g0 = e
								U = 0
								*(*int64)(unsafe.Add(b, uint32(e)+24)) = U
								*(*int64)(unsafe.Add(b, uint32(e)+16)) = U
								*(*int32)(unsafe.Add(b, uint32(e)+12)) = v
								w = fn1332(m, e+16, 58224, v)
								b = m.M
								if w < 0 {
									ak = *(*int32)(unsafe.Add(b, _consts[11]))
									al = fn691(m, ak)
									b = m.M
									*(*int32)(unsafe.Add(b, uint32(e))) = al
									fn55(m, 65176, e)
									b = m.M
								} else {
									x = e + 16
									am = fn654(m, x)
									b = m.M
									an = fn289(m, l0, am, w)
									b = m.M
									fn92(m, x)
									b = m.M
								}
								m.g0 = e + 32
								n = n + 1
								continue
							}
							break
							break
						}
						*(*float64)(unsafe.Add(b, uint32(c)+72)) = q
						*(*float64)(unsafe.Add(b, uint32(c)+64)) = r
						y = c - -64
						ao = m.g0
						f = ao - 32
						m.g0 = f
						V = 0
						*(*int64)(unsafe.Add(b, uint32(f)+24)) = V
						*(*int64)(unsafe.Add(b, uint32(f)+16)) = V
						*(*int32)(unsafe.Add(b, uint32(f)+12)) = y
						z = fn1332(m, f+16, 58224, y)
						b = m.M
						if z < 0 {
							ap = *(*int32)(unsafe.Add(b, _consts[11]))
							aq = fn691(m, ap)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(f))) = aq
							fn55(m, 65176, f)
							b = m.M
						} else {
							B = f + 16
							ar = fn654(m, B)
							b = m.M
							as = fn289(m, l0, ar, z)
							b = m.M
							fn92(m, B)
							b = m.M
						}
						m.g0 = f + 32
						at = *(*int32)(unsafe.Add(b, uint32(l1)+8))
						*(*int32)(unsafe.Add(b, uint32(c)+52)) = at
						*(*int32)(unsafe.Add(b, uint32(c)+48)) = 4
						C = c + 48
						au = m.g0
						g = au - 32
						m.g0 = g
						W = 0
						*(*int64)(unsafe.Add(b, uint32(g)+24)) = W
						*(*int64)(unsafe.Add(b, uint32(g)+16)) = W
						*(*int32)(unsafe.Add(b, uint32(g)+12)) = C
						D = fn1332(m, g+16, 64327, C)
						b = m.M
						if D < 0 {
							av = *(*int32)(unsafe.Add(b, _consts[11]))
							aw = fn691(m, av)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(g))) = aw
							fn55(m, 65176, g)
							b = m.M
						} else {
							E = g + 16
							ax = fn654(m, E)
							b = m.M
							ay = fn289(m, l0, ax, D)
							b = m.M
							fn92(m, E)
							b = m.M
						}
						m.g0 = g + 32
					} else {
					}
					o = 0
					az = m.g0
					h = az - 32
					m.g0 = h
					X = 0
					*(*int64)(unsafe.Add(b, uint32(h)+24)) = X
					*(*int64)(unsafe.Add(b, uint32(h)+16)) = X
					*(*int32)(unsafe.Add(b, uint32(h)+12)) = o
					F = fn1332(m, h+16, 58375, o)
					b = m.M
					if F < o {
						aA = *(*int32)(unsafe.Add(b, _consts[11]))
						aB = fn691(m, aA)
						b = m.M
						*(*int32)(unsafe.Add(b, uint32(h))) = aB
						fn55(m, 65176, h)
						b = m.M
					} else {
						G = h + 16
						aC = fn654(m, G)
						b = m.M
						aD = fn289(m, l0, aC, F)
						b = m.M
						fn92(m, G)
						b = m.M
					}
					m.g0 = h + 32
					p = o
					for {
						if b2i32(p == 4) == 0 {
							H = c + 96 + p<<4
							a2 = *(*float64)(unsafe.Add(b, uint32(H)))
							*(*float64)(unsafe.Add(b, uint32(c)+32)) = a2
							a3 = *(*float64)(unsafe.Add(b, uint32(H)+8))
							*(*float64)(unsafe.Add(b, uint32(c)+40)) = a3
							I = 32
							J = c + I
							aE = m.g0
							i = aE - I
							m.g0 = i
							Y = 0
							*(*int64)(unsafe.Add(b, uint32(i)+24)) = Y
							*(*int64)(unsafe.Add(b, uint32(i)+16)) = Y
							*(*int32)(unsafe.Add(b, uint32(i)+12)) = J
							K = fn1332(m, i+16, 58224, J)
							b = m.M
							if K < 0 {
								aF = *(*int32)(unsafe.Add(b, _consts[11]))
								aG = fn691(m, aF)
								b = m.M
								*(*int32)(unsafe.Add(b, uint32(i))) = aG
								fn55(m, 65176, i)
								b = m.M
							} else {
								L = i + 16
								aH = fn654(m, L)
								b = m.M
								aI = fn289(m, l0, aH, K)
								b = m.M
								fn92(m, L)
								b = m.M
							}
							m.g0 = i + 32
							p = p + 1
							continue
						}
						break
						break
					}
					*(*float64)(unsafe.Add(b, uint32(c)+24)) = q
					*(*float64)(unsafe.Add(b, uint32(c)+16)) = r
					N = 16
					O = c + N
					aJ = m.g0
					j = aJ - 32
					m.g0 = j
					Z = 0
					*(*int64)(unsafe.Add(b, uint32(j)+24)) = Z
					*(*int64)(unsafe.Add(b, uint32(j)+16)) = Z
					*(*int32)(unsafe.Add(b, uint32(j)+12)) = O
					P = fn1332(m, j+N, 58224, O)
					b = m.M
					if P < 0 {
						aK = *(*int32)(unsafe.Add(b, _consts[11]))
						aL = fn691(m, aK)
						b = m.M
						*(*int32)(unsafe.Add(b, uint32(j))) = aL
						fn55(m, 65176, j)
						b = m.M
					} else {
						Q = j + 16
						aM = fn654(m, Q)
						b = m.M
						aN = fn289(m, l0, aM, P)
						b = m.M
						fn92(m, Q)
						b = m.M
					}
					m.g0 = j + 32
					aO = *(*int32)(unsafe.Add(b, uint32(l1)+8))
					*(*int32)(unsafe.Add(b, uint32(c)+4)) = aO
					*(*int32)(unsafe.Add(b, uint32(c))) = 4
					aP = m.g0
					k = aP - 32
					m.g0 = k
					aa = 0
					*(*int64)(unsafe.Add(b, uint32(k)+24)) = aa
					*(*int64)(unsafe.Add(b, uint32(k)+16)) = aa
					*(*int32)(unsafe.Add(b, uint32(k)+12)) = c
					R = fn1332(m, k+16, 64360, c)
					b = m.M
					if R < 0 {
						aQ = *(*int32)(unsafe.Add(b, _consts[11]))
						aR = fn691(m, aQ)
						b = m.M
						*(*int32)(unsafe.Add(b, uint32(k))) = aR
						fn55(m, 65176, k)
						b = m.M
					} else {
						S = k + 16
						aS = fn654(m, S)
						b = m.M
						aT = fn289(m, l0, aS, R)
						b = m.M
						fn92(m, S)
						b = m.M
					}
					m.g0 = k + 32
				} else {
				}
				m.g0 = c + 160
				return
			}
		}
	} else {
		m.a.A(m, int32(24419), int32(24137), int32(207), int32(24423))
		b = m.M
		wasm_trap_unreachable()
		for {
		}
	}
}
func fn2530(m *Module, l0 int32) {
	b := m.M
	var h, i, g, s, d, j, k, e, t, l, c, n, u, o, p, q int32
	var v, w, x, y, z, r, A, f int32
	var B int64
	_ = x
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	s = m.g0
	d = s - 16
	m.g0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	j = *(*int32)(unsafe.Add(b, _consts[802]))
	if j != 0 {
		goto b
	}
c:
	c = 0
d:
	if c != 0 {
		goto e
	}
	n = h
f:
	if n == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != u {
		goto h
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+36))
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if p != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[802])) = o
j:
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if q&32 == 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if y != 0 {
		goto m
	}
n:
	r = 0
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if A&32 != 0 {
		f = r
		goto a
	}
	fn24(m, c)
	b = m.M
	f = r
a:
	m.g0 = d + 16
	if 4294963201 <= uint32(f) {
		goto o
	}
p:
	return
b:
	k = d + 12
	e = j
q:
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	if i == t {
		c = e
		goto d
	}
	if k != 0 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if l != 0 {
		e = l
		goto q
	}
	goto c
r:
	*(*int32)(unsafe.Add(b, uint32(k))) = e
	goto s
e:
	n = g
	goto f
g:
	f = -28
	goto a
h:
	f = -28
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(p)+36)) = o
	goto j
k:
	v = *(*int32)(unsafe.Add(b, uint32(c)+32))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	B = *(*int64)(unsafe.Add(b, uint32(c)+24))
	x = m.a.N(m, i, g, v, q, w, B)
	b = m.M
	goto l
m:
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	fn24(m, z)
	b = m.M
	goto n
o:
	*(*int32)(unsafe.Add(b, _consts[11])) = 0 - f
	goto p
}
func fn2531(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var U, d, V, W, y, X, o, Y, Z, aa, p, k, ab, l, c, z int32
	var ac, ad, ae, q, n, B, r, af, s, ag, C, ah, D, ai, E, F int32
	var aj, f, G, ak, al, H, am, an, ao, ap, e, t, aq, ar, as, at int32
	var i, I, u, au, av, J, j, v, w, aw, ax, K, L, ay, az, g int32
	var N, aA, aB, O, aC, aD, x, aE, h, P, aF, aG, Q, aH, aI int32
	var aJ, aK, aL, aM float64
	var R, S, T int64
	_, _, _, _ = ac, an, aD, aI
	U = m.g0
	d = U - 128
	m.g0 = d
	if l0 != 0 {
		goto i
	}
	m.a.A(m, int32(24419), int32(24137), int32(146), int32(5471))
	b = m.M
	wasm_trap_unreachable()
	for {
	}
j:
	m.a.A(m, int32(19535), int32(24137), int32(148), int32(5471))
	b = m.M
	wasm_trap_unreachable()
	for {
	}
k:
	m.a.A(m, int32(4954), int32(24137), int32(147), int32(5471))
	b = m.M
	wasm_trap_unreachable()
	for {
	}
i:
	if l1 == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if V == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if W != 0 {
		goto l
	}
m:
	X = fn1256(m, l1)
	b = m.M
	if X == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(b, uint32(o)+76))
	if Y < 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(b, uint32(o)+60))
	p = aa
o:
	if p < 0 {
		goto p
	}
	k = p
q:
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if ab&-2 == 6 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	C = ag
s:
	if C != 0 {
		goto t
	}
u:
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+17)))
	if ah != 1 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if D == 0 {
		goto d
	}
	fn491(m, D)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = 0
d:
	ai = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if ai == 0 {
		goto c
	}
v:
	aJ = *(*float64)(unsafe.Add(b, uint32(l1)+32))
	aK = *(*float64)(unsafe.Add(b, uint32(l2)))
	aL = *(*float64)(unsafe.Add(b, uint32(l2)+8))
	aM = *(*float64)(unsafe.Add(b, uint32(l1)+40))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = f64_sub(aL, aM)
	*(*float64)(unsafe.Add(b, uint32(d)+16)) = f64_sub(aK, aJ)
	E = 16
	F = d + E
	aj = m.g0
	f = aj - 32
	m.g0 = f
	R = 0
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = R
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = R
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = F
	G = fn1332(m, f+E, 67769, F)
	b = m.M
	if G < 0 {
		goto w
	}
	H = f + 16
	am = fn654(m, H)
	b = m.M
	an = fn289(m, l0, am, G)
	b = m.M
	fn92(m, H)
	b = m.M
x:
	m.g0 = f + 32
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if ao == 1 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = ay
	az = m.g0
	g = az - 32
	m.g0 = g
	S = 0
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = S
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = S
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	N = fn1332(m, g+16, 73419, d)
	b = m.M
	if N < 0 {
		goto z
	}
	O = g + 16
	aC = fn654(m, O)
	b = m.M
	aD = fn289(m, l0, aC, N)
	b = m.M
	fn92(m, O)
	b = m.M
A:
	m.g0 = g + 32
B:
	x = 0
	aE = m.g0
	h = aE - 32
	m.g0 = h
	T = 0
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = T
	*(*int64)(unsafe.Add(b, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = x
	P = fn1332(m, h+16, 71292, x)
	b = m.M
	if P < x {
		goto C
	}
	Q = h + 16
	aH = fn654(m, Q)
	b = m.M
	aI = fn289(m, l0, aH, P)
	b = m.M
	fn92(m, Q)
	b = m.M
D:
	m.g0 = h + 32
c:
	m.g0 = d + 128
	return
l:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	if y == 403 {
		goto v
	}
	m.t0[y].(func(*Module, int32))(m, l1)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l1)+76)) = 0
	*(*int64)(unsafe.Add(b, uint32(l1)+68)) = 0
	goto m
n:
	Z = *(*int32)(unsafe.Add(b, uint32(o)+60))
	p = Z
	goto o
p:
	*(*int32)(unsafe.Add(b, _consts[11])) = 8
	k = -1
	goto q
r:
	fn1510(m, k, d+32)
	b = m.M
	l = *(*int32)(unsafe.Add(b, uint32(d)+56))
	*(*int32)(unsafe.Add(b, uint32(l1)+72)) = l
	if 2147483647 <= uint32(l) {
		goto E
	}
	c = fn77(m, 40)
	b = m.M
	z = m.a.M(m, l, int32(1), int32(2), k, int64(0), c+8, c)
	b = m.M
	if 0 <= z {
		goto F
	}
	fn24(m, c)
	b = m.M
	q = z
G:
	if q == -63 {
		goto H
	}
	n = q
I:
	if 4294963201 <= uint32(n) {
		goto J
	}
	B = n
K:
	r = B
L:
	af = 1
	*(*uint8)(unsafe.Add(b, uint32(l1)+16)) = uint8(af)
	if r != -1 {
		goto M
	}
	s = 0
N:
	*(*int32)(unsafe.Add(b, uint32(l1)+68)) = s
	C = s
	goto s
E:
	*(*int32)(unsafe.Add(b, _consts[11])) = 48
	r = -1
	goto L
O:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	ac = 181240
	ad = *(*int32)(unsafe.Add(b, _consts[802]))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = ad
	*(*int32)(unsafe.Add(b, _consts[802])) = c
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	q = ae
	goto G
F:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	goto O
H:
	n = -63
	goto I
J:
	*(*int32)(unsafe.Add(b, _consts[11])) = 0 - n
	B = -1
	goto K
M:
	s = r
	goto N
t:
	*(*int32)(unsafe.Add(b, uint32(l1)+76)) = 403
	goto u
w:
	ak = *(*int32)(unsafe.Add(b, _consts[11]))
	al = fn691(m, ak)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f))) = al
	fn55(m, 65176, f)
	b = m.M
	goto x
y:
	ap = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	e = ap
a:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if t == 0 {
		goto B
	}
	aq = fn256(m, e, 27775, 5)
	b = m.M
	if aq == 0 {
		goto b
	}
	ar = fn256(m, e, 26692, 7)
	b = m.M
	if ar == 0 {
		goto b
	}
	as = fn256(m, e, 28135, 5)
	b = m.M
	if as == 0 {
		goto b
	}
	at = fn256(m, e, 26561, 9)
	b = m.M
	if at != 0 {
		goto P
	}
b:
	i = e
	I = t
Q:
	u = I & 255
	switch u - 10 {
	case 0:
		goto e
	case 1, 2:
		goto R
	case 3:
		goto S
	default:
	}
	if u == 0 {
		goto e
	}
R:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	i = i + 1
	I = au
	goto Q
P:
	j = e
	v = t
T:
	w = v & 255
	switch w - 10 {
	case 0:
		goto f
	case 1, 2:
		goto U
	case 3:
		goto V
	default:
	}
	if w == 0 {
		goto f
	}
U:
	fn101(m, l0, i32_extend8_s(v))
	b = m.M
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(j)+1)))
	j = j + 1
	v = aw
	goto T
g:
	e = i + J
	goto a
e:
	J = b2i32(u != 0)
	goto g
S:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if av != 10 {
		J = 1
		goto g
	}
	e = i + 2
	goto a
h:
	fn101(m, l0, 10)
	b = m.M
	e = j + L
	goto a
f:
	L = b2i32(w != 0)
	goto h
V:
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(j)+1)))
	if ax == 10 {
		goto W
	}
	K = 1
X:
	L = K
	goto h
W:
	K = 2
	goto X
z:
	aA = *(*int32)(unsafe.Add(b, _consts[11]))
	aB = fn691(m, aA)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g))) = aB
	fn55(m, 65176, g)
	b = m.M
	goto A
C:
	aF = *(*int32)(unsafe.Add(b, _consts[11]))
	aG = fn691(m, aF)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(h))) = aG
	fn55(m, 65176, h)
	b = m.M
	goto D
}
func fn2532(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var Z, l, v, aa, ab, n, ac, c, w, ad, ae, x, af, ag, o, ah int32
	var d, y, ai, aj, z, ak, al, p, am, e, B, an, ao, C, ap, aq int32
	var q, ar, f, D, as, at, E, au, av, r, aw, g, F, ax, ay, G int32
	var az, aA, s, aB, h, H, aC, aD, I, aE, aF, aG, aH, i, J, aI int32
	var aJ, K, aK, aL, t, aM, j, L, aN, aO, N, aP, aQ, u, aR, k int32
	var O, aS, aT, P, aU, aV int32
	var Q, R, S, T, U, V, W, X, Y int64
	_, _, _, _, _, _, _, _, _ = ag, al, aq, av, aA, aF, aL, aQ, aV
	Z = m.g0
	l = Z - 16
	m.g0 = l
	if l0 != 0 {
		v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if v == 0 {
			m.a.A(m, int32(15026), int32(24137), int32(115), int32(14079))
			b = m.M
			wasm_trap_unreachable()
			for {
			}
		} else {
			if l1 == 0 {
				m.a.A(m, int32(4954), int32(24137), int32(116), int32(14079))
				b = m.M
				wasm_trap_unreachable()
				for {
				}
			} else {
				aa = *(*int32)(unsafe.Add(b, uint32(l1)+8))
				if aa == 0 {
					m.a.A(m, int32(19535), int32(24137), int32(117), int32(14079))
					b = m.M
					wasm_trap_unreachable()
					for {
					}
				} else {
					ab = *(*int32)(unsafe.Add(b, uint32(v)+8))
					if ab == 0 {
						m.a.A(m, int32(13707), int32(24137), int32(119), int32(14079))
						b = m.M
						wasm_trap_unreachable()
						for {
						}
					} else {
						n = 0
						ac = m.g0
						c = ac - 32
						m.g0 = c
						Q = 0
						*(*int64)(unsafe.Add(b, uint32(c)+24)) = Q
						*(*int64)(unsafe.Add(b, uint32(c)+16)) = Q
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
						w = fn1332(m, c+16, 60096, n)
						b = m.M
						if w < n {
							ad = *(*int32)(unsafe.Add(b, _consts[11]))
							ae = fn691(m, ad)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(c))) = ae
							fn55(m, 65176, c)
							b = m.M
						} else {
							x = c + 16
							af = fn654(m, x)
							b = m.M
							ag = fn289(m, l0, af, w)
							b = m.M
							fn92(m, x)
							b = m.M
						}
						m.g0 = c + 32
						o = 0
						ah = m.g0
						d = ah - 32
						m.g0 = d
						R = 0
						*(*int64)(unsafe.Add(b, uint32(d)+24)) = R
						*(*int64)(unsafe.Add(b, uint32(d)+16)) = R
						*(*int32)(unsafe.Add(b, uint32(d)+12)) = o
						y = fn1332(m, d+16, 60105, o)
						b = m.M
						if y < o {
							ai = *(*int32)(unsafe.Add(b, _consts[11]))
							aj = fn691(m, ai)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(d))) = aj
							fn55(m, 65176, d)
							b = m.M
						} else {
							z = d + 16
							ak = fn654(m, z)
							b = m.M
							al = fn289(m, l0, ak, y)
							b = m.M
							fn92(m, z)
							b = m.M
						}
						m.g0 = d + 32
						p = 0
						am = m.g0
						e = am - 32
						m.g0 = e
						S = 0
						*(*int64)(unsafe.Add(b, uint32(e)+24)) = S
						*(*int64)(unsafe.Add(b, uint32(e)+16)) = S
						*(*int32)(unsafe.Add(b, uint32(e)+12)) = p
						B = fn1332(m, e+16, 60071, p)
						b = m.M
						if B < p {
							an = *(*int32)(unsafe.Add(b, _consts[11]))
							ao = fn691(m, an)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(e))) = ao
							fn55(m, 65176, e)
							b = m.M
						} else {
							C = e + 16
							ap = fn654(m, C)
							b = m.M
							aq = fn289(m, l0, ap, B)
							b = m.M
							fn92(m, C)
							b = m.M
						}
						m.g0 = e + 32
						q = 0
						ar = m.g0
						f = ar - 32
						m.g0 = f
						T = 0
						*(*int64)(unsafe.Add(b, uint32(f)+24)) = T
						*(*int64)(unsafe.Add(b, uint32(f)+16)) = T
						*(*int32)(unsafe.Add(b, uint32(f)+12)) = q
						D = fn1332(m, f+16, 76665, q)
						b = m.M
						if D < q {
							as = *(*int32)(unsafe.Add(b, _consts[11]))
							at = fn691(m, as)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(f))) = at
							fn55(m, 65176, f)
							b = m.M
						} else {
							E = f + 16
							au = fn654(m, E)
							b = m.M
							av = fn289(m, l0, au, D)
							b = m.M
							fn92(m, E)
							b = m.M
						}
						m.g0 = f + 32
						r = 0
						aw = m.g0
						g = aw - 32
						m.g0 = g
						U = 0
						*(*int64)(unsafe.Add(b, uint32(g)+24)) = U
						*(*int64)(unsafe.Add(b, uint32(g)+16)) = U
						*(*int32)(unsafe.Add(b, uint32(g)+12)) = r
						F = fn1332(m, g+16, 77023, r)
						b = m.M
						if F < r {
							ax = *(*int32)(unsafe.Add(b, _consts[11]))
							ay = fn691(m, ax)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(g))) = ay
							fn55(m, 65176, g)
							b = m.M
						} else {
							G = g + 16
							az = fn654(m, G)
							b = m.M
							aA = fn289(m, l0, az, F)
							b = m.M
							fn92(m, G)
							b = m.M
						}
						m.g0 = g + 32
						s = 0
						aB = m.g0
						h = aB - 32
						m.g0 = h
						V = 0
						*(*int64)(unsafe.Add(b, uint32(h)+24)) = V
						*(*int64)(unsafe.Add(b, uint32(h)+16)) = V
						*(*int32)(unsafe.Add(b, uint32(h)+12)) = s
						H = fn1332(m, h+16, 59082, s)
						b = m.M
						if H < s {
							aC = *(*int32)(unsafe.Add(b, _consts[11]))
							aD = fn691(m, aC)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(h))) = aD
							fn55(m, 65176, h)
							b = m.M
						} else {
							I = h + 16
							aE = fn654(m, I)
							b = m.M
							aF = fn289(m, l0, aE, H)
							b = m.M
							fn92(m, I)
							b = m.M
						}
						m.g0 = h + 32
						aG = *(*int32)(unsafe.Add(b, uint32(l1)+8))
						*(*int32)(unsafe.Add(b, uint32(l))) = aG
						aH = m.g0
						i = aH - 32
						m.g0 = i
						W = 0
						*(*int64)(unsafe.Add(b, uint32(i)+24)) = W
						*(*int64)(unsafe.Add(b, uint32(i)+16)) = W
						*(*int32)(unsafe.Add(b, uint32(i)+12)) = l
						J = fn1332(m, i+16, 59043, l)
						b = m.M
						if J < 0 {
							aI = *(*int32)(unsafe.Add(b, _consts[11]))
							aJ = fn691(m, aI)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(i))) = aJ
							fn55(m, 65176, i)
							b = m.M
						} else {
							K = i + 16
							aK = fn654(m, K)
							b = m.M
							aL = fn289(m, l0, aK, J)
							b = m.M
							fn92(m, K)
							b = m.M
						}
						m.g0 = i + 32
						t = 0
						aM = m.g0
						j = aM - 32
						m.g0 = j
						X = 0
						*(*int64)(unsafe.Add(b, uint32(j)+24)) = X
						*(*int64)(unsafe.Add(b, uint32(j)+16)) = X
						*(*int32)(unsafe.Add(b, uint32(j)+12)) = t
						L = fn1332(m, j+16, 59084, t)
						b = m.M
						if L < t {
							aN = *(*int32)(unsafe.Add(b, _consts[11]))
							aO = fn691(m, aN)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(j))) = aO
							fn55(m, 65176, j)
							b = m.M
						} else {
							N = j + 16
							aP = fn654(m, N)
							b = m.M
							aQ = fn289(m, l0, aP, L)
							b = m.M
							fn92(m, N)
							b = m.M
						}
						m.g0 = j + 32
						u = 0
						aR = m.g0
						k = aR - 32
						m.g0 = k
						Y = 0
						*(*int64)(unsafe.Add(b, uint32(k)+24)) = Y
						*(*int64)(unsafe.Add(b, uint32(k)+16)) = Y
						*(*int32)(unsafe.Add(b, uint32(k)+12)) = u
						O = fn1332(m, k+16, 60068, u)
						b = m.M
						if O < u {
							aS = *(*int32)(unsafe.Add(b, _consts[11]))
							aT = fn691(m, aS)
							b = m.M
							*(*int32)(unsafe.Add(b, uint32(k))) = aT
							fn55(m, 65176, k)
							b = m.M
						} else {
							P = k + 16
							aU = fn654(m, P)
							b = m.M
							aV = fn289(m, l0, aU, O)
							b = m.M
							fn92(m, P)
							b = m.M
						}
						m.g0 = k + 32
						m.g0 = l + 16
						return
					}
				}
			}
		}
	} else {
		m.a.A(m, int32(24419), int32(24137), int32(114), int32(14079))
		b = m.M
		wasm_trap_unreachable()
		for {
		}
	}
}
func fn2533(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var t, c, j, g, k, u, d, l, v, w, n, x, y, z, e, o int32
	var B, C, p, D, E int32
	var f, q int64
	var r, s, h, i float64
	_, _ = y, E
	t = m.g0
	c = t - 160
	m.g0 = c
	if l0 != 0 {
		if l1 == 0 {
			m.a.A(m, int32(4954), int32(24137), int32(93), int32(16564))
			b = m.M
			wasm_trap_unreachable()
			for {
			}
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
			if j == 0 {
				m.a.A(m, int32(19535), int32(24137), int32(94), int32(16564))
				b = m.M
				wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(b, uint32(c)+156)) = j
				g = 0
				*(*int32)(unsafe.Add(b, uint32(c)+152)) = g
				*(*int64)(unsafe.Add(b, uint32(c)+144)) = 21474836480
				f = 0
				*(*int64)(unsafe.Add(b, uint32(c)+136)) = f
				*(*int64)(unsafe.Add(b, uint32(c)+128)) = f
				*(*int64)(unsafe.Add(b, uint32(c)+120)) = f
				*(*int32)(unsafe.Add(b, uint32(c)+112)) = g
				*(*int64)(unsafe.Add(b, uint32(c)+104)) = -4294967295
				*(*int64)(unsafe.Add(b, uint32(c)+96)) = -4294967296
				*(*int64)(unsafe.Add(b, uint32(c)+88)) = f
				*(*int64)(unsafe.Add(b, uint32(c)+80)) = 21474836482
				k = c + 80
				u = m.g0
				d = u - 32
				m.g0 = d
				*(*int64)(unsafe.Add(b, uint32(d)+24)) = f
				*(*int64)(unsafe.Add(b, uint32(d)+16)) = f
				*(*int32)(unsafe.Add(b, uint32(d)+12)) = k
				l = fn1332(m, d+16, 64867, k)
				b = m.M
				if l < g {
					v = *(*int32)(unsafe.Add(b, _consts[11]))
					w = fn691(m, v)
					b = m.M
					*(*int32)(unsafe.Add(b, uint32(d))) = w
					fn55(m, 65176, d)
					b = m.M
				} else {
					n = d + 16
					x = fn654(m, n)
					b = m.M
					y = fn289(m, l0, x, l)
					b = m.M
					fn92(m, n)
					b = m.M
				}
				m.g0 = d + 32
				r = *(*float64)(unsafe.Add(b, uint32(l2)+24))
				s = *(*float64)(unsafe.Add(b, uint32(l2)+16))
				h = *(*float64)(unsafe.Add(b, uint32(l2)))
				i = *(*float64)(unsafe.Add(b, uint32(l2)+8))
				*(*float64)(unsafe.Add(b, uint32(c)+72)) = i
				*(*float64)(unsafe.Add(b, uint32(c - -64))) = h
				*(*float64)(unsafe.Add(b, uint32(c)+56)) = i
				*(*float64)(unsafe.Add(b, uint32(c)+48)) = s
				*(*float64)(unsafe.Add(b, uint32(c)+40)) = r
				*(*float64)(unsafe.Add(b, uint32(c)+32)) = s
				*(*float64)(unsafe.Add(b, uint32(c)+24)) = r
				*(*float64)(unsafe.Add(b, uint32(c)+16)) = h
				*(*float64)(unsafe.Add(b, uint32(c)+8)) = i
				*(*float64)(unsafe.Add(b, uint32(c))) = h
				z = m.g0
				e = z - 32
				m.g0 = e
				q = 0
				*(*int64)(unsafe.Add(b, uint32(e)+24)) = q
				*(*int64)(unsafe.Add(b, uint32(e)+16)) = q
				*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
				o = fn1332(m, e+16, 70244, c)
				b = m.M
				if o < 0 {
					B = *(*int32)(unsafe.Add(b, _consts[11]))
					C = fn691(m, B)
					b = m.M
					*(*int32)(unsafe.Add(b, uint32(e))) = C
					fn55(m, 65176, e)
					b = m.M
				} else {
					p = e + 16
					D = fn654(m, p)
					b = m.M
					E = fn289(m, l0, D, o)
					b = m.M
					fn92(m, p)
					b = m.M
				}
				m.g0 = e + 32
				m.g0 = c + 160
				return
			}
		}
	} else {
		m.a.A(m, int32(24419), int32(24137), int32(92), int32(16564))
		b = m.M
		wasm_trap_unreachable()
		for {
		}
	}
}
func fn2534(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var F, c, G, k, H, I, l, J, K, L, n, N, d, o, O, P int32
	var p, Q, R, S, q, r, T, e, s, U, V, t, W, X, Y, f int32
	var u, Z, aa, v, ab, ac, w, ad, ae int32
	var x, y, z, B, g, h, i, j float64
	var C, D, E int64
	_, _, _, _, _, _ = I, K, R, X, ac, ae
	F = m.g0
	c = F - 96
	m.g0 = c
	if l0 != 0 {
		if l1 == 0 {
			m.a.A(m, int32(4954), int32(24137), int32(49), int32(15979))
			b = m.M
			wasm_trap_unreachable()
			for {
			}
		} else {
			G = *(*int32)(unsafe.Add(b, uint32(l1)+8))
			if G == 0 {
				m.a.A(m, int32(19535), int32(24137), int32(50), int32(15979))
				b = m.M
				wasm_trap_unreachable()
				for {
				}
			} else {
				x = *(*float64)(unsafe.Add(b, uint32(l2)+8))
				y = *(*float64)(unsafe.Add(b, uint32(l2)+24))
				z = *(*float64)(unsafe.Add(b, uint32(l2)+16))
				B = *(*float64)(unsafe.Add(b, uint32(l2)))
				g = f64_sub(z, B)
				h = f64_mul(f64_sub(f64_add(z, B), g), float64(0.5))
				k = 57517
				H = fn63(m, k)
				b = m.M
				I = fn289(m, l0, k, H)
				b = m.M
				l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
				J = fn63(m, l)
				b = m.M
				K = fn289(m, l0, l, J)
				b = m.M
				i = f64_sub(y, x)
				j = f64_mul(f64_add(f64_add(y, x), i), float64(-0.5))
				L = *(*int32)(unsafe.Add(b, uint32(l0)+360))
				if L != 0 {
					*(*float64)(unsafe.Add(b, uint32(c)+88)) = j
					*(*float64)(unsafe.Add(b, uint32(c)+80)) = h
					*(*float64)(unsafe.Add(b, uint32(c)+72)) = g
					*(*float64)(unsafe.Add(b, uint32(c)+64)) = i
					n = c - -64
					N = m.g0
					d = N - 32
					m.g0 = d
					C = 0
					*(*int64)(unsafe.Add(b, uint32(d)+24)) = C
					*(*int64)(unsafe.Add(b, uint32(d)+16)) = C
					*(*int32)(unsafe.Add(b, uint32(d)+12)) = n
					o = fn1332(m, d+16, 56296, n)
					b = m.M
					if o < 0 {
						O = *(*int32)(unsafe.Add(b, _consts[11]))
						P = fn691(m, O)
						b = m.M
						*(*int32)(unsafe.Add(b, uint32(d))) = P
						fn55(m, 65176, d)
						b = m.M
					} else {
						p = d + 16
						Q = fn654(m, p)
						b = m.M
						R = fn289(m, l0, Q, o)
						b = m.M
						fn92(m, p)
						b = m.M
					}
					m.g0 = d + 32
					S = *(*int32)(unsafe.Add(b, uint32(l0)+360))
					*(*float64)(unsafe.Add(b, uint32(c)+48)) = j
					*(*float64)(unsafe.Add(b, uint32(c)+40)) = h
					*(*int32)(unsafe.Add(b, uint32(c)+32)) = S
					q = 32
					r = c + q
					T = m.g0
					e = T - q
					m.g0 = e
					D = 0
					*(*int64)(unsafe.Add(b, uint32(e)+24)) = D
					*(*int64)(unsafe.Add(b, uint32(e)+16)) = D
					*(*int32)(unsafe.Add(b, uint32(e)+12)) = r
					s = fn1332(m, e+16, 57745, r)
					b = m.M
					if s < 0 {
						U = *(*int32)(unsafe.Add(b, _consts[11]))
						V = fn691(m, U)
						b = m.M
						*(*int32)(unsafe.Add(b, uint32(e))) = V
						fn55(m, 65176, e)
						b = m.M
					} else {
						t = e + 16
						W = fn654(m, t)
						b = m.M
						X = fn289(m, l0, W, s)
						b = m.M
						fn92(m, t)
						b = m.M
					}
					m.g0 = e + 32
				} else {
					*(*float64)(unsafe.Add(b, uint32(c)+24)) = j
					*(*float64)(unsafe.Add(b, uint32(c)+16)) = h
					*(*float64)(unsafe.Add(b, uint32(c)+8)) = i
					*(*float64)(unsafe.Add(b, uint32(c))) = g
					Y = m.g0
					f = Y - 32
					m.g0 = f
					E = 0
					*(*int64)(unsafe.Add(b, uint32(f)+24)) = E
					*(*int64)(unsafe.Add(b, uint32(f)+16)) = E
					*(*int32)(unsafe.Add(b, uint32(f)+12)) = c
					u = fn1332(m, f+16, 56217, c)
					b = m.M
					if u < 0 {
						Z = *(*int32)(unsafe.Add(b, _consts[11]))
						aa = fn691(m, Z)
						b = m.M
						*(*int32)(unsafe.Add(b, uint32(f))) = aa
						fn55(m, 65176, f)
						b = m.M
					} else {
						v = f + 16
						ab = fn654(m, v)
						b = m.M
						ac = fn289(m, l0, ab, u)
						b = m.M
						fn92(m, v)
						b = m.M
					}
					m.g0 = f + 32
				}
				w = 75995
				ad = fn63(m, w)
				b = m.M
				ae = fn289(m, l0, w, ad)
				b = m.M
				m.g0 = c + 96
				return
			}
		}
	} else {
		m.a.A(m, int32(24419), int32(24137), int32(48), int32(15979))
		b = m.M
		wasm_trap_unreachable()
		for {
		}
	}
}
func fn2535(m *Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, c, i, b, e, j, k, f, l, n int32
	var g int64
	_ = n
	h = m.g0
	d = 16
	c = h - d
	m.g0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	i = m.g0
	b = i - 32
	m.g0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = fn1332(m, b+d, 65000, c)
	a = m.M
	if e < 0 {
		j = *(*int32)(unsafe.Add(a, _consts[11]))
		k = fn691(m, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		fn55(m, 65176, b)
		a = m.M
	} else {
		f = b + 16
		l = fn654(m, f)
		a = m.M
		n = fn289(m, l0, l, e)
		a = m.M
		fn92(m, f)
		a = m.M
	}
	m.g0 = b + 32
	m.g0 = c + 16
	return
}
func fn2536(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, q, U, V, W, r, X, l, s, n, Y, o, t, u, v int32
	var Z, c, w, aa, ab, x, ac, ad, i, y, ae, af, z, ag, d, A int32
	var ah, ai, B, aj, ak, al, C, am, e, D, an, ao, E, ap, aq, ar int32
	var F, G, as, f, H, at, au, I, av, aw, ax, g, J, ay, az, K int32
	var aA, aB, L, aC, N, aD, h, O, aE, aF, P, aG, aH int32
	var Q, R, j, k, S, p int64
	var aI, aJ, aK, aL, aM, aN, aO float64
	_, _, _, _, _, _, _, _ = V, ad, af, ak, aq, aw, aB, aH
	T = m.g0
	b = T - 192
	m.g0 = b
	q = 71357
	U = fn63(m, q)
	a = m.M
	V = fn289(m, l0, q, U)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[803]))
	*(*int32)(unsafe.Add(a, _consts[804])) = W - 6
	r = b + 152
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = X + 16
	s = 40
	n = r
	for {
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Y)
		o = 1
		t = s - o
		if t != 0 {
			l = l + o
			s = t
			n = n + o
			continue
		}
		break
		break
	}
	u = fn444(m, r, float32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 19373
	v = b + 144
	Z = m.g0
	c = Z - 32
	m.g0 = c
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	w = fn1332(m, c+16, 78744, v)
	a = m.M
	if w < 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[11]))
		ab = fn691(m, aa)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = ab
		fn55(m, 65176, c)
		a = m.M
	} else {
		x = c + 16
		ac = fn654(m, x)
		a = m.M
		ad = fn289(m, l0, ac, w)
		a = m.M
		fn92(m, x)
		a = m.M
	}
	m.g0 = c + 32
	i = 0
	for {
		if l2 == i {
			break
		}
		L = l1 + i<<4
		aK = *(*float64)(unsafe.Add(a, uint32(L)))
		aL = *(*float64)(unsafe.Add(a, uint32(L)+8))
		aM = *(*float64)(unsafe.Add(a, uint32(l0)+504))
		aN = *(*float64)(unsafe.Add(a, uint32(l0)+512))
		aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aO = *(*float64)(unsafe.Add(a, uint32(aC)+160))
		*(*float64)(unsafe.Add(a, uint32(b)+136)) = aO
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
		*(*float64)(unsafe.Add(a, uint32(b)+120)) = f64_add(aL, aN)
		*(*float64)(unsafe.Add(a, uint32(b)+112)) = f64_add(aK, aM)
		N = b + 112
		aD = m.g0
		h = aD - 32
		m.g0 = h
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = p
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = p
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
		O = fn1332(m, h+16, 70046, N)
		a = m.M
		if O < 0 {
			aE = *(*int32)(unsafe.Add(a, _consts[11]))
			aF = fn691(m, aE)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(h))) = aF
			fn55(m, 65176, h)
			a = m.M
		} else {
			P = h + 16
			aG = fn654(m, P)
			a = m.M
			aH = fn289(m, l0, aG, O)
			a = m.M
			fn92(m, P)
			a = m.M
		}
		m.g0 = h + 32
		i = i + 1
		continue
		break
	}
	y = 76972
	ae = fn63(m, y)
	a = m.M
	af = fn289(m, l0, y, ae)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(l0)+488))
	aJ = *(*float64)(unsafe.Add(a, uint32(l0)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = aI
	z = b + 80
	ag = m.g0
	d = ag - 32
	m.g0 = d
	R = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	A = fn1332(m, d+16, 75833, z)
	a = m.M
	if A < 0 {
		ah = *(*int32)(unsafe.Add(a, _consts[11]))
		ai = fn691(m, ah)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = ai
		fn55(m, 65176, d)
		a = m.M
	} else {
		B = d + 16
		aj = fn654(m, B)
		a = m.M
		ak = fn289(m, l0, aj, A)
		a = m.M
		fn92(m, B)
		a = m.M
	}
	m.g0 = d + 32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*float64)(unsafe.Add(a, uint32(b - -64))) = f64_promote_f32(f32_convert_i32_s(al))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	C = b + 48
	am = m.g0
	e = am - 32
	m.g0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	D = fn1332(m, e+16, 75797, C)
	a = m.M
	if D < 0 {
		an = *(*int32)(unsafe.Add(a, _consts[11]))
		ao = fn691(m, an)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e))) = ao
		fn55(m, 65176, e)
		a = m.M
	} else {
		E = e + 16
		ap = fn654(m, E)
		a = m.M
		aq = fn289(m, l0, ap, D)
		a = m.M
		fn92(m, E)
		a = m.M
	}
	m.g0 = e + 32
	ar = *(*int32)(unsafe.Add(a, _consts[804]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	F = 16
	G = b + F
	as = m.g0
	f = as - 32
	m.g0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	H = fn1332(m, f+F, 75956, G)
	a = m.M
	if H < 0 {
		at = *(*int32)(unsafe.Add(a, _consts[11]))
		au = fn691(m, at)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(f))) = au
		fn55(m, 65176, f)
		a = m.M
	} else {
		I = f + 16
		av = fn654(m, I)
		a = m.M
		aw = fn289(m, l0, av, H)
		a = m.M
		fn92(m, I)
		a = m.M
	}
	m.g0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	ax = m.g0
	g = ax - 32
	m.g0 = g
	S = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	J = fn1332(m, g+16, 58830, b)
	a = m.M
	if J < 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[11]))
		az = fn691(m, ay)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = az
		fn55(m, 65176, g)
		a = m.M
	} else {
		K = g + 16
		aA = fn654(m, K)
		a = m.M
		aB = fn289(m, l0, aA, J)
		a = m.M
		fn92(m, K)
		a = m.M
	}
	m.g0 = g + 32
	fn24(m, u)
	a = m.M
	m.g0 = b + 192
	return
}
func fn2537(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, r, S, T, U, s, V, n, t, o, W, p, u, v, i int32
	var j, X, q, Y, c, Z, aa, ab, ac, ad, ae, w, x, af, d, y int32
	var ag, ah, z, ai, aj, A, ak, e, B, al, am, C, an, ao, ap, D int32
	var aq, f, E, ar, as, F, at, au, av, G, H, aw, g, I, ax, ay int32
	var J, az, aA, aB, h, K, aC, aD, L, aE, aF, aG, aH int32
	var N, O, P, k, l, Q int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT float64
	_, _, _, _, _, _ = T, aj, ao, au, aA, aF
	R = m.g0
	b = R - 256
	m.g0 = b
	r = 66365
	S = fn63(m, r)
	a = m.M
	T = fn289(m, l0, r, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[803]))
	*(*int32)(unsafe.Add(a, _consts[804])) = U - 4
	s = b + 200
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = V + 56
	t = 40
	o = s
b:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(W)
	p = 1
	u = t - p
	if u != 0 {
		n = n + p
		t = u
		o = o + p
		goto b
	}
	v = fn444(m, s, float32(0))
	a = m.M
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 19387
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l2 + 2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	fn115(m, b+240, 78744, b+192)
	a = m.M
	i = 0
a:
	if l2 != i {
		goto c
	}
	c = b + 240
	Z = fn40(m, c)
	a = m.M
	if Z != 0 {
		goto d
	}
e:
	fn1932(m, c)
	a = m.M
f:
	ab = fn40(m, c)
	a = m.M
	if ab != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
h:
	ad = fn40(m, c)
	a = m.M
	if ad != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ae
j:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	x = b + 112
	af = m.g0
	d = af - 32
	m.g0 = d
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	y = fn1332(m, d+16, 76966, x)
	a = m.M
	if y < 0 {
		goto k
	}
	z = d + 16
	ai = fn654(m, z)
	a = m.M
	aj = fn289(m, l0, ai, y)
	a = m.M
	fn92(m, z)
	a = m.M
l:
	m.g0 = d + 32
	aS = *(*float64)(unsafe.Add(a, uint32(l0)+488))
	aT = *(*float64)(unsafe.Add(a, uint32(l0)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = aS
	A = b + 80
	ak = m.g0
	e = ak - 32
	m.g0 = e
	P = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	B = fn1332(m, e+16, 75833, A)
	a = m.M
	if B < 0 {
		goto m
	}
	C = e + 16
	an = fn654(m, C)
	a = m.M
	ao = fn289(m, l0, an, B)
	a = m.M
	fn92(m, C)
	a = m.M
n:
	m.g0 = e + 32
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*float64)(unsafe.Add(a, uint32(b - -64))) = f64_promote_f32(f32_convert_i32_s(ap))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	D = b + 48
	aq = m.g0
	f = aq - 32
	m.g0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	E = fn1332(m, f+16, 75797, D)
	a = m.M
	if E < 0 {
		goto o
	}
	F = f + 16
	at = fn654(m, F)
	a = m.M
	au = fn289(m, l0, at, E)
	a = m.M
	fn92(m, F)
	a = m.M
p:
	m.g0 = f + 32
	av = *(*int32)(unsafe.Add(a, _consts[804]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av - 2
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	G = 16
	H = b + G
	aw = m.g0
	g = aw - 32
	m.g0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	I = fn1332(m, g+G, 75956, H)
	a = m.M
	if I < 0 {
		goto q
	}
	J = g + 16
	az = fn654(m, J)
	a = m.M
	aA = fn289(m, l0, az, I)
	a = m.M
	fn92(m, J)
	a = m.M
r:
	m.g0 = g + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	aB = m.g0
	h = aB - 32
	m.g0 = h
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	K = fn1332(m, h+16, 58830, b)
	a = m.M
	if K < 0 {
		goto s
	}
	L = h + 16
	aE = fn654(m, L)
	a = m.M
	aF = fn289(m, l0, aE, K)
	a = m.M
	fn92(m, L)
	a = m.M
t:
	m.g0 = h + 32
	fn24(m, v)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aG == 255 {
		goto u
	}
v:
	m.g0 = b + 256
	return
c:
	j = l1 + i<<4
	aI = *(*float64)(unsafe.Add(a, uint32(j)))
	aJ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+504))
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+512))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*float64)(unsafe.Add(a, uint32(X)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = f64_add(aJ, aL)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f64_add(aI, aK)
	fn115(m, b+240, 70046, b+160)
	a = m.M
	q = i + 1
	if i != 0 {
		goto w
	}
x:
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+504))
	aO = *(*float64)(unsafe.Add(a, uint32(j)))
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+512))
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*float64)(unsafe.Add(a, uint32(Y)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = f64_add(aQ, aP)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = f64_add(aO, aN)
	fn115(m, b+240, 70046, b+128)
	a = m.M
	i = q
	goto a
w:
	if q != l2 {
		i = q
		goto a
	}
	goto x
d:
	aa = fn37(m, c)
	a = m.M
	if aa == 15 {
		goto f
	}
	goto e
g:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ac)
	goto h
i:
	w = c
	goto j
k:
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = fn691(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	fn55(m, 65176, d)
	a = m.M
	goto l
m:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = fn691(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	fn55(m, 65176, e)
	a = m.M
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = fn691(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	fn55(m, 65176, f)
	a = m.M
	goto p
q:
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = fn691(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	fn55(m, 65176, g)
	a = m.M
	goto r
s:
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	aD = fn691(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	fn55(m, 65176, h)
	a = m.M
	goto t
u:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	fn24(m, aH)
	a = m.M
	goto v
}
func fn2538(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aN, b, F, aO, aP, aQ, G, aR, w, H, x, aS, y, I, J, K int32
	var aT, c, L, aU, aV, N, aW, aX, q, aY, O, aZ, d, P, a0, a1 int32
	var Q, a2, a3, R, a4, a5, S, a6, e, T, a7, a8, U, a9, ba, bb int32
	var V, bc, f, W, bd, be, X, bf, bg, Y, bh, Z, bi, g, aa, bj int32
	var bk, ab, bl, bm, ac, bn, h, ad, bo, bp, ae, bq, br, af, bs, z int32
	var ag, A, bt, B, ah, ai, aj, bu, i, ak, bv, bw, al, bx, by, r int32
	var am, bz, bA, an, bB, j, ao, bC, bD, ap, bE, bF, bG, aq, bH, k int32
	var ar, bI, bJ, as, bK, bL, bM, at, au, bN, l, av, bO, bP, aw, bQ int32
	var bR, bS, n, ax, bT, bU, ay, bV, bW, az, aA, bX, o, aB, bY, bZ int32
	var aC, b0, b1, aD, b2, aE, b3, p, aF, b4, b5, aG, b6, b7 int32
	var aH, C, aI, s, t, aJ, aK, aL, u, v, aM, D, E int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn float64
	var co, cp float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aP, aX, a3, a5, ba, bg, bm, br, by, bA, bF, bL, bR, bW, b1, b7
	aN = m.g0
	b = aN - 416
	m.g0 = b
	F = 66846
	aO = fn63(m, F)
	a = m.M
	aP = fn289(m, l0, F, aO)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[803]))
	*(*int32)(unsafe.Add(a, _consts[804])) = aQ - 2
	G = b + 376
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = aR + 16
	H = 40
	x = G
	for {
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aS)
		y = 1
		I = H - y
		if I != 0 {
			w = w + y
			H = I
			x = x + y
			continue
		}
		break
		break
	}
	J = fn444(m, G, float32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 19373
	K = b + 368
	aT = m.g0
	c = aT - 32
	m.g0 = c
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	L = fn1332(m, c+16, 78744, K)
	a = m.M
	if L < 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[11]))
		aV = fn691(m, aU)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = aV
		fn55(m, 65176, c)
		a = m.M
	} else {
		N = c + 16
		aW = fn654(m, N)
		a = m.M
		aX = fn289(m, l0, aW, L)
		a = m.M
		fn92(m, N)
		a = m.M
	}
	m.g0 = c + 32
	q = 0
	for {
		if l2 == q {
			break
		}
		aD = l1 + q<<4
		cl = *(*float64)(unsafe.Add(a, uint32(aD)))
		cm = *(*float64)(unsafe.Add(a, uint32(aD)+8))
		cn = *(*float64)(unsafe.Add(a, uint32(l0)+504))
		co = *(*float64)(unsafe.Add(a, uint32(l0)+512))
		b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		cp = *(*float64)(unsafe.Add(a, uint32(b2)+160))
		*(*float64)(unsafe.Add(a, uint32(b)+360)) = cp
		E = 0
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
		*(*float64)(unsafe.Add(a, uint32(b)+344)) = f64_add(cm, co)
		*(*float64)(unsafe.Add(a, uint32(b)+336)) = f64_add(cl, cn)
		aE = b + 336
		b3 = m.g0
		p = b3 - 32
		m.g0 = p
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = E
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = aE
		aF = fn1332(m, p+16, 70046, aE)
		a = m.M
		if aF < 0 {
			b4 = *(*int32)(unsafe.Add(a, _consts[11]))
			b5 = fn691(m, b4)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(p))) = b5
			fn55(m, 65176, p)
			a = m.M
		} else {
			aG = p + 16
			b6 = fn654(m, aG)
			a = m.M
			b7 = fn289(m, l0, b6, aF)
			a = m.M
			fn92(m, aG)
			a = m.M
		}
		m.g0 = p + 32
		q = q + 1
		continue
		break
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l0)+504))
	b9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ca = *(*float64)(unsafe.Add(a, uint32(l0)+512))
	cb = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*float64)(unsafe.Add(a, uint32(aY)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = cc
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = f64_add(cb, ca)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = f64_add(b9, b8)
	O = b + 304
	aZ = m.g0
	d = aZ - 32
	m.g0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	P = fn1332(m, d+16, 70046, O)
	a = m.M
	if P < 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[11]))
		a1 = fn691(m, a0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = a1
		fn55(m, 65176, d)
		a = m.M
	} else {
		Q = d + 16
		a2 = fn654(m, Q)
		a = m.M
		a3 = fn289(m, l0, a2, P)
		a = m.M
		fn92(m, Q)
		a = m.M
	}
	m.g0 = d + 32
	R = 76992
	a4 = fn63(m, R)
	a = m.M
	a5 = fn289(m, l0, R, a4)
	a = m.M
	cd = *(*float64)(unsafe.Add(a, uint32(l0)+488))
	ce = *(*float64)(unsafe.Add(a, uint32(l0)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+280)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = cd
	S = b + 272
	a6 = m.g0
	e = a6 - 32
	m.g0 = e
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	T = fn1332(m, e+16, 75833, S)
	a = m.M
	if T < 0 {
		a7 = *(*int32)(unsafe.Add(a, _consts[11]))
		a8 = fn691(m, a7)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e))) = a8
		fn55(m, 65176, e)
		a = m.M
	} else {
		U = e + 16
		a9 = fn654(m, U)
		a = m.M
		ba = fn289(m, l0, a9, T)
		a = m.M
		fn92(m, U)
		a = m.M
	}
	m.g0 = e + 32
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = f64_promote_f32(f32_convert_i32_s(bb))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	V = b + 240
	bc = m.g0
	f = bc - 32
	m.g0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	W = fn1332(m, f+16, 75797, V)
	a = m.M
	if W < 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[11]))
		be = fn691(m, bd)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(f))) = be
		fn55(m, 65176, f)
		a = m.M
	} else {
		X = f + 16
		bf = fn654(m, X)
		a = m.M
		bg = fn289(m, l0, bf, W)
		a = m.M
		fn92(m, X)
		a = m.M
	}
	m.g0 = f + 32
	Y = 0
	bh = *(*int32)(unsafe.Add(a, _consts[804]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bh - 2
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	Z = b + 208
	bi = m.g0
	g = bi - 32
	m.g0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	aa = fn1332(m, g+16, 75956, Z)
	a = m.M
	if aa < Y {
		bj = *(*int32)(unsafe.Add(a, _consts[11]))
		bk = fn691(m, bj)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = bk
		fn55(m, 65176, g)
		a = m.M
	} else {
		ab = g + 16
		bl = fn654(m, ab)
		a = m.M
		bm = fn289(m, l0, bl, aa)
		a = m.M
		fn92(m, ab)
		a = m.M
	}
	m.g0 = g + 32
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = J
	ac = b + 192
	bn = m.g0
	h = bn - 32
	m.g0 = h
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
	ad = fn1332(m, h+16, 58830, ac)
	a = m.M
	if ad < 0 {
		bo = *(*int32)(unsafe.Add(a, _consts[11]))
		bp = fn691(m, bo)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(h))) = bp
		fn55(m, 65176, h)
		a = m.M
	} else {
		ae = h + 16
		bq = fn654(m, ae)
		a = m.M
		br = fn289(m, l0, bq, ad)
		a = m.M
		fn92(m, ae)
		a = m.M
	}
	m.g0 = h + 32
	fn24(m, J)
	a = m.M
	if l3 == 0 {
	} else {
		af = b + 152
		bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		z = bs + 56
		ag = 40
		A = af
		for {
			bt = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
			*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bt)
			B = 1
			ah = ag - B
			if ah != 0 {
				z = z + B
				ag = ah
				A = A + B
				continue
			}
			break
			break
		}
		ai = fn444(m, af, float32(0.25))
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = l2
		aj = b + 144
		bu = m.g0
		i = bu - 32
		m.g0 = i
		aK = 0
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = aK
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = aK
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = aj
		ak = fn1332(m, i+16, 78728, aj)
		a = m.M
		if ak < 0 {
			bv = *(*int32)(unsafe.Add(a, _consts[11]))
			bw = fn691(m, bv)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(i))) = bw
			fn55(m, 65176, i)
			a = m.M
		} else {
			al = i + 16
			bx = fn654(m, al)
			a = m.M
			by = fn289(m, l0, bx, ak)
			a = m.M
			fn92(m, al)
			a = m.M
		}
		m.g0 = i + 32
		r = Y
		for {
			if l2 == r {
				break
			}
			az = l1 + r<<4
			ch = *(*float64)(unsafe.Add(a, uint32(az)))
			ci = *(*float64)(unsafe.Add(a, uint32(az)+8))
			cj = *(*float64)(unsafe.Add(a, uint32(l0)+504))
			ck = *(*float64)(unsafe.Add(a, uint32(l0)+512))
			D = 0
			*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
			*(*float64)(unsafe.Add(a, uint32(b)+120)) = f64_add(ci, ck)
			*(*float64)(unsafe.Add(a, uint32(b)+112)) = f64_add(ch, cj)
			aA = b + 112
			bX = m.g0
			o = bX - 32
			m.g0 = o
			*(*int64)(unsafe.Add(a, uint32(o)+24)) = D
			*(*int64)(unsafe.Add(a, uint32(o)+16)) = D
			*(*int32)(unsafe.Add(a, uint32(o)+12)) = aA
			aB = fn1332(m, o+16, 28421, aA)
			a = m.M
			if aB < 0 {
				bY = *(*int32)(unsafe.Add(a, _consts[11]))
				bZ = fn691(m, bY)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(o))) = bZ
				fn55(m, 65176, o)
				a = m.M
			} else {
				aC = o + 16
				b0 = fn654(m, aC)
				a = m.M
				b1 = fn289(m, l0, b0, aB)
				a = m.M
				fn92(m, aC)
				a = m.M
			}
			m.g0 = o + 32
			r = r + 1
			continue
			break
		}
		am = 58820
		bz = fn63(m, am)
		a = m.M
		bA = fn289(m, l0, am, bz)
		a = m.M
		cf = *(*float64)(unsafe.Add(a, uint32(l0)+488))
		cg = *(*float64)(unsafe.Add(a, uint32(l0)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4607182418800017408
		*(*float64)(unsafe.Add(a, uint32(b)+88)) = cg
		*(*float64)(unsafe.Add(a, uint32(b)+80)) = cf
		an = b + 80
		bB = m.g0
		j = bB - 32
		m.g0 = j
		aL = 0
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = aL
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = aL
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = an
		ao = fn1332(m, j+16, 75833, an)
		a = m.M
		if ao < 0 {
			bC = *(*int32)(unsafe.Add(a, _consts[11]))
			bD = fn691(m, bC)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(j))) = bD
			fn55(m, 65176, j)
			a = m.M
		} else {
			ap = j + 16
			bE = fn654(m, ap)
			a = m.M
			bF = fn289(m, l0, bE, ao)
			a = m.M
			fn92(m, ap)
			a = m.M
		}
		m.g0 = j + 32
		bG = *(*int32)(unsafe.Add(a, uint32(l0)+360))
		*(*float64)(unsafe.Add(a, uint32(b - -64))) = f64_promote_f32(f32_convert_i32_s(bG))
		u = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
		aq = b + 48
		bH = m.g0
		k = bH - 32
		m.g0 = k
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = u
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = aq
		ar = fn1332(m, k+16, 75797, aq)
		a = m.M
		if ar < 0 {
			bI = *(*int32)(unsafe.Add(a, _consts[11]))
			bJ = fn691(m, bI)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(k))) = bJ
			fn55(m, 65176, k)
			a = m.M
		} else {
			as = k + 16
			bK = fn654(m, as)
			a = m.M
			bL = fn289(m, l0, bK, ar)
			a = m.M
			fn92(m, as)
			a = m.M
		}
		m.g0 = k + 32
		bM = *(*int32)(unsafe.Add(a, _consts[804]))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM - 2
		v = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
		at = 16
		au = b + at
		bN = m.g0
		l = bN - 32
		m.g0 = l
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = v
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = v
		*(*int32)(unsafe.Add(a, uint32(l)+12)) = au
		av = fn1332(m, l+at, 75956, au)
		a = m.M
		if av < 0 {
			bO = *(*int32)(unsafe.Add(a, _consts[11]))
			bP = fn691(m, bO)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l))) = bP
			fn55(m, 65176, l)
			a = m.M
		} else {
			aw = l + 16
			bQ = fn654(m, aw)
			a = m.M
			bR = fn289(m, l0, bQ, av)
			a = m.M
			fn92(m, aw)
			a = m.M
		}
		m.g0 = l + 32
		*(*int32)(unsafe.Add(a, uint32(b))) = ai
		bS = m.g0
		n = bS - 32
		m.g0 = n
		aM = 0
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = aM
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = aM
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
		ax = fn1332(m, n+16, 58830, b)
		a = m.M
		if ax < 0 {
			bT = *(*int32)(unsafe.Add(a, _consts[11]))
			bU = fn691(m, bT)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(n))) = bU
			fn55(m, 65176, n)
			a = m.M
		} else {
			ay = n + 16
			bV = fn654(m, ay)
			a = m.M
			bW = fn289(m, l0, bV, ax)
			a = m.M
			fn92(m, ay)
			a = m.M
		}
		m.g0 = n + 32
		fn24(m, ai)
		a = m.M
	}
	m.g0 = b + 416
	return
}
func fn2539(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, v, ah, ai, aj, w, x, k, y, l, ak, n, z, A, c int32
	var al, am, an, ao, ap, aq, ar, as, o, at, au, B, av, p, C, q int32
	var aw, r, D, E, F, ax, d, G, ay, az, H, aA, aB, I, aC, e int32
	var J, aD, aE, K, aF, aG, aH, L, aI, f, N, aJ, aK, O, aL, aM int32
	var aN, P, Q, aO, g, R, aP, aQ, S, aR, aS, aT, h, T, aU, aV int32
	var U, aW, aX, V, aY, aZ int32
	var a0, a1, a2, W, X, a3, Y, Z, a4, s, t, aa, ab, ac float64
	var u, i, ad, j, ae, af int64
	_, _, _, _, _, _, _ = ai, au, aB, aG, aM, aS, aX
	ag = m.g0
	b = ag - 368
	m.g0 = b
	v = 71163
	ah = fn63(m, v)
	a = m.M
	ai = fn289(m, l0, v, ah)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[803]))
	*(*int32)(unsafe.Add(a, _consts[804])) = aj - 6
	a0 = *(*float64)(unsafe.Add(a, uint32(l0)+512))
	a1 = *(*float64)(unsafe.Add(a, uint32(l0)+504))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = *(*float64)(unsafe.Add(a, uint32(w)+160))
	W = *(*float64)(unsafe.Add(a, uint32(l0)+488))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*float64)(unsafe.Add(a, uint32(l0)+496))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	x = b + 312
	k = w + 16
	y = 40
	l = x
a:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ak)
	n = 1
	z = y - n
	if z != 0 {
		k = k + n
		y = z
		l = l + n
		goto a
	}
	A = fn444(m, x, float32(0))
	a = m.M
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	s = f64_mul(W, f64_sub(a3, X))
	t = f64_mul(Y, f64_sub(a4, Z))
	aa = f64_add(s, t)
	*(*float64)(unsafe.Add(a, uint32(b)+296)) = f64_mul(f64_mul(f64_div(a2, aa), float64(0.5)), float64(5))
	c = b + 352
	fn115(m, c, 70026, b+288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+264)) = f64_mul(aa, float64(0.25))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = s
	fn115(m, c, 75833, b+256)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = f64_promote_f32(f32_convert_i32_s(al))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4636033603912859648
	fn115(m, c, 75797, b+224)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[804]))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = am
	ab = f64_mul(W, f64_add(X, a1))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = f64_mul(Y, f64_add(Z, a0))
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = ac
	fn115(m, c, 75956, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	fn115(m, c, 58830, b+176)
	a = m.M
	an = fn40(m, c)
	a = m.M
	if an != 0 {
		goto b
	}
c:
	fn1932(m, c)
	a = m.M
d:
	ap = fn40(m, c)
	a = m.M
	if ap != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
f:
	ar = fn40(m, c)
	a = m.M
	if ar != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	o = as
h:
	at = fn63(m, o)
	a = m.M
	au = fn289(m, l0, o, at)
	a = m.M
	fn24(m, A)
	a = m.M
	if l2 != 0 {
		goto i
	}
j:
	V = b + 352
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+15)))
	if aY == 255 {
		goto k
	}
l:
	m.g0 = b + 368
	return
b:
	ao = fn37(m, c)
	a = m.M
	if ao == 15 {
		goto d
	}
	goto c
e:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aq)
	goto f
g:
	o = c
	goto h
i:
	B = b + 136
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = av + 56
	C = 40
	q = B
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aw)
	r = 1
	D = C - r
	if D != 0 {
		p = p + r
		C = D
		q = q + r
		goto m
	}
	E = fn444(m, B, float32(0))
	a = m.M
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	F = b + 112
	ax = m.g0
	d = ax - 32
	m.g0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	G = fn1332(m, d+16, 77121, F)
	a = m.M
	if G < 0 {
		goto n
	}
	H = d + 16
	aA = fn654(m, H)
	a = m.M
	aB = fn289(m, l0, aA, G)
	a = m.M
	fn92(m, H)
	a = m.M
o:
	m.g0 = d + 32
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = s
	I = b + 80
	aC = m.g0
	e = aC - 32
	m.g0 = e
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	J = fn1332(m, e+16, 75833, I)
	a = m.M
	if J < 0 {
		goto p
	}
	K = e + 16
	aF = fn654(m, K)
	a = m.M
	aG = fn289(m, l0, aF, J)
	a = m.M
	fn92(m, K)
	a = m.M
q:
	m.g0 = e + 32
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*float64)(unsafe.Add(a, uint32(b - -64))) = f64_promote_f32(f32_convert_i32_s(aH))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	L = b + 48
	aI = m.g0
	f = aI - 32
	m.g0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	N = fn1332(m, f+16, 75797, L)
	a = m.M
	if N < 0 {
		goto r
	}
	O = f + 16
	aL = fn654(m, O)
	a = m.M
	aM = fn289(m, l0, aL, N)
	a = m.M
	fn92(m, O)
	a = m.M
s:
	m.g0 = f + 32
	aN = *(*int32)(unsafe.Add(a, _consts[804]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ac
	P = 16
	Q = b + P
	aO = m.g0
	g = aO - 32
	m.g0 = g
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	R = fn1332(m, g+P, 75956, Q)
	a = m.M
	if R < 0 {
		goto t
	}
	S = g + 16
	aR = fn654(m, S)
	a = m.M
	aS = fn289(m, l0, aR, R)
	a = m.M
	fn92(m, S)
	a = m.M
u:
	m.g0 = g + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	aT = m.g0
	h = aT - 32
	m.g0 = h
	af = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	T = fn1332(m, h+16, 58830, b)
	a = m.M
	if T < 0 {
		goto v
	}
	U = h + 16
	aW = fn654(m, U)
	a = m.M
	aX = fn289(m, l0, aW, T)
	a = m.M
	fn92(m, U)
	a = m.M
w:
	m.g0 = h + 32
	fn24(m, E)
	a = m.M
	goto j
n:
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	az = fn691(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	fn55(m, 65176, d)
	a = m.M
	goto o
p:
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = fn691(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	fn55(m, 65176, e)
	a = m.M
	goto q
r:
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = fn691(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	fn55(m, 65176, f)
	a = m.M
	goto s
t:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	aQ = fn691(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	fn55(m, 65176, g)
	a = m.M
	goto u
v:
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	aV = fn691(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	fn55(m, 65176, h)
	a = m.M
	goto w
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	fn24(m, aZ)
	a = m.M
	goto l
}
func fn2540(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, l, y, n, z, d, o, A, B, p, C, D, E, q int32
	var r, F, f, s, g, G, h, t, u, H, I, J, c, K, L, N int32
	var O, P, Q, R, S, T, i, U, V, W, X int32
	var Y, j, Z, aa, k, ab, ac, ad, ae, af, ag, ah float64
	var v, e int64
	_, _ = D, V
	w = m.g0
	b = w - 208
	m.g0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Y = *(*float64)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	n = b + 160
	z = m.g0
	d = z - 32
	m.g0 = d
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	o = fn1332(m, d+16, 64925, n)
	a = m.M
	if o < 0 {
		goto b
	}
	p = d + 16
	C = fn654(m, p)
	a = m.M
	D = fn289(m, l0, C, o)
	a = m.M
	fn92(m, p)
	a = m.M
c:
	m.g0 = d + 32
	E = *(*int32)(unsafe.Add(a, _consts[803]))
	*(*int32)(unsafe.Add(a, _consts[804])) = E - 9
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if q == 108 {
		k = j
		goto a
	}
	if q == 114 {
		goto d
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	k = f64_add(j, f64_mul(aa, float64(-0.5)))
a:
	ab = *(*float64)(unsafe.Add(a, uint32(l0)+496))
	ac = *(*float64)(unsafe.Add(a, uint32(l0)+512))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(l0)+488))
	af = *(*float64)(unsafe.Add(a, uint32(l0)+504))
	r = b + 120
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = F + 16
	s = 40
	g = r
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	h = 1
	t = s - h
	if t != 0 {
		f = f + h
		s = t
		g = g + h
		goto e
	}
	u = fn444(m, r, float32(0))
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4598175219545276416
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	c = b + 192
	fn115(m, c, 60581, b+96)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = *(*float64)(unsafe.Add(a, uint32(K)+16))
	ah = *(*float64)(unsafe.Add(a, uint32(l0)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = f64_mul(ag, ah)
	fn115(m, c, 70010, b+80)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*float64)(unsafe.Add(a, uint32(b - -64))) = f64_promote_f32(f32_convert_i32_s(L))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	fn115(m, c, 75797, b+48)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[804]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = f64_mul(ae, f64_add(k, af))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = f64_mul(ab, f64_add(ad, ac))
	fn115(m, c, 75956, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	fn115(m, c, 58830, b)
	a = m.M
	O = fn40(m, c)
	a = m.M
	if O != 0 {
		goto f
	}
g:
	fn1932(m, c)
	a = m.M
h:
	Q = fn40(m, c)
	a = m.M
	if Q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
j:
	S = fn40(m, c)
	a = m.M
	if S != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	i = T
l:
	U = fn63(m, i)
	a = m.M
	V = fn289(m, l0, i, U)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if W == 255 {
		goto m
	}
n:
	fn24(m, u)
	a = m.M
	m.g0 = b + 208
	return
b:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = fn691(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	fn55(m, 65176, d)
	a = m.M
	goto c
d:
	Z = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	k = f64_sub(j, Z)
	goto a
f:
	P = fn37(m, c)
	a = m.M
	if P == 15 {
		goto h
	}
	goto g
i:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(R)
	goto j
k:
	i = c
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	fn24(m, X)
	a = m.M
	goto n
}
func fn2541(m *Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	_, _ = d, e
	b = 71575
	c = fn63(m, b)
	a = m.M
	d = fn289(m, l0, b, c)
	a = m.M
	e = 179408
	f = *(*int32)(unsafe.Add(a, _consts[803]))
	*(*int32)(unsafe.Add(a, _consts[803])) = f + 5
	return
}
func fn2542(m *Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	_, _ = d, e
	b = 71557
	c = fn63(m, b)
	a = m.M
	d = fn289(m, l0, b, c)
	a = m.M
	e = 179408
	f = *(*int32)(unsafe.Add(a, _consts[803]))
	*(*int32)(unsafe.Add(a, _consts[803])) = f - 5
	return
}
func fn2543(m *Module, l0 int32) {
	var a, b, c int32
	_ = c
	a = 71856
	b = fn63(m, a)
	c = fn289(m, l0, a, b)
	return
}
func fn2544(m *Module, l0 int32) {
	a := m.M
	var h, d, c, i, j, k, l, b, e, n, o, f, p, q int32
	var g int64
	_ = q
	h = m.g0
	d = 16
	c = h - d
	m.g0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = fn33(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = m.g0
	b = l - 32
	m.g0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = fn1332(m, b+d, 65322, c)
	a = m.M
	if e < 0 {
		n = *(*int32)(unsafe.Add(a, _consts[11]))
		o = fn691(m, n)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		fn55(m, 65176, b)
		a = m.M
	} else {
		f = b + 16
		p = fn654(m, f)
		a = m.M
		q = fn289(m, l0, p, e)
		a = m.M
		fn92(m, f)
		a = m.M
	}
	m.g0 = b + 32
	m.g0 = c + 16
	return
}
func fn2545(m *Module, l0 int32) {
	var a, b, c int32
	_ = c
	a = 66177
	b = fn63(m, a)
	c = fn289(m, l0, a, b)
	return
}
func fn2546(m *Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	_, _ = d, e
	b = 66156
	c = fn63(m, b)
	a = m.M
	d = fn289(m, l0, b, c)
	a = m.M
	e = 179408
	f = *(*int32)(unsafe.Add(a, _consts[803]))
	*(*int32)(unsafe.Add(a, _consts[803])) = f - 2
	return
}
func fn2547(m *Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var L, N, e, r, j, s, t, u, O, v, c, P, w, k, Q, R int32
	var f, S, x, h, T, l, y, n, d, U, z, o, V, B, p, W int32
	var C, X, Y, D, Z, aa, E, g, F, ab, q, i, G, H, ac, I int32
	var J, ad, ae int32
	var K, af int64
	_, _ = U, ae
	L = 0
	N = m.g0
	e = N - 48
	m.g0 = e
	r = 36
	j = e + 12
e:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(L)
	s = 1
	t = r - s
	if t != 0 {
		r = t
		j = j + s
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = l1
	u = fn45(m, l0, l1)
	b = m.M
	if u != 0 {
		goto f
	}
	O = fn318(m, l0, l1)
	b = m.M
	v = O
g:
	c = v
h:
	if c != 0 {
		goto i
	}
	K = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	E = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if g != 0 {
		goto j
	}
	m.a.A(m, int32(27153), int32(24235), int32(517), int32(17562))
	b = m.M
	wasm_trap_unreachable()
	for {
	}
f:
	v = u
	goto g
i:
	P = *(*int32)(unsafe.Add(b, uint32(c)))
	if P&3 == 2 {
		goto k
	}
	x = c
l:
	h = fn400(m, l0, x)
	b = m.M
	if h == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(h)+40))
	if T == l1 {
		x = h
		goto l
	}
	l = h
c:
	y = l
m:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	d = 3
	U = b2i32(n&d == d)
	if n&d == d {
		goto n
	}
	z = 0
o:
	o = c + z
	V = *(*int32)(unsafe.Add(b, uint32(o)+40))
	if n&d == d {
		goto p
	}
	B = 48
q:
	p = c + B
	W = *(*int32)(unsafe.Add(b, uint32(p)+40))
	C = fn229(m, l0, W)
	b = m.M
	X = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	fn603(m, X, C+32, o)
	b = m.M
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	fn603(m, Y, C+24, o)
	b = m.M
	D = fn229(m, l0, V)
	b = m.M
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	fn603(m, Z, D+28, p)
	b = m.M
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	fn603(m, aa, D+20, p)
	b = m.M
	c = y
	goto h
b:
	y = 0
	goto m
k:
	w = fn48(m, l0, c)
	b = m.M
	if w != 0 {
		l = w
		goto c
	}
	k = 0
r:
	if k == 0 {
		goto s
	}
	R = fn400(m, l0, k)
	b = m.M
	f = R
t:
	if f == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(f)+40))
	if S == l1 {
		k = f
		goto r
	}
	l = f
	goto c
s:
	Q = fn318(m, l0, l1)
	b = m.M
	f = Q
	goto t
n:
	z = -48
	goto o
p:
	B = 0
	goto q
a:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	ad = *(*int32)(unsafe.Add(b, uint32(J)))
	ae = m.t0[ad].(func(*Module, int32, int32, int32) int32)(m, J, e+12, 2)
	b = m.M
	m.g0 = e + 48
	return
j:
	F = *(*int32)(unsafe.Add(b, uint32(g)))
	if F != 0 {
		goto u
	}
	q = E
v:
	i = E
w:
	if i == q {
		goto a
	}
	G = F + (i+i32_wrap_i64(K))&(q-1)<<2
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	switch H + 1 {
	case 0:
		goto d
	case 1:
		goto a
	default:
	}
	ac = *(*int32)(unsafe.Add(b, uint32(H)+16))
	af = *(*int64)(unsafe.Add(b, uint32(ac)+8))
	if af != K {
		goto d
	}
	I = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if I != 0 {
		goto x
	}
	m.a.A(m, int32(51915), int32(24235), int32(536), int32(17562))
	b = m.M
	wasm_trap_unreachable()
	for {
	}
u:
	ab = *(*int32)(unsafe.Add(b, uint32(g)+8))
	q = int32(1) << (uint(ab) % 32)
	goto v
d:
	i = i + 1
	goto w
x:
	*(*int32)(unsafe.Add(b, uint32(G))) = -1
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = I - 1
	goto a
}
func fn2548(m *Module, l0 int32) {
	var a, b, c int32
	_ = c
	a = 71782
	b = fn63(m, a)
	c = fn289(m, l0, a, b)
	return
}
func fn2549(m *Module, l0 int32) {
	var a, b, c int32
	_ = c
	a = 71764
	b = fn63(m, a)
	c = fn289(m, l0, a, b)
	return
}
func fn2550(m *Module, l0 int32) {
	var a, b, c int32
	_ = c
	a = 66041
	b = fn63(m, a)
	c = fn289(m, l0, a, b)
	return
}
func fn2551(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, c, i, b, e, j, k, f, l, n int32
	var g int64
	_ = n
	h = m.g0
	d = 16
	c = h - d
	m.g0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	i = m.g0
	b = i - 32
	m.g0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = fn1332(m, b+d, 73527, c)
	a = m.M
	if e < 0 {
		j = *(*int32)(unsafe.Add(a, _consts[11]))
		k = fn691(m, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		fn55(m, 65176, b)
		a = m.M
	} else {
		f = b + 16
		l = fn654(m, f)
		a = m.M
		n = fn289(m, l0, l, e)
		a = m.M
		fn92(m, f)
		a = m.M
	}
	m.g0 = b + 32
	*(*int32)(unsafe.Add(a, _consts[803])) = l2 * -10
	m.g0 = c + 16
	return
}
func fn2552(m *Module, l0 int32) {
	var a, b, c int32
	_ = c
	a = 67800
	b = fn63(m, a)
	c = fn289(m, l0, a, b)
	return
}
func fn2553(m *Module, l0 int32) {
	a := m.M
	var z, b, ah, ai, aj, A, ak, g, B, al, am, C, an, ao, k, p int32
	var D, l, q, E, ap, h, F, aq, ar, G, as, at, H, au, av, I int32
	var aw, ax int32
	var J, K, L, N int64
	var ay, az, aA, O, aB, r, s, n, P, i, c, t, d, Q, R, aC float64
	var aD, S, T, U, u, o, V, j, e, v, f, W, X, aE, aF, Y float64
	var Z, aa, w, ab, ac, ad, x, ae, y, af, ag float64
	_, _, _, _ = ao, at, av, ax
	z = m.g0
	b = z + -64
	m.g0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = fn33(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	A = z + -16
	ak = m.g0
	g = ak - 32
	m.g0 = g
	J = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	B = fn1332(m, g+16, 64075, A)
	a = m.M
	if B < 0 {
		goto e
	}
	C = g + 16
	an = fn654(m, C)
	a = m.M
	ao = fn289(m, l0, an, B)
	a = m.M
	fn92(m, C)
	a = m.M
f:
	m.g0 = g + 32
	ay = *(*float64)(unsafe.Add(a, uint32(l0)+488))
	az = *(*float64)(unsafe.Add(a, uint32(l0)+368))
	aA = *(*float64)(unsafe.Add(a, uint32(l0)+376))
	O = float64(0.5)
	aB = *(*float64)(unsafe.Add(a, uint32(l0)+496))
	r = f64_mul(f64_mul(aA, O), aB)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = r
	s = f64_mul(ay, f64_mul(az, O))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = s
	n = f64_div(r, float64(500))
	K = i64_reinterpret_f64(n)
	k = i32_wrap_i64(int64(uint64(K)>>32)) & 2147483647
	if 1141899264 <= uint32(k) {
		goto g
	}
	if uint32(k) <= 1071382527 {
		goto h
	}
	i = f64_abs(n)
	if uint32(k) <= 1072889855 {
		goto i
	}
	if uint32(k) <= 1073971199 {
		goto j
	}
	c = f64_div(float64(-1), i)
	p = 3
a:
	t = f64_mul(c, c)
	d = f64_mul(t, t)
	Q = f64_mul(d, f64_add(f64_mul(d, f64_add(f64_mul(d, f64_add(f64_mul(d, f64_add(f64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	R = f64_mul(t, f64_add(f64_mul(d, f64_add(f64_mul(d, f64_add(f64_mul(d, f64_add(f64_mul(d, f64_add(f64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(k) <= 1071382527 {
		goto k
	}
	D = p << 3
	aC = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	aD = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	S = f64_sub(aC, f64_sub(f64_sub(f64_mul(c, f64_add(Q, R)), aD), c))
	if K < 0 {
		goto l
	}
	T = S
m:
	U = T
n:
	u = U
c:
	o = f64_div(s, float64(500))
	L = i64_reinterpret_f64(o)
	l = i32_wrap_i64(int64(uint64(L)>>32)) & 2147483647
	if 1141899264 <= uint32(l) {
		goto o
	}
	if uint32(l) <= 1071382527 {
		goto p
	}
	j = f64_abs(o)
	if uint32(l) <= 1072889855 {
		goto q
	}
	if uint32(l) <= 1073971199 {
		goto r
	}
	e = f64_div(float64(-1), j)
	q = 3
b:
	v = f64_mul(e, e)
	f = f64_mul(v, v)
	W = f64_mul(f, f64_add(f64_mul(f, f64_add(f64_mul(f, f64_add(f64_mul(f, f64_add(f64_mul(f, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	X = f64_mul(v, f64_add(f64_mul(f, f64_add(f64_mul(f, f64_add(f64_mul(f, f64_add(f64_mul(f, f64_add(f64_mul(f, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(l) <= 1071382527 {
		goto s
	}
	E = q << 3
	aE = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	aF = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	Y = f64_sub(aE, f64_sub(f64_sub(f64_mul(e, f64_add(W, X)), aF), e))
	if L < 0 {
		goto t
	}
	Z = Y
u:
	aa = Z
v:
	w = aa
d:
	ab = float64(180)
	ac = float64(3.141592653589793)
	ad = f64_div(f64_mul(w, ab), ac)
	x = f64_add(ad, ad)
	ae = f64_div(f64_mul(u, ab), ac)
	y = f64_add(ae, ae)
	if 9218868437227405312 < uint64(i64_reinterpret_f64(y)&9223372036854775807) {
		goto w
	}
	af = f64_max(x, y)
x:
	if uint64(i64_reinterpret_f64(x)&9223372036854775807) <= 9218868437227405312 {
		goto y
	}
	ag = y
z:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = f64_mul(ag, float64(1.2))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(b))) = s
	ap = m.g0
	h = ap - 32
	m.g0 = h
	N = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	F = fn1332(m, h+16, 59919, b)
	a = m.M
	if F < 0 {
		goto A
	}
	G = h + 16
	as = fn654(m, G)
	a = m.M
	at = fn289(m, l0, as, F)
	a = m.M
	fn92(m, G)
	a = m.M
B:
	m.g0 = h + 32
	H = 59089
	au = fn63(m, H)
	a = m.M
	av = fn289(m, l0, H, au)
	a = m.M
	I = 58956
	aw = fn63(m, I)
	a = m.M
	ax = fn289(m, l0, I, aw)
	a = m.M
	m.g0 = b - -64
	return
e:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	am = fn691(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	fn55(m, 65176, g)
	a = m.M
	goto f
g:
	if 9218868437227405312 < uint64(i64_reinterpret_f64(n)&9223372036854775807) {
		goto C
	}
	P = f64_copysign(float64(1.5707963267948966), n)
D:
	u = P
	goto c
C:
	P = n
	goto D
h:
	if 1044381696 <= uint32(k) {
		c = n
		p = -1
		goto a
	}
	U = n
	goto n
i:
	if !(uint32(k) <= 1072037887) {
		c = f64_div(f64_add(i, float64(-1)), f64_add(i, float64(1)))
		p = 1
		goto a
	}
	c = f64_div(f64_add(f64_add(i, i), float64(-1)), f64_add(i, float64(2)))
	p = 0
	goto a
j:
	c = f64_div(f64_add(i, float64(-1.5)), f64_add(f64_mul(i, float64(1.5)), float64(1)))
	p = 2
	goto a
k:
	u = f64_sub(c, f64_mul(c, f64_add(Q, R)))
	goto c
l:
	T = f64_neg(S)
	goto m
o:
	if 9218868437227405312 < uint64(i64_reinterpret_f64(o)&9223372036854775807) {
		goto E
	}
	V = f64_copysign(float64(1.5707963267948966), o)
F:
	w = V
	goto d
E:
	V = o
	goto F
p:
	if 1044381696 <= uint32(l) {
		e = o
		q = -1
		goto b
	}
	aa = o
	goto v
q:
	if !(uint32(l) <= 1072037887) {
		e = f64_div(f64_add(j, float64(-1)), f64_add(j, float64(1)))
		q = 1
		goto b
	}
	e = f64_div(f64_add(f64_add(j, j), float64(-1)), f64_add(j, float64(2)))
	q = 0
	goto b
r:
	e = f64_div(f64_add(j, float64(-1.5)), f64_add(f64_mul(j, float64(1.5)), float64(1)))
	q = 2
	goto b
s:
	w = f64_sub(e, f64_mul(e, f64_add(W, X)))
	goto d
t:
	Z = f64_neg(Y)
	goto u
w:
	af = x
	goto x
y:
	ag = af
	goto z
A:
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = fn691(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	fn55(m, 65176, h)
	a = m.M
	goto B
}
func fn2554(m *Module, l0 int32) {
	a := m.M
	var r, b, e, s, t, f, u, v, g, w, x, h, y, z, i, j int32
	var A, c, k, B, C, l, D, E, F, d, n, G, H, o, I, J int32
	var p, q int64
	_, _, _, _, _, _ = t, v, x, z, E, J
	r = m.g0
	b = r - 32
	m.g0 = b
	e = 76467
	s = fn63(m, e)
	a = m.M
	t = fn289(m, l0, e, s)
	a = m.M
	f = 59004
	u = fn63(m, f)
	a = m.M
	v = fn289(m, l0, f, u)
	a = m.M
	g = 58885
	w = fn63(m, g)
	a = m.M
	x = fn289(m, l0, g, w)
	a = m.M
	h = 81320
	y = fn63(m, h)
	a = m.M
	z = fn289(m, l0, h, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15006
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15000
	i = 16
	j = b + i
	A = m.g0
	c = A - 32
	m.g0 = c
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = fn1332(m, c+i, 76200, j)
	a = m.M
	if k < 0 {
		B = *(*int32)(unsafe.Add(a, _consts[11]))
		C = fn691(m, B)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = C
		fn55(m, 65176, c)
		a = m.M
	} else {
		l = c + 16
		D = fn654(m, l)
		a = m.M
		E = fn289(m, l0, D, k)
		a = m.M
		fn92(m, l)
		a = m.M
	}
	m.g0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18633
	*(*int32)(unsafe.Add(a, uint32(b))) = 18627
	F = m.g0
	d = F - 32
	m.g0 = d
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	n = fn1332(m, d+16, 76200, b)
	a = m.M
	if n < 0 {
		G = *(*int32)(unsafe.Add(a, _consts[11]))
		H = fn691(m, G)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = H
		fn55(m, 65176, d)
		a = m.M
	} else {
		o = d + 16
		I = fn654(m, o)
		a = m.M
		J = fn289(m, l0, I, n)
		a = m.M
		fn92(m, o)
		a = m.M
	}
	m.g0 = d + 32
	m.g0 = b + 32
	return
}
func fn2555(m *Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, c, i, b, e, j, k, f, l, n int32
	var g int64
	_ = n
	h = m.g0
	d = 16
	c = h - d
	m.g0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 139549
	i = m.g0
	b = i - 32
	m.g0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = fn1332(m, b+d, 63477, c)
	a = m.M
	if e < 0 {
		j = *(*int32)(unsafe.Add(a, _consts[11]))
		k = fn691(m, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		fn55(m, 65176, b)
		a = m.M
	} else {
		f = b + 16
		l = fn654(m, f)
		a = m.M
		n = fn289(m, l0, l, e)
		a = m.M
		fn92(m, f)
		a = m.M
	}
	m.g0 = b + 32
	m.g0 = c + 16
	return
}
func fn2556(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, f, d int32
	var g, h, i, j float64
	_ = f
	e = m.g0
	b = e - 48
	m.g0 = b
	c = 0
	for {
		if l2 == c {
			break
		}
		if c == 0 {
			g = *(*float64)(unsafe.Add(a, uint32(l1)))
			h = *(*float64)(unsafe.Add(a, uint32(l1)+8))
			*(*float64)(unsafe.Add(a, uint32(b)+24)) = h
			*(*float64)(unsafe.Add(a, uint32(b)+16)) = g
			fn30(m, l0, 53657, b+16)
			a = m.M
		} else {
			d = l1 + c<<4
			i = *(*float64)(unsafe.Add(a, uint32(d)))
			j = *(*float64)(unsafe.Add(a, uint32(d)+8))
			*(*float64)(unsafe.Add(a, uint32(b)+40)) = j
			*(*float64)(unsafe.Add(a, uint32(b)+32)) = i
			fn30(m, l0, 53703, b+32)
			a = m.M
		}
		c = c + 1
		continue
		break
	}
	f = fn27(m, l0, 81938)
	a = m.M
	m.g0 = b + 48
	return
}
func fn2557(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, o, p, T, c, q, U, V, r, W, X, k, s, t, g int32
	var u, v, w, h, x, Y, e, i, f, l, y, j, z, A, B, C int32
	var D, E, F, G, H, I, Z, d, J, aa, ab, K, ac, ad, L, ae int32
	var af int32
	var N, O, ag, ah, n, P, ai, aj, ak, al, am, an float64
	var Q, ao, ap, aq, ar, as, at, R int64
	_, _, _ = X, ad, af
	S = m.g0
	b = S - 112
	m.g0 = b
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = O
	o = 16
	p = b + o
	T = m.g0
	c = T - 32
	m.g0 = c
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = fn1332(m, c+o, 53657, p)
	a = m.M
	if q < 0 {
		U = *(*int32)(unsafe.Add(a, _consts[11]))
		V = fn691(m, U)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = V
		fn55(m, 65176, c)
		a = m.M
	} else {
		r = c + 16
		W = fn654(m, r)
		a = m.M
		X = fn289(m, l0, W, q)
		a = m.M
		fn92(m, r)
		a = m.M
	}
	m.g0 = c + 32
	k = 0
	for {
		s = k + 3
		if b2i32(uint32(l2) <= uint32(s)) == 0 {
			ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
			ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
			t = 1
			g = t
			for {
				if b2i32(g == 4) == 0 {
					u = g << 4
					v = u + (b + 48)
					w = u + (l1 + k<<4)
					ag = *(*float64)(unsafe.Add(a, uint32(w)))
					*(*float64)(unsafe.Add(a, uint32(v))) = ag
					ah = *(*float64)(unsafe.Add(a, uint32(w)+8))
					*(*float64)(unsafe.Add(a, uint32(v)+8)) = ah
					g = g + 1
					continue
				}
				break
				break
			}
			h = t
			for {
				if b2i32(h == 7) == 0 {
					x = b + 32
					n = f64_div(f64_convert_i32_u(h), float64(6))
					Y = m.g0
					e = Y - 576
					m.g0 = e
					i = 0
					for {
						if i == 4 {
							break
						}
						G = i << 4
						H = e + G
						I = b + 48 + G
						as = *(*int64)(unsafe.Add(a, uint32(I)))
						*(*int64)(unsafe.Add(a, uint32(H))) = as
						at = *(*int64)(unsafe.Add(a, uint32(I)+8))
						*(*int64)(unsafe.Add(a, uint32(H)+8)) = at
						i = i + 1
						continue
						break
					}
					P = f64_sub(float64(1), n)
					f = 1
					l = 3
					for {
						if b2i32(f == 4) == 0 {
							y = e + (f-1)*96
							j = 0
							for {
								if b2i32(j == l) == 0 {
									z = 4
									A = j << (uint(z) % 32)
									B = A + (e + f*96)
									C = y + A
									ai = *(*float64)(unsafe.Add(a, uint32(C)))
									D = j + 1
									E = y + D<<(uint(z)%32)
									aj = *(*float64)(unsafe.Add(a, uint32(E)))
									*(*float64)(unsafe.Add(a, uint32(B))) = f64_add(f64_mul(P, ai), f64_mul(n, aj))
									ak = *(*float64)(unsafe.Add(a, uint32(C)+8))
									al = *(*float64)(unsafe.Add(a, uint32(E)+8))
									*(*float64)(unsafe.Add(a, uint32(B)+8)) = f64_add(f64_mul(P, ak), f64_mul(n, al))
									j = D
									continue
								}
								break
								break
							}
							F = 1
							f = f + F
							l = l - F
							continue
						}
						break
						break
					}
					aq = *(*int64)(unsafe.Add(a, uint32(e)+288))
					*(*int64)(unsafe.Add(a, uint32(x))) = aq
					ar = *(*int64)(unsafe.Add(a, uint32(e)+296))
					*(*int64)(unsafe.Add(a, uint32(x)+8)) = ar
					m.g0 = e + 576
					am = *(*float64)(unsafe.Add(a, uint32(b)+32))
					*(*float64)(unsafe.Add(a, uint32(b))) = am
					an = *(*float64)(unsafe.Add(a, uint32(b)+40))
					*(*float64)(unsafe.Add(a, uint32(b)+8)) = an
					Z = m.g0
					d = Z - 32
					m.g0 = d
					R = 0
					*(*int64)(unsafe.Add(a, uint32(d)+24)) = R
					*(*int64)(unsafe.Add(a, uint32(d)+16)) = R
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
					J = fn1332(m, d+16, 53678, b)
					a = m.M
					if J < 0 {
						aa = *(*int32)(unsafe.Add(a, _consts[11]))
						ab = fn691(m, aa)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(d))) = ab
						fn55(m, 65176, d)
						a = m.M
					} else {
						K = d + 16
						ac = fn654(m, K)
						a = m.M
						ad = fn289(m, l0, ac, J)
						a = m.M
						fn92(m, K)
						a = m.M
					}
					m.g0 = d + 32
					h = h + 1
					continue
				}
				break
				break
			}
			k = s
			continue
		}
		break
		break
	}
	L = 81938
	ae = fn63(m, L)
	a = m.M
	af = fn289(m, l0, L, ae)
	a = m.M
	m.g0 = b + 112
	return
}
func fn2558(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, f, d int32
	var g, h, i, j, k, l float64
	_ = f
	e = m.g0
	b = e - 48
	m.g0 = b
	c = 0
	for {
		if l2 == c {
			break
		}
		if c == 0 {
			i = *(*float64)(unsafe.Add(a, uint32(l1)))
			j = *(*float64)(unsafe.Add(a, uint32(l1)+8))
			*(*float64)(unsafe.Add(a, uint32(b)+24)) = j
			*(*float64)(unsafe.Add(a, uint32(b)+16)) = i
			fn30(m, l0, 53657, b+16)
			a = m.M
		} else {
			d = l1 + c<<4
			k = *(*float64)(unsafe.Add(a, uint32(d)))
			l = *(*float64)(unsafe.Add(a, uint32(d)+8))
			*(*float64)(unsafe.Add(a, uint32(b)+40)) = l
			*(*float64)(unsafe.Add(a, uint32(b)+32)) = k
			fn30(m, l0, 53703, b+32)
			a = m.M
		}
		c = c + 1
		continue
		break
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(b))) = g
	fn30(m, l0, 53703, b)
	a = m.M
	f = fn27(m, l0, 81938)
	a = m.M
	m.g0 = b + 48
	return
}
func fn2559(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, e, o, c, f, p, q, g, r, s int32
	var t, u, h, i, d, j, k float64
	var l int64
	_ = s
	n = m.g0
	b = n - 48
	m.g0 = b
	t = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	u = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	d = float64(72)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = f64_div(i, d)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = f64_div(h, d)
	j = f64_sub(u, i)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = f64_div(f64_add(j, j), d)
	if l2 != 0 {
		e = 58132
	} else {
		e = 81941
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = f64_sub(t, h)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = f64_div(f64_add(k, k), float64(72))
	o = m.g0
	c = o - 32
	m.g0 = c
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = fn1332(m, c+16, 76482, b)
	a = m.M
	if f < 0 {
		p = *(*int32)(unsafe.Add(a, _consts[11]))
		q = fn691(m, p)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		fn55(m, 65176, c)
		a = m.M
	} else {
		g = c + 16
		r = fn654(m, g)
		a = m.M
		s = fn289(m, l0, r, f)
		a = m.M
		fn92(m, g)
		a = m.M
	}
	m.g0 = c + 32
	m.g0 = b + 48
	return
}
func fn2560(m *Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, d, W, X, c, B, C, Y, D, E, F, p, Z, G, H, aN int32
	var aa, j, aO, ab, q, ac, ad, r, aP, ae, af, i, s, ag, h, aQ int32
	var ah, k, aR, ai, t, aj, ak, u, aS, al, v, I, am, J, l, an int32
	var w, ao, ap, aq, ar, as, K, L, at, au, aT, av, N, aw, ax, aU int32
	var O, ay, az, aV, e, aA, aW, aX, aB, aY, aZ, aC, a0, aD, a1, f int32
	var aE, a2, a3, aF, a4, a5, a6, a7, aG, x, a8, a9, ba, y, P, Q int32
	var R, bb, bc, g, aH, bd, be, aI, bf, bg int32
	var S, bh, bi, bj, T, bk, U, bl, n, bm, V, aJ, z, bn float64
	var aK, aL, aM int64
	_, _, _, _, _ = aZ, a5, a8, bb, bg
	o = m.g0
	d = o + -64
	m.g0 = d
	S = *(*float64)(unsafe.Add(b, uint32(l2)+32))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+48)))
	if W != 114 {
		goto h
	}
	bi = *(*float64)(unsafe.Add(b, uint32(l1)))
	T = f64_sub(bi, S)
a:
	bk = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	U = *(*float64)(unsafe.Add(b, uint32(X)+16))
	c = *(*int32)(unsafe.Add(b, uint32(X)))
	if c == 0 {
		n = U
		goto b
	}
	B = *(*int32)(unsafe.Add(b, _consts[805]))
	if B != 0 {
		goto i
	}
j:
	if c&3 == 0 {
		ab = c
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aN == 0 {
		goto k
	}
	aa = c
l:
	j = aa + 1
	if j&3 == 0 {
		ab = j
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if aO != 0 {
		aa = j
		goto l
	}
	ae = j
m:
	af = ae - c
n:
	i = af
o:
	s = 0
p:
	if s == 33 {
		goto q
	}
	ag = s << 3
	h = *(*int32)(unsafe.Add(b, uint32(ag)+uint32(_consts[806])))
	if h == 0 {
		goto r
	}
	if h&3 == 0 {
		ai = h
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aQ == 0 {
		goto s
	}
	ah = h
t:
	k = ah + 1
	if k&3 == 0 {
		ai = k
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aR != 0 {
		ah = k
		goto t
	}
	al = k
u:
	v = al - h
v:
	if uint32(i) < uint32(v) {
		goto w
	}
	I = v
x:
	if I == 0 {
		goto y
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if am != 0 {
		goto z
	}
	at = h
	au = 0
A:
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	av = au - aT
B:
	if av|b2i32(i != v) != 0 {
		s = s + 1
		goto p
	}
	ay = ag + 139584
C:
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = ay
	az = o + -32
	aV = m.g0
	e = aV - 32
	m.g0 = e
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = aK
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = aK
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = az
	aA = fn1332(m, e+16, 63241, az)
	b = m.M
	if aA < 0 {
		goto D
	}
	aB = e + 16
	aY = fn654(m, aB)
	b = m.M
	aZ = fn289(m, l0, aY, aA)
	b = m.M
	fn92(m, aB)
	b = m.M
E:
	m.g0 = e + 32
	aC = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	a0 = *(*int32)(unsafe.Add(b, uint32(aC)))
	*(*int32)(unsafe.Add(b, _consts[805])) = a0
	bl = *(*float64)(unsafe.Add(b, uint32(aC)+16))
	n = bl
b:
	bm = *(*float64)(unsafe.Add(b, _consts[807]))
	V = float64(1)
	if 9218868437227405312 < uint64(i64_reinterpret_f64(V)&9223372036854775807) {
		goto F
	}
	aJ = f64_max(n, V)
G:
	if uint64(i64_reinterpret_f64(n)&9223372036854775807) <= 9218868437227405312 {
		goto H
	}
	z = V
I:
	if f64_gt(f64_abs(f64_sub(z, bm)), float64(0.5)) != 0 {
		goto J
	}
K:
	a6 = 34
	a7 = m.g0
	aG = 16
	x = a7 - aG
	m.g0 = x
	*(*uint8)(unsafe.Add(b, uint32(x)+15)) = uint8(a6)
	a8 = fn289(m, l0, x+15, 1)
	b = m.M
	m.g0 = x + aG
	a9 = *(*int32)(unsafe.Add(b, uint32(l2)))
	ba = m.g0
	y = ba - 16
	m.g0 = y
	P = a9
L:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if Q != 92 {
		goto M
	}
	bb = fn27(m, l0, 25591)
	b = m.M
e:
	P = P + 1
	goto L
N:
	bj = *(*float64)(unsafe.Add(b, uint32(l1)))
	T = f64_add(bj, f64_mul(S, float64(-0.5)))
	goto a
h:
	if W != 108 {
		goto N
	}
	bh = *(*float64)(unsafe.Add(b, uint32(l1)))
	T = bh
	goto a
i:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b2i32(C == 0)|b2i32(C != Y) != 0 {
		G = C
		H = Y
		goto f
	}
	D = B
	E = c
O:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E)+1)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(D)+1)))
	if p == 0 {
		G = p
		H = F
		goto f
	}
	Z = 1
	if p == F {
		D = D + Z
		E = E + Z
		goto O
	}
	G = p
	H = F
f:
	if G-H == 0 {
		n = U
		goto b
	}
	goto j
c:
	q = ab
P:
	ac = *(*int32)(unsafe.Add(b, uint32(q)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		q = q + 4
		goto P
	}
	r = q
Q:
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aP != 0 {
		r = r + 1
		goto Q
	}
	ae = r
	goto m
k:
	af = 0
	goto n
R:
	i = O - c
	goto o
r:
	m.a.A(m, int32(27264), int32(15750), int32(101), int32(7695))
	b = m.M
	wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(b, uint32(d)+56)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+52)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = 139552
	fn872(m, 61264, o+-16, 1)
	b = m.M
	N = i
S:
	if N == 0 {
		goto T
	}
	aw = N - 1
	ax = c + aw
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if aU != 45 {
		N = aw
		goto S
	}
	O = ax
U:
	if O != 0 {
		goto R
	}
	ay = 26648
	goto C
d:
	t = ai
V:
	aj = *(*int32)(unsafe.Add(b, uint32(t)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		t = t + 4
		goto V
	}
	u = t
W:
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aS != 0 {
		u = u + 1
		goto W
	}
	al = u
	goto u
s:
	v = 0
	goto v
w:
	I = i
	goto x
y:
	av = 0
	goto B
z:
	J = c
	l = h
	an = I
	w = am
X:
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if b2i32(w != ao)|b2i32(ao == 0) != 0 {
		K = l
		L = w
		goto g
	}
	ap = an - 1
	if ap == 0 {
		K = l
		L = w
		goto g
	}
	aq = 1
	ar = l + aq
	as = int32(*(*uint8)(unsafe.Add(b, uint32(J)+1)))
	if as != 0 {
		J = J + aq
		l = ar
		an = ap
		w = as
		goto X
	}
	K = ar
	L = 0
g:
	at = K
	au = L
	goto A
T:
	O = 0
	goto U
D:
	aW = *(*int32)(unsafe.Add(b, _consts[11]))
	aX = fn691(m, aW)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e))) = aX
	fn55(m, 65176, e)
	b = m.M
	goto E
F:
	aJ = n
	goto G
H:
	z = aJ
	goto I
J:
	*(*float64)(unsafe.Add(b, uint32(d)+16)) = z
	bn = *(*float64)(unsafe.Add(b, _consts[808]))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = bn
	aD = o + -48
	a1 = m.g0
	f = a1 - 32
	m.g0 = f
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = aL
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = aL
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = aD
	aE = fn1332(m, f+16, 60758, aD)
	b = m.M
	if aE < 0 {
		goto Y
	}
	aF = f + 16
	a4 = fn654(m, aF)
	b = m.M
	a5 = fn289(m, l0, a4, aE)
	b = m.M
	fn92(m, aF)
	b = m.M
Z:
	m.g0 = f + 32
	*(*float64)(unsafe.Add(b, _consts[807])) = z
	goto K
Y:
	a2 = *(*int32)(unsafe.Add(b, _consts[11]))
	a3 = fn691(m, a2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f))) = a3
	fn55(m, 65176, f)
	b = m.M
	goto Z
aa:
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = f64_add(bk, f64_div(U, float64(216)))
	*(*float64)(unsafe.Add(b, uint32(d))) = f64_add(T, f64_div(S, float64(144)))
	bc = m.g0
	g = bc - 32
	m.g0 = g
	aM = 0
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = aM
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = aM
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	aH = fn1332(m, g+16, 76533, d)
	b = m.M
	if aH < 0 {
		goto ab
	}
	aI = g + 16
	bf = fn654(m, aI)
	b = m.M
	bg = fn289(m, l0, bf, aH)
	b = m.M
	fn92(m, aI)
	b = m.M
ac:
	m.g0 = g + 32
	m.g0 = d - -64
	return
M:
	if Q == 0 {
		m.g0 = y + 16
		goto aa
	}
	R = i32_extend8_s(Q)
	if !(0 <= R) {
		*(*int32)(unsafe.Add(b, uint32(y))) = R
		fn30(m, l0, 12238, y)
		b = m.M
		goto e
	}
	fn101(m, l0, R)
	b = m.M
	goto e
ab:
	bd = *(*int32)(unsafe.Add(b, _consts[11]))
	be = fn691(m, bd)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g))) = be
	fn55(m, 65176, g)
	b = m.M
	goto ac
}
func fn2561(m *Module, l0 int32) {
	a := m.M
	var c, g, b, d, h, i, e, j, k int32
	var f int64
	_ = k
	c = 0
	g = m.g0
	b = g - 32
	m.g0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = fn1332(m, b+16, 75435, c)
	a = m.M
	if d < c {
		h = *(*int32)(unsafe.Add(a, _consts[11]))
		i = fn691(m, h)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		fn55(m, 65176, b)
		a = m.M
	} else {
		e = b + 16
		j = fn654(m, e)
		a = m.M
		k = fn289(m, l0, j, d)
		a = m.M
		fn92(m, e)
		a = m.M
	}
	m.g0 = b + 32
	return
}
func fn2562(m *Module, l0 int32) {
	a := m.M
	var cK, b, cL, cM, cN, cO, cP, ai, cQ, S, cR, aj, cS, d, ak, cT int32
	var cU, al, cV, cW, am, cX, e, an, cY, cZ, ao, c0, c1, ap, T, U int32
	var aq, c2, ar, as, c3, f, at, c4, c5, au, c6, c7, av, c8, g, aw int32
	var c9, da, ax, db, dc, ay, dd, h, az, de, df, aA, dg, dh, aB, di int32
	var i, aC, dj, dk, aD, dl, dm, aE, dn, j, aF, do, dp, aG, dq, dr int32
	var aH, ds, k, aI, dt, du, aJ, dv, dw, aK, dx, l, aL, dy, dz, aM int32
	var dA, dB, aN, dC, n, aO, dD, dE, aP, dF, dG, aQ, dH, o, aR, dI int32
	var dJ, aS, dK, dL, aT, dM, p, aU, dN, dO, aV, dP, dQ, aW, dR, q int32
	var aX, dS, dT, aY, dU, dV, aZ, dW, r, a0, dX, dY, a1, dZ, d0, V int32
	var d1, s, a2, d2, d3, a3, d4, d5, a4, d6, t, a5, d7, d8, a6, d9 int32
	var ea, a7, eb, u, a8, ec, ed, a9, ee, ef, W, eg, v, ba, eh, ei int32
	var bb, ej, ek, bc, el, w, bd, em, en, be, eo, ep, bf, eq, x, bg int32
	var er, es, bh, et, eu, bi, ev, y, bj, ew, ex, bk, ey, ez, X, eA int32
	var z, bl, eB, eC, bm, eD, eE, bn, eF, A, bo, eG, eH, bp, eI, eJ int32
	var bq, eK, B, br, eL, eM, bs, eN, eO, bt, eP, C, bu, eQ, eR, bv int32
	var eS, eT, bw, eU, D, bx, eV, eW, by, eX, eY, bz, eZ, E, bA, e0 int32
	var e1, bB, e2, e3, bC, e4, F, bD, e5, e6, bE, e7, e8, Y, e9, G int32
	var bF, fa, fb, bG, fc, fd, bH, fe, H, bI, ff, fg, bJ, fh, fi, bK int32
	var bL, fj, I, bM, fk, fl, bN, fm, fn, bO, bP, fo, J, bQ, fp, fq int32
	var bR, fr, fs, ft, K, bS, fu, fv, bT, fw, fx, Z, fy, L, bU, fz int32
	var fA, bV, fB, fC, aa, fD, N, bW, fE, fF, bX, fG, fH int32
	var bY, bZ, b0, ab, c, b1, b2, P, ac, ad, b3, b4, b5, ae, af, Q float64
	var b6, b7, R, b8, ag float64
	var b9, ca, O, cb, cc, ah, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cR, cW, c1, c7, dc, dh, dm, dr, dw, dB, dG, dL, dQ, dV, d0, d5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ea, ef, ek, ep, eu, ez, eE, eJ, eO, eT, eY, e3, e8, fd, fi, fn
	_, _, _, _ = fs, fx, fC, fH
	cK = m.g0
	b = cK - 480
	m.g0 = b
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[809])))
	if cP != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if b2i32(ai == 0)|b2i32(ai == 90) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 12692
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 139552
	fn872(m, 72234, b+464, 0)
	a = m.M
	cQ = 1
	*(*uint8)(unsafe.Add(a, _consts[809])) = uint8(cQ)
c:
	bY = float64(72)
	bZ = f64_div(f64_sub(f64_convert_i32_s(cM), f64_convert_i32_s(cO)), bY)
	b0 = f64_div(f64_sub(f64_convert_i32_s(cL), f64_convert_i32_s(cN)), bY)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	cR = b2i32(S == 90)
	if S == 90 {
		goto e
	}
	ab = b0
f:
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = ab
	if S == 90 {
		goto g
	}
	c = bZ
h:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	aj = b + 448
	cS = m.g0
	d = cS - 32
	m.g0 = d
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	ak = fn1332(m, d+16, 69817, aj)
	a = m.M
	if ak < 0 {
		goto i
	}
	al = d + 16
	cV = fn654(m, al)
	a = m.M
	cW = fn289(m, l0, cV, ak)
	a = m.M
	fn92(m, al)
	a = m.M
j:
	m.g0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 139549
	am = b + 432
	cX = m.g0
	e = cX - 32
	m.g0 = e
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ca
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	an = fn1332(m, e+16, 65713, am)
	a = m.M
	if an < 0 {
		goto k
	}
	ao = e + 16
	c0 = fn654(m, ao)
	a = m.M
	c1 = fn289(m, l0, c0, an)
	a = m.M
	fn92(m, ao)
	a = m.M
l:
	m.g0 = e + 32
	if f64_gt(c, float64(0)) != 0 {
		goto m
	}
	b8 = float64(3)
n:
	ag = fn157(m, float64(10), b8)
	a = m.M
	*(*float64)(unsafe.Add(a, _consts[808])) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+424)) = ag
	as = b + 416
	c3 = m.g0
	f = c3 - 32
	m.g0 = f
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cd
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	at = fn1332(m, f+16, 70372, as)
	a = m.M
	if at < 0 {
		goto o
	}
	au = f + 16
	c6 = fn654(m, au)
	a = m.M
	c7 = fn289(m, l0, c6, at)
	a = m.M
	fn92(m, au)
	a = m.M
p:
	m.g0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 139549
	av = b + 400
	c8 = m.g0
	g = c8 - 32
	m.g0 = g
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ce
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	aw = fn1332(m, g+16, 67937, av)
	a = m.M
	if aw < 0 {
		goto q
	}
	ax = g + 16
	db = fn654(m, ax)
	a = m.M
	dc = fn289(m, l0, db, aw)
	a = m.M
	fn92(m, ax)
	a = m.M
r:
	m.g0 = g + 32
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 139549
	ay = b + 384
	dd = m.g0
	h = dd - 32
	m.g0 = h
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cf
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ay
	az = fn1332(m, h+16, 76708, ay)
	a = m.M
	if az < 0 {
		goto s
	}
	aA = h + 16
	dg = fn654(m, aA)
	a = m.M
	dh = fn289(m, l0, dg, az)
	a = m.M
	fn92(m, aA)
	a = m.M
t:
	m.g0 = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 139549
	aB = b + 368
	di = m.g0
	i = di - 32
	m.g0 = i
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cg
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	aC = fn1332(m, i+16, 60496, aB)
	a = m.M
	if aC < 0 {
		goto u
	}
	aD = i + 16
	dl = fn654(m, aD)
	a = m.M
	dm = fn289(m, l0, dl, aC)
	a = m.M
	fn92(m, aD)
	a = m.M
v:
	m.g0 = i + 32
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 139549
	aE = b + 352
	dn = m.g0
	j = dn - 32
	m.g0 = j
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aE
	aF = fn1332(m, j+16, 61935, aE)
	a = m.M
	if aF < 0 {
		goto w
	}
	aG = j + 16
	dq = fn654(m, aG)
	a = m.M
	dr = fn289(m, l0, dq, aF)
	a = m.M
	fn92(m, aG)
	a = m.M
x:
	m.g0 = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 139549
	aH = b + 336
	ds = m.g0
	k = ds - 32
	m.g0 = k
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ci
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	aI = fn1332(m, k+16, 77070, aH)
	a = m.M
	if aI < 0 {
		goto y
	}
	aJ = k + 16
	dv = fn654(m, aJ)
	a = m.M
	dw = fn289(m, l0, dv, aI)
	a = m.M
	fn92(m, aJ)
	a = m.M
z:
	m.g0 = k + 32
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 139549
	aK = b + 320
	dx = m.g0
	l = dx - 32
	m.g0 = l
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cj
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cj
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aK
	aL = fn1332(m, l+16, 74406, aK)
	a = m.M
	if aL < 0 {
		goto A
	}
	aM = l + 16
	dA = fn654(m, aM)
	a = m.M
	dB = fn289(m, l0, dA, aL)
	a = m.M
	fn92(m, aM)
	a = m.M
B:
	m.g0 = l + 32
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 139549
	aN = b + 304
	dC = m.g0
	n = dC - 32
	m.g0 = n
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aN
	aO = fn1332(m, n+16, 76768, aN)
	a = m.M
	if aO < 0 {
		goto C
	}
	aP = n + 16
	dF = fn654(m, aP)
	a = m.M
	dG = fn289(m, l0, dF, aO)
	a = m.M
	fn92(m, aP)
	a = m.M
D:
	m.g0 = n + 32
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 139549
	aQ = b + 288
	dH = m.g0
	o = dH - 32
	m.g0 = o
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cl
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aQ
	aR = fn1332(m, o+16, 60405, aQ)
	a = m.M
	if aR < 0 {
		goto E
	}
	aS = o + 16
	dK = fn654(m, aS)
	a = m.M
	dL = fn289(m, l0, dK, aR)
	a = m.M
	fn92(m, aS)
	a = m.M
F:
	m.g0 = o + 32
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 139549
	aT = b + 272
	dM = m.g0
	p = dM - 32
	m.g0 = p
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cm
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aT
	aU = fn1332(m, p+16, 67415, aT)
	a = m.M
	if aU < 0 {
		goto G
	}
	aV = p + 16
	dP = fn654(m, aV)
	a = m.M
	dQ = fn289(m, l0, dP, aU)
	a = m.M
	fn92(m, aV)
	a = m.M
H:
	m.g0 = p + 32
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 139549
	aW = b + 256
	dR = m.g0
	q = dR - 32
	m.g0 = q
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cn
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aW
	aX = fn1332(m, q+16, 76878, aW)
	a = m.M
	if aX < 0 {
		goto I
	}
	aY = q + 16
	dU = fn654(m, aY)
	a = m.M
	dV = fn289(m, l0, dU, aX)
	a = m.M
	fn92(m, aY)
	a = m.M
J:
	m.g0 = q + 32
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 139549
	aZ = b + 240
	dW = m.g0
	r = dW - 32
	m.g0 = r
	co = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aZ
	a0 = fn1332(m, r+16, 62001, aZ)
	a = m.M
	if a0 < 0 {
		goto K
	}
	a1 = r + 16
	dZ = fn654(m, a1)
	a = m.M
	d0 = fn289(m, l0, dZ, a0)
	a = m.M
	fn92(m, a1)
	a = m.M
L:
	m.g0 = r + 32
	V = 0
	d1 = m.g0
	s = d1 - 32
	m.g0 = s
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cp
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = V
	a2 = fn1332(m, s+16, 75240, V)
	a = m.M
	if a2 < V {
		goto M
	}
	a3 = s + 16
	d4 = fn654(m, a3)
	a = m.M
	d5 = fn289(m, l0, d4, a2)
	a = m.M
	fn92(m, a3)
	a = m.M
N:
	m.g0 = s + 32
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 139549
	a4 = b + 224
	d6 = m.g0
	t = d6 - 32
	m.g0 = t
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cq
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a4
	a5 = fn1332(m, t+16, 71057, a4)
	a = m.M
	if a5 < 0 {
		goto O
	}
	a6 = t + 16
	d9 = fn654(m, a6)
	a = m.M
	ea = fn289(m, l0, d9, a5)
	a = m.M
	fn92(m, a6)
	a = m.M
P:
	m.g0 = t + 32
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 139549
	a7 = b + 208
	eb = m.g0
	u = eb - 32
	m.g0 = u
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cr
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a7
	a8 = fn1332(m, u+16, 71017, a7)
	a = m.M
	if a8 < 0 {
		goto Q
	}
	a9 = u + 16
	ee = fn654(m, a9)
	a = m.M
	ef = fn289(m, l0, ee, a8)
	a = m.M
	fn92(m, a9)
	a = m.M
R:
	m.g0 = u + 32
	W = 0
	eg = m.g0
	v = eg - 32
	m.g0 = v
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cs
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = W
	ba = fn1332(m, v+16, 76374, W)
	a = m.M
	if ba < W {
		goto S
	}
	bb = v + 16
	ej = fn654(m, bb)
	a = m.M
	ek = fn289(m, l0, ej, ba)
	a = m.M
	fn92(m, bb)
	a = m.M
T:
	m.g0 = v + 32
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 139549
	bc = b + 192
	el = m.g0
	w = el - 32
	m.g0 = w
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bc
	bd = fn1332(m, w+16, 79042, bc)
	a = m.M
	if bd < 0 {
		goto U
	}
	be = w + 16
	eo = fn654(m, be)
	a = m.M
	ep = fn289(m, l0, eo, bd)
	a = m.M
	fn92(m, be)
	a = m.M
V:
	m.g0 = w + 32
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 139549
	bf = b + 176
	eq = m.g0
	x = eq - 32
	m.g0 = x
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bf
	bg = fn1332(m, x+16, 76289, bf)
	a = m.M
	if bg < 0 {
		goto W
	}
	bh = x + 16
	et = fn654(m, bh)
	a = m.M
	eu = fn289(m, l0, et, bg)
	a = m.M
	fn92(m, bh)
	a = m.M
X:
	m.g0 = x + 32
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 139549
	bi = b + 160
	ev = m.g0
	y = ev - 32
	m.g0 = y
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bi
	bj = fn1332(m, y+16, 76219, bi)
	a = m.M
	if bj < 0 {
		goto Y
	}
	bk = y + 16
	ey = fn654(m, bk)
	a = m.M
	ez = fn289(m, l0, ey, bj)
	a = m.M
	fn92(m, bk)
	a = m.M
Z:
	m.g0 = y + 32
	X = 0
	eA = m.g0
	z = eA - 32
	m.g0 = z
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cw
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	bl = fn1332(m, z+16, 75151, X)
	a = m.M
	if bl < X {
		goto aa
	}
	bm = z + 16
	eD = fn654(m, bm)
	a = m.M
	eE = fn289(m, l0, eD, bl)
	a = m.M
	fn92(m, bm)
	a = m.M
ab:
	m.g0 = z + 32
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 139549
	bn = b + 144
	eF = m.g0
	A = eF - 32
	m.g0 = A
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cx
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bn
	bo = fn1332(m, A+16, 66651, bn)
	a = m.M
	if bo < 0 {
		goto ac
	}
	bp = A + 16
	eI = fn654(m, bp)
	a = m.M
	eJ = fn289(m, l0, eI, bo)
	a = m.M
	fn92(m, bp)
	a = m.M
ad:
	m.g0 = A + 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 139549
	bq = b + 128
	eK = m.g0
	B = eK - 32
	m.g0 = B
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cy
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bq
	br = fn1332(m, B+16, 66756, bq)
	a = m.M
	if br < 0 {
		goto ae
	}
	bs = B + 16
	eN = fn654(m, bs)
	a = m.M
	eO = fn289(m, l0, eN, br)
	a = m.M
	fn92(m, bs)
	a = m.M
af:
	m.g0 = B + 32
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 139549
	bt = b + 112
	eP = m.g0
	C = eP - 32
	m.g0 = C
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bt
	bu = fn1332(m, C+16, 60161, bt)
	a = m.M
	if bu < 0 {
		goto ag
	}
	bv = C + 16
	eS = fn654(m, bv)
	a = m.M
	eT = fn289(m, l0, eS, bu)
	a = m.M
	fn92(m, bv)
	a = m.M
ah:
	m.g0 = C + 32
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 139549
	bw = b + 96
	eU = m.g0
	D = eU - 32
	m.g0 = D
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cA
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bw
	bx = fn1332(m, D+16, 61150, bw)
	a = m.M
	if bx < 0 {
		goto ai
	}
	by = D + 16
	eX = fn654(m, by)
	a = m.M
	eY = fn289(m, l0, eX, bx)
	a = m.M
	fn92(m, by)
	a = m.M
aj:
	m.g0 = D + 32
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 139549
	bz = b + 80
	eZ = m.g0
	E = eZ - 32
	m.g0 = E
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cB
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bz
	bA = fn1332(m, E+16, 60200, bz)
	a = m.M
	if bA < 0 {
		goto ak
	}
	bB = E + 16
	e2 = fn654(m, bB)
	a = m.M
	e3 = fn289(m, l0, e2, bA)
	a = m.M
	fn92(m, bB)
	a = m.M
al:
	m.g0 = E + 32
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 139549
	bC = b - -64
	e4 = m.g0
	F = e4 - 32
	m.g0 = F
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cC
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bC
	bD = fn1332(m, F+16, 61061, bC)
	a = m.M
	if bD < 0 {
		goto am
	}
	bE = F + 16
	e7 = fn654(m, bE)
	a = m.M
	e8 = fn289(m, l0, e7, bD)
	a = m.M
	fn92(m, bE)
	a = m.M
an:
	m.g0 = F + 32
	Y = 0
	e9 = m.g0
	G = e9 - 32
	m.g0 = G
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cD
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Y
	bF = fn1332(m, G+16, 67673, Y)
	a = m.M
	if bF < Y {
		goto ao
	}
	bG = G + 16
	fc = fn654(m, bG)
	a = m.M
	fd = fn289(m, l0, fc, bF)
	a = m.M
	fn92(m, bG)
	a = m.M
ap:
	m.g0 = G + 32
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 139549
	bH = b + 48
	fe = m.g0
	H = fe - 32
	m.g0 = H
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cE
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bH
	bI = fn1332(m, H+16, 60978, bH)
	a = m.M
	if bI < 0 {
		goto aq
	}
	bJ = H + 16
	fh = fn654(m, bJ)
	a = m.M
	fi = fn289(m, l0, fh, bI)
	a = m.M
	fn92(m, bJ)
	a = m.M
ar:
	m.g0 = H + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 139549
	bK = 32
	bL = b + bK
	fj = m.g0
	I = fj - bK
	m.g0 = I
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cF
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bL
	bM = fn1332(m, I+16, 66550, bL)
	a = m.M
	if bM < 0 {
		goto as
	}
	bN = I + 16
	fm = fn654(m, bN)
	a = m.M
	fn = fn289(m, l0, fm, bM)
	a = m.M
	fn92(m, bN)
	a = m.M
at:
	m.g0 = I + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139549
	bO = 16
	bP = b + bO
	fo = m.g0
	J = fo - 32
	m.g0 = J
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cG
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bP
	bQ = fn1332(m, J+bO, 74468, bP)
	a = m.M
	if bQ < 0 {
		goto au
	}
	bR = J + 16
	fr = fn654(m, bR)
	a = m.M
	fs = fn289(m, l0, fr, bQ)
	a = m.M
	fn92(m, bR)
	a = m.M
av:
	m.g0 = J + 32
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(b))) = ab
	ft = m.g0
	K = ft - 32
	m.g0 = K
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cH
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	bS = fn1332(m, K+16, 70799, b)
	a = m.M
	if bS < 0 {
		goto aw
	}
	bT = K + 16
	fw = fn654(m, bT)
	a = m.M
	fx = fn289(m, l0, fw, bS)
	a = m.M
	fn92(m, bT)
	a = m.M
ax:
	m.g0 = K + 32
	Z = 0
	fy = m.g0
	L = fy - 32
	m.g0 = L
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cI
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = Z
	bU = fn1332(m, L+16, 75089, Z)
	a = m.M
	if bU < Z {
		goto ay
	}
	bV = L + 16
	fB = fn654(m, bV)
	a = m.M
	fC = fn289(m, l0, fB, bU)
	a = m.M
	fn92(m, bV)
	a = m.M
az:
	m.g0 = L + 32
	aa = 0
	fD = m.g0
	N = fD - 32
	m.g0 = N
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aa
	bW = fn1332(m, N+16, 80500, aa)
	a = m.M
	if bW < aa {
		goto aA
	}
	bX = N + 16
	fG = fn654(m, bX)
	a = m.M
	fH = fn289(m, l0, fG, bW)
	a = m.M
	fn92(m, bX)
	a = m.M
aB:
	m.g0 = N + 32
	m.g0 = b + 480
	return
e:
	ab = bZ
	goto f
g:
	c = b0
	goto h
i:
	cT = *(*int32)(unsafe.Add(a, _consts[11]))
	cU = fn691(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	fn55(m, 65176, d)
	a = m.M
	goto j
k:
	cY = *(*int32)(unsafe.Add(a, _consts[11]))
	cZ = fn691(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	fn55(m, 65176, e)
	a = m.M
	goto l
m:
	O = i64_reinterpret_f64(c)
	if O <= 4503599627370495 {
		goto aC
	}
	if 9218868437227405311 < uint64(O) {
		b7 = c
		goto d
	}
	ap = -1023
	cb = int64(uint64(O) >> 32)
	if cb != 1072693248 {
		goto aD
	}
	if i32_wrap_i64(O) != 0 {
		T = ap
		ah = O
		U = 1072693248
		goto a
	}
	R = float64(0)
b:
	if f64_lt(f64_abs(R), float64(2.147483648e+09)) != 0 {
		goto aE
	}
	ar = -2147483648
aF:
	b8 = f64_add(R, f64_sub(float64(3), f64_convert_i32_s(ar)))
	goto n
d:
	R = b7
	goto b
a:
	aq = U + 614242
	b1 = f64_convert_i32_s(int32(uint32(aq)>>20) + T)
	b2 = f64_mul(b1, float64(0.30102999566361177))
	P = f64_add(f64_reinterpret_i64(ah&4294967295|i64_extend_i32_u(aq&1048575+1072079006)<<32), float64(-1))
	ac = f64_mul(P, f64_mul(P, float64(0.5)))
	ad = f64_reinterpret_i64(i64_reinterpret_f64(f64_sub(P, ac)) & -4294967296)
	b3 = float64(0.4342944818781689)
	b4 = f64_mul(ad, b3)
	b5 = f64_add(b2, b4)
	ae = f64_div(P, f64_add(P, float64(2)))
	af = f64_mul(ae, ae)
	Q = f64_mul(af, af)
	b6 = f64_add(f64_mul(ae, f64_add(ac, f64_add(f64_mul(Q, f64_add(f64_mul(Q, f64_add(f64_mul(Q, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), f64_mul(af, f64_add(f64_mul(Q, f64_add(f64_mul(Q, f64_add(f64_mul(Q, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), f64_sub(f64_sub(P, ad), ac))
	b7 = f64_add(b5, f64_add(f64_add(b4, f64_sub(b2, b5)), f64_add(f64_mul(b6, b3), f64_add(f64_mul(b1, float64(3.694239077158931e-13)), f64_mul(f64_add(b6, ad), float64(2.5082946711645275e-11))))))
	goto d
aG:
	cc = i64_reinterpret_f64(f64_mul(c, float64(1.8014398509481984e+16)))
	T = -1077
	ah = cc
	U = i32_wrap_i64(int64(uint64(cc) >> 32))
	goto a
aC:
	if f64_eq(c, float64(0)) != 0 {
		R = f64_div(float64(-1), f64_mul(c, c))
		goto b
	}
	if 0 <= O {
		goto aG
	}
	R = f64_div(f64_sub(c, c), float64(0))
	goto b
aD:
	T = ap
	ah = O
	U = i32_wrap_i64(cb)
	goto a
aE:
	c2 = i32_trunc_f64_s(R)
	ar = c2
	goto aF
o:
	c4 = *(*int32)(unsafe.Add(a, _consts[11]))
	c5 = fn691(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	fn55(m, 65176, f)
	a = m.M
	goto p
q:
	c9 = *(*int32)(unsafe.Add(a, _consts[11]))
	da = fn691(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	fn55(m, 65176, g)
	a = m.M
	goto r
s:
	de = *(*int32)(unsafe.Add(a, _consts[11]))
	df = fn691(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	fn55(m, 65176, h)
	a = m.M
	goto t
u:
	dj = *(*int32)(unsafe.Add(a, _consts[11]))
	dk = fn691(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	fn55(m, 65176, i)
	a = m.M
	goto v
w:
	do = *(*int32)(unsafe.Add(a, _consts[11]))
	dp = fn691(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	fn55(m, 65176, j)
	a = m.M
	goto x
y:
	dt = *(*int32)(unsafe.Add(a, _consts[11]))
	du = fn691(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = du
	fn55(m, 65176, k)
	a = m.M
	goto z
A:
	dy = *(*int32)(unsafe.Add(a, _consts[11]))
	dz = fn691(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	fn55(m, 65176, l)
	a = m.M
	goto B
C:
	dD = *(*int32)(unsafe.Add(a, _consts[11]))
	dE = fn691(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	fn55(m, 65176, n)
	a = m.M
	goto D
E:
	dI = *(*int32)(unsafe.Add(a, _consts[11]))
	dJ = fn691(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = dJ
	fn55(m, 65176, o)
	a = m.M
	goto F
G:
	dN = *(*int32)(unsafe.Add(a, _consts[11]))
	dO = fn691(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = dO
	fn55(m, 65176, p)
	a = m.M
	goto H
I:
	dS = *(*int32)(unsafe.Add(a, _consts[11]))
	dT = fn691(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	fn55(m, 65176, q)
	a = m.M
	goto J
K:
	dX = *(*int32)(unsafe.Add(a, _consts[11]))
	dY = fn691(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = dY
	fn55(m, 65176, r)
	a = m.M
	goto L
M:
	d2 = *(*int32)(unsafe.Add(a, _consts[11]))
	d3 = fn691(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = d3
	fn55(m, 65176, s)
	a = m.M
	goto N
O:
	d7 = *(*int32)(unsafe.Add(a, _consts[11]))
	d8 = fn691(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = d8
	fn55(m, 65176, t)
	a = m.M
	goto P
Q:
	ec = *(*int32)(unsafe.Add(a, _consts[11]))
	ed = fn691(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = ed
	fn55(m, 65176, u)
	a = m.M
	goto R
S:
	eh = *(*int32)(unsafe.Add(a, _consts[11]))
	ei = fn691(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	fn55(m, 65176, v)
	a = m.M
	goto T
U:
	em = *(*int32)(unsafe.Add(a, _consts[11]))
	en = fn691(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = en
	fn55(m, 65176, w)
	a = m.M
	goto V
W:
	er = *(*int32)(unsafe.Add(a, _consts[11]))
	es = fn691(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = es
	fn55(m, 65176, x)
	a = m.M
	goto X
Y:
	ew = *(*int32)(unsafe.Add(a, _consts[11]))
	ex = fn691(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	fn55(m, 65176, y)
	a = m.M
	goto Z
aa:
	eB = *(*int32)(unsafe.Add(a, _consts[11]))
	eC = fn691(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = eC
	fn55(m, 65176, z)
	a = m.M
	goto ab
ac:
	eG = *(*int32)(unsafe.Add(a, _consts[11]))
	eH = fn691(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = eH
	fn55(m, 65176, A)
	a = m.M
	goto ad
ae:
	eL = *(*int32)(unsafe.Add(a, _consts[11]))
	eM = fn691(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	fn55(m, 65176, B)
	a = m.M
	goto af
ag:
	eQ = *(*int32)(unsafe.Add(a, _consts[11]))
	eR = fn691(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	fn55(m, 65176, C)
	a = m.M
	goto ah
ai:
	eV = *(*int32)(unsafe.Add(a, _consts[11]))
	eW = fn691(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = eW
	fn55(m, 65176, D)
	a = m.M
	goto aj
ak:
	e0 = *(*int32)(unsafe.Add(a, _consts[11]))
	e1 = fn691(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = e1
	fn55(m, 65176, E)
	a = m.M
	goto al
am:
	e5 = *(*int32)(unsafe.Add(a, _consts[11]))
	e6 = fn691(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = e6
	fn55(m, 65176, F)
	a = m.M
	goto an
ao:
	fa = *(*int32)(unsafe.Add(a, _consts[11]))
	fb = fn691(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = fb
	fn55(m, 65176, G)
	a = m.M
	goto ap
aq:
	ff = *(*int32)(unsafe.Add(a, _consts[11]))
	fg = fn691(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = fg
	fn55(m, 65176, H)
	a = m.M
	goto ar
as:
	fk = *(*int32)(unsafe.Add(a, _consts[11]))
	fl = fn691(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	fn55(m, 65176, I)
	a = m.M
	goto at
au:
	fp = *(*int32)(unsafe.Add(a, _consts[11]))
	fq = fn691(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = fq
	fn55(m, 65176, J)
	a = m.M
	goto av
aw:
	fu = *(*int32)(unsafe.Add(a, _consts[11]))
	fv = fn691(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = fv
	fn55(m, 65176, K)
	a = m.M
	goto ax
ay:
	fz = *(*int32)(unsafe.Add(a, _consts[11]))
	fA = fn691(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = fA
	fn55(m, 65176, L)
	a = m.M
	goto az
aA:
	fE = *(*int32)(unsafe.Add(a, _consts[11]))
	fF = fn691(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = fF
	fn55(m, 65176, N)
	a = m.M
	goto aB
}
func fn2563(m *Module, l0 int32) {
	a := m.M
	var h, d, c, i, b, e, j, k, f, l, n int32
	var g int64
	_ = n
	h = m.g0
	d = 16
	c = h - d
	m.g0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 139544
	i = m.g0
	b = i - 32
	m.g0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = fn1332(m, b+d, 75383, c)
	a = m.M
	if e < 0 {
		j = *(*int32)(unsafe.Add(a, _consts[11]))
		k = fn691(m, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		fn55(m, 65176, b)
		a = m.M
	} else {
		f = b + 16
		l = fn654(m, f)
		a = m.M
		n = fn289(m, l0, l, e)
		a = m.M
		fn92(m, f)
		a = m.M
	}
	m.g0 = b + 32
	m.g0 = c + 16
	return
}
func fn2564(m *Module, l0 int32) {
	a := m.M
	var f, u, g, h int64
	var v, b, w, x, i, y, j, k, z, c, l, A, B, n, C, D int32
	var E, F, o, p, G, d, q, H, I, r, J, K, L, e, s, N int32
	var O, t, P, Q int32
	_, _, _ = D, K, Q
	f = 0
	v = m.g0
	b = v - 48
	m.g0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	u = *(*int64)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 139544
	j = 32
	k = b + j
	z = m.g0
	c = z - j
	m.g0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = fn1332(m, c+16, 79448, k)
	a = m.M
	if l < 0 {
		A = *(*int32)(unsafe.Add(a, _consts[11]))
		B = fn691(m, A)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = B
		fn55(m, 65176, c)
		a = m.M
	} else {
		n = c + 16
		C = fn654(m, n)
		a = m.M
		D = fn289(m, l0, C, l)
		a = m.M
		fn92(m, n)
		a = m.M
	}
	m.g0 = c + 32
	E = *(*int32)(unsafe.Add(a, uint32(w)+8))
	F = fn33(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 139544
	o = 16
	p = b + o
	G = m.g0
	d = G - 32
	m.g0 = d
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	q = fn1332(m, d+o, 65295, p)
	a = m.M
	if q < 0 {
		H = *(*int32)(unsafe.Add(a, _consts[11]))
		I = fn691(m, H)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = I
		fn55(m, 65176, d)
		a = m.M
	} else {
		r = d + 16
		J = fn654(m, r)
		a = m.M
		K = fn289(m, l0, J, q)
		a = m.M
		fn92(m, r)
		a = m.M
	}
	m.g0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = 139544
	L = m.g0
	e = L - 32
	m.g0 = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	s = fn1332(m, e+16, 70407, b)
	a = m.M
	if s < 0 {
		N = *(*int32)(unsafe.Add(a, _consts[11]))
		O = fn691(m, N)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e))) = O
		fn55(m, 65176, e)
		a = m.M
	} else {
		t = e + 16
		P = fn654(m, t)
		a = m.M
		Q = fn289(m, l0, P, s)
		a = m.M
		fn92(m, t)
		a = m.M
	}
	m.g0 = e + 32
	m.g0 = b + 48
	return
}
func fn2565(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, h, f, C, D, E, F, l, G, n, H, I, J, e, g, o int32
	var K, p, q, L, N, d, i, r, j, O, k, s, P, b, Q, R int32
	var S, T, U, V, W, X, Y, Z, t, u, aa, ab, ac, v, w, ad int32
	var ae, af, c, x, y, ag, ah, ai, z, aj, ak, A, al, am int32
	var an, ao int64
	_, _, _, _, _, _, _, _, _, _, _ = G, I, K, N, S, X, Z, ab, ae, ah, am
	B = m.g0
	h = B - 48
	m.g0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(f)+152))
	if C != 0 {
		goto b
	}
c:
	m.g0 = h + 48
	return
b:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	if D == 1 {
		goto d
	}
	l = 24385
e:
	G = fn27(m, l0, l)
	a = m.M
	n = 58308
	H = fn63(m, n)
	a = m.M
	I = fn289(m, l0, n, H)
	a = m.M
	J = m.g0
	e = J - 16
	m.g0 = e
	g = 0
	o = 81941
f:
	if l2 == g {
		goto g
	}
	K = fn27(m, l0, o)
	a = m.M
	p = l1 + g<<4
	an = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ao
	fn231(m, l0, e)
	a = m.M
	g = g + 1
	o = 58828
	goto f
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto e
h:
	q = 58130
	L = fn63(m, q)
	a = m.M
	N = fn289(m, l0, q, L)
	a = m.M
	d = h + 8
	i = f + 16
	r = 40
	j = d
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(O)
	k = 1
	s = r - k
	if s != 0 {
		i = i + k
		r = s
		j = j + k
		goto i
	}
	P = m.g0
	b = P - 32
	m.g0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	switch Q - 1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(b))) = 23976
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = fn31(m, W, 73318, b)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
l:
	goto h
g:
	m.g0 = e + 16
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(f)+152))
	if t == 1 {
		goto n
	}
	v = t
o:
	if v == 2 {
		goto p
	}
q:
	af = m.g0
	c = af - 32
	m.g0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 12 <= uint32(y) {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	z = y << 2
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	fn30(m, l0, 1040, c)
	a = m.M
	m.g0 = c + 32
	A = 81938
	al = fn63(m, A)
	a = m.M
	am = fn289(m, l0, A, al)
	a = m.M
	goto c
a:
	m.g0 = b + 32
	goto m
k:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = fn27(m, l0, Y)
	a = m.M
	goto a
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if R != 0 {
		T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
		fn30(m, l0, 2507, b+16)
		a = m.M
		goto a
	}
	S = fn27(m, l0, 57888)
	a = m.M
	goto a
n:
	u = 36309
	aa = fn63(m, u)
	a = m.M
	ab = fn289(m, l0, u, aa)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f)+152))
	v = ac
	goto o
p:
	w = 46693
	ad = fn63(m, w)
	a = m.M
	ae = fn289(m, l0, w, ad)
	a = m.M
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23976
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = fn31(m, ag, 73318, c+16)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
}
func fn2566(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, h, e, E, F, G, H, l, I, n, J, K, L, f, g, o int32
	var N, p, q, O, P, d, i, r, j, Q, k, s, R, b, S, T int32
	var U, V, W, X, Y, Z, aa, ab, t, ac, ad, u, v, ae, af, ag int32
	var w, x, ah, ai, y, aj, ak, al, c, z, A, am, an, ao, B, ap int32
	var aq, C, ar, as int32
	var at, au int64
	var av float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = I, K, N, P, U, Z, ab, ad, af, ai, ak, an, as
	D = m.g0
	h = D - 48
	m.g0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if E != 0 {
		goto b
	}
c:
	m.g0 = h + 48
	return
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	if F == 1 {
		goto d
	}
	l = 24385
e:
	I = fn27(m, l0, l)
	a = m.M
	n = 58308
	J = fn63(m, n)
	a = m.M
	K = fn289(m, l0, n, J)
	a = m.M
	L = m.g0
	f = L - 16
	m.g0 = f
	g = 0
	o = 81941
f:
	if l2 == g {
		goto g
	}
	N = fn27(m, l0, o)
	a = m.M
	p = l1 + g<<4
	at = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f))) = au
	fn231(m, l0, f)
	a = m.M
	g = g + 1
	o = 58828
	goto f
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = H
	goto e
h:
	q = 58130
	O = fn63(m, q)
	a = m.M
	P = fn289(m, l0, q, O)
	a = m.M
	d = h + 8
	i = e + 16
	r = 40
	j = d
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Q)
	k = 1
	s = r - k
	if s != 0 {
		i = i + k
		r = s
		j = j + k
		goto i
	}
	R = m.g0
	b = R - 32
	m.g0 = b
	S = *(*int32)(unsafe.Add(a, uint32(d)+32))
	switch S - 1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(b))) = 23976
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = fn31(m, Y, 73318, b)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
l:
	goto h
g:
	m.g0 = f + 16
	goto l
m:
	t = 58152
	ac = fn63(m, t)
	a = m.M
	ad = fn289(m, l0, t, ac)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(e)+160))
	fn123(m, l0, av)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if u == 1 {
		goto n
	}
	w = u
o:
	if w == 2 {
		goto p
	}
q:
	y = 58066
	aj = fn63(m, y)
	a = m.M
	ak = fn289(m, l0, y, aj)
	a = m.M
	al = m.g0
	c = al - 32
	m.g0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if 12 <= uint32(A) {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	B = A << 2
	ap = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	fn30(m, l0, 1040, c)
	a = m.M
	m.g0 = c + 32
	C = 81938
	ar = fn63(m, C)
	a = m.M
	as = fn289(m, l0, C, ar)
	a = m.M
	goto c
a:
	m.g0 = b + 32
	goto m
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = fn27(m, l0, aa)
	a = m.M
	goto a
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if T != 0 {
		V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
		fn30(m, l0, 2507, b+16)
		a = m.M
		goto a
	}
	U = fn27(m, l0, 57888)
	a = m.M
	goto a
n:
	v = 36309
	ae = fn63(m, v)
	a = m.M
	af = fn289(m, l0, v, ae)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)+152))
	w = ag
	goto o
p:
	x = 46693
	ah = fn63(m, x)
	a = m.M
	ai = fn289(m, l0, x, ah)
	a = m.M
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23976
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = fn31(m, am, 73318, c+16)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
}
func fn2567(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, g, O, P, Q, R, q, S, r, T, U, V, h, i, s int32
	var W, t, u, X, Y, v, f, j, w, k, Z, l, x, aa, c, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, y, am, an, z, ao, ap int32
	var aq, A, ar, as, B, at, au, n, C, o, av, p, D, aw, d, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, E, F, aH, aI, aJ, G, H int32
	var aK, aL, aM, e, I, J, aN, aO, aP, K, aQ, aR, L, aS, aT int32
	var aU, aV int64
	var aW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = S, U, W, Y, ad, ai, ak, an, ap, as, au, az, aE, aG, aI, aL
	_, _ = aO, aT
	N = m.g0
	b = N - 80
	m.g0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(g)+152))
	if O != 0 {
		goto d
	}
e:
	m.g0 = b + 80
	return
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	if P == 1 {
		goto f
	}
	q = 24385
g:
	S = fn27(m, l0, q)
	a = m.M
	r = 58102
	T = fn63(m, r)
	a = m.M
	U = fn289(m, l0, r, T)
	a = m.M
	V = m.g0
	h = V - 16
	m.g0 = h
	i = 0
	s = 81941
h:
	if l2 == i {
		goto i
	}
	W = fn27(m, l0, s)
	a = m.M
	t = l1 + i<<4
	aU = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aV
	fn231(m, l0, h)
	a = m.M
	i = i + 1
	s = 58828
	goto h
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	q = R
	goto g
j:
	u = 58130
	X = fn63(m, u)
	a = m.M
	Y = fn289(m, l0, u, X)
	a = m.M
	if l3 != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, _consts[810]))
	if al != 0 {
		goto l
	}
	z = 57888
	ao = fn63(m, z)
	a = m.M
	ap = fn289(m, l0, z, ao)
	a = m.M
c:
	aq = *(*int32)(unsafe.Add(a, _consts[810]))
	if aq == 1 {
		goto m
	}
n:
	A = 58152
	ar = fn63(m, A)
	a = m.M
	as = fn289(m, l0, A, ar)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(g)+160))
	fn123(m, l0, aW)
	a = m.M
	B = 58297
	at = fn63(m, B)
	a = m.M
	au = fn289(m, l0, B, at)
	a = m.M
	n = g + 16
	C = 40
	o = b
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(av)
	p = 1
	D = C - p
	if D != 0 {
		n = n + p
		C = D
		o = o + p
		goto o
	}
	aw = m.g0
	d = aw - 32
	m.g0 = d
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch ax - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 23976
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	aE = fn31(m, aD, 73318, d)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
r:
	goto j
i:
	m.g0 = h + 16
	goto r
k:
	v = 40
	f = b + v
	j = g + 56
	w = v
	k = f
s:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Z)
	l = 1
	x = w - l
	if x != 0 {
		j = j + l
		w = x
		k = k + l
		goto s
	}
	aa = m.g0
	c = aa - 32
	m.g0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(f)+32))
	switch ab - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 23976
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = fn31(m, ah, 73318, c)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
v:
	goto c
a:
	m.g0 = c + 32
	goto v
u:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = fn27(m, l0, aj)
	a = m.M
	goto a
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if ac != 0 {
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
		fn30(m, l0, 2507, c+16)
		a = m.M
		goto a
	}
	ad = fn27(m, l0, 57888)
	a = m.M
	goto a
l:
	y = 18627
	am = fn63(m, y)
	a = m.M
	an = fn289(m, l0, y, am)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[810])) = 0
	goto n
w:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	if E == 1 {
		goto x
	}
	G = E
y:
	if G == 2 {
		goto z
	}
A:
	aM = m.g0
	e = aM - 32
	m.g0 = e
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 12 <= uint32(J) {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	K = J << 2
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	fn30(m, l0, 1040, e)
	a = m.M
	m.g0 = e + 32
	L = 81938
	aS = fn63(m, L)
	a = m.M
	aT = fn289(m, l0, L, aS)
	a = m.M
	goto e
b:
	m.g0 = d + 32
	goto w
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = fn27(m, l0, aF)
	a = m.M
	goto b
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ay != 0 {
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = aC
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
		fn30(m, l0, 2507, d+16)
		a = m.M
		goto b
	}
	az = fn27(m, l0, 57888)
	a = m.M
	goto b
x:
	F = 36309
	aH = fn63(m, F)
	a = m.M
	aI = fn289(m, l0, F, aH)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+152))
	G = aJ
	goto y
z:
	H = 46693
	aK = fn63(m, H)
	a = m.M
	aL = fn289(m, l0, H, aK)
	a = m.M
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 100
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 23976
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = fn31(m, aN, 73318, e+16)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
}
func fn2568(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, g, Q, R, S, T, q, U, r, V, W, X, h, i, s int32
	var Y, t, u, Z, aa, v, f, j, w, k, ab, l, x, ac, c, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, y, ao, ap, z, aq, ar int32
	var as, A, at, au, B, av, aw, n, C, o, ax, p, D, ay, d, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, E, F, aJ, aK, aL, G, H int32
	var aM, aN, aO, e, I, J, aP, aQ, aR, K, aS, aT, L, aU, aV int32
	var N, aW, O, aX, aY float64
	var aZ, a0 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = U, W, Y, aa, af, ak, am, ap, ar, au, aw, aB, aG, aI, aK, aN
	_, _ = aQ, aV
	P = m.g0
	b = P - 80
	m.g0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+152))
	if Q != 0 {
		goto d
	}
e:
	m.g0 = b + 80
	return
d:
	N = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = f64_sub(N, f64_sub(aW, N))
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l1))) = f64_sub(O, f64_sub(aX, O))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	if R == 1 {
		goto f
	}
	q = 24385
g:
	U = fn27(m, l0, q)
	a = m.M
	r = 58138
	V = fn63(m, r)
	a = m.M
	W = fn289(m, l0, r, V)
	a = m.M
	X = m.g0
	h = X - 16
	m.g0 = h
	i = 0
	s = 81941
h:
	if 2 == i {
		goto i
	}
	Y = fn27(m, l0, s)
	a = m.M
	t = l1 + i<<4
	aZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(h))) = a0
	fn231(m, l0, h)
	a = m.M
	i = i + 1
	s = 58828
	goto h
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	q = T
	goto g
j:
	u = 58130
	Z = fn63(m, u)
	a = m.M
	aa = fn289(m, l0, u, Z)
	a = m.M
	if l2 != 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, _consts[810]))
	if an != 0 {
		goto l
	}
	z = 57888
	aq = fn63(m, z)
	a = m.M
	ar = fn289(m, l0, z, aq)
	a = m.M
c:
	as = *(*int32)(unsafe.Add(a, _consts[810]))
	if as == 1 {
		goto m
	}
n:
	A = 58152
	at = fn63(m, A)
	a = m.M
	au = fn289(m, l0, A, at)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(g)+160))
	fn123(m, l0, aY)
	a = m.M
	B = 58297
	av = fn63(m, B)
	a = m.M
	aw = fn289(m, l0, B, av)
	a = m.M
	n = g + 16
	C = 40
	o = b
o:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ax)
	p = 1
	D = C - p
	if D != 0 {
		n = n + p
		C = D
		o = o + p
		goto o
	}
	ay = m.g0
	d = ay - 32
	m.g0 = d
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch az - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 23976
	aF = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = fn31(m, aF, 73318, d)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
r:
	goto j
i:
	m.g0 = h + 16
	goto r
k:
	v = 40
	f = b + v
	j = g + 56
	w = v
	k = f
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ab)
	l = 1
	x = w - l
	if x != 0 {
		j = j + l
		w = x
		k = k + l
		goto s
	}
	ac = m.g0
	c = ac - 32
	m.g0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(f)+32))
	switch ad - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 23976
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = fn31(m, aj, 73318, c)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
v:
	goto c
a:
	m.g0 = c + 32
	goto v
u:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = fn27(m, l0, al)
	a = m.M
	goto a
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if ae != 0 {
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
		fn30(m, l0, 2507, c+16)
		a = m.M
		goto a
	}
	af = fn27(m, l0, 57888)
	a = m.M
	goto a
l:
	y = 18627
	ao = fn63(m, y)
	a = m.M
	ap = fn289(m, l0, y, ao)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[810])) = 0
	goto n
w:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	if E == 1 {
		goto x
	}
	G = E
y:
	if G == 2 {
		goto z
	}
A:
	aO = m.g0
	e = aO - 32
	m.g0 = e
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 12 <= uint32(J) {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aR
	K = J << 2
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	fn30(m, l0, 1040, e)
	a = m.M
	m.g0 = e + 32
	L = 81938
	aU = fn63(m, L)
	a = m.M
	aV = fn289(m, l0, L, aU)
	a = m.M
	goto e
b:
	m.g0 = d + 32
	goto w
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = fn27(m, l0, aH)
	a = m.M
	goto b
p:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aA != 0 {
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = aE
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = aD
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
		fn30(m, l0, 2507, d+16)
		a = m.M
		goto b
	}
	aB = fn27(m, l0, 57888)
	a = m.M
	goto b
x:
	F = 36309
	aJ = fn63(m, F)
	a = m.M
	aK = fn289(m, l0, F, aJ)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)+152))
	G = aL
	goto y
z:
	H = 46693
	aM = fn63(m, H)
	a = m.M
	aN = fn289(m, l0, H, aM)
	a = m.M
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 100
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 23976
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	aQ = fn31(m, aP, 73318, e+16)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
}
func fn2569(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, o, T, U, V, W, X, p, Y, q, Z, aa, r, ab, s int32
	var c, t, ac, ad, ae, u, af, ag, ah, v, ai, d, w, aj, ak, x int32
	var al, am, h, i, y, j, an, k, z, ao, e, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, A, az, aA, B, C, D, E, F, aB, aC, aD int32
	var aE, G, aF, aG, aH, f, H, aI, aJ, I, aK, aL, J, l, aM, aN int32
	var aO, g, K, L, aP, aQ, aR, N, aS, aT, O, aU, aV int32
	var aW, aX, n, aY, aZ, a0 float64
	var a1, a2, P, Q, R int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Y, aa, ad, ae, ag, am, ar, aw, ay, aA, aC, aE, aG, aL, aN, aQ
	_ = aV
	S = m.g0
	b = S - 80
	m.g0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(o)+152))
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aW = *(*float64)(unsafe.Add(a, uint32(U)+16))
	aX = *(*float64)(unsafe.Add(a, uint32(l0)+352))
	n = f64_trunc(f64_mul(aW, aX))
	if f64_gt(n, float64(0)) == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	if V == 1 {
		goto c
	}
	p = 24385
d:
	Y = fn27(m, l0, p)
	a = m.M
	q = 58015
	Z = fn63(m, q)
	a = m.M
	aa = fn289(m, l0, q, Z)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = f64_add(aY, f64_mul(n, float64(-0.55)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	r = b - -64
	ab = m.g0
	s = 16
	c = ab - s
	m.g0 = c
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	aZ = *(*float64)(unsafe.Add(a, uint32(r)))
	fn1305(m, c, aZ)
	a = m.M
	t = fn654(m, c)
	a = m.M
	ac = fn63(m, t)
	a = m.M
	ad = fn289(m, l0, t, ac)
	a = m.M
	ae = fn289(m, l0, 58828, 1)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	fn1305(m, c, a0)
	a = m.M
	u = fn654(m, c)
	a = m.M
	af = fn63(m, u)
	a = m.M
	ag = fn289(m, l0, u, af)
	a = m.M
	fn92(m, c)
	a = m.M
	m.g0 = c + s
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	v = b + 48
	ai = m.g0
	d = ai - 32
	m.g0 = d
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	w = fn1332(m, d+16, 58119, v)
	a = m.M
	if w < 0 {
		goto e
	}
	x = d + 16
	al = fn654(m, x)
	a = m.M
	am = fn289(m, l0, al, w)
	a = m.M
	fn92(m, x)
	a = m.M
f:
	m.g0 = d + 32
	h = b + 8
	i = o + 16
	y = 40
	j = h
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(an)
	k = 1
	z = y - k
	if z != 0 {
		i = i + k
		y = z
		j = j + k
		goto g
	}
	ao = m.g0
	e = ao - 32
	m.g0 = e
	ap = *(*int32)(unsafe.Add(a, uint32(h)+32))
	switch ap - 1 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = 23976
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	aw = fn31(m, av, 73318, e)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
a:
	m.g0 = b + 80
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	p = X
	goto d
e:
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = fn691(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	fn55(m, 65176, d)
	a = m.M
	goto f
j:
	A = 1085
	az = fn63(m, A)
	a = m.M
	aA = fn289(m, l0, A, az)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C != 0 {
		goto k
	}
	D = B
l:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 57889
	aB = fn63(m, F)
	a = m.M
	aC = fn289(m, l0, F, aB)
	a = m.M
	aD = fn63(m, E)
	a = m.M
	aE = fn289(m, l0, E, aD)
	a = m.M
	G = 57889
	aF = fn63(m, G)
	a = m.M
	aG = fn289(m, l0, G, aF)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b))) = n
	aH = m.g0
	f = aH - 32
	m.g0 = f
	R = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	H = fn1332(m, f+16, 1056, b)
	a = m.M
	if H < 0 {
		goto m
	}
	I = f + 16
	aK = fn654(m, I)
	a = m.M
	aL = fn289(m, l0, aK, H)
	a = m.M
	fn92(m, I)
	a = m.M
n:
	m.g0 = f + 32
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if J == 108 {
		goto o
	}
	if J != 114 {
		goto p
	}
	l = 20684
q:
	aM = fn63(m, l)
	a = m.M
	aN = fn289(m, l0, l, aM)
	a = m.M
p:
	aO = m.g0
	g = aO - 32
	m.g0 = g
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if 12 <= uint32(L) {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	N = L << 2
	aS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	fn30(m, l0, 1040, g)
	a = m.M
	m.g0 = g + 32
	O = 81938
	aU = fn63(m, O)
	a = m.M
	aV = fn289(m, l0, O, aU)
	a = m.M
	goto a
b:
	m.g0 = e + 32
	goto j
i:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = fn27(m, l0, ax)
	a = m.M
	goto b
h:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if aq != 0 {
		as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
		au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = au
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = at
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = as
		fn30(m, l0, 2507, e+16)
		a = m.M
		goto b
	}
	ar = fn27(m, l0, 57888)
	a = m.M
	goto b
k:
	D = C + 4
	goto l
m:
	aI = *(*int32)(unsafe.Add(a, _consts[11]))
	aJ = fn691(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	fn55(m, 65176, f)
	a = m.M
	goto n
o:
	l = 2963
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 100
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 23976
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	aQ = fn31(m, aP, 73318, g+16)
	a = m.M
	fn60(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
}
func fn2570(m *Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[810])) = -1
	return
}
func fn2571(m *Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[810])) = 1
	return
}
func fn2572(m *Module, l0 int32) {
	a := m.M
	var p, d, e, f, q, r, s, t, u, v, w, g, h, x, b, i int32
	var y, z, j, A, B, C, D, E, c, k, F, G, l, H, I int32
	var n, o int64
	_, _, _ = r, B, I
	p = m.g0
	d = p - 32
	m.g0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = 54734
	q = fn63(m, f)
	a = m.M
	r = fn289(m, l0, f, q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = fn33(m, s)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(e)+8))
		w = fn33(m, v)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
		g = 16
		h = d + g
		x = m.g0
		b = x - 32
		m.g0 = b
		n = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
		i = fn1332(m, b+g, 6707, h)
		a = m.M
		if i < 0 {
			y = *(*int32)(unsafe.Add(a, _consts[11]))
			z = fn691(m, y)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			fn55(m, 65176, b)
			a = m.M
		} else {
			j = b + 16
			A = fn654(m, j)
			a = m.M
			B = fn289(m, l0, A, i)
			a = m.M
			fn92(m, j)
			a = m.M
		}
		m.g0 = b + 32
	} else {
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(d))) = C * D
	E = m.g0
	c = E - 32
	m.g0 = c
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	k = fn1332(m, c+16, 74335, d)
	a = m.M
	if k < 0 {
		F = *(*int32)(unsafe.Add(a, _consts[11]))
		G = fn691(m, F)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c))) = G
		fn55(m, 65176, c)
		a = m.M
	} else {
		l = c + 16
		H = fn654(m, l)
		a = m.M
		I = fn289(m, l0, H, k)
		a = m.M
		fn92(m, l)
		a = m.M
	}
	m.g0 = c + 32
	*(*int32)(unsafe.Add(a, _consts[810])) = 0
	m.g0 = d + 32
	return
}
func fn2573(m *Module, l0 int32) {
	a := m.M
	var d, i int64
	var j, e, c, k, f, l, n, b, g, o, p, h, q, r int32
	_ = r
	d = 0
	j = m.g0
	e = 16
	c = j - e
	m.g0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	i = *(*int64)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	n = m.g0
	b = n - 32
	m.g0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = fn1332(m, b+e, 79380, c)
	a = m.M
	if g < 0 {
		o = *(*int32)(unsafe.Add(a, _consts[11]))
		p = fn691(m, o)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		fn55(m, 65176, b)
		a = m.M
	} else {
		h = b + 16
		q = fn654(m, h)
		a = m.M
		r = fn289(m, l0, q, g)
		a = m.M
		fn92(m, h)
		a = m.M
	}
	m.g0 = b + 32
	m.g0 = c + 16
	return
}
func fn2574(m *Module, l0 int32) {
	a := m.M
	var j, c, k, b, l, n, o, p, q, f, r, s, d, t, u, e int32
	var v, w, x, g, y, z, h, i, A int32
	j = m.g0
	c = j - 16
	m.g0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = *(*int32)(unsafe.Add(a, _consts[811]))
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[812])) = 288
		*(*int32)(unsafe.Add(a, _consts[813])) = 289
		n = *(*int32)(unsafe.Add(a, _consts[717]))
		*(*int32)(unsafe.Add(a, _consts[811])) = n
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 179360
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p & -9
	q = fn120(m, b)
	a = m.M
	f = q
	for {
		if f != 0 {
			fn1940(m, f, 0)
			a = m.M
			r = fn119(m, f)
			a = m.M
			f = r
			continue
		}
		break
		break
	}
	s = fn28(m, b)
	a = m.M
	d = s
	for {
		if d == 0 {
			break
		}
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = t & -9
		u = fn45(m, b, d)
		a = m.M
		e = u
		for {
			if e != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = v & -9
				w = fn48(m, b, e)
				a = m.M
				e = w
				continue
			}
			break
			break
		}
		x = fn29(m, b, d)
		a = m.M
		d = x
		continue
		break
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+115)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b2i32(z == h))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = b2i32(i == g) | b2i32(i == 3)
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(A)
	fn1939(m, b, l0, h, c+8)
	a = m.M
	m.g0 = c + 16
	return
}
func fn2575(m *Module, l0 int32) {
	a := m.M
	var aj, g, c, u, L, v, ak, w, N, al, am, an, ao, h, ap, n int32
	var O, P, x, Q, R, S, aq, i, T, ar, as, b, U, y, V, at int32
	var au, f, p, av, o, z, aw, ax, ay, az, A, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, W, aJ, B, X, q, aK, aL, Y, aM, aN, Z, d int32
	var aO, C, aP, D, E, aa, ab, ac, aQ, aR, aS, ad, F, G, aT, ae int32
	var aU, aV, aW, H, I, J, aX, r, aY, af, e, aZ, j, ag, a0, K int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, k, ba, bb, bc, s, bd, l int32
	var be, bf, bg, t, bh, bi, ah int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, ai int64
	var bs float64
	_, _, _, _, _ = aP, a1, a3, a8, bs
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch aj {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	return
i:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+160))
	ah = 0
	bs = fn1090(m, bi, ah, ah)
	a = m.M
	goto j
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = fn1314(m, 384)
	a = m.M
	u = g
	L = 40
	v = c
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ak)
	w = 1
	N = L - w
	if N != 0 {
		u = u + w
		L = N
		v = v + w
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = al
	bj = *(*int64)(unsafe.Add(a, uint32(g)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(g)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(g)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(g)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = bm
	am = *(*int32)(unsafe.Add(a, uint32(g)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = m.g0
	n = ap - 16
	m.g0 = n
	O = 3861
	P = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if P == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[168]))
	if Q == 0 {
		i = P
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 0 {
		i = R
		goto a
	}
	S = fn629(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = S
	i = S
a:
	*(*int32)(unsafe.Add(a, _consts[168])) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = O
	T = 0
	ar = fn466(m, c, 3, O, T)
	a = m.M
	if b2i32(ar != T) == 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+52))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = fn466(m, C, 3, aO, 0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(C)+96))
	if D != 0 {
		goto n
	}
o:
	H = 999
b:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = H
	I = 4880
	J = 0
	aX = m.g0
	r = aX - 16
	m.g0 = r
	aY = fn46(m, h)
	a = m.M
	af = fn107(m, h, I, J)
	a = m.M
	if af|1 != 0 {
		K = af
		goto c
	}
	e = fn71(m, J, 1)
	a = m.M
	if e == 0 {
		goto p
	}
	aZ = fn174(m, aY, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j == 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if j == ag {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
d:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a0&4 != 0 {
		K = e
		goto c
	}
	fn964(m, h, e, 0)
	a = m.M
	K = e
c:
	a1 = fn107(m, h, I, 1)
	a = m.M
	m.g0 = r + 16
	if K != 0 {
		goto s
	}
t:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+155)))
	if a6&4 != 0 {
		goto e
	}
	fn872(m, 71336, 0, 1)
	a = m.M
f:
	m.g0 = n + 16
	bd = *(*int32)(unsafe.Add(a, uint32(c)+152))
	l = bd
u:
	if l != 0 {
		goto v
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = t
	*(*int32)(unsafe.Add(a, _consts[168])) = t
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	fn24(m, c)
	a = m.M
	return
l:
	x = fn629(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = x
	i = x
	goto a
m:
	as = m.g0
	b = as - 80
	m.g0 = b
	U = 58
	fn208(m, b+72, 3861, U)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c+12)+64))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(V+at))))
	if au == U {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	B = 1
	X = 0
	q = y
y:
	if q != 0 {
		goto z
	}
	if B&1 != 0 {
		Z = 81941
		goto A
	}
B:
	aN = fn339(m, 175544)
	a = m.M
	Z = aN
A:
	m.g0 = b + 80
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(n))) = 3861
	fn872(m, 63137, n, 1)
	a = m.M
	goto f
w:
	f = y
	p = 1
C:
	if f != 0 {
		goto D
	}
	if p == 0 {
		goto B
	}
	goto x
D:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fn208(m, b - -64, av, 58)
	a = m.M
	o = y
	z = 0
E:
	if f == o {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = fn47(m, aB, aC)
	a = m.M
	if aD != 0 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aI = fn47(m, aF, aH)
	a = m.M
	W = aI
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	o = aJ
	z = b2i32(W == 0) | z&1
	goto E
F:
	if z&1 != 0 {
		A = p
		goto g
	}
	if V != 0 {
		goto I
	}
J:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	fn142(m, 175544, 6572, b+32)
	a = m.M
	A = 0
g:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aA
	p = A
	goto C
I:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	aw = fn889(m, b+48, b+40)
	a = m.M
	if aw == 0 {
		A = p
		goto g
	}
	goto J
G:
	W = 1
	goto H
z:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fn208(m, b+56, aK, 58)
	a = m.M
	if X != 0 {
		goto K
	}
L:
	br = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = i64_rotl(br, int64(32))
	fn142(m, 175544, 6475, b)
	a = m.M
	Y = 0
M:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	B = Y
	X = i32_wrap_i64(ai)
	q = aM
	goto y
K:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	aL = fn889(m, b+24, b+16)
	a = m.M
	if aL != 0 {
		Y = B
		goto M
	}
	goto L
n:
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ac
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+152))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = aR | aS
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = ad
	F = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aT
	ae = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ae
	aU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aV | ad
	if aa == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+64)) = ac
		H = 300
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aW
	H = 300
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = a7 | 134217728
	a8 = fn799(m, c, h)
	a = m.M
	fn520(m, d)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	k = a9
N:
	if k != 0 {
		goto O
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = s
	*(*int32)(unsafe.Add(a, _consts[168])) = s
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	a3 = fn31(m, a2, 62339, r)
	a = m.M
	fn44(m)
	a = m.M
	wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	goto d
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if a5 != 0 {
		goto e
	}
	goto t
O:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+584))
	fn24(m, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)+588))
	fn24(m, bc)
	a = m.M
	fn24(m, k)
	a = m.M
	k = ba
	goto N
v:
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+584))
	fn24(m, bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(l)+588))
	fn24(m, bg)
	a = m.M
	fn24(m, l)
	a = m.M
	l = be
	goto u
}
func fn2576(m *Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, h, d, b, i, e, j, k int32
	_, _ = g, k
	c = 58663
	f = fn63(m, c)
	a = m.M
	g = fn289(m, l0, c, f)
	a = m.M
	h = m.g0
	d = 16
	b = h - d
	m.g0 = b
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	fn544(m, l1, b+12, 32, l0)
	a = m.M
	m.g0 = b + d
	e = 76017
	j = fn63(m, e)
	a = m.M
	k = fn289(m, l0, e, j)
	a = m.M
	return
}
func fn2577(m *Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, w, x, g, y, b, c, z, A, l, B, n, o, C, D, h int32
	var E, F, p, G, H, I, q, J, i, r, K, L, d, s, N, O int32
	var t, e, P, j, Q, R, u, f, S, v, T, U int32
	var V, W, X, Y float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = x, z, A, B, C, E, F, G, H, L, P, S, U
	k = 19311
	w = fn63(m, k)
	a = m.M
	x = fn289(m, l0, k, w)
	a = m.M
	g = 0
	y = m.g0
	b = y - 144
	m.g0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = fn27(m, l0, 57492)
	a = m.M
	switch g {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	}
	o = b + 72
	C = fn32(m, o, c+56, 40)
	a = m.M
	fn1941(m, l0, o)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if D != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	if b2i32(h == 0)|b2i32(h == 255) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = f64_div(f64_convert_i32_u(h), float64(255))
	fn30(m, l0, 17231, b - -64)
	a = m.M
a:
	F = fn27(m, l0, 57594)
	a = m.M
	p = b + 24
	G = fn32(m, p, c+16, 40)
	a = m.M
	fn1941(m, l0, p)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(c)+160))
	if f64_lt(f64_abs(f64_add(V, float64(-1))), float64(0.005)) == 0 {
		goto h
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+152))
	switch I - 1 {
	case 0:
		q = 139425
		goto b
	case 1:
		goto j
	default:
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if J != 1 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if b2i32(i == 0)|b2i32(i == 255) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = f64_div(f64_convert_i32_u(i), float64(255))
	fn30(m, l0, 17250, b)
	a = m.M
c:
	fn101(m, l0, 34)
	a = m.M
	m.g0 = b + 144
	r = 57453
	K = fn63(m, r)
	a = m.M
	L = fn289(m, l0, r, K)
	a = m.M
	d = 0
d:
	if l2 != d {
		goto l
	}
	v = 75994
	T = fn63(m, v)
	a = m.M
	U = fn289(m, l0, v, T)
	a = m.M
	return
e:
	E = fn27(m, l0, 139420)
	a = m.M
	goto a
g:
	B = fn27(m, l0, 54706)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if n != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	fn30(m, l0, 53940, b+128)
	a = m.M
	goto a
f:
	A = fn27(m, l0, 54706)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if l != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	fn30(m, l0, 53946, b+112)
	a = m.M
	goto a
o:
	fn136(m, l0, l)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto p
m:
	fn136(m, l0, n)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto n
h:
	H = fn27(m, l0, 57500)
	a = m.M
	W = *(*float64)(unsafe.Add(a, uint32(c)+160))
	fn123(m, l0, W)
	a = m.M
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	fn30(m, l0, 6621, b+16)
	a = m.M
	goto k
j:
	q = 139429
	goto b
l:
	s = l1 + d<<4
	X = *(*float64)(unsafe.Add(a, uint32(s)))
	fn123(m, l0, X)
	a = m.M
	N = 44
	O = m.g0
	t = 16
	e = O - t
	m.g0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(N)
	P = fn289(m, l0, e+15, 1)
	a = m.M
	m.g0 = e + t
	Y = *(*float64)(unsafe.Add(a, uint32(s)+8))
	fn123(m, l0, f64_neg(Y))
	a = m.M
	j = d + 1
	if j == l2 {
		d = j
		goto d
	}
	Q = 32
	R = m.g0
	u = 16
	f = R - u
	m.g0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(Q)
	S = fn289(m, l0, f+15, 1)
	a = m.M
	m.g0 = f + u
	d = j
	goto d
}
func fn2578(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, g, t, af, b, ag, o, f, ah, ai, u, aj, ak, al, am, an int32
	var v, w, ao, x, ap, aq, e, ar, p, i, y, as, z, q, A, at int32
	var B, au, j, C, av, aw, ax, D, ay, az, aA, aB, E, k, aC, F int32
	var aD, aE, aF, c, d, aG, aH, G, aI, H, I, aJ, aK, r, aL, aM int32
	var J, aN, aO, aP, K, aQ, s, L, aR, aS, aT, h, N, O, aU, P int32
	var aV, aW, Q, l, aX, R, S, aY, aZ int32
	var n int64
	var a0, a1, a2, a3, T, U, V, W, X, Y, Z, a4, aa, a5, ab, a6 float64
	var a7, ac, ad, a8, a9, ba, bb float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ai, aj, ak, al, am, an, ao, ap, ar, as, at, au, aw, az, aE
	_, _, _, _, _, _, _, _, _, _, _, _ = aG, aH, aI, aJ, aL, aM, aN, aO, aS, aU, aX, aZ
	ae = m.g0
	g = ae - 16
	m.g0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch l3 - 2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		j = 0
	}
b:
	C = 15434
	av = fn63(m, C)
	a = m.M
	aw = fn289(m, l0, C, av)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t)+269)))
	if ax&2 != 0 {
		goto g
	}
h:
	aF = m.g0
	c = aF - 144
	m.g0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = fn27(m, l0, 57492)
	a = m.M
	switch l3 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	}
	I = c + 72
	aJ = fn32(m, I, d+56, 40)
	a = m.M
	fn1941(m, l0, I)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if aK != 1 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+59)))
	if b2i32(r == 0)|b2i32(r == 255) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = f64_div(f64_convert_i32_u(r), float64(255))
	fn30(m, l0, 17231, c - -64)
	a = m.M
a:
	aM = fn27(m, l0, 57594)
	a = m.M
	J = c + 24
	aN = fn32(m, J, d+16, 40)
	a = m.M
	fn1941(m, l0, J)
	a = m.M
	a8 = *(*float64)(unsafe.Add(a, uint32(d)+160))
	if f64_lt(f64_abs(f64_add(a8, float64(-1))), float64(0.005)) == 0 {
		goto l
	}
m:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+152))
	switch aP - 1 {
	case 0:
		K = 139425
		goto c
	case 1:
		goto n
	default:
	}
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aQ != 1 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if b2i32(s == 0)|b2i32(s == 255) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = f64_div(f64_convert_i32_u(s), float64(255))
	fn30(m, l0, 17250, c)
	a = m.M
d:
	fn101(m, l0, 34)
	a = m.M
	m.g0 = c + 144
	L = 57679
	aR = fn63(m, L)
	a = m.M
	aS = fn289(m, l0, L, aR)
	a = m.M
	aT = 77
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(aT)
	h = 0
p:
	if b2i32(l2 == h) == 0 {
		goto q
	}
	S = 75994
	aY = fn63(m, S)
	a = m.M
	aZ = fn289(m, l0, S, aY)
	a = m.M
	m.g0 = g + 16
	return
f:
	aq = m.g0
	e = aq - 112
	m.g0 = e
	ar = 179356
	p = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, _consts[226])) = p + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)+136))
	if y == 0 {
		goto r
	}
	Z = f64_div(f64_mul(f64_convert_i32_s(y), float64(3.141592653589793)), float64(180))
	a4 = fn75(m, Z)
	a = m.M
	aa = float64(1)
	a5 = fn87(m, Z)
	a = m.M
	ab = float64(50)
	a6 = fn49(m, f64_mul(f64_sub(aa, a5), ab))
	a = m.M
	a7 = fn49(m, f64_mul(f64_add(a4, aa), ab))
	a = m.M
	ac = a6
	ad = a7
s:
	as = fn27(m, l0, 57633)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if z != 0 {
		goto t
	}
u:
	*(*float64)(unsafe.Add(a, uint32(e)+96)) = ac
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = p
	fn30(m, l0, 76134, e+80)
	a = m.M
	q = 40
	A = e + q
	at = fn32(m, A, i+56, q)
	a = m.M
	fn770(m, l0, float64(0), A)
	a = m.M
	B = fn32(m, e, i+96, q)
	a = m.M
	fn770(m, l0, float64(1), B)
	a = m.M
	au = fn27(m, l0, 75743)
	a = m.M
	m.g0 = B + 112
	j = p
	goto b
e:
	af = m.g0
	b = af - 128
	m.g0 = b
	ag = 179352
	o = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, _consts[227])) = o + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+136))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	fn848(m, l1, b+96, l2, f64_div(f64_mul(f64_convert_i32_s(ah), float64(3.141592653589793)), float64(180)), 0)
	a = m.M
	ai = fn27(m, l0, 57605)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if u != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	fn30(m, l0, 58682, b+80)
	a = m.M
	aj = fn27(m, l0, 57705)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	fn123(m, l0, a0)
	a = m.M
	ak = fn27(m, l0, 57698)
	a = m.M
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+104))
	fn123(m, l0, a1)
	a = m.M
	al = fn27(m, l0, 57691)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+112))
	fn123(m, l0, a2)
	a = m.M
	am = fn27(m, l0, 57684)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+120))
	fn123(m, l0, a3)
	a = m.M
	an = fn27(m, l0, 76195)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(f)+144))
	v = 40
	w = b + v
	ao = fn32(m, w, f+56, v)
	a = m.M
	U = float64(0)
	if f64_gt(T, U) != 0 {
		goto x
	}
	V = U
y:
	fn770(m, l0, V, w)
	a = m.M
	W = *(*float64)(unsafe.Add(a, uint32(f)+144))
	if f64_gt(W, float64(0)) != 0 {
		goto z
	}
	X = float64(1)
A:
	x = fn32(m, b, f+96, 40)
	a = m.M
	fn770(m, l0, X, x)
	a = m.M
	ap = fn27(m, l0, 75716)
	a = m.M
	m.g0 = x + 128
	j = o
	goto b
v:
	fn136(m, l0, u)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto w
x:
	V = f64_add(T, float64(-0.001))
	goto y
z:
	X = W
	goto A
r:
	Y = float64(50)
	ac = Y
	ad = Y
	goto s
t:
	fn136(m, l0, z)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto u
g:
	D = 57673
	ay = fn63(m, D)
	a = m.M
	az = fn289(m, l0, D, ay)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(t)+220))
	aB = m.g0
	E = 16
	k = aB - E
	m.g0 = k
	aC = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC
	fn544(m, aA, k+12, 32, l0)
	a = m.M
	m.g0 = k + E
	F = 58677
	aD = fn63(m, F)
	a = m.M
	aE = fn289(m, l0, F, aD)
	a = m.M
	goto h
i:
	aL = fn27(m, l0, 139420)
	a = m.M
	goto a
k:
	aI = fn27(m, l0, 54706)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if H != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = j
	fn30(m, l0, 53940, c+128)
	a = m.M
	goto a
j:
	aH = fn27(m, l0, 54706)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if G != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = j
	fn30(m, l0, 53946, c+112)
	a = m.M
	goto a
D:
	fn136(m, l0, G)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto E
B:
	fn136(m, l0, H)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto C
l:
	aO = fn27(m, l0, 57500)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(d)+160))
	fn123(m, l0, a9)
	a = m.M
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	fn30(m, l0, 6621, c+16)
	a = m.M
	goto o
n:
	K = 139429
	goto c
q:
	N = 15
	O = 1
	aU = fn289(m, l0, g+N, O)
	a = m.M
	P = l1 + h<<4
	ba = *(*float64)(unsafe.Add(a, uint32(P)))
	fn123(m, l0, ba)
	a = m.M
	aV = 44
	aW = m.g0
	Q = 16
	l = aW - Q
	m.g0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(aV)
	aX = fn289(m, l0, l+N, O)
	a = m.M
	m.g0 = l + Q
	bb = *(*float64)(unsafe.Add(a, uint32(P)+8))
	fn123(m, l0, f64_neg(bb))
	a = m.M
	if h != 0 {
		goto F
	}
	R = 67
G:
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(R)
	h = h + 1
	goto p
F:
	R = 32
	goto G
}
func fn2579(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, aa, b, ab, o, f, ac, ad, u, ae, af, ag, ah, ai, v, w int32
	var aj, x, ak, al, e, am, p, g, y, an, z, q, A, ao, B, ap int32
	var h, C, aq, ar, as, c, d, at, au, D, av, E, F, aw, ax, r int32
	var ay, az, G, aA, aB, aC, H, aD, s, I, aE, aF, i, aG, aH, J int32
	var j, aI, K, aJ, aK, L, aL, aM, N, k, aN, aO, aP, O, l, aQ int32
	var n int64
	var aR, aS, aT, aU, P, Q, R, S, T, U, V, aV, W, aW, X, aX float64
	var aY, Y, Z, aZ, a0, a1, a2, a3, a4 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ab, ad, ae, af, ag, ah, ai, aj, ak, am, an, ao, ap, ar, at, au
	_, _, _, _, _, _, _, _, _, _, _ = av, aw, ay, az, aA, aB, aF, aI, aK, aN, aQ
	t = 0
	switch l3 - 2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		h = t
	}
b:
	C = 12782
	aq = fn63(m, C)
	a = m.M
	ar = fn289(m, l0, C, aq)
	a = m.M
	as = m.g0
	c = as - 144
	m.g0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = fn27(m, l0, 57492)
	a = m.M
	switch l3 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	}
	F = c + 72
	aw = fn32(m, F, d+56, 40)
	a = m.M
	fn1941(m, l0, F)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ax != 1 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+59)))
	if b2i32(r == 0)|b2i32(r == 255) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = f64_div(f64_convert_i32_u(r), float64(255))
	fn30(m, l0, 17231, c - -64)
	a = m.M
a:
	az = fn27(m, l0, 57594)
	a = m.M
	G = c + 24
	aA = fn32(m, G, d+16, 40)
	a = m.M
	fn1941(m, l0, G)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(d)+160))
	if f64_lt(f64_abs(f64_add(aZ, float64(-1))), float64(0.005)) == 0 {
		goto k
	}
l:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+152))
	switch aC - 1 {
	case 0:
		H = 139425
		goto c
	case 1:
		goto m
	default:
	}
n:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aD != 1 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if b2i32(s == 0)|b2i32(s == 255) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = f64_div(f64_convert_i32_u(s), float64(255))
	fn30(m, l0, 17250, c)
	a = m.M
d:
	fn101(m, l0, 34)
	a = m.M
	m.g0 = c + 144
	I = 57453
	aE = fn63(m, I)
	a = m.M
	aF = fn289(m, l0, I, aE)
	a = m.M
	i = t
o:
	if l2 == i {
		goto p
	}
	L = l1 + i<<4
	a3 = *(*float64)(unsafe.Add(a, uint32(L)))
	fn123(m, l0, a3)
	a = m.M
	aL = 44
	aM = m.g0
	N = 16
	k = aM - N
	m.g0 = k
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(aL)
	aN = fn289(m, l0, k+15, 1)
	a = m.M
	m.g0 = k + N
	a4 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	fn123(m, l0, f64_neg(a4))
	a = m.M
	aO = 32
	aP = m.g0
	O = 16
	l = aP - O
	m.g0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(aO)
	aQ = fn289(m, l0, l+15, 1)
	a = m.M
	m.g0 = l + O
	i = i + 1
	goto o
g:
	al = m.g0
	e = al - 112
	m.g0 = e
	am = 179356
	p = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, _consts[226])) = p + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if y == 0 {
		goto q
	}
	V = f64_div(f64_mul(f64_convert_i32_s(y), float64(3.141592653589793)), float64(180))
	aV = fn75(m, V)
	a = m.M
	W = float64(1)
	aW = fn87(m, V)
	a = m.M
	X = float64(50)
	aX = fn49(m, f64_mul(f64_sub(W, aW), X))
	a = m.M
	aY = fn49(m, f64_mul(f64_add(aV, W), X))
	a = m.M
	Y = aX
	Z = aY
r:
	an = fn27(m, l0, 57633)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if z != 0 {
		goto s
	}
t:
	*(*float64)(unsafe.Add(a, uint32(e)+96)) = Y
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = p
	fn30(m, l0, 76134, e+80)
	a = m.M
	q = 40
	A = e + q
	ao = fn32(m, A, g+56, q)
	a = m.M
	fn770(m, l0, float64(0), A)
	a = m.M
	B = fn32(m, e, g+96, q)
	a = m.M
	fn770(m, l0, float64(1), B)
	a = m.M
	ap = fn27(m, l0, 75743)
	a = m.M
	m.g0 = B + 112
	h = p
	goto b
f:
	aa = m.g0
	b = aa - 128
	m.g0 = b
	ab = 179352
	o = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, _consts[227])) = o + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+136))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	fn848(m, l1, b+96, l2, f64_div(f64_mul(f64_convert_i32_s(ac), float64(3.141592653589793)), float64(180)), 0)
	a = m.M
	ad = fn27(m, l0, 57605)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if u != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	fn30(m, l0, 58682, b+80)
	a = m.M
	ae = fn27(m, l0, 57705)
	a = m.M
	aR = *(*float64)(unsafe.Add(a, uint32(b)+96))
	fn123(m, l0, aR)
	a = m.M
	af = fn27(m, l0, 57698)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+104))
	fn123(m, l0, aS)
	a = m.M
	ag = fn27(m, l0, 57691)
	a = m.M
	aT = *(*float64)(unsafe.Add(a, uint32(b)+112))
	fn123(m, l0, aT)
	a = m.M
	ah = fn27(m, l0, 57684)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(b)+120))
	fn123(m, l0, aU)
	a = m.M
	ai = fn27(m, l0, 76195)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(f)+144))
	v = 40
	w = b + v
	aj = fn32(m, w, f+56, v)
	a = m.M
	Q = float64(0)
	if f64_gt(P, Q) != 0 {
		goto w
	}
	R = Q
x:
	fn770(m, l0, R, w)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(f)+144))
	if f64_gt(S, float64(0)) != 0 {
		goto y
	}
	T = float64(1)
z:
	x = fn32(m, b, f+96, 40)
	a = m.M
	fn770(m, l0, T, x)
	a = m.M
	ak = fn27(m, l0, 75716)
	a = m.M
	m.g0 = x + 128
	h = o
	goto b
u:
	fn136(m, l0, u)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto v
w:
	R = f64_add(P, float64(-0.001))
	goto x
y:
	T = S
	goto z
q:
	U = float64(50)
	Y = U
	Z = U
	goto r
s:
	fn136(m, l0, z)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto t
h:
	ay = fn27(m, l0, 139420)
	a = m.M
	goto a
j:
	av = fn27(m, l0, 54706)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if E != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h
	fn30(m, l0, 53940, c+128)
	a = m.M
	goto a
i:
	au = fn27(m, l0, 54706)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if D != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = h
	fn30(m, l0, 53946, c+112)
	a = m.M
	goto a
C:
	fn136(m, l0, D)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto D
A:
	fn136(m, l0, E)
	a = m.M
	fn101(m, l0, 95)
	a = m.M
	goto B
k:
	aB = fn27(m, l0, 57500)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+160))
	fn123(m, l0, a0)
	a = m.M
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	fn30(m, l0, 6621, c+16)
	a = m.M
	goto n
m:
	H = 139429
	goto c
e:
	return
p:
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	fn123(m, l0, a1)
	a = m.M
	aG = 44
	aH = m.g0
	J = 16
	j = aH - J
	m.g0 = j
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(aG)
	aI = fn289(m, l0, j+15, 1)
	a = m.M
	m.g0 = j + J
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	fn123(m, l0, f64_neg(a2))
	a = m.M
	K = 75994
	aJ = fn63(m, K)
	a = m.M
	aK = fn289(m, l0, K, aJ)
	a = m.M
	goto e
	goto e
}
